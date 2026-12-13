// Package updater adopts and evolves managed SDLC harness files in repositories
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

// Plan describes the proposed changes independently of actual writes.
type Plan struct {
	Created         int      `json:"created"`
	Updated         int      `json:"updated"`
	Unchanged       int      `json:"unchanged"`
	Conflicts       int      `json:"conflicts"`
	ManifestUpdated bool     `json:"manifest_updated"`
	Workspace       []string `json:"workspace"`
	Changes         []Change `json:"changes"`
}

// Report distinguishes simulation, conflict, interrupted writes and verification.
type Report struct {
	Path            string               `json:"path"`
	DryRun          bool                 `json:"dry_run"`
	OK              bool                 `json:"ok"`
	CanApply        bool                 `json:"can_apply"`
	PreviousVersion string               `json:"previous_version,omitempty"`
	TargetVersion   string               `json:"target_version"`
	Project         manifest.ProjectInfo `json:"project"`
	CustomSkills    []string             `json:"custom_skills,omitempty"`
	Plan            `json:"planned"`
	Blockers        []string      `json:"blockers"`
	Applied         []string      `json:"applied"`
	Verification    *audit.Report `json:"verification"`
	Failure         string        `json:"failure,omitempty"`
	NextAction      string        `json:"next_action,omitempty"`
}

type plannedOp struct {
	rel          string
	previousHash string
	file         templates.File
	change       Change
	nextHash     string
	perm         os.FileMode
}

// Update evolves only the managed baseline of a previously adopted project.
func Update(dir string, opts Options) (Report, error) {
	return run(dir, request{Options: opts})
}

func buildNextManifest(
	current manifest.Manifest,
	targetVersion string,
	ops []plannedOp,
) (manifest.Manifest, bool, error) {
	next := current
	next.ManagedFiles = make(map[string]string, len(ops))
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
			rel:      rel,
			file:     f,
			change:   Change{Path: f.Path, Action: ActionCreated, Reason: "new managed harness file"},
			nextHash: targetHash,
			perm:     wantPerm,
		}, nil
	}

	if info.Mode()&os.ModeSymlink != 0 {
		return plannedOp{}, fmt.Errorf("refusing to update symlink at %s", f.Path)
	}
	if !info.Mode().IsRegular() {
		return plannedOp{}, fmt.Errorf("expected a regular file at %s", f.Path)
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
			rel:          rel,
			file:         f,
			change:       Change{Path: f.Path, Action: ActionUpdated, Reason: "restored executable permission"},
			nextHash:     targetHash,
			previousHash: targetHash,
			perm:         wantPerm,
		}, nil
	}

	diskHash := manifest.HashContent(existing)
	untouchedByTeam := manifestFound && baseHash != "" && diskHash == baseHash
	if !untouchedByTeam && (!force || baseHash == "") {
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
		rel:          rel,
		file:         f,
		change:       Change{Path: f.Path, Action: ActionUpdated, Reason: reason},
		previousHash: diskHash,
		nextHash:     targetHash,
		perm:         wantPerm,
	}, nil
}

func conflictReason(manifestFound bool, baseHash string) string {
	switch {
	case !manifestFound:
		return "team file differs from the incoming file. Preserve it before adopting"
	case baseHash == "":
		return "not tracked in .faber.json baseline and differs from canonical"
	default:
		return "locally modified. Review the edit before updating"
	}
}

func applyOp(root *os.Root, op plannedOp) error {
	if op.change.Action == ActionCreated {
		return safefs.CreateFileMode(root, op.rel, op.file.Content, op.perm)
	}
	if op.change.Action != ActionUpdated {
		return nil
	}
	current, err := safefs.ReadRegularNoSymlink(root, op.rel)
	if err != nil {
		return err
	}
	if manifest.HashContent(current) != op.previousHash {
		return fmt.Errorf("%s changed since planning", op.rel)
	}
	// Publish mode repairs through a fresh inode. A chmod could affect a hard link outside the project.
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
