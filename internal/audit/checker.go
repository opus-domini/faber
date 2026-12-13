// Package audit inspects repositories for compliance with faber guardrails,
// .faber.json manifest parity, and SDLC harness contracts.
// All repository file reads are confined inside os.OpenRoot and reject symlinks.
package audit

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
	"syscall"
	"unicode/utf8"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/internal/templates"
	"github.com/opus-domini/faber/internal/workspace"
	"github.com/opus-domini/faber/pkg/faber"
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

// Report aggregates all compliance checks for an audited repository. HarnessVersion and
// Project come from a readable manifest, so nobody has to open the file to learn them.
type Report struct {
	Path           string                `json:"path"`
	HarnessVersion string                `json:"harness_version,omitempty"`
	Project        *manifest.ProjectInfo `json:"project"`
	Passed         bool                  `json:"passed"`
	PassedCount    int                   `json:"passed_count"`
	FailedCount    int                   `json:"failed_count"`
	Findings       []Finding             `json:"findings"`
}

const (
	categoryHarness             = "harness"
	manifestCheckID             = "faber-manifest"
	manifestCheckName           = "Faber repository manifest (.faber.json)"
	ephemeralArtifactsCheckID   = "ephemeral-artifacts-in-work"
	ephemeralArtifactsCheckName = "No test or coverage artifacts at repo root"
	hintRunFaberUpdate          = "Run `faber update --dry-run` to review repairs before applying them"
	hintUpdateHarness           = "Run `faber update --dry-run` to see what this version changes"
	hintPreserveChanges         = "Preserve local edits first. Run `faber update --dry-run` to inspect changes"
	hintRunFaberInit            = "Run `faber init` to adopt this repository and create .faber.json"
	hintUpgradeFaber            = "Upgrade faber to a release that supports this .faber.json schema_version"
	hintRestoreManifest         = "Repair the reported field or restore a known good .faber.json from Git"
)

// Check audits the repository located at root against the faber guardrail contract.
func Check(root string) (Report, error) {
	_, rootFS, err := safefs.OpenDir(root)
	if err != nil {
		return Report{}, err
	}
	defer func() { _ = rootFS.Close() }()

	return CheckRoot(rootFS)
}

// CheckRoot checks the same confined root used for a write.
func CheckRoot(rootFS *os.Root) (Report, error) {
	harness, err := Installed(rootFS)
	if err != nil {
		return Report{}, err
	}
	report := finalizeReport(rootFS.Name(), slices.Concat(Assess(rootFS).Findings, harness.Findings))
	report.HarnessVersion, report.Project = harness.HarnessVersion, harness.Project
	return report, nil
}

// Installed verifies the existing baseline independently of planned workspace repairs.
func Installed(rootFS *os.Root) (Report, error) {
	m, found, readErr := manifest.ReadFromRoot(rootFS)
	var transitionErr error
	var manifestFinding Finding
	if found && readErr == nil {
		canonical, loadErr := templates.CanonicalHarnessFiles()
		if loadErr != nil {
			return Report{}, fmt.Errorf("load canonical harness: %w", loadErr)
		}
		transitionErr = manifest.CheckTransition(m.FaberVersion, faber.Version())
		manifestFinding = verifyManifestIntegrity(rootFS, m, canonical, transitionErr)
	} else {
		manifestFinding = manifestError(readErr)
	}

	harness := []Finding{
		checkFaberSkills(rootFS),
		checkFileExists(rootFS, "specs-contract", "Versioned specs contract (specs/README.md)", categoryHarness, "specs/README.md"),
	}
	// Align every managed-file hint with the operations permitted by the manifest.
	if !found || readErr != nil || transitionErr != nil {
		hint := manifestFinding.Hint
		if errors.Is(transitionErr, manifest.ErrDevelopmentBuild) {
			hint = "Use `faber update --dry-run` to review changes. Install faber " + m.FaberVersion + " or newer before applying"
			if !manifestFinding.Passed {
				manifestFinding.Hint = hint
			}
		}
		for i := range harness {
			if !harness[i].Passed {
				harness[i].Hint = hint
			}
		}
	}

	report := finalizeReport(rootFS.Name(), append(harness, manifestFinding))
	if found && readErr == nil {
		report.HarnessVersion, report.Project = m.FaberVersion, &m.Project
	}
	return report, nil
}

