package updater

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/internal/spec"
	"github.com/opus-domini/faber/internal/templates"
)

// ErrAdopted refuses a second adoption. A project is adopted once: afterwards update
// brings the harness to a new version, config set changes the languages and work prepare
// makes a new clone ready.
var ErrAdopted = errors.New("this project already uses Faber")

// InitOptions names the languages chosen for the adoption. Defaults fill in what was
// not chosen.
type InitOptions struct {
	DryRun              bool
	DocsLang, SpecsLang string
	Defaults            manifest.ProjectInfo
}

// Init adopts a project. It fails with ErrAdopted when the project holds a manifest.
func Init(dir string, opts InitOptions) (Report, error) {
	return run(dir, request{init: &opts, Options: Options{DryRun: opts.DryRun}})
}

func configuredProject(opts InitOptions) (manifest.ProjectInfo, error) {
	docs, err := language(opts.DocsLang, opts.Defaults.DocsLang)
	if err != nil {
		return manifest.ProjectInfo{}, err
	}
	specs, err := language(opts.SpecsLang, opts.Defaults.SpecsLang)
	return manifest.ProjectInfo{DocsLang: docs, SpecsLang: specs}, err
}

func language(values ...string) (string, error) {
	for _, value := range values {
		if value != "" {
			lang := spec.NormalizeLang(value)
			return lang, spec.ValidateLang(lang)
		}
	}
	return spec.DefaultLang, nil
}

func detectCustomSkills(rootFS *os.Root) ([]string, error) {
	if err := safefs.RejectAncestorSymlinks(rootFS, ".agents/skills/entry"); err != nil {
		return nil, err
	}
	info, err := rootFS.Lstat(".agents/skills")
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("stat .agents/skills: %w", err)
	}
	if !info.IsDir() {
		return []string{}, nil
	}

	dir, err := rootFS.Open(".agents/skills")
	if err != nil {
		return nil, fmt.Errorf("open .agents/skills: %w", err)
	}
	defer func() { _ = dir.Close() }()

	entries, err := dir.ReadDir(-1)
	if err != nil {
		return nil, fmt.Errorf("read .agents/skills: %w", err)
	}

	canonicalSet := make(map[string]bool)
	for _, name := range templates.CanonicalSkillNames() {
		canonicalSet[name] = true
	}

	custom := make([]string, 0)
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") || canonicalSet[name] {
			continue
		}
		custom = append(custom, name)
	}
	slices.Sort(custom)
	return custom, nil
}
