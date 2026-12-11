package updater

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/audit"
	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/internal/spec"
	"github.com/opus-domini/faber/internal/templates"
	"github.com/opus-domini/faber/pkg/faber"
)

// InitOptions configures brownfield repository adoption via Init.
// A nil capability flag keeps the declaration on reinitialization or the
// inferred value on first adoption. Explicit flags override that choice.
type InitOptions struct {
	DryRun    bool
	Force     bool
	Module    string
	Author    string
	DocsLang  string
	SpecsLang string
	CLI       *bool
	API       *bool
	Storage   *string
	Web       *bool
	Daemon    *bool
	Omarchy   *bool
}

// InitReport summarizes a `faber init` brownfield adoption run.
type InitReport struct {
	Path            string               `json:"path"`
	DryRun          bool                 `json:"dry_run"`
	Force           bool                 `json:"force"`
	Reinitialized   bool                 `json:"reinitialized"`
	TargetVersion   string               `json:"target_version"`
	Project         manifest.ProjectInfo `json:"project"`
	ManifestWritten bool                 `json:"manifest_written"`
	Created         int                  `json:"created"`
	Updated         int                  `json:"updated"`
	Unchanged       int                  `json:"unchanged"`
	Conflicts       int                  `json:"conflicts"`
	Changes         []Change             `json:"changes"`
	LegacySkills    []string             `json:"legacy_skills"`
	Warnings        []string             `json:"warnings"`
	Checklist       []audit.Finding      `json:"checklist"`
	Assessment      *audit.Assessment    `json:"assessment,omitempty"`
	AuditPassed     bool                 `json:"audit_passed"`
	NextActions     []string             `json:"next_actions"`
}

// Init adopts an existing Go repository into the faber harness without touching
// application business code, CI workflows, .gitignore, or legacy non-canonical skills.
//
// Safety invariants:
//   - Requires go.mod at repo root to guard against polluting non-Go directories.
//   - Refuses re-initializing an existing .faber.json unless opts.Force is true.
//   - All-or-nothing on managed-file conflicts without --force (zero partial disk writes).
//   - All file I/O is confined to os.OpenRoot with ancestor/leaf symlink rejection and atomic writes.
func Init(repoDir string, opts InitOptions) (InitReport, error) {
	if err := manifest.ValidateVersion(faber.Version()); err != nil {
		return InitReport{}, err
	}
	if err := validateInitOptions(opts); err != nil {
		return InitReport{}, err
	}

	absRoot, rootFS, err := safefs.OpenDir(repoDir)
	if err != nil {
		return InitReport{}, err
	}
	defer func() { _ = rootFS.Close() }()

	existingMeta, reinit, err := checkInitPreconditions(rootFS, absRoot, opts.Force)
	if err != nil {
		return InitReport{}, err
	}

	targetVersion := faber.Version()
	plannedManifest, err := buildInitManifest(rootFS, absRoot, opts, existingMeta, targetVersion)
	if err != nil {
		return InitReport{}, err
	}

	canonical, err := templates.CanonicalHarnessFiles()
	if err != nil {
		return InitReport{}, fmt.Errorf("load canonical harness files: %w", err)
	}

	report := InitReport{
		Path:          absRoot,
		DryRun:        opts.DryRun,
		Force:         opts.Force,
		Reinitialized: reinit,
		TargetVersion: targetVersion,
		Project:       plannedManifest.Project,
		Changes:       make([]Change, 0, len(canonical)),
		LegacySkills:  []string{},
		Warnings:      []string{},
		Checklist:     []audit.Finding{},
		NextActions:   []string{},
	}

	// Phase 1: Preflight all canonical managed harness files without mutating disk.
	ops, err := planInitOps(rootFS, canonical, opts.Force, &report)
	if err != nil {
		return InitReport{}, err
	}

	legacySkills, warnings, err := collectInitAdvisories(rootFS)
	if err != nil {
		return InitReport{}, err
	}
	report.LegacySkills = legacySkills
	report.Warnings = warnings

	// All-or-nothing guard: never partially adopt a brownfield repo on unresolved conflicts.
	if report.Conflicts > 0 || opts.DryRun {
		auditRep, checkErr := audit.CheckResidual(absRoot, plannedManifest)
		if checkErr != nil {
			return InitReport{}, checkErr
		}
		applyAuditChecklist(&report, auditRep)
		report.NextActions = buildInitNextActions(report)
		return report, nil
	}

	// Phase 2: Atomically write all canonical managed harness files, then persist .faber.json.
	if err := applyInitOps(rootFS, ops, &plannedManifest); err != nil {
		return InitReport{}, err
	}
	report.ManifestWritten = true

	auditRep, err := audit.Check(absRoot)
	if err != nil {
		return InitReport{}, err
	}
	applyAuditChecklist(&report, auditRep)
	report.NextActions = buildInitNextActions(report)
	return report, nil
}

