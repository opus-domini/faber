package doctor_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/doctor"
)

type fakeRunner struct {
	paths    map[string]string
	versions map[string]string
	verErr   map[string]error
}

func (f fakeRunner) LookPath(name string) (string, error) {
	if p, ok := f.paths[name]; ok {
		return p, nil
	}
	return "", errors.New("not found")
}

func (f fakeRunner) VersionOutput(_ context.Context, name string, _ ...string) (string, error) {
	if err := f.verErr[name]; err != nil {
		return "", err
	}
	return f.versions[name], nil
}

func TestRunDoctorHealthyAndGovulncheckParsing(t *testing.T) {
	r := fakeRunner{
		paths: map[string]string{
			"go":            "/usr/bin/go",
			"git":           "/usr/bin/git",
			"make":          "/usr/bin/make",
			"golangci-lint": "/usr/bin/golangci-lint",
			"mise":          "/usr/bin/mise",
			"govulncheck":   "/usr/bin/govulncheck",
		},
		versions: map[string]string{
			"go":            "go version go1.27.4 linux/amd64",
			"git":           "git version 2.49.0",
			"make":          "GNU Make 4.4.1",
			"golangci-lint": "2.15.0",
			"govulncheck":   "Go: go1.27.4\nScanner: govulncheck@v1.10.0\nDB: https://vuln.go.dev",
		},
		verErr: map[string]error{
			"mise": errors.New("probe timeout"),
		},
	}

	rep := doctor.RunWithRunner(context.Background(), r)
	if !rep.Healthy {
		t.Fatalf("expected healthy report, got %+v", rep)
	}
	for _, c := range rep.Checks {
		if c.Name == "govulncheck" && c.Version != "govulncheck@v1.10.0" {
			t.Fatalf("govulncheck version = %q, want govulncheck@v1.10.0", c.Version)
		}
	}
}

func TestRunDoctorUnhealthyWhenRequiredMissingOrBroken(t *testing.T) {
	t.Run("missing required binary", func(t *testing.T) {
		r := fakeRunner{
			paths:    map[string]string{"go": "/usr/bin/go"},
			versions: map[string]string{"go": "go version go1.27.4"},
		}
		rep := doctor.RunWithRunner(context.Background(), r)
		if rep.Healthy {
			t.Fatal("expected unhealthy report when git, make, and golangci-lint are missing")
		}
		if len(rep.MissingRequired) != 3 {
			t.Fatalf("missing required = %v, want 3 tools (git, make, golangci-lint)", rep.MissingRequired)
		}
	})

	t.Run("missing required tools get hints that work outside a mise-pinned repository", func(t *testing.T) {
		// `faber doctor` runs before any project exists, where a bare `mise install` installs nothing.
		rep := doctor.RunWithRunner(context.Background(), fakeRunner{})
		if len(rep.MissingRequired) != 4 {
			t.Fatalf("missing required = %v, want go, git, make, golangci-lint", rep.MissingRequired)
		}
		for _, c := range rep.Checks {
			if !c.Required {
				continue
			}
			worksAnywhere := strings.Contains(c.Message, "https://") || strings.Contains(c.Message, "system packages")
			if !worksAnywhere {
				t.Errorf("hint for missing %s = %q, want an install URL or system-package instruction", c.Name, c.Message)
			}
		}
	})

	t.Run("missing make only", func(t *testing.T) {
		r := fakeRunner{
			paths: map[string]string{
				"go":            "/usr/bin/go",
				"git":           "/usr/bin/git",
				"golangci-lint": "/usr/bin/golangci-lint",
			},
			versions: map[string]string{
				"go":            "go version go1.27.4",
				"git":           "git version 2.49.0",
				"golangci-lint": "2.15.0",
			},
		}
		rep := doctor.RunWithRunner(context.Background(), r)
		if rep.Healthy || len(rep.MissingRequired) != 1 || rep.MissingRequired[0] != "make" {
			t.Fatalf("expected make to be required, got %+v", rep)
		}
	})

	t.Run("required binary fails version probe", func(t *testing.T) {
		r := fakeRunner{
			paths: map[string]string{
				"go":            "/usr/bin/go",
				"git":           "/usr/bin/git",
				"make":          "/usr/bin/make",
				"golangci-lint": "/usr/bin/golangci-lint",
			},
			versions: map[string]string{
				"go":   "go version go1.27.4",
				"git":  "git version 2.49.0",
				"make": "GNU Make 4.4.1",
			},
			verErr: map[string]error{
				"golangci-lint": errors.New("corrupt binary"),
			},
		}
		rep := doctor.RunWithRunner(context.Background(), r)
		if rep.Healthy {
			t.Fatal("expected unhealthy report when required golangci-lint probe fails")
		}
	})
}

