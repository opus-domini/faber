// Package updater adopts and evolves managed SDLC harness files in Go repositories
// using two-phase 3-way SHA-256 conflict detection backed by .faber.json and confined os.Root I/O.
package updater

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/opus-domini/faber/internal/audit"
	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/internal/templates"
	"github.com/opus-domini/faber/pkg/faber"
)

// Action describes the outcome (or planned action in dry-run) for a managed file.
type Action string

// Supported update actions.
const (
	ActionCreated   Action = "created"
	ActionUpdated   Action = "updated"
	ActionUnchanged Action = "unchanged"
	ActionConflict  Action = "conflict"
)

// Change records the per-file action and human explanation.
type Change struct {
	Path   string `json:"path"`
	Action Action `json:"action"`
	Reason string `json:"reason,omitempty"`
}

// Options controls write and conflict-override behavior for Update.
type Options struct {
	DryRun bool
	Force  bool
}

// Report summarizes an update run over all managed harness files and .faber.json.
type Report struct {
	Path            string            `json:"path"`
	DryRun          bool              `json:"dry_run"`
	Force           bool              `json:"force"`
	ManifestFound   bool              `json:"manifest_found"`
	ManifestUpdated bool              `json:"manifest_updated"`
	PreviousVersion string            `json:"previous_version,omitempty"`
	TargetVersion   string            `json:"target_version"`
	Created         int               `json:"created"`
	Updated         int               `json:"updated"`
	Unchanged       int               `json:"unchanged"`
	Conflicts       int               `json:"conflicts"`
	NextAction      string            `json:"next_action,omitempty"`
	Assessment      *audit.Assessment `json:"assessment"`
	Checklist       []audit.Finding   `json:"checklist"`
	PreviewOnly     bool              `json:"preview_only"`
	Changes         []Change          `json:"changes"`
}

type plannedOp struct {
	rel        string
	file       templates.File
	change     Change
	nextHash   string
	writeBytes bool
	chmodOnly  bool
	perm       os.FileMode
}

// Update evolves managed harness files inside an already-initialized repoDir using a
// strict two-phase workflow: Phase 1 validates all targets (including symlink rejection
// on ancestors and leaf paths) and classifies 3-way SHA-256 actions; Phase 2 applies
// safe atomic writes only if preflight succeeded.
// Repositories lacking .faber.json are rejected with guidance to run `faber init`.
func Update(repoDir string, opts Options) (Report, error) {
	absRoot, rootFS, err := safefs.OpenDir(repoDir)
	if err != nil {
		return Report{}, err
	}
	defer func() { _ = rootFS.Close() }()

	currentManifest, previewOnly, err := updateBaseline(rootFS, opts.DryRun)
	if err != nil {
		return Report{}, err
	}
	targetVersion := faber.Version()
	canonical, err := templates.CanonicalHarnessFiles()
	if err != nil {
		return Report{}, fmt.Errorf("load canonical harness files: %w", err)
	}

	residual := audit.Assess(rootFS, currentManifest, canonical)
	report := Report{
		PreviewOnly:     previewOnly,
		Assessment:      residual.Assessment,
		Checklist:       make([]audit.Finding, 0),
		Path:            absRoot,
		DryRun:          opts.DryRun,
		Force:           opts.Force,
		ManifestFound:   true,
		PreviousVersion: currentManifest.FaberVersion,
		TargetVersion:   targetVersion,
		Changes:         make([]Change, 0, len(canonical)),
	}

	for _, finding := range residual.Findings {
		if !finding.Passed {
			report.Checklist = append(report.Checklist, finding)
		}
	}

	// Phase 1: Preflight and plan every managed file without mutating disk.
	ops := make([]plannedOp, 0, len(canonical))
	for _, f := range canonical {
		baseHash := currentManifest.ManagedFiles[f.Path]
		op, planErr := planFile(rootFS, f, baseHash, true, opts.Force)
		if planErr != nil {
			return Report{}, planErr
		}
		ops = append(ops, op)
		report.Changes = append(report.Changes, op.change)
		tallyAction(&report.Created, &report.Updated, &report.Unchanged, &report.Conflicts, op.change.Action)
	}

	// Keep the release and every recorded hash on the same baseline.
	if report.Conflicts > 0 {
		report.NextAction = buildNextAction(report)
		return report, nil
	}

	nextManifest, shouldWriteManifest, err := buildNextManifest(currentManifest, targetVersion, ops)
	if err != nil {
		return Report{}, err
	}
	report.ManifestUpdated = shouldWriteManifest
	report.NextAction = buildNextAction(report)

	if opts.DryRun {
		return report, nil
	}

	// Phase 2: Write each file atomically and persist the manifest last.
	for _, op := range ops {
		if err := applyOp(rootFS, op); err != nil {
			return Report{}, err
		}
	}
	if shouldWriteManifest {
		if err := manifest.WriteToRoot(rootFS, nextManifest); err != nil {
			return Report{}, err
		}
	}

	return report, nil
}

func updateBaseline(root *os.Root, dryRun bool) (manifest.Manifest, bool, error) {
	m, found, err := manifest.ReadFromRoot(root)
	if err != nil {
		return manifest.Manifest{}, false, err
	}
	if !found {
		return manifest.Manifest{}, false, fmt.Errorf("missing %s in %s: repository is not initialized with faber", manifest.FileName, root.Name())
	}
	err = manifest.CheckTransition(m.FaberVersion, faber.Version())
	if dryRun && errors.Is(err, manifest.ErrDevelopmentBuild) {
		return m, true, nil
	}
	return m, false, err
}

