// Package audit inspects Go repositories for compliance with faber guardrails,
// .faber.json manifest parity, capability invariants, and SDLC harness contracts.
// All repository file reads are confined inside os.OpenRoot and reject symlinks.
package audit

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/internal/templates"
)

// Finding describes the outcome of a single compliance rule.
type Finding struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Passed   bool   `json:"passed"`
	Message  string `json:"message"`
	Hint     string `json:"hint,omitempty"`
}

// Report aggregates all compliance checks for an audited repository.
type Report struct {
	Path        string    `json:"path"`
	Passed      bool      `json:"passed"`
	PassedCount int       `json:"passed_count"`
	FailedCount int       `json:"failed_count"`
	Findings    []Finding `json:"findings"`
}

const (
	categoryToolchain           = "toolchain"
	categoryQuality             = "quality"
	categoryCI                  = "ci"
	categoryHarness             = "harness"
	categoryDocs                = "docs"
	manifestCheckID             = "faber-manifest"
	manifestCheckName           = "Faber repository manifest (.faber.json)"
	docsContractCheckID         = "docs-contract-test"
	docsContractCheckName       = "Automated Docsify sidebar contract test"
	ephemeralArtifactsCheckID   = "ephemeral-artifacts-in-work"
	ephemeralArtifactsCheckName = "Ephemeral test and coverage artifacts confined to .work/tmp/"
	workTmpPrefix               = ".work/tmp/"
	hintRunFaberUpdate          = "Run `faber update` to restore managed harness files and .faber.json"
	// hintRestoreOrForceUpdate serves rules that a local edit can fail, which plain
	// `faber update` reports as a conflict instead of fixing.
	hintRestoreOrForceUpdate = "Run `faber update` to restore missing managed harness files; for locally edited ones, revert the edits or run `faber update --force` (plain `faber update` reports them as conflicts)"
	hintRunFaberInit         = "Run `faber init` to adopt this repository and create .faber.json"
)

// Check audits the repository located at root against the faber guardrail contract.
func Check(root string) (Report, error) {
	absRoot, rootFS, err := safefs.OpenDir(root)
	if err != nil {
		return Report{}, err
	}
	defer func() { _ = rootFS.Close() }()

	manifestFindings, adopted, err := checkManifestAndCapabilities(rootFS)
	if err != nil {
		return Report{}, err
	}

	harness := []Finding{
		checkSDLCSkills(rootFS),
		checkFileExists(rootFS, "specs-contract", "Versioned specs contract (specs/README.md)", categoryHarness, "specs/README.md"),
		checkDocsContractTest(rootFS),
		checkExecutableScript(rootFS, "nonempty-test-script", "Anti-empty Go test filter guard", categoryQuality, "scripts/go-test-nonempty.sh"),
	}
	if !adopted {
		// `faber update` refuses a repository without .faber.json, so failing managed-file
		// rules point at adoption, matching the faber-manifest finding.
		for i := range harness {
			if !harness[i].Passed {
				harness[i].Hint = hintRunFaberInit
			}
		}
	}

	checks := make([]Finding, 0, 20)
	checks = append(checks, nonHarnessChecks(rootFS)...)
	checks = append(checks, harness...)
	checks = append(checks, manifestFindings...)

	return finalizeReport(absRoot, checks), nil
}

// CheckResidual evaluates non-harness baseline checks and capability invariants for
// a planned manifest during `faber init --dry-run` (or pre-apply conflict previews),
// omitting the 5 harness checks satisfied directly by managed file adoption.
func CheckResidual(root string, planned manifest.Manifest) (Report, error) {
	absRoot, rootFS, err := safefs.OpenDir(root)
	if err != nil {
		return Report{}, err
	}
	defer func() { _ = rootFS.Close() }()

	checks := nonHarnessChecks(rootFS)
	checks = append(checks, checkCapabilityFindings(rootFS, planned)...)
	return finalizeReport(absRoot, checks), nil
}

func nonHarnessChecks(rootFS *os.Root) []Finding {
	return []Finding{
		checkFileExists(rootFS, "go-mod", "Go module manifest", categoryToolchain, "go.mod"),
		checkMiseToolchain(rootFS),
		checkUncommentedContains(rootFS, "golangci-depguard", "Linter v2 + depguard boundaries", categoryQuality, ".golangci.yml", [][]string{
			{`version: "2"`, `version: '2'`, `version: 2`},
			{"depguard"},
		}),
		checkUncommentedContains(rootFS, "makefile-gates", "Makefile ci-fast/ci-full/docs-check gates", categoryQuality, "Makefile", [][]string{
			{"ci-fast:"},
			{"ci-full:"},
			{"docs-check:"},
		}),
		checkCIWorkflow(rootFS),
		checkFileExists(rootFS, "agents-md", "Agent contract (AGENTS.md)", categoryHarness, "AGENTS.md"),
		checkWorkGitignored(rootFS),
		checkEphemeralArtifactsInWork(rootFS),
		checkSpecsNoBinaries(rootFS),
		checkDocsify(rootFS),
	}
}

func finalizeReport(absRoot string, checks []Finding) Report {
	report := Report{
		Path:     absRoot,
		Passed:   true,
		Findings: checks,
	}
	for i := range checks {
		if checks[i].Passed {
			report.PassedCount++
			continue
		}
		if checks[i].Hint == "" {
			checks[i].Hint = defaultFindingHint(checks[i].ID)
		}
		report.FailedCount++
		report.Passed = false
	}
	return report
}

var findingHints = map[string]string{
	"go-mod":                  "Initialize a Go module at repo root (`go mod init <module>`)",
	"mise-toml":               "Pin Go and lint tool versions in mise.toml (`go = \"...\"`) matching go.mod",
	"golangci-depguard":       "Configure golangci-lint v2 with `depguard` rules in .golangci.yml",
	"makefile-gates":          "Define `ci-fast:`, `ci-full:`, and `docs-check:` targets in Makefile",
	"ci-workflow":             "Run `make ci-fast` with `persist-credentials: false`, or delegate to a 40-char SHA-pinned reusable workflow with `permissions: contents: read` in .github/workflows/ci.yml",
	"agents-md":               "Add an AGENTS.md repository contract at repo root",
	"sdlc-skills":             hintRestoreOrForceUpdate,
	"specs-contract":          hintRunFaberUpdate,
	docsContractCheckID:       hintRestoreOrForceUpdate,
	"nonempty-test-script":    hintRestoreOrForceUpdate,
	manifestCheckID:           hintRunFaberUpdate,
	"work-gitignored":         "Add `.work/` to .gitignore so local references, logs, and scratch files are never committed (migrate any legacy `.refs/` or `.tmp/` into `.work/`)",
	ephemeralArtifactsCheckID: "Move coverage and test outputs under .work/tmp/ (e.g. COVERAGE_PROFILE ?= .work/tmp/coverage.out) and remove root test-results/ or coverage files",
	"specs-no-binaries":       "Remove binary media or HTML previews from specs/ (keep text/Mermaid in specs/, move durable visuals to docs/assets/<topic>/, or disposable previews to .work/tmp/previews/)",
	"docs-docsify":            "Add Docsify entry files `docs/.nojekyll`, `docs/index.html`, and `docs/_sidebar.md`",
	"cap-web-embed":           "Restore `internal/ui/embed.go` with `//go:embed all:dist` for the web capability",
	"cap-web-package":         "Restore `web/package.json` (or `frontend/package.json`) for the web SPA workspace",
	"cap-omarchy-manifest":    "Restore `internal/omarchy/plugin/manifest.json` (or `packaging/omarchy/manifest.json`) for the Omarchy plugin capability",
}

