package scaffold_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/opus-domini/faber/internal/scaffold"
	"github.com/opus-domini/faber/internal/spec"
)

func TestGenerateProjectAndGitInit(t *testing.T) {
	target := filepath.Join(t.TempDir(), "beacon")
	cfg := spec.Default("beacon")
	cfg.CLI = true
	cfg.API = true
	cfg.Storage = spec.StorageSQLite

	res, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: target})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if !res.GitInited {
		t.Fatal("expected GitInited=true")
	}
	if len(res.Files) == 0 {
		t.Fatal("expected generated files")
	}
	if _, err := os.Stat(filepath.Join(target, ".git")); err != nil {
		t.Fatalf("expected .git directory: %v", err)
	}
	info, err := os.Stat(filepath.Join(target, "scripts", "go-test-nonempty.sh"))
	if err != nil {
		t.Fatalf("stat script: %v", err)
	}
	if info.Mode().Perm()&0o111 == 0 {
		t.Fatal("expected scripts/go-test-nonempty.sh to be executable")
	}
}

func TestGenerateRefusesNonEmptyDirectoryWithoutForce(t *testing.T) {
	target := t.TempDir()
	existing := filepath.Join(target, "keep.txt")
	if err := os.WriteFile(existing, []byte("precious"), 0o600); err != nil {
		t.Fatalf("write seed file: %v", err)
	}

	cfg := spec.Default("safe-app")
	cfg.GitInit = false

	if _, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: target}); err == nil {
		t.Fatal("expected error when overwriting non-empty directory without --force")
	}

	data, err := os.ReadFile(existing)
	if err != nil || string(data) != "precious" {
		t.Fatalf("existing file must remain untouched: %v %q", err, string(data))
	}

	res, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: target, Force: true})
	if err != nil {
		t.Fatalf("Generate with Force=true: %v", err)
	}
	if res.GitInited {
		t.Fatal("expected GitInited=false when cfg.GitInit=false")
	}
}

func TestGenerateRejectsInvalidConfig(t *testing.T) {
	cfg := spec.ProjectConfig{Name: "../bad"}
	if _, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: t.TempDir()}); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestGenerateForceRestoresExecutableBitAndBlocksSymlink(t *testing.T) {
	target := t.TempDir()
	scriptDir := filepath.Join(target, "scripts")
	if err := os.MkdirAll(scriptDir, 0o750); err != nil {
		t.Fatal(err)
	}
	scriptPath := filepath.Join(scriptDir, "go-test-nonempty.sh")
	if err := os.WriteFile(scriptPath, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := spec.Default("force-app")
	cfg.GitInit = false
	if _, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: target, Force: true}); err != nil {
		t.Fatalf("Generate(force): %v", err)
	}
	info, err := os.Stat(scriptPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o111 == 0 {
		t.Fatal("expected --force to restore executable bit on scripts/go-test-nonempty.sh")
	}

	// Symlink pointing outside target directory must be refused.
	outside := filepath.Join(t.TempDir(), "outside.txt")
	if err := os.WriteFile(outside, []byte("untouched"), 0o600); err != nil {
		t.Fatal(err)
	}
	symlinkTarget := filepath.Join(target, "AGENTS.md")
	if err := os.Remove(symlinkTarget); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, symlinkTarget); err != nil {
		t.Fatal(err)
	}

	if _, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: target, Force: true}); err == nil {
		t.Fatal("expected Generate to reject overwriting symlink")
	}
	got, err := os.ReadFile(outside)
	if err != nil || string(got) != "untouched" {
		t.Fatalf("external file was modified through symlink: %v %q", err, string(got))
	}

	// Ancestor symlink directory pointing outside target directory must also be refused.
	ancestorTarget := t.TempDir()
	externalDir := t.TempDir()
	if err := os.Symlink(externalDir, filepath.Join(ancestorTarget, "scripts")); err != nil {
		t.Fatal(err)
	}
	if _, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: ancestorTarget, Force: true}); err == nil {
		t.Fatal("expected Generate to reject ancestor symlink directory")
	}
	if entries, readErr := os.ReadDir(externalDir); readErr != nil || len(entries) != 0 {
		t.Fatalf("external directory modified via ancestor symlink: err=%v entries=%v", readErr, entries)
	}
}

func TestGenerateDryRunDoesNotWriteDisk(t *testing.T) {
	target := filepath.Join(t.TempDir(), "planned-app")
	cfg := spec.Default("planned-app")
	cfg.Web = true
	cfg.Storage = spec.StoragePostgres

	res, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: target, DryRun: true})
	if err != nil {
		t.Fatalf("Generate(dry-run): %v", err)
	}
	if !res.DryRun || res.GitInited || len(res.Files) == 0 || len(res.Capabilities) == 0 {
		t.Fatalf("unexpected dry-run result: %+v", res)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatalf("expected dry-run not to create %s, err=%v", target, err)
	}
}