func buildNextManifest(
	current manifest.Manifest,
	targetVersion string,
	ops []plannedOp,
) (manifest.Manifest, bool, error) {
	next := current
	cloned := make(map[string]string, len(current.ManagedFiles))
	for k, v := range current.ManagedFiles {
		cloned[k] = v
	}
	next.ManagedFiles = cloned
	next.SchemaVersion = manifest.CurrentSchemaVersion

	for _, op := range ops {
		if op.nextHash != "" {
			next.ManagedFiles[op.file.Path] = op.nextHash
		}
	}

	next.FaberVersion = targetVersion

	dirty, err := manifestChanged(current, next)
	if err != nil {
		return manifest.Manifest{}, false, err
	}
	return next, dirty, nil
}

func planFile(root *os.Root, f templates.File, baseHash string, manifestFound, force bool) (plannedOp, error) {
	rel, err := safefs.CleanRel(f.Path)
	if err != nil {
		return plannedOp{}, err
	}
	if err := safefs.RejectAncestorSymlinks(root, rel); err != nil {
		return plannedOp{}, err
	}

	targetHash := manifest.HashContent(f.Content)
	wantPerm := filePerm(f.Executable)

	info, statErr := root.Lstat(rel)
	if statErr != nil {
		if !errors.Is(statErr, fs.ErrNotExist) {
			return plannedOp{}, fmt.Errorf("stat %s: %w", f.Path, statErr)
		}
		return plannedOp{
			rel:        rel,
			file:       f,
			change:     Change{Path: f.Path, Action: ActionCreated, Reason: "new managed harness file"},
			nextHash:   targetHash,
			writeBytes: true,
			perm:       wantPerm,
		}, nil
	}

	if info.Mode()&os.ModeSymlink != 0 {
		return plannedOp{}, fmt.Errorf("refusing to update symlink at %s", f.Path)
	}
	if info.IsDir() {
		return plannedOp{}, fmt.Errorf("expected file at %s, found directory", f.Path)
	}
	return planExistingFile(root, info, rel, f, baseHash, targetHash, manifestFound, force)
}

func planExistingFile(root *os.Root, info os.FileInfo, rel string, f templates.File, baseHash, targetHash string, manifestFound, force bool) (plannedOp, error) {
	existing, err := root.ReadFile(rel)
	if err != nil {
		return plannedOp{}, fmt.Errorf("read existing %s: %w", f.Path, err)
	}

	wantPerm := filePerm(f.Executable)
	if bytes.Equal(existing, f.Content) {
		if !f.Executable || info.Mode().Perm()&0o111 != 0 {
			return plannedOp{
				rel:      rel,
				file:     f,
				change:   Change{Path: f.Path, Action: ActionUnchanged},
				nextHash: targetHash,
			}, nil
		}
		return plannedOp{
			rel:       rel,
			file:      f,
			change:    Change{Path: f.Path, Action: ActionUpdated, Reason: "restored executable permission"},
			nextHash:  targetHash,
			chmodOnly: true,
			perm:      wantPerm,
		}, nil
	}

	diskHash := manifest.HashContent(existing)
	untouchedByTeam := manifestFound && baseHash != "" && diskHash == baseHash
	if !untouchedByTeam && !force {
		reason := conflictReason(manifestFound, baseHash)
		return plannedOp{
			rel:      rel,
			file:     f,
			change:   Change{Path: f.Path, Action: ActionConflict, Reason: reason},
			nextHash: baseHash,
		}, nil
	}

	reason := "updated untouched managed file"
	if !untouchedByTeam {
		reason = "overwritten with --force"
	}
	return plannedOp{
		rel:        rel,
		file:       f,
		change:     Change{Path: f.Path, Action: ActionUpdated, Reason: reason},
		nextHash:   targetHash,
		writeBytes: true,
		perm:       wantPerm,
	}, nil
}

func conflictReason(manifestFound bool, baseHash string) string {
	switch {
	case !manifestFound:
		return "existing file differs from canonical (pass --force to overwrite)"
	case baseHash == "":
		return "not tracked in .faber.json baseline and differs from canonical (pass --force to adopt)"
	default:
		return "locally modified (differs from .faber.json baseline; pass --force to overwrite)"
	}
}

func applyOp(root *os.Root, op plannedOp) error {
	if op.chmodOnly {
		if err := root.Chmod(op.rel, op.perm); err != nil {
			return fmt.Errorf("chmod %s: %w", op.file.Path, err)
		}
		return nil
	}
	if !op.writeBytes {
		return nil
	}
	return safefs.WriteFileAtomic(root, op.file.Path, op.file.Content, op.perm)
}

func filePerm(executable bool) os.FileMode {
	if executable {
		return 0o755
	}
	return 0o644
}

func tallyAction(created, updated, unchanged, conflicts *int, action Action) {
	switch action {
	case ActionCreated:
		*created++
	case ActionUpdated:
		*updated++
	case ActionUnchanged:
		*unchanged++
	case ActionConflict:
		*conflicts++
	}
}

func buildNextAction(report Report) string {
	switch {
	case report.PreviewOnly:
		return "Preview only. Use a release at least as recent as the recorded version before applying changes."
	case report.Conflicts > 0:
		return "No files written. Review local edits, move team guidance outside managed paths and retry."
	case report.DryRun && (report.Created > 0 || report.Updated > 0 || report.ManifestUpdated):
		return "Re-run without --dry-run to apply planned harness updates"
	default:
		return ""
	}
}

func manifestChanged(prev, next manifest.Manifest) (bool, error) {
	prevBytes, err := manifest.Marshal(prev)
	if err != nil {
		return false, err
	}
	nextBytes, err := manifest.Marshal(next)
	if err != nil {
		return false, err
	}
	return !bytes.Equal(prevBytes, nextBytes), nil
}