func planInitOps(rootFS *os.Root, canonical []templates.File, force bool, report *InitReport) ([]plannedOp, error) {
	ops := make([]plannedOp, 0, len(canonical))
	for _, f := range canonical {
		op, err := planFile(rootFS, f, "", false, force)
		if err != nil {
			return nil, err
		}
		ops = append(ops, op)
		report.Changes = append(report.Changes, op.change)
		tallyAction(&report.Created, &report.Updated, &report.Unchanged, &report.Conflicts, op.change.Action)
	}
	return ops, nil
}

func applyInitOps(rootFS *os.Root, ops []plannedOp, planned *manifest.Manifest) error {
	for _, op := range ops {
		if err := applyOp(rootFS, op); err != nil {
			return err
		}
		if op.nextHash != "" {
			planned.ManagedFiles[op.file.Path] = op.nextHash
		}
	}
	return manifest.WriteToRoot(rootFS, *planned)
}

func validateInitOptions(opts InitOptions) error {
	if mod := strings.TrimSpace(opts.Module); mod != "" {
		if err := spec.ValidateModule(mod); err != nil {
			return err
		}
	}
	if opts.Author != "" {
		if err := spec.ValidateSingleLine("author", opts.Author); err != nil {
			return err
		}
	}
	if opts.DocsLang != "" {
		if err := spec.ValidateLang(spec.NormalizeLang(opts.DocsLang)); err != nil {
			return err
		}
	}
	if opts.SpecsLang != "" {
		if err := spec.ValidateLang(spec.NormalizeLang(opts.SpecsLang)); err != nil {
			return err
		}
	}
	if opts.Storage != nil {
		if _, err := spec.ParseStorage(*opts.Storage); err != nil {
			return err
		}
	}
	return nil
}

type existingInitMeta struct {
	capabilities []string
	author       string
	docsLang     string
	specsLang    string
}

func checkInitPreconditions(rootFS *os.Root, absRoot string, force bool) (existing existingInitMeta, reinit bool, err error) {
	if _, statErr := safefs.StatRegularNoSymlink(rootFS, "go.mod"); statErr != nil {
		if errors.Is(statErr, fs.ErrNotExist) {
			return existingInitMeta{}, false, fmt.Errorf("no go.mod found in %s: faber init adopts existing Go repositories", absRoot)
		}
		return existingInitMeta{}, false, fmt.Errorf("invalid go.mod in %s: %w", absRoot, statErr)
	}

	info, lstatErr := rootFS.Lstat(manifest.FileName)
	if lstatErr != nil {
		if errors.Is(lstatErr, fs.ErrNotExist) {
			return existingInitMeta{}, false, nil
		}
		return existingInitMeta{}, false, fmt.Errorf("stat %s: %w", manifest.FileName, lstatErr)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return existingInitMeta{}, false, fmt.Errorf("refusing to overwrite symlink at %s", manifest.FileName)
	}
	if info.IsDir() {
		return existingInitMeta{}, false, fmt.Errorf("refusing to overwrite directory at %s", manifest.FileName)
	}
	prev, _, err := manifest.ReadFromRoot(rootFS)
	if err != nil {
		return existingInitMeta{}, false, err
	}
	if err := manifest.CheckTransition(prev.FaberVersion, faber.Version()); err != nil {
		return existingInitMeta{}, false, err
	}
	if !force {
		return existingInitMeta{}, false, fmt.Errorf("repository already initialized: %s already exists in %s", manifest.FileName, absRoot)
	}

	return existingInitMeta{
		author:       prev.Project.Author,
		docsLang:     prev.Project.DocsLang,
		specsLang:    prev.Project.SpecsLang,
		capabilities: prev.Project.Capabilities,
	}, true, nil
}

func buildInitManifest(rootFS *os.Root, absRoot string, opts InitOptions, existing existingInitMeta, targetVersion string) (manifest.Manifest, error) {
	m := manifest.InferFromRepo(rootFS, absRoot)
	m.SchemaVersion = manifest.CurrentSchemaVersion
	m.FaberVersion = targetVersion
	m.ManagedFiles = map[string]string{}

	if mod := strings.TrimSpace(opts.Module); mod != "" {
		m.Project.Module = mod
	}
	if author := strings.TrimSpace(opts.Author); author != "" {
		m.Project.Author = author
	} else if existing.author != "" {
		m.Project.Author = existing.author
	}
	if docsLang := spec.NormalizeLang(opts.DocsLang); docsLang != "" {
		m.Project.DocsLang = docsLang
	} else if existing.docsLang != "" {
		m.Project.DocsLang = existing.docsLang
	}
	if specsLang := spec.NormalizeLang(opts.SpecsLang); specsLang != "" {
		m.Project.SpecsLang = specsLang
	} else if existing.specsLang != "" {
		m.Project.SpecsLang = existing.specsLang
	}

	// A declaration can describe a custom layout that inference cannot see.
	if existing.capabilities != nil {
		m.Project.Capabilities = existing.capabilities
	}
	caps, err := resolveInitCapabilities(m.Project.Capabilities, opts, existing.capabilities != nil)
	if err != nil {
		return manifest.Manifest{}, err
	}
	m.Project.Capabilities = caps
	return m, nil
}