func TestDoctorGolangciLintGoVersionCompatibility(t *testing.T) {
	basePaths := map[string]string{
		"go":            "/usr/bin/go",
		"git":           "/usr/bin/git",
		"make":          "/usr/bin/make",
		"golangci-lint": "/usr/bin/golangci-lint",
	}

	lookupLint := func(t *testing.T, rep doctor.Report) doctor.ToolCheck {
		t.Helper()
		for _, c := range rep.Checks {
			if c.Name == "golangci-lint" {
				return c
			}
		}
		t.Fatal("golangci-lint check not found")
		return doctor.ToolCheck{}
	}

	t.Run("built with older Go minor fails health with mise hint", func(t *testing.T) {
		r := fakeRunner{
			paths: basePaths,
			versions: map[string]string{
				"go":            "go version go1.27.4 linux/amd64",
				"git":           "git version 2.49.0",
				"make":          "GNU Make 4.4.1",
				"golangci-lint": "golangci-lint has version 2.5.0 built with go1.25.1 from abc123 on 2025-10-01",
			},
		}
		rep := doctor.RunWithRunner(context.Background(), r)
		if rep.Healthy {
			t.Fatalf("expected unhealthy report for golangci-lint built with go1.25.1, got %+v", rep)
		}
		lc := lookupLint(t, rep)
		if !lc.Installed || lc.Healthy || lc.Version != "2.5.0" || lc.BuiltWith != "go1.25.1" {
			t.Fatalf("unexpected golangci-lint check: %+v", lc)
		}
		if !strings.Contains(lc.Message, "mise install") || !strings.Contains(lc.Message, "go1.25.1") {
			t.Fatalf("expected actionable message naming go1.25.1 and mise install, got %q", lc.Message)
		}
	})

	t.Run("same Go minor with older patch passes (go1.27.0 vs go1.27.4)", func(t *testing.T) {
		r := fakeRunner{
			paths: basePaths,
			versions: map[string]string{
				"go":            "go version go1.27.4 linux/amd64",
				"git":           "git version 2.49.0",
				"make":          "GNU Make 4.4.1",
				"golangci-lint": "golangci-lint has version 2.15.0 built with go1.27.0 from 25c5369a on 2026-10-16T11:03:09Z",
			},
		}
		rep := doctor.RunWithRunner(context.Background(), r)
		if !rep.Healthy {
			t.Fatalf("expected healthy report for same Go minor (1.27.0 vs 1.27.4), got %+v", rep)
		}
		lc := lookupLint(t, rep)
		if !lc.Healthy || lc.Version != "2.15.0" || lc.BuiltWith != "go1.27.0" {
			t.Fatalf("unexpected golangci-lint check: %+v", lc)
		}
	})

	t.Run("missing built-with token passes gracefully", func(t *testing.T) {
		r := fakeRunner{
			paths: basePaths,
			versions: map[string]string{
				"go":            "go version go1.27.4 linux/amd64",
				"git":           "git version 2.49.0",
				"make":          "GNU Make 4.4.1",
				"golangci-lint": "2.15.0",
			},
		}
		rep := doctor.RunWithRunner(context.Background(), r)
		if !rep.Healthy {
			t.Fatalf("expected healthy report when built-with is absent, got %+v", rep)
		}
		lc := lookupLint(t, rep)
		if lc.Version != "2.15.0" || lc.BuiltWith != "" {
			t.Fatalf("unexpected golangci-lint check: %+v", lc)
		}
	})

	t.Run("uses project go.mod target version when Dir is set", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/x\n\ngo 1.28.0\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		r := fakeRunner{
			paths: basePaths,
			versions: map[string]string{
				"go":            "go version go1.28.0 linux/amd64",
				"git":           "git version 2.49.0",
				"make":          "GNU Make 4.4.1",
				"golangci-lint": "golangci-lint has version 2.15.0 built with go1.27.0 from abc on 2026-10-16",
			},
		}
		rep := doctor.RunWithOptions(context.Background(), r, doctor.Options{Dir: dir})
		if rep.Healthy {
			t.Fatalf("expected unhealthy report when go.mod targets 1.28.0 and lint built with go1.27.0: %+v", rep)
		}
	})
}

func FuzzParseGolangciVersion(f *testing.F) {
	seeds := []string{
		"",
		"2.15.0",
		"golangci-lint has version 2.15.0 built with go1.27.0 from 25c5369a on 2026-10-16T11:03:09Z",
		"golangci-lint has version v2.5.0 built with go1.25.1 from deadbeef on 2025-09-01",
		"unexpected output\nsecond line",
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		ver, built := doctor.ParseGolangciVersion(raw)
		if strings.Contains(ver, "\n") {
			t.Fatalf("version must be single-line: %q", ver)
		}
		if built != "" && !strings.HasPrefix(built, "go") {
			t.Fatalf("builtWith must have go prefix when non-empty: %q", built)
		}
	})
}
