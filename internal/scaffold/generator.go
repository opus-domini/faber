// Package scaffold writes rendered Golden Path projects safely to disk and
// optionally initializes a local Git repository.
package scaffold

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/internal/spec"
	"github.com/opus-domini/faber/internal/templates"
	"github.com/opus-domini/faber/pkg/faber"
)

// Options controls disk output behavior for Generate.
type Options struct {
	TargetDir string
	Force     bool
	DryRun    bool
}

// Result summarizes the generated (or planned, when DryRun is true) project.
type Result struct {
	TargetDir    string             `json:"target_dir"`
	DryRun       bool               `json:"dry_run,omitempty"`
	Project      spec.ProjectConfig `json:"project"`
	Capabilities []string           `json:"capabilities"`
	Files        []string           `json:"files"`
	GitInited    bool               `json:"git_inited"`
	NextSteps    []string           `json:"next_steps,omitempty"`
}

// Generate renders and writes a complete Go project according to cfg and opts.
func Generate(ctx context.Context, cfg spec.ProjectConfig, opts Options) (Result, error) {
	cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		return Result{}, err
	}

	targetDir := strings.TrimSpace(opts.TargetDir)
	if targetDir == "" {
		targetDir = cfg.Name
	}
	absTarget, err := filepath.Abs(targetDir)
	if err != nil {
		return Result{}, fmt.Errorf("resolve target directory: %w", err)
	}

	if err := ensureTargetReady(absTarget, opts.Force); err != nil {
		return Result{}, err
	}

	files, err := templates.RenderProject(cfg)
	if err != nil {
		return Result{}, fmt.Errorf("render templates: %w", err)
	}

	caps := cfg.Capabilities()
	if caps == nil {
		caps = []string{}
	}
	planned := make([]string, 0, len(files))
	for _, f := range files {
		planned = append(planned, f.Path)
	}

	if opts.DryRun {
		return Result{
			TargetDir:    absTarget,
			DryRun:       true,
			Project:      cfg,
			Capabilities: caps,
			Files:        planned,
			GitInited:    false,
			NextSteps:    []string{"Re-run without --dry-run to write files to disk"},
		}, nil
	}

	if err := os.MkdirAll(absTarget, 0o750); err != nil {
		return Result{}, fmt.Errorf("create target directory %s: %w", absTarget, err)
	}

	rootFS, err := os.OpenRoot(absTarget)
	if err != nil {
		return Result{}, fmt.Errorf("open confined target root %s: %w", absTarget, err)
	}
	defer func() { _ = rootFS.Close() }()

	written := make([]string, 0, len(files))
	for _, f := range files {
		if err := writeRenderedFile(rootFS, f); err != nil {
			return Result{}, err
		}
		written = append(written, f.Path)
	}

	gitInited := false
	if cfg.GitInit {
		inited, gitErr := initGitRepo(ctx, absTarget)
		if gitErr != nil {
			return Result{}, gitErr
		}
		gitInited = inited
	}

	return Result{
		TargetDir:    absTarget,
		Project:      cfg,
		Capabilities: caps,
		Files:        written,
		GitInited:    gitInited,
		NextSteps:    buildNextSteps(absTarget, cfg, gitInited),
	}, nil
}

// skillsLinkStep is the optional, user-invoked Claude Code bridge; faber itself
// never writes under vendor paths such as .claude/.
const skillsLinkStep = "make skills-link   # optional: link .agents/skills into .claude/skills for Claude Code"

// buildNextSteps lists the commands to run after a real (non dry-run) scaffold.
// The baseline commit step appears only when faber itself ran `git init`, so it
// never sweeps unrelated files of a pre-existing repository into the commit.
func buildNextSteps(targetDir string, cfg spec.ProjectConfig, gitInited bool) []string {
	steps := []string{
		fmt.Sprintf("cd %s", targetDir),
		"mise install",
	}
	if cfg.Web {
		steps = append(steps, "make build-web")
	}
	steps = append(steps, "make tidy && make ci-fast", skillsLinkStep)
	if gitInited {
		steps = append(steps, fmt.Sprintf("git add -A && git commit -m \"chore: scaffold %s with faber\"", cfg.Name))
	}
	return steps
}

func ensureTargetReady(targetDir string, force bool) error {
	if err := manifest.ValidateVersion(faber.Version()); err != nil {
		return err
	}
	info, err := os.Stat(targetDir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("stat target directory %s: %w", targetDir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("target path %s exists and is not a directory", targetDir)
	}
	if force {
		root, err := os.OpenRoot(targetDir)
		if err != nil {
			return fmt.Errorf("open target: %w", err)
		}
		defer func() { _ = root.Close() }()
		prev, found, err := manifest.ReadFromRoot(root)
		if err != nil || !found {
			return err
		}
		return manifest.CheckTransition(prev.FaberVersion, faber.Version())
	}
	entries, err := os.ReadDir(targetDir)
	if err != nil {
		return fmt.Errorf("read target directory %s: %w", targetDir, err)
	}
	if len(entries) > 0 {
		return fmt.Errorf("target directory %s is not empty (pass --force to overwrite)", targetDir)
	}
	return nil
}

func writeRenderedFile(root *os.Root, f templates.File) error {
	perm := os.FileMode(0o644)
	if f.Executable {
		perm = 0o755
	}
	return safefs.WriteFileAtomic(root, f.Path, f.Content, perm)
}

func initGitRepo(ctx context.Context, targetDir string) (bool, error) {
	if _, err := os.Stat(filepath.Join(targetDir, ".git")); err == nil {
		return false, nil
	}
	cmd := exec.CommandContext(ctx, "git", "init", "-b", "main")
	cmd.Dir = targetDir
	if out, err := cmd.CombinedOutput(); err != nil {
		return false, fmt.Errorf("git init failed: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return true, nil
}