type capSet struct {
	cli      bool
	api      bool
	web      bool
	daemon   bool
	omarchy  bool
	storages []string
}

func resolveInitCapabilities(inferred []string, opts InitOptions, reinit bool) ([]string, error) {
	cs := parseInferredCaps(inferred)
	if err := cs.applyOverrides(opts, reinit); err != nil {
		return nil, err
	}
	return cs.ordered(), nil
}

func parseInferredCaps(inferred []string) capSet {
	var cs capSet
	for _, c := range inferred {
		switch {
		case c == "cli":
			cs.cli = true
		case c == "api":
			cs.api = true
		case c == "web":
			cs.web = true
		case c == "daemon":
			cs.daemon = true
		case c == "omarchy":
			cs.omarchy = true
		case strings.HasPrefix(c, "storage:"):
			cs.storages = append(cs.storages, c)
		}
	}
	return cs
}

func (c *capSet) applyOverrides(opts InitOptions, reinit bool) error {
	applyBoolOverride(&c.cli, opts.CLI)
	applyBoolOverride(&c.api, opts.API)
	applyBoolOverride(&c.web, opts.Web)
	applyBoolOverride(&c.daemon, opts.Daemon)
	applyBoolOverride(&c.omarchy, opts.Omarchy)

	if opts.Storage != nil {
		kind, err := spec.ParseStorage(*opts.Storage)
		if err != nil {
			return err
		}
		if kind == spec.StorageNone {
			c.storages = nil
		} else {
			c.storages = []string{"storage:" + string(kind)}
		}
	}

	// On reinitialization preserve even explicit exclusions from the original adoption.
	if c.web && opts.API == nil && (!reinit || opts.Web != nil) {
		c.api = true
	}
	if c.omarchy && opts.CLI == nil && (!reinit || opts.Omarchy != nil) {
		c.cli = true
	}
	return nil
}

func applyBoolOverride(dst *bool, override *bool) {
	if override != nil {
		*dst = *override
	}
}

func (c capSet) ordered() []string {
	caps := make([]string, 0, 6)
	if c.cli {
		caps = append(caps, "cli")
	}
	if c.api {
		caps = append(caps, "api")
	}
	caps = append(caps, c.storages...)
	if c.web {
		caps = append(caps, "web")
	}
	if c.daemon {
		caps = append(caps, "daemon")
	}
	if c.omarchy {
		caps = append(caps, "omarchy")
	}
	return caps
}

func collectInitAdvisories(rootFS *os.Root) ([]string, []string, error) {
	legacySkills, err := detectLegacySkills(rootFS)
	if err != nil {
		return nil, nil, err
	}
	warnings := make([]string, 0, 4)
	if len(legacySkills) > 0 {
		warnings = append(warnings, fmt.Sprintf(
			"Non-canonical skill(s) preserved in .agents/skills/: %s (faber never manages them; remove only those that duplicate an sdlc-* skill)",
			strings.Join(legacySkills, ", "),
		))
	}
	if msg := detectLegacyEphemeralDirsWarning(rootFS); msg != "" {
		warnings = append(warnings, msg)
	}
	if msg := detectAllowlistGitignoreWarning(rootFS); msg != "" {
		warnings = append(warnings, msg)
	}
	if msg := detectMissingDocsSidebarWarning(rootFS); msg != "" {
		warnings = append(warnings, msg)
	}
	if msg := detectDuplicateDocsSidebarTestWarning(rootFS); msg != "" {
		warnings = append(warnings, msg)
	}
	return legacySkills, warnings, nil
}

func detectLegacySkills(rootFS *os.Root) ([]string, error) {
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

	legacy := make([]string, 0)
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") || canonicalSet[name] {
			continue
		}
		legacy = append(legacy, name)
	}
	slices.Sort(legacy)
	return legacy, nil
}

type allowlistCoverage struct {
	all      bool
	manifest bool
	agentsMD bool
	agents   bool
	specs    bool
}