func defaultFindingHint(id string) string {
	if hint, ok := findingHints[id]; ok {
		return hint
	}
	if strings.HasPrefix(id, "cap-") && strings.HasSuffix(id, "-depguard") {
		return "Restore the storage adapter depguard boundary rule in .golangci.yml"
	}
	return ""
}

// checkManifestAndCapabilities audits .faber.json and the capability rules it declares.
// The bool reports adoption: it is false only when .faber.json is absent, so an
// unreadable or invalid manifest still marks the repository as adopted.
func checkManifestAndCapabilities(rootFS *os.Root) ([]Finding, bool, error) {
	m, found, err := manifest.ReadFromRoot(rootFS)
	if err != nil {
		return []Finding{{
			ID:       manifestCheckID,
			Name:     manifestCheckName,
			Category: categoryHarness,
			Passed:   false,
			Message:  err.Error(),
			Hint:     "Fix or restore .faber.json from git (or upgrade faber if schema_version is newer), or run `faber init --force` to regenerate .faber.json",
		}}, true, nil
	}
	if !found {
		return []Finding{{
			ID:       manifestCheckID,
			Name:     manifestCheckName,
			Category: categoryHarness,
			Passed:   false,
			Message:  "missing .faber.json (run `faber init` to adopt this repository)",
			Hint:     hintRunFaberInit,
		}}, false, nil
	}

	manifestFinding, err := verifyManifestIntegrity(rootFS, m)
	if err != nil {
		return nil, true, err
	}

	findings := []Finding{manifestFinding}
	findings = append(findings, checkCapabilityFindings(rootFS, m)...)
	return findings, true, nil
}

func checkCapabilityFindings(rootFS *os.Root, m manifest.Manifest) []Finding {
	var findings []Finding
	storageChecks := []struct {
		capName string
		id      string
		label   string
		rule    string
		driver  string
	}{
		{"storage:sqlite", "cap-sqlite-depguard", "SQLite adapter boundary (depguard)", "sqlite-adapter-boundary", "modernc.org/sqlite"},
		{"storage:postgres", "cap-postgres-depguard", "PostgreSQL adapter boundary (depguard)", "postgres-adapter-boundary", "github.com/jackc/pgx/v5"},
		{"storage:mysql", "cap-mysql-depguard", "MySQL adapter boundary (depguard)", "mysql-adapter-boundary", "github.com/go-sql-driver/mysql"},
		{"storage:mariadb", "cap-mariadb-depguard", "MariaDB adapter boundary (depguard)", "mariadb-adapter-boundary", "github.com/go-sql-driver/mysql"},
	}
	for _, sc := range storageChecks {
		if m.HasCapability(sc.capName) {
			findings = append(findings, checkStorageDepguard(rootFS, sc.id, sc.label, sc.rule, sc.driver))
		}
	}
	if m.HasCapability("web") {
		findings = append(
			findings,
			checkFileExists(rootFS, "cap-web-embed", "Embedded SPA package (internal/ui/embed.go)", categoryQuality, "internal/ui/embed.go"),
			checkAnyFileExists(rootFS, "cap-web-package", "Web SPA workspace manifest", categoryQuality, []string{"web/package.json", "frontend/package.json"}),
		)
	}
	if m.HasCapability("omarchy") {
		findings = append(findings, checkAnyFileExists(
			rootFS,
			"cap-omarchy-manifest",
			"Omarchy bar plugin manifest",
			categoryQuality,
			[]string{"internal/omarchy/plugin/manifest.json", "packaging/omarchy/manifest.json"},
		))
	}
	return findings
}

type manifestScan struct {
	missingTracked []string
	missingOnDisk  []string
	locallyDrifted []string
	missingExec    []string
	outdated       int
}

func scanManagedFiles(rootFS *os.Root, m manifest.Manifest, canonical []templates.File) manifestScan {
	var scan manifestScan
	for _, f := range canonical {
		recorded, ok := m.ManagedFiles[f.Path]
		if !ok {
			scan.missingTracked = append(scan.missingTracked, f.Path)
			continue
		}
		if recorded != manifest.HashContent(f.Content) {
			scan.outdated++
		}
		data, readErr := safefs.ReadRegularNoSymlink(rootFS, f.Path)
		if readErr != nil {
			if errors.Is(readErr, fs.ErrNotExist) {
				scan.missingOnDisk = append(scan.missingOnDisk, f.Path)
			} else {
				scan.locallyDrifted = append(scan.locallyDrifted, f.Path)
			}
			continue
		}
		if manifest.HashContent(data) != recorded {
			scan.locallyDrifted = append(scan.locallyDrifted, f.Path)
			continue
		}
		if f.Executable {
			info, statErr := safefs.StatRegularNoSymlink(rootFS, f.Path)
			if statErr != nil || info.Mode().Perm()&0o111 == 0 {
				scan.missingExec = append(scan.missingExec, f.Path)
			}
		}
	}
	return scan
}

