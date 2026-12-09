package doctor

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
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

func findCheck(t *testing.T, rep Report, name string) ToolCheck {
	t.Helper()
	for _, c := range rep.Checks {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("%s check not found in %+v", name, rep.Checks)
	return ToolCheck{}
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

	rep := Run(context.Background(), r, Options{})
	if !rep.Healthy || len(rep.MissingRequired) != 0 {
		t.Fatalf("expected healthy report with no missing tools, got %+v", rep)
	}
	if c := findCheck(t, rep, "govulncheck"); c.Version != "govulncheck@v1.10.0" {
		t.Fatalf("govulncheck version = %q, want govulncheck@v1.10.0", c.Version)
	}
	// Optional tools that are absent or broken are not usable, yet never fail the report.
	if c := findCheck(t, rep, "mise"); c.Healthy {
		t.Fatalf("mise with a failed version probe must not be healthy: %+v", c)
	}
	if c := findCheck(t, rep, "node"); c.Installed || c.Healthy {
		t.Fatalf("missing node must be neither installed nor healthy: %+v", c)
	}
}

func TestRunDoctorUnhealthyWhenRequiredMissingOrBroken(t *testing.T) {
	t.Run("missing required binary", func(t *testing.T) {
		r := fakeRunner{
			paths:    map[string]string{"go": "/usr/bin/go"},
			versions: map[string]string{"go": "go version go1.27.4"},
		}
		rep := Run(context.Background(), r, Options{})
		if rep.Healthy {
			t.Fatal("expected unhealthy report when git, make, and golangci-lint are missing")
		}
		if len(rep.MissingRequired) != 3 {
			t.Fatalf("missing required = %v, want 3 tools (git, make, golangci-lint)", rep.MissingRequired)
		}
	})

	t.Run("missing required tools get hints that work outside a mise-pinned repository", func(t *testing.T) {
		// `faber doctor` runs before any project exists, where a bare `mise install` installs nothing.
		rep := Run(context.Background(), fakeRunner{}, Options{})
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
		rep := Run(context.Background(), r, Options{})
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
		rep := Run(context.Background(), r, Options{})
		if rep.Healthy {
			t.Fatal("expected unhealthy report when required golangci-lint probe fails")
		}
		// The binary is on PATH, so it is installed but unusable, never missing.
		if c := findCheck(t, rep, "golangci-lint"); !c.Installed || c.Healthy || c.Path == "" {
			t.Fatalf("golangci-lint with a failed version probe must be installed, unhealthy, and keep its path: %+v", c)
		}
		if len(rep.MissingRequired) != 0 {
			t.Fatalf("missing required = %v, want none: a tool found on PATH is not missing", rep.MissingRequired)
		}
	})
}

// requireNoGoModAbove skips when dir or one of its ancestors holds a go.mod,
// because dir is then not outside a Go module on this machine.
func requireNoGoModAbove(t *testing.T, dir string) {
	t.Helper()
	for cur := dir; ; {
		if _, err := os.Stat(filepath.Join(cur, "go.mod")); err == nil {
			t.Skipf("%s has a go.mod at or above it; cannot test outside a Go module here", dir)
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return
		}
		cur = parent
	}
}

func TestDoctorGolangciLintCompatibility(t *testing.T) {
	// Real `golangci-lint version` output from a v1 release, which cannot load a v2 `.golangci.yml`.
	const v1Output = "golangci-lint has version 1.64.8 built with go1.24.1 from 8b37f141 on 2025-03-17T20:41:53Z"
	v2Output := func(goVersion string) string {
		return "golangci-lint has version 2.15.0 built with " + goVersion + " from 25c5369a on 2026-10-16T11:03:09Z"
	}

	cases := []struct {
		name          string
		files         map[string]string // module layout written under a temp root
		runFrom       string            // directory doctor starts from, relative to the temp root
		lintOutput    string
		wantHealthy   bool
		wantVersion   string
		wantBuiltWith string
		wantMessage   []string // substrings; "{root}" expands to the temp root
	}{
		{
			name:          "v1 is rejected with the v2 hint even when its Go build satisfies go.mod",
			files:         map[string]string{"go.mod": "module example.com/x\n\ngo 1.24.0\n"},
			runFrom:       ".",
			lintOutput:    v1Output,
			wantVersion:   "1.64.8",
			wantBuiltWith: "go1.24.1",
			wantMessage:   []string{"1.64.8 predates v2", "install golangci-lint v2", "https://golangci-lint.run/"},
		},
		{
			name:          "v1 is rejected with the v2 hint outside a Go module",
			runFrom:       ".",
			lintOutput:    v1Output,
			wantVersion:   "1.64.8",
			wantBuiltWith: "go1.24.1",
			wantMessage:   []string{"1.64.8 predates v2", "install golangci-lint v2"},
		},
		{
			name:          "v2 built with an older Go minor than go.mod is rejected naming that go.mod",
			files:         map[string]string{"go.mod": "module example.com/x\n\ngo 1.27.0\n"},
			runFrom:       ".",
			lintOutput:    v2Output("go1.26.3"),
			wantVersion:   "2.15.0",
			wantBuiltWith: "go1.26.3",
			wantMessage:   []string{"built with go1.26.3, older than go1.27", filepath.Join("{root}", "go.mod"), "mise install", "Go >= 1.27"},
		},
		{
			name:          "patch differences are compatible (go1.27.0 build, go 1.27.4 target)",
			files:         map[string]string{"go.mod": "module example.com/x\n\ngo 1.27.4\n"},
			runFrom:       ".",
			lintOutput:    v2Output("go1.27.0"),
			wantHealthy:   true,
			wantVersion:   "2.15.0",
			wantBuiltWith: "go1.27.0",
			wantMessage:   []string{"ok"},
		},
		{
			name:          "a subdirectory resolves the module's go.mod",
			files:         map[string]string{"go.mod": "module example.com/x\n\ngo 1.27.0\n", "internal/pkg/pkg.go": "package pkg\n"},
			runFrom:       "internal/pkg",
			lintOutput:    v2Output("go1.26.3"),
			wantVersion:   "2.15.0",
			wantBuiltWith: "go1.26.3",
			wantMessage:   []string{"older than go1.27", filepath.Join("{root}", "go.mod")},
		},
		{
			name: "the nearest go.mod wins over an enclosing module",
			files: map[string]string{
				"go.mod":          "module example.com/x\n\ngo 1.27.0\n",
				"tools/go.mod":    "module example.com/x/tools\n\ngo 1.26.0\n",
				"tools/cmd/do.go": "package main\n",
			},
			runFrom:       "tools/cmd",
			lintOutput:    v2Output("go1.26.3"),
			wantHealthy:   true,
			wantVersion:   "2.15.0",
			wantBuiltWith: "go1.26.3",
			wantMessage:   []string{"ok"},
		},
		{
			name:          "outside a Go module the build version is reported without a comparison",
			runFrom:       ".",
			lintOutput:    v2Output("go1.20.0"),
			wantHealthy:   true,
			wantVersion:   "2.15.0",
			wantBuiltWith: "go1.20.0",
			wantMessage:   []string{"ok"},
		},
		{
			name:          "a go.mod without a go directive skips the comparison",
			files:         map[string]string{"go.mod": "module example.com/x\n"},
			runFrom:       ".",
			lintOutput:    v2Output("go1.20.0"),
			wantHealthy:   true,
			wantVersion:   "2.15.0",
			wantBuiltWith: "go1.20.0",
			wantMessage:   []string{"ok"},
		},
		{
			name:        "output without a built-with token passes",
			files:       map[string]string{"go.mod": "module example.com/x\n\ngo 1.27.4\n"},
			runFrom:     ".",
			lintOutput:  "2.15.0",
			wantHealthy: true,
			wantVersion: "2.15.0",
			wantMessage: []string{"ok"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			if _, hasGoMod := tc.files["go.mod"]; !hasGoMod {
				requireNoGoModAbove(t, root)
			}
			for rel, content := range tc.files {
				path := filepath.Join(root, filepath.FromSlash(rel))
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			r := fakeRunner{
				paths: map[string]string{
					"go":            "/usr/bin/go",
					"git":           "/usr/bin/git",
					"make":          "/usr/bin/make",
					"golangci-lint": "/usr/bin/golangci-lint",
				},
				versions: map[string]string{
					"go":            "go version go1.27.4 linux/amd64",
					"git":           "git version 2.49.0",
					"make":          "GNU Make 4.4.1",
					"golangci-lint": tc.lintOutput,
				},
			}

			rep := Run(context.Background(), r, Options{Dir: filepath.Join(root, filepath.FromSlash(tc.runFrom))})

			lint := findCheck(t, rep, "golangci-lint")
			if rep.Healthy != tc.wantHealthy || lint.Healthy != tc.wantHealthy {
				t.Fatalf("healthy: report=%v lint=%v, want %v (%+v)", rep.Healthy, lint.Healthy, tc.wantHealthy, lint)
			}
			if len(rep.MissingRequired) != 0 {
				t.Fatalf("an installed golangci-lint must not be reported missing: %v", rep.MissingRequired)
			}
			if !lint.Installed || lint.Version != tc.wantVersion || lint.BuiltWith != tc.wantBuiltWith {
				t.Fatalf("golangci-lint check = %+v, want version %q built with %q", lint, tc.wantVersion, tc.wantBuiltWith)
			}
			for _, want := range tc.wantMessage {
				want = strings.ReplaceAll(want, "{root}", root)
				if !strings.Contains(lint.Message, want) {
					t.Errorf("message %q does not contain %q", lint.Message, want)
				}
			}
		})
	}
}

func TestDoctorRefusesSymlinkedGoModWithoutWalkingPast(t *testing.T) {
	// Both the parent go.mod (1.27) and the symlink target (1.30) are newer than the
	// go1.26.3 build, so following the symlink or walking past it to the parent
	// would make golangci-lint unhealthy. Refusing it leaves no target: "ok".
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/x\n\ngo 1.27.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(root, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "real.mod"), []byte("module example.com/x/sub\n\ngo 1.30.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// A relative target keeps the link inside the opened directory.
	if err := os.Symlink("real.mod", filepath.Join(sub, "go.mod")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	r := fakeRunner{
		paths: map[string]string{
			"go":            "/usr/bin/go",
			"git":           "/usr/bin/git",
			"make":          "/usr/bin/make",
			"golangci-lint": "/usr/bin/golangci-lint",
		},
		versions: map[string]string{
			"go":            "go version go1.27.4 linux/amd64",
			"git":           "git version 2.49.0",
			"make":          "GNU Make 4.4.1",
			"golangci-lint": "golangci-lint has version 2.15.0 built with go1.26.3 from 25c5369a on 2026-10-16T11:03:09Z",
		},
	}
	rep := Run(context.Background(), r, Options{Dir: sub})

	if target := findGoTarget(sub); target != (goTarget{}) {
		t.Fatalf("findGoTarget(%s) = %+v, want no target for a symlinked go.mod", sub, target)
	}
	lint := findCheck(t, rep, "golangci-lint")
	if !rep.Healthy || !lint.Healthy || lint.Message != "ok" {
		t.Fatalf("report healthy=%v, lint = %+v; want healthy with message \"ok\"", rep.Healthy, lint)
	}
}

// FuzzParseGolangciVersion feeds arbitrary version numbers and build metadata
// through the real `golangci-lint version` output format. The parsed fields must
// round-trip, and the verdict must follow the compatibility contract: releases
// before v2 fail, a build Go minor older than the target fails, patch numbers
// never matter, and without a target only the major version is checked.
func FuzzParseGolangciVersion(f *testing.F) {
	f.Add(uint16(2), uint16(15), uint16(0), uint16(27), uint16(0), true, uint16(27), uint16(4), "25c5369a on 2026-10-16T11:03:09Z")
	f.Add(uint16(1), uint16(64), uint16(8), uint16(24), uint16(1), true, uint16(24), uint16(0), "8b37f141 on 2025-03-17T20:41:53Z")
	f.Add(uint16(1), uint16(64), uint16(8), uint16(24), uint16(1), false, uint16(0), uint16(0), "")
	f.Add(uint16(2), uint16(5), uint16(0), uint16(25), uint16(1), true, uint16(27), uint16(0), "abc123 on 2025-10-01\nsecond line")
	f.Add(uint16(2), uint16(15), uint16(0), uint16(20), uint16(9), false, uint16(0), uint16(0), "built with go1.99.0")

	var lintProbe probeSpec
	for _, p := range probes {
		if p.name == golangciLintTool {
			lintProbe = p
		}
	}

	f.Fuzz(func(t *testing.T, major, minor, patch, goMinor, goPatch uint16, hasTarget bool, targetMinor, targetPatch uint16, trailer string) {
		wantVersion := fmt.Sprintf("%d.%d.%d", major, minor, patch)
		wantBuiltWith := fmt.Sprintf("go1.%d.%d", goMinor, goPatch)
		raw := fmt.Sprintf("golangci-lint has version %s built with %s from %s", wantVersion, wantBuiltWith, trailer)

		var target goTarget
		if hasTarget {
			target = goTarget{version: fmt.Sprintf("1.%d.%d", targetMinor, targetPatch), goMod: "/repo/go.mod"}
		}
		got := evaluateGolangciLint(lintProbe, "/usr/bin/golangci-lint", raw, target)

		if got.Version != wantVersion || got.BuiltWith != wantBuiltWith {
			t.Fatalf("parsed (%q, %q) from %q, want (%q, %q)", got.Version, got.BuiltWith, raw, wantVersion, wantBuiltWith)
		}
		wantHealthy := major >= 2 && (!hasTarget || goMinor >= targetMinor)
		if got.Healthy != wantHealthy {
			t.Fatalf("healthy = %v for v%s built with %s against target %+v, want %v (%s)", got.Healthy, wantVersion, wantBuiltWith, target, wantHealthy, got.Message)
		}
	})
}
