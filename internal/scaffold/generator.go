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
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/internal/spec"
	"github.com/opus-domini/faber/internal/templates"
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
	AgentLinks   []string           `json:"agent_links,omitempty"`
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
	plannedLinks := plannedAgentLinks(cfg, files)

	if opts.DryRun {
		return Result{
			TargetDir:    absTarget,
			DryRun:       true,
			Project:      cfg,
			Capabilities: caps,
			Files:        planned,
			AgentLinks:   plannedLinks,
			GitInited:    false,
			NextSteps:    []string{"Re-run without --dry-run to write files to disk"},
		}, nil
	}

	written, agentLinks, gitInited, err := writeProjectToDisk(ctx, absTarget, cfg, files)
	if err != nil {
		return Result{}, err
	}

	return Result{
		TargetDir:    absTarget,
		Project:      cfg,
		Capabilities: caps,
		Files:        written,
		AgentLinks:   agentLinks,
		GitInited:    gitInited,
		NextSteps:    buildNextSteps(absTarget, cfg),
	}, nil
}

func writeProjectToDisk(ctx context.Context, absTarget string, cfg spec.ProjectConfig, files []templates.File) (written, agentLinks []string, gitInited bool, err error) {
	if err = os.MkdirAll(absTarget, 0o750); err != nil {
		return nil, nil, false, fmt.Errorf("create target directory %s: %w", absTarget, err)
	}

	rootFS, err := os.OpenRoot(absTarget)
	if err != nil {
		return nil, nil, false, fmt.Errorf("open confined target root %s: %w", absTarget, err)
	}
	defer func() { _ = rootFS.Close() }()

	written = make([]string, 0, len(files))
	for _, f := range files {
		if err = writeRenderedFile(rootFS, f); err != nil {
			return nil, nil, false, err
		}
		written = append(written, f.Path)
	}

	agentLinks, err = createAgentLinks(rootFS, cfg, files)
	if err != nil {
		return nil, nil, false, err
	}

	if cfg.GitInit {
		gitInited, err = initGitRepo(ctx, absTarget)
		if err != nil {
			return nil, nil, false, err
		}
	}
	return written, agentLinks, gitInited, nil
}

func skillNamesFromFiles(files []templates.File) []string {
	const prefix = ".agents/skills/"
	const suffix = "/SKILL.md"
	names := make([]string, 0, 8)
	for _, f := range files {
		if !strings.HasPrefix(f.Path, prefix) || !strings.HasSuffix(f.Path, suffix) {
			continue
		}
		name := strings.TrimSuffix(strings.TrimPrefix(f.Path, prefix), suffix)
		if name != "" && !strings.Contains(name, "/") {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

func plannedAgentLinks(cfg spec.ProjectConfig, files []templates.File) []string {
	if !slices.Contains(cfg.Agents, "claude") {
		return nil
	}
	names := skillNamesFromFiles(files)
	links := make([]string, 0, len(names))
	for _, name := range names {
		links = append(links, ".claude/skills/"+name)
	}
	return links
}

func createAgentLinks(root *os.Root, cfg spec.ProjectConfig, files []templates.File) ([]string, error) {
	if !slices.Contains(cfg.Agents, "claude") {
		return nil, nil
	}
	if err := safefs.RejectAncestorSymlinks(root, ".claude/skills/placeholder"); err != nil {
		return nil, err
	}
	if err := root.MkdirAll(filepath.FromSlash(".claude/skills"), 0o750); err != nil {
		return nil, fmt.Errorf("create .claude/skills: %w", err)
	}

	names := skillNamesFromFiles(files)
	created := make([]string, 0, len(names))
	for _, name := range names {
		rel := ".claude/skills/" + name
		if _, err := root.Lstat(filepath.FromSlash(rel)); err == nil {
			// Preserve preexisting user skill directories or links without overwriting.
			continue
		} else if !errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("stat %s: %w", rel, err)
		}
		if err := root.Symlink("../../.agents/skills/"+name, filepath.FromSlash(rel)); err != nil {
			return nil, fmt.Errorf("create symlink %s: %w", rel, err)
		}
		created = append(created, rel)
	}
	return created, nil
}

func buildNextSteps(targetDir string, cfg spec.ProjectConfig) []string {
	steps := []string{
		fmt.Sprintf("cd %s", targetDir),
		"mise install",
	}
	if cfg.Web {
		steps = append(steps, "make build-web")
	}
	steps = append(steps, "make tidy && make ci-fast")
	if cfg.GitInit {
		steps = append(steps, fmt.Sprintf("git add -A && git commit -m \"chore: scaffold %s with faber\"", cfg.Name))
	}
	return steps
}

func ensureTargetReady(targetDir string, force bool) error {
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
		return nil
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