func verifyManifestIntegrity(rootFS *os.Root, m manifest.Manifest) (Finding, error) {
	canonical, err := templates.CanonicalHarnessFiles()
	if err != nil {
		return Finding{}, fmt.Errorf("load canonical harness files: %w", err)
	}

	scan := scanManagedFiles(rootFS, m, canonical)

	if len(scan.missingTracked) > 0 {
		return Finding{
			ID:       manifestCheckID,
			Name:     manifestCheckName,
			Category: categoryHarness,
			Passed:   false,
			Message:  fmt.Sprintf(".faber.json is missing managed_files entries: %s (run `faber update`)", strings.Join(scan.missingTracked, ", ")),
		}, nil
	}
	if len(scan.locallyDrifted) > 0 {
		// Plain `faber update` reports locally edited files as conflicts, so the hint
		// must name the two actions that actually clear this finding.
		return Finding{
			ID:       manifestCheckID,
			Name:     manifestCheckName,
			Category: categoryHarness,
			Passed:   false,
			Message:  fmt.Sprintf("managed files on disk diverge from .faber.json baseline: %s (revert local edits or run `faber update --force`)", strings.Join(scan.locallyDrifted, ", ")),
			Hint:     "Revert the local edits to the listed managed files, or run `faber update --force` to overwrite them with canonical content (plain `faber update` reports edited files as conflicts and exits 1)",
		}, nil
	}
	if len(scan.missingOnDisk) > 0 {
		return Finding{
			ID:       manifestCheckID,
			Name:     manifestCheckName,
			Category: categoryHarness,
			Passed:   false,
			Message:  fmt.Sprintf("managed files missing on disk: %s (run `faber update`)", strings.Join(scan.missingOnDisk, ", ")),
		}, nil
	}
	if len(scan.missingExec) > 0 {
		return Finding{
			ID:       manifestCheckID,
			Name:     manifestCheckName,
			Category: categoryHarness,
			Passed:   false,
			Message:  fmt.Sprintf("managed executable files missing +x permission: %s (run `faber update`)", strings.Join(scan.missingExec, ", ")),
		}, nil
	}

	msg := fmt.Sprintf("schema v%d (faber %s, %d managed files verified)", m.SchemaVersion, m.FaberVersion, len(canonical))
	if scan.outdated > 0 {
		msg = fmt.Sprintf("schema v%d (faber %s; %d managed file update(s) available via `faber update`)", m.SchemaVersion, m.FaberVersion, scan.outdated)
	}
	return Finding{
		ID:       manifestCheckID,
		Name:     manifestCheckName,
		Category: categoryHarness,
		Passed:   true,
		Message:  msg,
	}, nil
}

func checkFileExists(rootFS *os.Root, id, name, category, rel string) Finding {
	if _, err := safefs.StatRegularNoSymlink(rootFS, rel); err != nil {
		return Finding{
			ID:       id,
			Name:     name,
			Category: category,
			Passed:   false,
			Message:  fmt.Sprintf("missing or invalid %s (%v)", rel, err),
		}
	}
	return Finding{
		ID:       id,
		Name:     name,
		Category: category,
		Passed:   true,
		Message:  fmt.Sprintf("found %s", rel),
	}
}

func checkAnyFileExists(rootFS *os.Root, id, name, category string, candidates []string) Finding {
	for _, rel := range candidates {
		if _, err := safefs.StatRegularNoSymlink(rootFS, rel); err == nil {
			return Finding{
				ID:       id,
				Name:     name,
				Category: category,
				Passed:   true,
				Message:  fmt.Sprintf("found %s", rel),
			}
		}
	}
	return Finding{
		ID:       id,
		Name:     name,
		Category: category,
		Passed:   false,
		Message:  fmt.Sprintf("missing %s", strings.Join(candidates, " or ")),
	}
}

var forbiddenSpecMediaExts = map[string]bool{
	".png":  true,
	".jpg":  true,
	".jpeg": true,
	".gif":  true,
	".webp": true,
	".webm": true,
	".mp4":  true,
	".pdf":  true,
	".html": true,
	".htm":  true,
}

func checkWorkGitignored(rootFS *os.Root) Finding {
	const (
		id   = "work-gitignored"
		name = "Local .work/ workspace ignored in .gitignore"
	)
	data, err := safefs.ReadRegularNoSymlink(rootFS, ".gitignore")
	if err != nil {
		return Finding{
			ID:       id,
			Name:     name,
			Category: categoryHarness,
			Passed:   false,
			Message:  fmt.Sprintf("missing or invalid .gitignore (%v)", err),
		}
	}

	rules := parseGitignoreRules(string(data))
	if !rules.isIgnored(".work") {
		return Finding{
			ID:       id,
			Name:     name,
			Category: categoryHarness,
			Passed:   false,
			Message:  ".gitignore is missing required directive(s): .work/",
		}
	}

	// Brownfield leak guard: if legacy root .refs/ or .tmp/ exists on disk,
	// ensure it is also ignored so unmigrated scratch directories cannot leak into Git.
	var exposedLegacy []string
	for _, legacy := range []string{".refs", ".tmp"} {
		if _, statErr := rootFS.Lstat(legacy); statErr == nil && !rules.isIgnored(legacy) {
			exposedLegacy = append(exposedLegacy, legacy+"/")
		}
	}
	if len(exposedLegacy) > 0 {
		return Finding{
			ID:       id,
			Name:     name,
			Category: categoryHarness,
			Passed:   false,
			Message:  fmt.Sprintf("legacy root directory(s) on disk not ignored in .gitignore: %s", strings.Join(exposedLegacy, ", ")),
		}
	}

	msg := ".gitignore satisfies all required directives"
	if rules.allowlistAll && !rules.explicit[".work"] {
		msg = ".gitignore ignores .work/ via allowlist mode (*)"
	}
	return Finding{
		ID:       id,
		Name:     name,
		Category: categoryHarness,
		Passed:   true,
		Message:  msg,
	}
}

type gitignoreRules struct {
	allowlistAll bool
	explicit     map[string]bool
	negated      map[string]bool
}

func parseGitignoreRules(content string) gitignoreRules {
	r := gitignoreRules{
		explicit: map[string]bool{},
		negated:  map[string]bool{},
	}
	for line := range strings.SplitSeq(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if trimmed == "*" || trimmed == "/*" {
			r.allowlistAll = true
			continue
		}
		if neg, ok := strings.CutPrefix(trimmed, "!"); ok {
			if norm := strings.Trim(neg, "/"); norm != "" {
				r.negated[norm] = true
			}
			continue
		}
		if norm := strings.Trim(trimmed, "/"); norm != "" {
			r.explicit[norm] = true
		}
	}
	return r
}

func (r gitignoreRules) isIgnored(dir string) bool {
	if r.negated[dir] {
		return false
	}
	return r.explicit[dir] || r.allowlistAll
}

func checkSpecsNoBinaries(rootFS *os.Root) Finding {
	const (
		id   = "specs-no-binaries"
		name = "No binary media or HTML previews committed under specs/"
	)
	info, err := rootFS.Lstat("specs")
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return Finding{
				ID:       id,
				Name:     name,
				Category: categoryHarness,
				Passed:   true,
				Message:  "no binary media or HTML previews found under specs/",
			}
		}
		return Finding{
			ID:       id,
			Name:     name,
			Category: categoryHarness,
			Passed:   false,
			Message:  fmt.Sprintf("inspect specs/: %v", err),
		}
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return Finding{
			ID:       id,
			Name:     name,
			Category: categoryHarness,
			Passed:   false,
			Message:  "specs/ must be a real directory (not a symlink or file)",
		}
	}

	offenders, walkErr := findSpecBinaries(rootFS, "specs")
	if walkErr != nil {
		return Finding{
			ID:       id,
			Name:     name,
			Category: categoryHarness,
			Passed:   false,
			Message:  walkErr.Error(),
		}
	}
	if len(offenders) > 0 {
		slices.Sort(offenders)
		return Finding{
			ID:       id,
			Name:     name,
			Category: categoryHarness,
			Passed:   false,
			Message:  fmt.Sprintf("binary media or HTML previews not allowed under specs/: %s", strings.Join(offenders, ", ")),
		}
	}
	return Finding{
		ID:       id,
		Name:     name,
		Category: categoryHarness,
		Passed:   true,
		Message:  "no binary media or HTML previews found under specs/",
	}
}

