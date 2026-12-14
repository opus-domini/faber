// Package updater adopts and evolves managed SDLC harness files in repositories
// using two-phase 3-way SHA-256 conflict detection backed by .faber.json and confined os.Root I/O.
package updater

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"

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
	ActionRemoved   Action = "removed"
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
	Removed         int      `json:"removed"`
	Conflicts       int      `json:"conflicts"`
	ManifestUpdated bool     `json:"manifest_updated"`
	Workspace       []string `json:"workspace"`
	Changes         []Change `json:"changes"`
}

// Report distinguishes simulation, conflict, interrupted writes and verification.
type Report struct {
	Path            string                `json:"path"`
	DryRun          bool                  `json:"dry_run"`
	OK              bool                  `json:"ok"`
	CanApply        bool                  `json:"can_apply"`
	PreviousVersion string                `json:"previous_version,omitempty"`
	TargetVersion   string                `json:"target_version"`
	Project         *manifest.ProjectInfo `json:"project,omitempty"`
	CustomSkills    []string              `json:"custom_skills,omitempty"`
	// Portal says that the manifest records the documentation portal, so the batch holds
	// the portal files beside the harness.
	Portal       bool `json:"portal"`
	Plan         `json:"planned"`
	Blockers     []string      `json:"blockers"`
	Applied      []string      `json:"applied"`
	Verification *audit.Report `json:"verification"`
	Failure      string        `json:"failure,omitempty"`
	NextAction   string        `json:"next_action,omitempty"`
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
			change:   Change{Path: f.Path, Action: ActionCreated, Reason: "new managed file"},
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

// planRetired plans the removal of a file an earlier version installed and this one no
// longer ships. A file the team edited is a conflict, like any other managed file. One
// that is already gone needs nothing: the next manifest simply stops recording it.
func planRetired(root *os.Root, name, baseHash string, force bool) (plannedOp, bool, error) {
	rel, err := safefs.CleanRel(name)
	if err != nil {
		return plannedOp{}, false, err
	}
	if err := safefs.RejectAncestorSymlinks(root, rel); err != nil {
		return plannedOp{}, false, err
	}
	info, err := root.Lstat(rel)
	if errors.Is(err, fs.ErrNotExist) {
		return plannedOp{}, false, nil
	}
	if err != nil {
		return plannedOp{}, false, fmt.Errorf("stat %s: %w", name, err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return plannedOp{}, false, fmt.Errorf("refusing to remove symlink at %s", name)
	}
	if !info.Mode().IsRegular() {
		return plannedOp{}, false, fmt.Errorf("expected a regular file at %s", name)
	}
	existing, err := root.ReadFile(rel)
	if err != nil {
		return plannedOp{}, false, fmt.Errorf("read existing %s: %w", name, err)
	}
	op := plannedOp{rel: rel, file: templates.File{Path: name}, previousHash: manifest.HashContent(existing)}
	switch {
	case op.previousHash == baseHash:
		op.change = Change{Path: name, Action: ActionRemoved, Reason: "no longer shipped"}
	case force:
		op.change = Change{Path: name, Action: ActionRemoved, Reason: "removed with --force"}
	default:
		op.change = Change{Path: name, Action: ActionConflict, Reason: "locally modified, and no longer shipped"}
		op.nextHash = baseHash
	}
	return op, true, nil
}

func conflictReason(manifestFound bool, baseHash string) string {
	switch {
	case !manifestFound:
		return "team file differs from the incoming file"
	case baseHash == "":
		return "not tracked in .faber.json baseline and differs from canonical"
	default:
		return "locally modified"
	}
}

func applyOp(root *os.Root, op plannedOp) error {
	if op.change.Action == ActionCreated {
		return safefs.CreateFileMode(root, op.rel, op.file.Content, op.perm)
	}
	if op.change.Action != ActionUpdated && op.change.Action != ActionRemoved {
		return nil
	}
	current, err := safefs.ReadRegularNoSymlink(root, op.rel)
	if err != nil {
		return err
	}
	if manifest.HashContent(current) != op.previousHash {
		return fmt.Errorf("%s changed since planning", op.rel)
	}
	if op.change.Action == ActionRemoved {
		if err := root.Remove(op.rel); err != nil {
			return err
		}
		pruneSkillDirs(root, path.Dir(op.rel))
		return nil
	}
	// Publish mode repairs through a fresh inode. A chmod could affect a hard link outside the project.
	return safefs.WriteFileAtomic(root, op.file.Path, op.file.Content, op.perm)
}

// pruneSkillDirs removes the directories a retired skill leaves empty. A directory that
// still holds a team file stays, because removing one that has entries fails, and so
// does everything outside .agents/skills/. The file is already gone when this runs, so
// a directory that cannot be removed does not fail the update: Git never tracked it.
func pruneSkillDirs(root *os.Root, dir string) {
	const skills = ".agents/skills/"
	for ; strings.HasPrefix(dir, skills); dir = path.Dir(dir) {
		if err := root.Remove(dir); err != nil {
			return
		}
	}
}

func filePerm(executable bool) os.FileMode {
	if executable {
		return 0o755
	}
	return 0o644
}

func (p *Plan) tally(change Change) {
	p.Changes = append(p.Changes, change)
	switch change.Action {
	case ActionCreated:
		p.Created++
	case ActionUpdated:
		p.Updated++
	case ActionUnchanged:
		p.Unchanged++
	case ActionRemoved:
		p.Removed++
	case ActionConflict:
		p.Conflicts++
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
