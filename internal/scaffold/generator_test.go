package scaffold_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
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

func TestGenerateBaselineCommitNextSteps(t *testing.T) {
	t.Run("includes baseline commit step when GitInit is true", func(t *testing.T) {
		target := filepath.Join(t.TempDir(), "baseline-app")
		cfg := spec.Default("baseline-app")
		cfg.API = true
		cfg.GitInit = true

		res, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: target})
		if err != nil {
			t.Fatalf("Generate: %v", err)
		}
		wantCommit := `git add -A && git commit -m "chore: scaffold baseline-app with faber"`
		if len(res.NextSteps) < 2 {
			t.Fatalf("unexpected NextSteps: %v", res.NextSteps)
		}
		if res.NextSteps[len(res.NextSteps)-2] != "make tidy && make ci-fast" || res.NextSteps[len(res.NextSteps)-1] != wantCommit {
			t.Fatalf("expected baseline commit step after make tidy && make ci-fast, got %v", res.NextSteps)
		}
	})

	t.Run("omits baseline commit step when GitInit is false", func(t *testing.T) {
		target := filepath.Join(t.TempDir(), "nogit-app")
		cfg := spec.Default("nogit-app")
		cfg.GitInit = false

		res, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: target})
		if err != nil {
			t.Fatalf("Generate: %v", err)
		}
		for _, step := range res.NextSteps {
			if strings.Contains(step, "git commit") {
				t.Fatalf("unexpected git commit step when GitInit=false: %v", res.NextSteps)
			}
		}
	})
}

func TestGenerateAgentClaudeSymlinksAndPreservesUserDir(t *testing.T) {
	target := filepath.Join(t.TempDir(), "claude-app")
	// Pre-create a user-owned real directory for one skill to prove --force never overwrites it.
	userSkillDir := filepath.Join(target, ".claude", "skills", "sdlc-plan")
	if err := os.MkdirAll(userSkillDir, 0o750); err != nil {
		t.Fatal(err)
	}
	userMarker := filepath.Join(userSkillDir, "custom.txt")
	if err := os.WriteFile(userMarker, []byte("keep-me"), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg := spec.Default("claude-app")
	cfg.API = true
	cfg.Agents = []string{"claude"}
	cfg.GitInit = false

	res, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: target, Force: true})
	if err != nil {
		t.Fatalf("Generate(--agent claude): %v", err)
	}
	// 7 symlinks created (8 canonical minus the preserved real sdlc-plan directory).
	if len(res.AgentLinks) != 7 {
		t.Fatalf("AgentLinks count = %d, want 7 (%v)", len(res.AgentLinks), res.AgentLinks)
	}
	if slices.Contains(res.AgentLinks, ".claude/skills/sdlc-plan") {
		t.Fatalf("expected preexisting .claude/skills/sdlc-plan to be preserved, not symlinked")
	}
	if got, err := os.ReadFile(userMarker); err != nil || string(got) != "keep-me" {
		t.Fatalf("user skill directory was altered: err=%v got=%q", err, string(got))
	}

	// Verify created symlinks are relative and resolve to canonical SKILL.md files.
	linkPath := filepath.Join(target, ".claude", "skills", "sdlc-specify")
	dest, err := os.Readlink(linkPath)
	if err != nil {
		t.Fatalf("Readlink(%s): %v", linkPath, err)
	}
	if dest != "../../.agents/skills/sdlc-specify" {
		t.Fatalf("symlink target = %q, want ../../.agents/skills/sdlc-specify", dest)
	}
	if _, err := os.Stat(filepath.Join(linkPath, "SKILL.md")); err != nil {
		t.Fatalf("symlink does not resolve to SKILL.md: %v", err)
	}
}

func TestGeneratedMakefileCheckLintAndSkillsLink(t *testing.T) {
	if _, err := exec.LookPath("make"); err != nil {
		t.Skip("make not installed")
	}

	target := filepath.Join(t.TempDir(), "mk-test")
	cfg := spec.Default("mk-test")
	cfg.API = true
	cfg.GitInit = false
	if _, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: target}); err != nil {
		t.Fatalf("Generate: %v", err)
	}

	runCheckLint := func(t *testing.T, fakeOutput string) (string, error) {
		t.Helper()
		fakeBin := t.TempDir()
		script := filepath.Join(fakeBin, "golangci-lint")
		body := "#!/bin/sh\necho '" + fakeOutput + "'\n"
		if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
		cmd := exec.CommandContext(context.Background(), "make", "check-lint")
		cmd.Dir = target
		cmd.Env = append(os.Environ(), "PATH="+fakeBin+":"+os.Getenv("PATH"))
		out, err := cmd.CombinedOutput()
		return string(out), err
	}

	t.Run("check-lint rejects golangci-lint built with older Go minor", func(t *testing.T) {
		out, err := runCheckLint(t, "golangci-lint has version 2.5.0 built with go1.25.1 from abc on 2025-10-01")
		if err == nil {
			t.Fatalf("expected make check-lint to fail for go1.25.1, output:\n%s", out)
		}
		if !strings.Contains(out, "built with go1.25.1") || !strings.Contains(out, "mise install") {
			t.Fatalf("expected clear remediation message, got:\n%s", out)
		}
	})

	t.Run("check-lint accepts same Go minor with older patch (go1.27.0 vs go1.27.4)", func(t *testing.T) {
		out, err := runCheckLint(t, "golangci-lint has version 2.15.0 built with go1.27.0 from abc on 2026-10-16")
		if err != nil {
			t.Fatalf("expected make check-lint to pass for go1.27.0, err=%v out:\n%s", err, out)
		}
	})

	t.Run("check-lint warns and continues on unparseable output", func(t *testing.T) {
		out, err := runCheckLint(t, "2.15.0")
		if err != nil {
			t.Fatalf("expected make check-lint to continue on unknown format, err=%v out:\n%s", err, out)
		}
		if !strings.Contains(out, "warning:") {
			t.Fatalf("expected warning on unknown format, got:\n%s", out)
		}
	})

	t.Run("skills-link is idempotent and preserves existing user directory", func(t *testing.T) {
		userDir := filepath.Join(target, ".claude", "skills", "sdlc-plan")
		if err := os.MkdirAll(userDir, 0o750); err != nil {
			t.Fatal(err)
		}
		for range 2 {
			cmd := exec.CommandContext(context.Background(), "make", "skills-link")
			cmd.Dir = target
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("make skills-link failed: %v\n%s", err, string(out))
			}
		}
		info, err := os.Lstat(userDir)
		if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			t.Fatalf("expected user dir at .claude/skills/sdlc-plan to stay a real directory: info=%v err=%v", info, err)
		}
		specLink := filepath.Join(target, ".claude", "skills", "sdlc-specify")
		dest, err := os.Readlink(specLink)
		if err != nil || dest != "../../.agents/skills/sdlc-specify" {
			t.Fatalf("expected relative symlink at .claude/skills/sdlc-specify, got dest=%q err=%v", dest, err)
		}
	})
}