func findSpecBinaries(rootFS *os.Root, dirRel string) ([]string, error) {
	dir, err := rootFS.Open(dirRel)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", dirRel, err)
	}
	entries, readErr := dir.ReadDir(-1)
	_ = dir.Close()
	if readErr != nil {
		return nil, fmt.Errorf("read %s: %w", dirRel, readErr)
	}

	var offenders []string
	for _, entry := range entries {
		child := dirRel + "/" + entry.Name()
		if entry.Type()&fs.ModeSymlink != 0 {
			return nil, fmt.Errorf("symlink not allowed at %s", child)
		}
		if entry.IsDir() {
			nested, nestedErr := findSpecBinaries(rootFS, child)
			if nestedErr != nil {
				return nil, nestedErr
			}
			offenders = append(offenders, nested...)
			continue
		}
		ext := strings.ToLower(path.Ext(entry.Name()))
		if forbiddenSpecMediaExts[ext] {
			offenders = append(offenders, child)
		}
	}
	return offenders, nil
}

// checkUncommentedContains verifies every requirement group has at least one matching
// token on a non-comment line (lines starting with '#' are ignored).
func checkUncommentedContains(rootFS *os.Root, id, name, category, rel string, groups [][]string) Finding {
	data, err := safefs.ReadRegularNoSymlink(rootFS, rel)
	if err != nil {
		return Finding{
			ID:       id,
			Name:     name,
			Category: category,
			Passed:   false,
			Message:  fmt.Sprintf("missing or invalid %s (%v)", rel, err),
		}
	}

	var activeLines []string
	for line := range strings.SplitSeq(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		activeLines = append(activeLines, trimmed)
	}
	active := strings.Join(activeLines, "\n")

	var missing []string
	for _, alts := range groups {
		matched := false
		for _, tok := range alts {
			if strings.Contains(active, tok) {
				matched = true
				break
			}
		}
		if !matched {
			missing = append(missing, alts[0])
		}
	}
	if len(missing) > 0 {
		return Finding{
			ID:       id,
			Name:     name,
			Category: category,
			Passed:   false,
			Message:  fmt.Sprintf("%s is missing required directive(s): %s", rel, strings.Join(missing, ", ")),
		}
	}
	return Finding{
		ID:       id,
		Name:     name,
		Category: category,
		Passed:   true,
		Message:  fmt.Sprintf("%s satisfies all required directives", rel),
	}
}

func checkSDLCSkills(rootFS *os.Root) Finding {
	skills := templates.CanonicalSkillNames()
	var problems []string
	for _, skill := range skills {
		rel := ".agents/skills/" + skill + "/SKILL.md"
		data, err := safefs.ReadRegularNoSymlink(rootFS, rel)
		if err != nil {
			problems = append(problems, skill+" (missing/invalid)")
			continue
		}
		if !hasValidSkillFrontmatter(string(data), skill) {
			problems = append(problems, skill+" (empty or invalid frontmatter)")
		}
	}
	if len(problems) > 0 {
		return Finding{
			ID:       "sdlc-skills",
			Name:     "Canonical SDLC skills (.agents/skills/sdlc-*)",
			Category: categoryHarness,
			Passed:   false,
			Message:  fmt.Sprintf("invalid/missing skills: %s", strings.Join(problems, ", ")),
		}
	}
	return Finding{
		ID:       "sdlc-skills",
		Name:     "Canonical SDLC skills (.agents/skills/sdlc-*)",
		Category: categoryHarness,
		Passed:   true,
		Message:  fmt.Sprintf("all %d canonical sdlc-* skills valid", len(skills)),
	}
}

func hasValidSkillFrontmatter(raw, wantName string) bool {
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	rest, ok := strings.CutPrefix(normalized, "---\n")
	if !ok {
		return false
	}
	fm, _, found := strings.Cut(rest, "\n---")
	if !found {
		return false
	}
	var hasName, hasDesc bool
	lines := strings.Split(fm, "\n")
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if val, ok := strings.CutPrefix(trimmed, "name:"); ok {
			if strings.Trim(strings.TrimSpace(val), `"'`) == wantName {
				hasName = true
			}
		}
		if val, ok := strings.CutPrefix(trimmed, "description:"); ok && hasYAMLDescription(lines, i, val) {
			hasDesc = true
		}
	}
	return hasName && hasDesc
}

func hasYAMLDescription(lines []string, idx int, inline string) bool {
	desc := strings.TrimSpace(inline)
	if !slices.Contains([]string{"", ">", ">-", "|", "|-"}, desc) {
		return true
	}
	for _, next := range lines[idx+1:] {
		if !strings.HasPrefix(next, " ") && !strings.HasPrefix(next, "\t") {
			return false
		}
		if strings.TrimSpace(next) != "" {
			return true
		}
	}
	return false
}

func checkDocsify(rootFS *os.Root) Finding {
	required := []string{"docs/.nojekyll", "docs/index.html", "docs/_sidebar.md"}
	var missing []string
	for _, rel := range required {
		if _, err := safefs.StatRegularNoSymlink(rootFS, rel); err != nil {
			missing = append(missing, rel)
		}
	}
	if len(missing) > 0 {
		return Finding{
			ID:       "docs-docsify",
			Name:     "Docsify living documentation portal",
			Category: categoryDocs,
			Passed:   false,
			Message:  fmt.Sprintf("missing %s", strings.Join(missing, ", ")),
		}
	}
	return Finding{
		ID:       "docs-docsify",
		Name:     "Docsify living documentation portal",
		Category: categoryDocs,
		Passed:   true,
		Message:  "docs/.nojekyll, docs/index.html, and docs/_sidebar.md present",
	}
}

