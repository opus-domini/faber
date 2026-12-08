package doctor_test

import (
	"context"
	"errors"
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