// Assess checks the workspace and project-owned records without running project code.
func Assess(root *os.Root) Report {
	return finalizeReport(root.Name(), append([]Finding{checkWorkGitignored(root)}, Records(root).Findings...))
}

// Records returns the team-owned rules that harness writes cannot repair.
func Records(root *os.Root) Report {
	return finalizeReport(root.Name(), []Finding{checkEphemeralArtifactsInWork(root), checkSpecsNoBinaries(root)})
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
			checks[i].Hint = findingHints[checks[i].ID]
		}
		report.FailedCount++
		report.Passed = false
	}
	return report
}

var findingHints = map[string]string{
	"faber-skills": hintPreserveChanges, "specs-contract": hintRunFaberUpdate,
	manifestCheckID: hintRunFaberUpdate,

	ephemeralArtifactsCheckID: "Remove root artifacts before retrying. Use .work/tmp/ for disposable outputs after adoption",
	"specs-no-binaries":       "Move durable media to docs/assets/ and disposable previews to .work/tmp/",
}

func manifestError(err error) Finding {
	f := Finding{ID: manifestCheckID, Name: manifestCheckName, Category: categoryHarness}
	if err == nil {
		f.Message = "missing .faber.json"
		f.Hint = hintRunFaberInit
		return f
	}
	f.Message, f.Hint = err.Error(), hintRestoreManifest
	if errors.Is(err, manifest.ErrUnsupportedSchema) {
		f.Hint = hintUpgradeFaber
	}
	return f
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

func verifyManifestIntegrity(rootFS *os.Root, m manifest.Manifest, canonical []templates.File, transitionErr error) Finding {
	preview := errors.Is(transitionErr, manifest.ErrDevelopmentBuild)
	if transitionErr != nil && !preview {
		return Finding{
			ID: manifestCheckID, Name: manifestCheckName, Category: categoryHarness,
			Message: transitionErr.Error(), Hint: "Install faber " + m.FaberVersion + " or newer",
		}
	}
	scan := scanManagedFiles(rootFS, m, canonical)

	if len(scan.missingTracked) > 0 {
		return Finding{
			ID:       manifestCheckID,
			Name:     manifestCheckName,
			Category: categoryHarness,
			Passed:   false,
			Message:  fmt.Sprintf(".faber.json is missing managed_files entries: %s", strings.Join(scan.missingTracked, ", ")),
		}
	}
	if len(scan.locallyDrifted) > 0 {
		return Finding{
			ID:       manifestCheckID,
			Name:     manifestCheckName,
			Category: categoryHarness,
			Passed:   false,
			Message:  "managed files differ from the recorded baseline: " + strings.Join(scan.locallyDrifted, ", "),
			Hint:     hintPreserveChanges,
		}
	}
	if len(scan.missingOnDisk) > 0 {
		return Finding{
			ID:       manifestCheckID,
			Name:     manifestCheckName,
			Category: categoryHarness,
			Passed:   false,
			Message:  fmt.Sprintf("managed files missing on disk: %s", strings.Join(scan.missingOnDisk, ", ")),
		}
	}
	if len(scan.missingExec) > 0 {
		return Finding{
			ID:       manifestCheckID,
			Name:     manifestCheckName,
			Category: categoryHarness,
			Passed:   false,
			Message:  fmt.Sprintf("managed executable files missing +x permission: %s", strings.Join(scan.missingExec, ", ")),
		}
	}

	f := Finding{
		ID:       manifestCheckID,
		Name:     manifestCheckName,
		Category: categoryHarness,
		Passed:   true,
		Message:  fmt.Sprintf("schema v%d (faber %s, %d managed files verified)", m.SchemaVersion, m.FaberVersion, len(canonical)),
	}
	if preview {
		f.Message = fmt.Sprintf("schema v%d (faber %s, %d managed files verified, %d differ from this dev build, which can only preview changes)", m.SchemaVersion, m.FaberVersion, len(canonical), scan.outdated)
	} else if scan.outdated > 0 {
		// The harness is intact but older than this binary: its skills may name commands
		// that changed since, so the report says how to catch up.
		f.Message = fmt.Sprintf("schema v%d (faber %s, managed files to update: %d)", m.SchemaVersion, m.FaberVersion, scan.outdated)
		f.Hint = hintUpdateHarness
	}
	return f
}

func checkFileExists(rootFS *os.Root, id, name, category, rel string) Finding {
	if _, err := safefs.StatRegularNoSymlink(rootFS, rel); err != nil {
		message := "missing " + rel
		if !errors.Is(err, fs.ErrNotExist) {
			message = fmt.Sprintf("cannot use %s: %v", rel, safefs.Cause(err))
		}
		return Finding{
			ID:       id,
			Name:     name,
			Category: category,
			Passed:   false,
			Message:  message,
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

// Records under specs/ are text. These formats are refused by name, because an
// HTML preview is text and a PDF can be.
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

func checkWorkGitignored(root *os.Root) Finding {
	f := Finding{ID: "work-gitignored", Name: "Local workspace protection", Category: categoryHarness}
	state, err := workspace.Inspect(root)
	switch {
	case err != nil:
		f.Message = err.Error()
		f.Hint = "Resolve the workspace issue before using .work/"
	case !state.Protected():
		f.Message = ".gitignore does not protect .work/"
		f.Hint = "Run `faber init` to protect .work/ before storing local material"
	default:
		f.Passed = true
		f.Message = "root .gitignore protects .work/ (structural check outside Git)"
		if state.Git {
			f.Message = "Git confirms .work/ is ignored and untracked"
		}
	}
	return f
}

func checkSpecsNoBinaries(rootFS *os.Root) Finding {
	const (
		id   = "specs-no-binaries"
		name = "No binary files or HTML previews under specs/"
		none = "no binary files or HTML previews under specs/"
	)
	info, err := rootFS.Lstat("specs")
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return Finding{
				ID:       id,
				Name:     name,
				Category: categoryHarness,
				Passed:   true,
				Message:  none,
			}
		}
		return Finding{
			ID:       id,
			Name:     name,
			Category: categoryHarness,
			Passed:   false,
			Message:  fmt.Sprintf("cannot read specs/: %v", safefs.Cause(err)),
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
			Message:  fmt.Sprintf("binary files or HTML previews under specs/: %s", strings.Join(offenders, ", ")),
		}
	}
	return Finding{
		ID:       id,
		Name:     name,
		Category: categoryHarness,
		Passed:   true,
		Message:  none,
	}
}

func findSpecBinaries(rootFS *os.Root, dirRel string) ([]string, error) {
	dir, err := rootFS.Open(dirRel)
	if err != nil {
		return nil, fmt.Errorf("cannot read %s/: %w", dirRel, safefs.Cause(err))
	}
	entries, readErr := dir.ReadDir(-1)
	_ = dir.Close()
	if readErr != nil {
		return nil, fmt.Errorf("cannot read %s/: %w", dirRel, safefs.Cause(readErr))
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
		binary := !entry.Type().IsRegular() || forbiddenSpecMediaExts[strings.ToLower(path.Ext(entry.Name()))]
		if !binary {
			if binary, err = hasBinaryContent(rootFS, child); err != nil {
				return nil, err
			}
		}
		if binary {
			offenders = append(offenders, child)
		}
	}
	return offenders, nil
}

// hasBinaryContent samples the start of a file, as Git does. A NUL byte or
// text that is not UTF-8 marks the file as binary whatever its name.
func hasBinaryContent(rootFS *os.Root, rel string) (bool, error) {
	f, err := rootFS.OpenFile(rel, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return false, fmt.Errorf("cannot read %s: %w", rel, safefs.Cause(err))
	}
	defer func() { _ = f.Close() }()
	sample := make([]byte, 8192)
	n, err := io.ReadFull(f, sample)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return false, fmt.Errorf("cannot read %s: %w", rel, safefs.Cause(err))
	}
	sample = sample[:n]
	if n == cap(sample) {
		// The sample may end inside a character. Drop the unfinished one.
		for cut := n - 1; cut >= n-utf8.UTFMax && cut >= 0; cut-- {
			if utf8.RuneStart(sample[cut]) {
				if !utf8.FullRune(sample[cut:]) {
					sample = sample[:cut]
				}
				break
			}
		}
	}
	return bytes.IndexByte(sample, 0) >= 0 || !utf8.Valid(sample), nil
}

func checkFaberSkills(rootFS *os.Root) Finding {
	skills := templates.CanonicalSkillNames()
	var problems []string
	missing := 0
	for _, skill := range skills {
		rel := ".agents/skills/" + skill + "/SKILL.md"
		data, err := safefs.ReadRegularNoSymlink(rootFS, rel)
		if errors.Is(err, fs.ErrNotExist) {
			missing++
			problems = append(problems, skill+" (missing)")
			continue
		}
		if err != nil {
			problems = append(problems, skill+" (not a regular file)")
			continue
		}
		if !hasValidSkillFrontmatter(string(data), skill) {
			problems = append(problems, skill+" (invalid frontmatter)")
		}
	}
	if len(problems) > 0 {
		message := "missing or invalid skills: " + strings.Join(problems, ", ")
		if missing == len(skills) {
			message = "no canonical skills installed"
		}
		return Finding{
			ID:       "faber-skills",
			Name:     "Canonical Faber skills (.agents/skills/faber-*)",
			Category: categoryHarness,
			Passed:   false,
			Message:  message,
		}
	}
	return Finding{
		ID:       "faber-skills",
		Name:     "Canonical Faber skills (.agents/skills/faber-*)",
		Category: categoryHarness,
		Passed:   true,
		Message:  fmt.Sprintf("all %d canonical faber-* skills valid", len(skills)),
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

var rootEphemeralArtifacts = map[string]bool{
	"test-results":  true,
	"coverage.txt":  true,
	"coverage.out":  true,
	"cover.out":     true,
	"coverage.html": true,
}

// checkEphemeralArtifactsInWork is a working-tree hygiene check: stray test and
// coverage output at the repository root fails the local gate. Inside a Git
// checkout an artifact that Git ignores and does not track is left alone,
// because it cannot reach a commit.
func checkEphemeralArtifactsInWork(rootFS *os.Root) Finding {
	f := Finding{ID: ephemeralArtifactsCheckID, Name: ephemeralArtifactsCheckName, Category: categoryHarness}
	found, err := findRootEphemeralArtifacts(rootFS)
	if err != nil {
		f.Message = fmt.Sprintf("cannot read the repository root: %v", safefs.Cause(err))
		return f
	}
	ignored, err := workspace.Ignored(rootFS, found)
	if err != nil {
		f.Message = err.Error()
		return f
	}
	var offenders, hidden []string
	for _, name := range found {
		label := name
		if info, err := rootFS.Lstat(name); err == nil && info.IsDir() {
			label += "/"
		}
		if slices.Contains(ignored, name) {
			hidden = append(hidden, label)
		} else {
			offenders = append(offenders, label)
		}
	}
	switch {
	case len(offenders) > 0:
		f.Message = fmt.Sprintf("ephemeral test/coverage artifacts at repo root: %s", strings.Join(offenders, ", "))
	case len(hidden) > 0:
		f.Passed = true
		f.Message = fmt.Sprintf("Git ignores the root test/coverage artifacts: %s", strings.Join(hidden, ", "))
	default:
		f.Passed = true
		f.Message = "no root test/coverage artifacts found"
	}
	return f
}

// findRootEphemeralArtifacts returns the entry names in a stable order.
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

	var found []string
	for _, entry := range entries {
		if rootEphemeralArtifacts[entry.Name()] {
			found = append(found, entry.Name())
		}
	}
	slices.Sort(found)
	return found, nil
}