func checkDocsContractTest(rootFS *os.Root) Finding {
	dir, err := rootFS.Open("internal/contract")
	if err != nil {
		return Finding{
			ID:       docsContractCheckID,
			Name:     docsContractCheckName,
			Category: categoryDocs,
			Passed:   false,
			Message:  "missing internal/contract directory",
		}
	}
	defer func() { _ = dir.Close() }()

	entries, err := dir.ReadDir(-1)
	if err != nil {
		return Finding{
			ID:       docsContractCheckID,
			Name:     docsContractCheckName,
			Category: categoryDocs,
			Passed:   false,
			Message:  fmt.Sprintf("read internal/contract: %v", err),
		}
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		data, readErr := safefs.ReadRegularNoSymlink(rootFS, "internal/contract/"+entry.Name())
		if readErr == nil && strings.Contains(string(data), "func TestDocsSidebar") {
			return Finding{
				ID:       docsContractCheckID,
				Name:     docsContractCheckName,
				Category: categoryDocs,
				Passed:   true,
				Message:  "TestDocsSidebar found under internal/contract/",
			}
		}
	}
	return Finding{
		ID:       docsContractCheckID,
		Name:     docsContractCheckName,
		Category: categoryDocs,
		Passed:   false,
		Message:  "missing func TestDocsSidebar under internal/contract/*_test.go",
	}
}

func checkExecutableScript(rootFS *os.Root, id, name, category, rel string) Finding {
	info, err := safefs.StatRegularNoSymlink(rootFS, rel)
	if err != nil {
		return Finding{
			ID:       id,
			Name:     name,
			Category: category,
			Passed:   false,
			Message:  fmt.Sprintf("missing or invalid %s (%v)", rel, err),
		}
	}
	if info.Size() == 0 {
		return Finding{
			ID:       id,
			Name:     name,
			Category: category,
			Passed:   false,
			Message:  fmt.Sprintf("%s is empty", rel),
		}
	}
	if info.Mode().Perm()&0o111 == 0 {
		return Finding{
			ID:       id,
			Name:     name,
			Category: category,
			Passed:   false,
			Message:  fmt.Sprintf("%s is not executable (run chmod +x)", rel),
		}
	}
	return Finding{
		ID:       id,
		Name:     name,
		Category: category,
		Passed:   true,
		Message:  fmt.Sprintf("%s present and executable", rel),
	}
}

func checkMiseToolchain(rootFS *os.Root) Finding {
	const (
		id   = "mise-toml"
		name = "Pinned toolchain (mise.toml)"
	)
	data, err := safefs.ReadRegularNoSymlink(rootFS, "mise.toml")
	if err != nil {
		return Finding{
			ID:       id,
			Name:     name,
			Category: categoryToolchain,
			Passed:   false,
			Message:  fmt.Sprintf("cannot read mise.toml (%v)", err),
		}
	}
	miseGo, ok := parseMiseGoVersion(string(data))
	if !ok {
		return Finding{
			ID:       id,
			Name:     name,
			Category: categoryToolchain,
			Passed:   false,
			Message:  "mise.toml is missing an uncommented pinned Go version under [tools] (`go = \"...\"`)",
		}
	}

	goModData, err := safefs.ReadRegularNoSymlink(rootFS, "go.mod")
	if err != nil {
		return Finding{
			ID:       id,
			Name:     name,
			Category: categoryToolchain,
			Passed:   true,
			Message:  fmt.Sprintf("mise.toml pins go = %q", miseGo),
		}
	}
	goModVer, toolchainVer := parseGoModGoVersion(string(goModData))
	aligned, expected := goVersionsAlign(miseGo, goModVer, toolchainVer)
	if !aligned {
		return Finding{
			ID:       id,
			Name:     name,
			Category: categoryToolchain,
			Passed:   false,
			Message:  fmt.Sprintf("mise.toml pins go = %q but go.mod expects %s", miseGo, expected),
			Hint:     fmt.Sprintf("Align the pinned Go version in mise.toml (`go = %q`) with go.mod", expected),
		}
	}
	if expected == "" {
		return Finding{
			ID:       id,
			Name:     name,
			Category: categoryToolchain,
			Passed:   true,
			Message:  fmt.Sprintf("mise.toml pins go = %q", miseGo),
		}
	}
	return Finding{
		ID:       id,
		Name:     name,
		Category: categoryToolchain,
		Passed:   true,
		Message:  fmt.Sprintf("mise.toml pins go = %q matching go.mod (%s)", miseGo, expected),
	}
}

func parseMiseGoVersion(content string) (string, bool) {
	inTools := true
	for rawLine := range strings.SplitSeq(content, "\n") {
		line := strings.TrimSpace(stripTOMLComment(rawLine))
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(line, "["), "]"))
			inTools = section == "tools"
			continue
		}
		if !inTools {
			continue
		}
		key, val, found := strings.Cut(line, "=")
		if !found {
			continue
		}
		key = strings.TrimSpace(key)
		if key != "go" && key != `"go"` && key != `'go'` {
			continue
		}
		if ver := extractTOMLVersionValue(strings.TrimSpace(val)); ver != "" {
			return ver, true
		}
	}
	return "", false
}

func stripTOMLComment(line string) string {
	var quote byte
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if quote != 0 {
			if ch == '\\' && quote == '"' && i+1 < len(line) {
				i++
				continue
			}
			if ch == quote {
				quote = 0
			}
			continue
		}
		if ch == '"' || ch == '\'' {
			quote = ch
			continue
		}
		if ch == '#' {
			return line[:i]
		}
	}
	return line
}

func extractTOMLVersionValue(val string) string {
	if s, ok := unquoteTOMLString(val); ok {
		return strings.TrimSpace(s)
	}
	if strings.HasPrefix(val, "{") && strings.HasSuffix(val, "}") {
		inner := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(val, "{"), "}"))
		for pair := range strings.SplitSeq(inner, ",") {
			k, v, found := strings.Cut(pair, "=")
			if !found || strings.TrimSpace(k) != "version" {
				continue
			}
			if s, ok := unquoteTOMLString(strings.TrimSpace(v)); ok {
				return strings.TrimSpace(s)
			}
		}
	}
	return ""
}

func unquoteTOMLString(s string) (string, bool) {
	if len(s) < 2 {
		return "", false
	}
	if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
		return s[1 : len(s)-1], true
	}
	return "", false
}

func parseGoModGoVersion(content string) (goVer, toolchainVer string) {
	for rawLine := range strings.SplitSeq(content, "\n") {
		if idx := strings.Index(rawLine, "//"); idx >= 0 {
			rawLine = rawLine[:idx]
		}
		fields := strings.Fields(rawLine)
		if len(fields) < 2 {
			continue
		}
		switch fields[0] {
		case "go":
			goVer = fields[1]
		case "toolchain":
			if after, ok := strings.CutPrefix(fields[1], "go"); ok && after != "" {
				toolchainVer = after
			}
		}
	}
	return goVer, toolchainVer
}

func goVersionsAlign(miseVer, goModVer, toolchainVer string) (bool, string) {
	expected := goModVer
	if toolchainVer != "" {
		expected = toolchainVer
	}
	if expected == "" {
		return true, ""
	}
	if miseVer == expected {
		return true, expected
	}
	// When go.mod specifies only major.minor (e.g. "1.27"), a patch pin in the
	// same series inside mise.toml (e.g. "1.27.4") aligns cleanly.
	if strings.Count(expected, ".") == 1 && strings.HasPrefix(miseVer, expected+".") {
		return true, expected
	}
	return false, expected
}