func parseAllowlistGitignore(content string) allowlistCoverage {
	var cov allowlistCoverage
	for line := range strings.SplitSeq(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		switch trimmed {
		case "*", "/*":
			cov.all = true
		case "!.faber.json", "!/.faber.json":
			cov.manifest = true
		case "!AGENTS.md", "!/AGENTS.md":
			cov.agentsMD = true
		case "!.agents", "!/.agents", "!.agents/", "!/.agents/":
			cov.agents = true
		case "!specs", "!/specs", "!specs/", "!/specs/":
			cov.specs = true
		}
	}
	return cov
}

func detectAllowlistGitignoreWarning(rootFS *os.Root) string {
	data, err := safefs.ReadRegularNoSymlink(rootFS, ".gitignore")
	if err != nil {
		return ""
	}
	cov := parseAllowlistGitignore(string(data))
	if !cov.all {
		return ""
	}

	var missing []string
	if !cov.manifest {
		missing = append(missing, "!/.faber.json")
	}
	if !cov.agentsMD {
		missing = append(missing, "!/AGENTS.md")
	}
	if !cov.agents {
		missing = append(missing, "!/.agents", "!/.agents/**/*")
	}
	if !cov.specs {
		missing = append(missing, "!/specs", "!/specs/**/*")
	}
	if len(missing) == 0 {
		return ""
	}
	return fmt.Sprintf(
		"Allowlist .gitignore (*) hides managed harness paths; add %s to .gitignore if they should be tracked in Git",
		strings.Join(missing, ", "),
	)
}

func detectLegacyEphemeralDirsWarning(rootFS *os.Root) string {
	var found []string
	for _, dir := range []string{".refs", ".tmp", ".notes"} {
		if _, err := rootFS.Lstat(dir); err == nil {
			found = append(found, dir+"/")
		}
	}
	if len(found) == 0 {
		return ""
	}
	return fmt.Sprintf(
		"Legacy local directory(s) preserved at repo root: %s (migrate into .work/{refs,tmp,notes}/ when convenient)",
		strings.Join(found, ", "),
	)
}

func detectMissingDocsSidebarWarning(rootFS *os.Root) string {
	if _, err := safefs.StatRegularNoSymlink(rootFS, "docs/_sidebar.md"); err == nil {
		return ""
	}
	return "docs/_sidebar.md is missing; internal/contract/docs_test.go (TestDocsSidebar) will fail `go test ./...` until Docsify sidebar documentation is added"
}

func detectDuplicateDocsSidebarTestWarning(rootFS *os.Root) string {
	info, err := rootFS.Lstat("internal/contract")
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return ""
	}
	dir, err := rootFS.Open("internal/contract")
	if err != nil {
		return ""
	}
	defer func() { _ = dir.Close() }()

	entries, err := dir.ReadDir(-1)
	if err != nil {
		return ""
	}
	var duplicates []string
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, "_test.go") || name == "docs_test.go" {
			continue
		}
		rel := "internal/contract/" + name
		data, readErr := safefs.ReadRegularNoSymlink(rootFS, rel)
		if readErr != nil {
			continue
		}
		if hasTestDocsSidebarDecl(string(data)) {
			duplicates = append(duplicates, rel)
		}
	}
	if len(duplicates) == 0 {
		return ""
	}
	slices.Sort(duplicates)
	return fmt.Sprintf(
		"Existing TestDocsSidebar definition found in %s; remove the legacy definition so managed internal/contract/docs_test.go compiles",
		strings.Join(duplicates, ", "),
	)
}

func hasTestDocsSidebarDecl(content string) bool {
	for rawLine := range strings.SplitSeq(content, "\n") {
		line, _, _ := strings.Cut(rawLine, "//")
		if strings.Contains(line, "func TestDocsSidebar(") {
			return true
		}
	}
	return false
}

func applyAuditChecklist(report *InitReport, auditRep audit.Report) {
	report.Assessment = auditRep.Assessment
	report.AuditPassed = auditRep.Passed
	checklist := make([]audit.Finding, 0, auditRep.FailedCount)
	for _, f := range auditRep.Findings {
		if !f.Passed {
			checklist = append(checklist, f)
		}
	}
	report.Checklist = checklist
}

func buildInitNextActions(report InitReport) []string {
	switch {
	case report.Conflicts > 0:
		return []string{"Inspect conflicted files or re-run `faber init --force` to overwrite with canonical harness files"}
	case report.DryRun:
		actions := []string{"Re-run without --dry-run to apply planned harness adoption"}
		if len(report.Checklist) > 0 {
			actions = append(actions, fmt.Sprintf("After applying, resolve the %d manual checklist item(s) above and run `faber check`", len(report.Checklist)))
		}
		return actions
	case !report.AuditPassed:
		return []string{fmt.Sprintf("Resolve the %d manual checklist item(s) above, then run `faber check` to confirm that every audit rule passes", len(report.Checklist))}
	default:
		return []string{"Run `faber check` for structure and `make ci-fast` to exercise the project gates"}
	}
}
