package scaffold_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/audit"
	"github.com/opus-domini/faber/internal/scaffold"
	"github.com/opus-domini/faber/internal/spec"
)

func TestGoldenGeneratedProjectsCompileTestAndLint(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping end-to-end golden tests in -short mode")
	}

	profiles := []struct {
		name string
		cfg  spec.ProjectConfig
	}{
		{
			name: "base",
			cfg:  spec.Default("golden-base"),
		},
		{
			name: "api-sqlite-no-cli",
			cfg: spec.ProjectConfig{
				Name:    "golden-api",
				Module:  "github.com/acme/golden-api",
				API:     true,
				Storage: spec.StorageSQLite,
			},
		},
		{
			name: "daemon-only",
			cfg: spec.ProjectConfig{
				Name:   "golden-daemon",
				Module: "github.com/acme/golden-daemon",
				Daemon: true,
			},
		},
		{
			name: "web-only",
			cfg: spec.ProjectConfig{
				Name:   "golden-web",
				Module: "github.com/acme/golden-web",
				Web:    true,
			},
		},
		{
			name: "cli-api-sqlite",
			cfg: spec.ProjectConfig{
				Name:    "golden-svc",
				Module:  "github.com/acme/golden-svc",
				CLI:     true,
				API:     true,
				Storage: spec.StorageSQLite,
			},
		},
		{
			name: "cli-api-postgres-daemon",
			cfg: spec.ProjectConfig{
				Name:    "golden-pg",
				Module:  "github.com/acme/golden-pg",
				CLI:     true,
				API:     true,
				Daemon:  true,
				Storage: spec.StoragePostgres,
			},
		},
		{
			name: "api-mysql",
			cfg: spec.ProjectConfig{
				Name:    "golden-mysql",
				Module:  "github.com/acme/golden-mysql",
				API:     true,
				Storage: spec.StorageMySQL,
			},
		},
		{
			name: "api-mariadb",
			cfg: spec.ProjectConfig{
				Name:    "golden-mariadb",
				Module:  "github.com/acme/golden-mariadb",
				API:     true,
				Storage: spec.StorageMariaDB,
			},
		},
		{
			name: "full-capabilities",
			cfg: spec.ProjectConfig{
				Name:    "golden-full",
				Module:  "github.com/acme/golden-full",
				CLI:     true,
				API:     true,
				Storage: spec.StorageSQLite,
				Web:     true,
				Daemon:  true,
				Omarchy: true,
			},
		},
	}

	_, lintErr := exec.LookPath("golangci-lint")
	if lintErr != nil && isTruthyCI() {
		t.Fatalf("golangci-lint is required in CI: %v", lintErr)
	}

	for _, profile := range profiles {
		t.Run(profile.name, func(t *testing.T) {
			target := filepath.Join(t.TempDir(), profile.cfg.Name)
			cfg := profile.cfg
			cfg.GitInit = false

			if _, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: target}); err != nil {
				t.Fatalf("Generate(%s): %v", profile.name, err)
			}

			// 1. Golden Path audit must pass 100%.
			rep, err := audit.Check(target)
			if err != nil {
				t.Fatalf("audit.Check: %v", err)
			}
			if !rep.Passed {
				t.Fatalf("generated project failed audit.Check: %+v", rep)
			}

			// 2. Resolve go.sum using cached modules if external deps are enabled.
			if cfg.CLI || cfg.HasStorage() || cfg.Omarchy {
				runCmd(t, target, "go", "mod", "tidy")
			}

			// 3. Verify gofmt, go vet, go test (including TestDocsSidebar), and golangci-lint.
			out := runCmd(t, target, "gofmt", "-l", "cmd", "internal", "pkg")
			if strings.TrimSpace(out) != "" {
				t.Fatalf("generated Go files are not gofmt-clean:\n%s", out)
			}

			runCmd(t, target, "go", "vet", "./...")
			runCmd(t, target, "go", "test", "-race", "./...")

			if lintErr == nil {
				runCmd(t, target, "golangci-lint", "run", "./...")
			}
		})
	}
}

func TestGoldenDepguardBlocksSQLiteLeak(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping depguard proof in -short mode")
	}
	if _, err := exec.LookPath("golangci-lint"); err != nil {
		if isTruthyCI() {
			t.Fatalf("golangci-lint is required in CI: %v", err)
		}
		t.Skip("golangci-lint not installed")
	}

	target := filepath.Join(t.TempDir(), "guard-demo")
	cfg := spec.ProjectConfig{
		Name:    "guard-demo",
		Module:  "github.com/acme/guard-demo",
		API:     true,
		Storage: spec.StorageSQLite,
		GitInit: false,
	}
	if _, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: target}); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	runCmd(t, target, "go", "mod", "tidy")

	// Intentionally violate the architecture boundary by importing database/sql in internal/domain.
	violation := `package domain

import "database/sql"

// LeakDB intentionally violates depguard to prove deterministic boundary enforcement.
func LeakDB(db *sql.DB) bool {
	return db != nil
}
`
	if err := os.WriteFile(filepath.Join(target, "internal", "domain", "leak.go"), []byte(violation), 0o600); err != nil {
		t.Fatalf("write violation: %v", err)
	}

	cmd := exec.CommandContext(context.Background(), "golangci-lint", "run", "./...")
	cmd.Dir = target
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatal("expected golangci-lint depguard to reject database/sql inside internal/domain")
	}
	if !strings.Contains(string(out), "depguard") {
		t.Fatalf("expected depguard error, got:\n%s", string(out))
	}
}

func runCmd(t *testing.T, dir, name string, args ...string) string {
	t.Helper()
	cmd := exec.CommandContext(context.Background(), name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("command %s %s failed in %s: %v\n%s", name, strings.Join(args, " "), dir, err, string(out))
	}
	return string(out)
}

func isTruthyCI() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("CI"))) {
	case "", "0", "false", "no", "off":
		return false
	default:
		return true
	}
}

// TestGoldenDocsGate exercises the generated Makefile and managed script
// together. Each failure must come from the intended check, not a build error.
func TestGoldenDocsGate(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping generated Make integration in -short mode")
	}
	dir := t.TempDir()
	cfg := spec.Default("domain")
	cfg.GitInit = false
	if _, err := scaffold.Generate(t.Context(), cfg, scaffold.Options{TargetDir: dir}); err != nil {
		t.Fatal(err)
	}
	runCmd(t, dir, "make", "build", "docs-check")
	testFile := filepath.Join(dir, "internal", "contract", "docs_test.go")
	original, err := os.ReadFile(testFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, replacement, failure string }{
		{"renamed", "func TestNavigation(t *testing.T) {", "no TestDocsSidebar* tests passed"},
		{"skipped", "func TestDocsSidebar(t *testing.T) { t.Skip(\"fixture\")", "no TestDocsSidebar* tests passed"},
		{"failed", "func TestDocsSidebar(t *testing.T) { t.Fatal(\"fixture failed\")", "fixture failed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			altered := strings.Replace(string(original), "func TestDocsSidebar(t *testing.T) {", tc.replacement, 1)
			if err := os.WriteFile(testFile, []byte(altered), 0o600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.CommandContext(t.Context(), "make", "docs-check")
			cmd.Dir = dir
			out, err := cmd.CombinedOutput()
			if err == nil || !strings.Contains(string(out), tc.failure) {
				t.Fatalf("expected failure containing %q, got %v:\n%s", tc.failure, err, out)
			}
		})
	}
}