var (
	reusableWorkflowSHARe   = regexp.MustCompile(`(?i)^\s*uses:\s*['"]?([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+/\.github/workflows/[A-Za-z0-9_.-]+\.ya?ml@[0-9a-f]{40})['"]?\s*$`)
	reusableWorkflowAnyRefR = regexp.MustCompile(`(?i)^\s*uses:\s*['"]?[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+/\.github/workflows/[A-Za-z0-9_.-]+\.ya?ml@`)
	// ciFastInvocationRe requires `make` and `ci-fast` on one line, so the job id
	// `ci-fast:`, `needs: ci-fast`, or a step named `Run ci-fast` alone cannot pass.
	ciFastInvocationRe = regexp.MustCompile(`\bmake\b[^\n]*\bci-fast\b`)
)

func checkCIWorkflow(rootFS *os.Root) Finding {
	const (
		id   = "ci-workflow"
		name = "GitHub Actions CI with hardened checkout"
		rel  = ".github/workflows/ci.yml"
	)
	data, err := safefs.ReadRegularNoSymlink(rootFS, rel)
	if err != nil {
		return Finding{
			ID:       id,
			Name:     name,
			Category: categoryCI,
			Passed:   false,
			Message:  fmt.Sprintf("cannot read %s (%v)", rel, err),
		}
	}

	var uncommentedLines []string
	var pinnedReusable string
	hasUnpinnedReusable := false
	for rawLine := range strings.SplitSeq(string(data), "\n") {
		line := stripTOMLComment(rawLine)
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		uncommentedLines = append(uncommentedLines, trimmed)
		if match := reusableWorkflowSHARe.FindStringSubmatch(trimmed); len(match) == 2 {
			pinnedReusable = match[1]
		} else if reusableWorkflowAnyRefR.MatchString(trimmed) {
			hasUnpinnedReusable = true
		}
	}

	body := strings.Join(uncommentedLines, "\n")
	if ciFastInvocationRe.MatchString(body) && strings.Contains(body, "persist-credentials: false") {
		return Finding{
			ID:       id,
			Name:     name,
			Category: categoryCI,
			Passed:   true,
			Message:  fmt.Sprintf("%s satisfies all required directives", rel),
		}
	}

	if pinnedReusable != "" {
		if strings.Contains(body, "permissions:") && strings.Contains(body, "contents: read") {
			return Finding{
				ID:       id,
				Name:     name,
				Category: categoryCI,
				Passed:   true,
				Message:  fmt.Sprintf("%s delegates CI to SHA-pinned reusable workflow (%s)", rel, pinnedReusable),
			}
		}
		return Finding{
			ID:       id,
			Name:     name,
			Category: categoryCI,
			Passed:   false,
			Message:  fmt.Sprintf("%s delegates to a reusable workflow without read-only permissions (contents: read)", rel),
		}
	}

	if hasUnpinnedReusable {
		return Finding{
			ID:       id,
			Name:     name,
			Category: categoryCI,
			Passed:   false,
			Message:  fmt.Sprintf("%s delegates to an unpinned reusable workflow (pin to a 40-char commit SHA)", rel),
		}
	}

	var missing []string
	if !ciFastInvocationRe.MatchString(body) {
		missing = append(missing, "make ci-fast")
	}
	if !strings.Contains(body, "persist-credentials: false") {
		missing = append(missing, "persist-credentials: false")
	}
	return Finding{
		ID:       id,
		Name:     name,
		Category: categoryCI,
		Passed:   false,
		Message:  fmt.Sprintf("%s is missing required directive(s): %s", rel, strings.Join(missing, ", ")),
	}
}

func checkStorageDepguard(rootFS *os.Root, id, name, canonicalRule, driver string) Finding {
	const rel = ".golangci.yml"
	data, err := safefs.ReadRegularNoSymlink(rootFS, rel)
	if err != nil {
		return Finding{
			ID:       id,
			Name:     name,
			Category: categoryQuality,
			Passed:   false,
			Message:  fmt.Sprintf("cannot read %s (%v)", rel, err),
		}
	}

	denied, hasCanonical := inspectDepguardDriverDeny(string(data), canonicalRule, driver)
	if !denied {
		return Finding{
			ID:       id,
			Name:     name,
			Category: categoryQuality,
			Passed:   false,
			Message:  fmt.Sprintf("%s is missing a depguard deny rule for %s (canonical rule: %s)", rel, driver, canonicalRule),
		}
	}
	if hasCanonical {
		return Finding{
			ID:       id,
			Name:     name,
			Category: categoryQuality,
			Passed:   true,
			Message:  fmt.Sprintf("%s enforces %s for %s", rel, canonicalRule, driver),
		}
	}
	return Finding{
		ID:       id,
		Name:     name,
		Category: categoryQuality,
		Passed:   true,
		Message:  fmt.Sprintf("%s enforces a depguard deny rule for %s (custom rule name; canonical name is %s)", rel, driver, canonicalRule),
	}
}

func inspectDepguardDriverDeny(content, canonicalRule, driver string) (denied, hasCanonical bool) {
	inDepguard := false
	depguardIndent := -1
	inDeny := false
	denyIndent := -1

	for rawLine := range strings.SplitSeq(content, "\n") {
		line := stripTOMLComment(rawLine)
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		indent := yamlIndent(line)
		if inDepguard && indent <= depguardIndent {
			inDepguard = false
			inDeny = false
		}
		if !inDepguard {
			if trimmed == "depguard:" {
				inDepguard = true
				depguardIndent = indent
			}
			continue
		}
		if strings.Contains(trimmed, canonicalRule+":") {
			hasCanonical = true
		}
		if inDeny && (indent < denyIndent || (indent == denyIndent && !strings.HasPrefix(trimmed, "-"))) {
			inDeny = false
		}
		if trimmed == "deny:" {
			inDeny = true
			denyIndent = indent
			continue
		}
		if inDeny && containsDepguardPkg(trimmed, driver) {
			denied = true
		}
	}
	return denied, hasCanonical
}

func yamlIndent(line string) int {
	n := 0
	for i := range len(line) {
		if line[i] == ' ' || line[i] == '\t' {
			n++
			continue
		}
		break
	}
	return n
}

func containsDepguardPkg(trimmed, driver string) bool {
	s := strings.TrimSpace(strings.TrimPrefix(trimmed, "-"))
	key, val, ok := strings.Cut(s, ":")
	if !ok || strings.TrimSpace(key) != "pkg" {
		return false
	}
	val = strings.TrimSpace(val)
	if unquoted, quoted := unquoteTOMLString(val); quoted {
		val = strings.TrimSpace(unquoted)
	}
	return val == driver || strings.HasPrefix(val, driver+"/")
}

const maxMakeExprDepth = 16

var (
	makefileCoverageAssignRe       = regexp.MustCompile(`^[ \t]*(?:(?:override|export|private)[ \t]+)*(COVERAGE_PROFILE|COVERAGE_HTML)[ \t]*(:::=|::=|[:?+!]?=)(.*)$`)
	makefileTargetCoverageAssignRe = regexp.MustCompile(`^[ \t]*[^:=;\t#]+:[ \t]*(?:(?:override|export|private)[ \t]+)*(COVERAGE_PROFILE|COVERAGE_HTML)[ \t]*(:::=|::=|[:?+!]?=)(.*)$`)
)

type makefileLine struct {
	num  int
	text string
}

type makefileAssignment struct {
	line  int
	name  string
	op    string
	value string
}

func checkEphemeralArtifactsInWork(rootFS *os.Root) Finding {
	checkedVars, makefileProblems := inspectMakefileCoverageTargets(rootFS)
	rootArtifacts, err := findRootEphemeralArtifacts(rootFS)
	if err != nil {
		return Finding{
			ID:       ephemeralArtifactsCheckID,
			Name:     ephemeralArtifactsCheckName,
			Category: categoryHarness,
			Passed:   false,
			Message:  fmt.Sprintf("inspect repository root: %v", err),
		}
	}

	if len(makefileProblems) > 0 || len(rootArtifacts) > 0 {
		var parts []string
		if len(makefileProblems) > 0 {
			parts = append(parts, fmt.Sprintf("Makefile coverage target(s) outside .work/tmp/: %s", strings.Join(makefileProblems, "; ")))
		}
		if len(rootArtifacts) > 0 {
			parts = append(parts, fmt.Sprintf("ephemeral test/coverage artifact(s) at repo root: %s", strings.Join(rootArtifacts, ", ")))
		}
		return Finding{
			ID:       ephemeralArtifactsCheckID,
			Name:     ephemeralArtifactsCheckName,
			Category: categoryHarness,
			Passed:   false,
			Message:  strings.Join(parts, "; "),
		}
	}

	msg := "no root test/coverage artifacts found"
	if checkedVars > 0 {
		msg = "Makefile coverage targets use .work/tmp/ and no root test/coverage artifacts found"
	}
	return Finding{
		ID:       ephemeralArtifactsCheckID,
		Name:     ephemeralArtifactsCheckName,
		Category: categoryHarness,
		Passed:   true,
		Message:  msg,
	}
}

func inspectMakefileCoverageTargets(rootFS *os.Root) (int, []string) {
	data, err := safefs.ReadRegularNoSymlink(rootFS, "Makefile")
	if err != nil {
		return 0, nil
	}
	assignments := parseMakefileCoverageAssignments(string(data))
	var problems []string
	for _, a := range assignments {
		if isWorkTmpCoverageExpr(a.value, 0) {
			continue
		}
		val := a.value
		if val == "" {
			val = "(empty)"
		}
		problems = append(problems, fmt.Sprintf("Makefile:%d: %s %s %s", a.line, a.name, a.op, val))
	}
	return len(assignments), problems
}

func findRootEphemeralArtifacts(rootFS *os.Root) ([]string, error) {
	dir, err := rootFS.Open(".")
	if err != nil {
		return nil, err
	}
	entries, readErr := dir.ReadDir(-1)
	_ = dir.Close()
	if readErr != nil {
		return nil, readErr
	}

	var offenders []string
	for _, entry := range entries {
		name := entry.Name()
		if !isRootEphemeralArtifact(name) {
			continue
		}
		if entry.IsDir() {
			name += "/"
		}
		offenders = append(offenders, name)
	}
	slices.Sort(offenders)
	return offenders, nil
}

func isRootEphemeralArtifact(name string) bool {
	switch name {
	case "test-results", "coverage.txt", "coverage.out", "cover.out", "coverage.html":
		return true
	}
	return strings.HasPrefix(name, "coverage.txt.")
}

func parseMakefileCoverageAssignments(content string) []makefileAssignment {
	var assignments []makefileAssignment
	for _, line := range splitMakefileLogicalLines(content) {
		name, op, value, ok := matchMakefileCoverageAssign(line.text)
		if !ok {
			continue
		}
		assignments = append(assignments, makefileAssignment{
			line:  line.num,
			name:  name,
			op:    op,
			value: value,
		})
	}
	return assignments
}

func matchMakefileCoverageAssign(line string) (name, op, value string, ok bool) {
	if match := makefileCoverageAssignRe.FindStringSubmatch(line); len(match) == 4 {
		return match[1], match[2], strings.TrimSpace(match[3]), true
	}
	if isTopLevelMakeCall(strings.TrimSpace(line)) {
		return "", "", "", false
	}
	if match := makefileTargetCoverageAssignRe.FindStringSubmatch(line); len(match) == 4 {
		return match[1], match[2], strings.TrimSpace(match[3]), true
	}
	return "", "", "", false
}

func splitMakefileLogicalLines(content string) []makefileLine {
	normalized := strings.ReplaceAll(content, "\r\n", "\n")
	var (
		out          []makefileLine
		inRule       bool
		skipCont     bool
		defineDepth  int
		pendingLine  int
		pendingParts []string
	)
	for idx, raw := range strings.Split(normalized, "\n") {
		if skipCont {
			skipCont = hasTrailingBackslash(raw)
			continue
		}
		if len(pendingParts) == 0 {
			if nextDepth, consumed := advanceDefineDepth(raw, defineDepth, inRule); consumed {
				defineDepth = nextDepth
				continue
			}
			if shouldSkipMakefileRawLine(raw, inRule) {
				skipCont = hasTrailingBackslash(raw)
				continue
			}
			pendingLine = idx + 1
		}
		cleaned, hasComment := stripMakeComment(raw)
		if !hasComment && hasTrailingBackslash(cleaned) {
			pendingParts = append(pendingParts, strings.TrimRight(cleaned[:len(cleaned)-1], " "))
			continue
		}
		pendingParts = append(pendingParts, cleaned)
		joined := strings.Join(pendingParts, " ")
		pendingParts = pendingParts[:0]
		if strings.TrimSpace(joined) == "" {
			continue
		}
		inRule = nextMakeRuleState(joined, inRule)
		out = append(out, makefileLine{num: pendingLine, text: joined})
	}
	if len(pendingParts) > 0 {
		if joined := strings.Join(pendingParts, " "); strings.TrimSpace(joined) != "" {
			out = append(out, makefileLine{num: pendingLine, text: joined})
		}
	}
	return out
}

func advanceDefineDepth(raw string, depth int, inRule bool) (int, bool) {
	if depth > 0 {
		if isMakefileEndef(raw) {
			return depth - 1, true
		}
		if isMakefileDefineStart(strings.TrimSpace(raw)) {
			return depth + 1, true
		}
		return depth, true
	}
	if inRule && strings.HasPrefix(raw, "\t") {
		return 0, false
	}
	cleaned, _ := stripMakeComment(raw)
	if isMakefileDefineStart(strings.TrimSpace(cleaned)) {
		return 1, true
	}
	return 0, false
}

func isMakefileDefineStart(trimmed string) bool {
	fields := strings.Fields(trimmed)
	for i, tok := range fields {
		switch tok {
		case "override", "export", "private":
			continue
		case "define":
			return i+1 < len(fields)
		default:
			return false
		}
	}
	return false
}

func isMakefileEndef(raw string) bool {
	cleaned, _ := stripMakeComment(raw)
	return strings.TrimSpace(cleaned) == "endef"
}

func shouldSkipMakefileRawLine(raw string, inRule bool) bool {
	if inRule && strings.HasPrefix(raw, "\t") {
		return true
	}
	return strings.HasPrefix(strings.TrimLeft(raw, " \t"), "#")
}

func nextMakeRuleState(line string, inRule bool) bool {
	trimmed := strings.TrimSpace(line)
	if isMakefileConditional(trimmed) || isTopLevelMakeCall(trimmed) {
		return inRule
	}
	if isMakefileRuleHeader(line) {
		return true
	}
	if !strings.HasPrefix(line, "\t") {
		return false
	}
	return inRule
}

func isMakefileRuleHeader(line string) bool {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" || strings.HasPrefix(line, "\t") || strings.HasPrefix(trimmed, ".PHONY:") || isTopLevelMakeCall(trimmed) {
		return false
	}
	colonIdx := strings.IndexByte(trimmed, ':')
	if colonIdx <= 0 {
		return false
	}
	if eqIdx := strings.IndexByte(trimmed, '='); eqIdx >= 0 && eqIdx < colonIdx {
		return false
	}
	rest := trimmed[colonIdx:]
	if strings.HasPrefix(rest, ":=") || strings.HasPrefix(rest, "::=") || strings.HasPrefix(rest, ":::=") {
		return false
	}
	return true
}

func isTopLevelMakeCall(trimmed string) bool {
	if len(trimmed) < 4 || trimmed[0] != '$' {
		return false
	}
	var openDelim, closeDelim byte
	switch trimmed[1] {
	case '(':
		openDelim, closeDelim = '(', ')'
	case '{':
		openDelim, closeDelim = '{', '}'
	default:
		return false
	}
	parenDepth, braceDepth := 0, 0
	updateMakeDelimDepth(openDelim, &parenDepth, &braceDepth)
	for i := 2; i < len(trimmed); i++ {
		ch := trimmed[i]
		updateMakeDelimDepth(ch, &parenDepth, &braceDepth)
		if parenDepth < 0 || braceDepth < 0 {
			return false
		}
		if parenDepth == 0 && braceDepth == 0 {
			return i == len(trimmed)-1 && ch == closeDelim
		}
	}
	return false
}

func isMakefileConditional(trimmed string) bool {
	fields := strings.Fields(trimmed)
	if len(fields) == 0 {
		return false
	}
	switch fields[0] {
	case "ifdef", "ifndef", "ifeq", "ifneq", "else", "endif":
		return true
	}
	return strings.HasPrefix(trimmed, "ifeq(") || strings.HasPrefix(trimmed, "ifneq(")
}

func stripMakeComment(line string) (string, bool) {
	for i := range len(line) {
		if line[i] != '#' {
			continue
		}
		if !hasTrailingBackslash(line[:i]) {
			return line[:i], true
		}
	}
	return line, false
}

func hasTrailingBackslash(s string) bool {
	n := 0
	for i := len(s) - 1; i >= 0 && s[i] == '\\'; i-- {
		n++
	}
	return n%2 == 1
}

func isWorkTmpCoverageExpr(raw string, depth int) bool {
	if depth > maxMakeExprDepth {
		return false
	}
	expr := strings.TrimSpace(raw)
	if unquoted, ok := unquoteTOMLString(expr); ok {
		expr = strings.TrimSpace(unquoted)
	}
	if expr == "" {
		return false
	}
	if thenPart, elsePart, ok := extractMakeIfArgs(expr); ok {
		return isWorkTmpCoverageExpr(thenPart, depth+1) && isWorkTmpCoverageExpr(elsePart, depth+1)
	}
	expr = strings.TrimPrefix(expr, "$(CURDIR)/")
	expr = strings.TrimPrefix(expr, "${CURDIR}/")
	if strings.Contains(expr, "..") || hasTopLevelWhitespace(expr) {
		return false
	}
	cleaned := path.Clean(expr)
	return strings.HasPrefix(cleaned, workTmpPrefix) && len(cleaned) > len(workTmpPrefix)
}

func makeIfDelimiters(expr string) (openDelim, closeDelim byte, ok bool) {
	if len(expr) < 6 || expr[0] != '$' || expr[2:4] != "if" || (expr[4] != ' ' && expr[4] != '\t') {
		return 0, 0, false
	}
	switch expr[1] {
	case '(':
		return '(', ')', true
	case '{':
		return '{', '}', true
	default:
		return 0, 0, false
	}
}

func updateMakeDelimDepth(ch byte, parenDepth, braceDepth *int) {
	switch ch {
	case '(':
		*parenDepth++
	case ')':
		*parenDepth--
	case '{':
		*braceDepth++
	case '}':
		*braceDepth--
	}
}

func extractMakeIfArgs(expr string) (thenPart, elsePart string, ok bool) {
	openDelim, closeDelim, matched := makeIfDelimiters(expr)
	if !matched {
		return "", "", false
	}
	parenDepth, braceDepth := 0, 0
	updateMakeDelimDepth(openDelim, &parenDepth, &braceDepth)

	var commas []int
	for i := 5; i < len(expr); i++ {
		ch := expr[i]
		if ch == ',' && parenDepth+braceDepth == 1 && len(commas) < 2 {
			commas = append(commas, i)
			continue
		}
		updateMakeDelimDepth(ch, &parenDepth, &braceDepth)
		if parenDepth < 0 || braceDepth < 0 {
			return "", "", false
		}
		if parenDepth == 0 && braceDepth == 0 {
			if i != len(expr)-1 || ch != closeDelim || len(commas) < 2 {
				return "", "", false
			}
			return expr[commas[0]+1 : commas[1]], expr[commas[1]+1 : i], true
		}
	}
	return "", "", false
}

func hasTopLevelWhitespace(expr string) bool {
	parenDepth, braceDepth := 0, 0
	for i := range len(expr) {
		ch := expr[i]
		updateMakeDelimDepth(ch, &parenDepth, &braceDepth)
		if parenDepth <= 0 && braceDepth <= 0 && (ch == ' ' || ch == '\t') {
			return true
		}
	}
	return false
}
