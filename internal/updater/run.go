package updater

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"slices"

	"github.com/opus-domini/faber/internal/audit"
	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/internal/templates"
	"github.com/opus-domini/faber/internal/workspace"
	"github.com/opus-domini/faber/pkg/faber"
)

type request struct {
	Options
	init *InitOptions
}

type batch struct {
	report        Report
	local         workspace.Plan
	ops           []plannedOp
	previewOnly   bool
	before, after manifest.Manifest
}

func run(dir string, req request) (Report, error) {
	abs, root, err := safefs.OpenDir(dir)
	if err != nil {
		return Report{}, err
	}
	defer func() { _ = root.Close() }()
	if !req.DryRun {
		lock, err := safefs.Lock(root)
		if err != nil {
			return Report{}, err
		}
		defer func() { _ = lock.Close() }()
	}
	b := batch{report: Report{
		Path: abs, DryRun: req.DryRun, TargetVersion: faber.Version(),
		Applied: []string{}, Blockers: []string{},
		Plan: Plan{Workspace: []string{}, Changes: []Change{}},
	}}
	if err = b.prepare(root, req); err != nil {
		return Report{}, err
	}
	r := &b.report
	if r.Conflicts > 0 {
		r.NextAction = b.conflictAdvice(req)
	}
	if r.Conflicts > 0 || len(r.Blockers) > 0 {
		return *r, nil
	}
	if err := b.checkParents(root); err != nil {
		r.Blockers = append(r.Blockers, err.Error())
		return *r, nil
	}
	r.CanApply = !b.previewOnly
	if req.DryRun {
		r.OK = true
		return *r, nil
	}
	if err = b.apply(root); err != nil {
		r.Failure = err.Error()
		r.NextAction = "Inspect the listed writes, resolve the error and retry"
		return *r, nil
	}
	verification, err := audit.CheckRoot(root)
	if err != nil {
		r.Failure = err.Error()
		return *r, nil
	}
	r.Verification = &verification
	r.OK = verification.Passed
	return *r, nil
}

func (b *batch) prepare(root *os.Root, req request) error {
	prev, found, err := manifest.ReadFromRoot(root)
	if err != nil {
		return err
	}
	switch {
	case found && req.init != nil:
		return ErrAdopted
	case !found && req.init == nil:
		return manifest.ErrMissing
	}
	r := &b.report
	b.before = prev
	r.PreviousVersion = prev.FaberVersion
	if err = b.validateTransition(req, found); err != nil {
		return err
	}
	b.planWorkspace(root, req.init != nil)
	b.rejectFailures(audit.Records(root).Findings)
	if req.init != nil {
		prev.Project, err = configuredProject(*req.init)
		if err != nil {
			return err
		}
		r.Project = &prev.Project
		r.CustomSkills, err = detectCustomSkills(root)
		if err != nil {
			return err
		}
	}
	return b.planFiles(root, prev, found, req.Force)
}

func (b *batch) validateTransition(req request, found bool) error {
	r := &b.report
	if !found {
		return manifest.ValidateVersion(r.TargetVersion)
	}
	err := manifest.CheckTransition(b.before.FaberVersion, r.TargetVersion)
	// A dev build may show what an update would do. It never writes over a release.
	if req.DryRun && errors.Is(err, manifest.ErrDevelopmentBuild) {
		b.previewOnly = true
		r.NextAction = "Preview only. Install faber " + b.before.FaberVersion + " or newer to apply"
		return nil
	}
	return err
}

// conflictAdvice names the step that lets the stopped run continue.
func (b *batch) conflictAdvice(req request) string {
	if req.init != nil {
		return "Move or rename the listed files, then run `faber init` again"
	}
	var harness, portal bool
	for _, op := range b.ops {
		if op.change.Action != ActionConflict {
			continue
		}
		// --force never replaces a file that the manifest does not record.
		if op.nextHash == "" {
			return "Move or rename the listed files, then run `faber update` again"
		}
		if manifest.PortalFile(op.file.Path) {
			portal = true
		} else {
			harness = true
		}
	}
	// The edit survives in a file of the team's own, and each part has its place for one.
	const skills, site = "a team skill or the team's instructions", "a style sheet or a script of your own that docs/index.html loads"
	switch {
	case harness && portal:
		return "Keep local edits in " + skills + ", and edits to the portal in " + site + ". Then run `faber update --force`"
	case portal:
		return "Keep local edits to the portal in " + site + ", then run `faber update --force`"
	}
	return "Keep local edits in " + skills + ", then run `faber update --force`"
}

// planWorkspace prepares the checkout that adopts the project. An update writes nothing
// there: it only refuses to run while Git could still commit local material.
func (b *batch) planWorkspace(root *os.Root, init bool) {
	p, err := workspace.Inspect(root)
	if err == nil {
		switch {
		case init:
			err = p.Prepare(root)
		case !p.Protected():
			err = errors.New("run `faber work prepare` to protect .work/ before updating")
		}
	}
	if err != nil {
		b.report.Blockers = append(b.report.Blockers, err.Error())
		return
	}
	b.local = p
	b.report.Workspace = append(b.report.Workspace, p.Paths...)
}

func (b *batch) rejectFailures(findings []audit.Finding) {
	for _, f := range findings {
		if !f.Passed {
			b.report.Blockers = append(b.report.Blockers, f.Message+" — "+f.Hint)
		}
	}
}

func (b *batch) planFiles(root *os.Root, prev manifest.Manifest, found, force bool) error {
	// A project that handed its portal to Faber gets the portal files in the same batch.
	r := &b.report
	r.Portal = prev.RecordsPortal()
	files, err := templates.InstalledFiles(r.Portal)
	if err != nil {
		return err
	}
	shipped := map[string]bool{}
	for _, file := range files {
		op, err := planFile(root, file, prev.ManagedFiles[file.Path], found, force)
		if err != nil {
			return err
		}
		shipped[file.Path] = true
		b.ops = append(b.ops, op)
		r.tally(op.change)
	}
	for _, name := range slices.Sorted(maps.Keys(prev.ManagedFiles)) {
		if shipped[name] {
			continue
		}
		op, present, err := planRetired(root, name, prev.ManagedFiles[name], force)
		if err != nil {
			return err
		}
		if present {
			b.ops = append(b.ops, op)
			r.tally(op.change)
		}
	}
	if r.Conflicts > 0 {
		return nil
	}
	b.after, r.ManifestUpdated, err = buildNextManifest(prev, r.TargetVersion, b.ops)
	return err
}

func (b *batch) apply(root *os.Root) error {
	r := &b.report
	if err := b.local.Apply(root, &r.Applied); err != nil {
		return err
	}
	for _, op := range b.ops {
		if err := applyOp(root, op); err != nil {
			return fmt.Errorf("write %s: %w", op.rel, err)
		}
		if op.change.Action != ActionUnchanged {
			r.Applied = append(r.Applied, op.rel)
		}
	}
	if !r.ManifestUpdated {
		return nil
	}
	data, err := manifest.Marshal(b.after)
	if err != nil {
		return err
	}
	if b.before.FaberVersion == "" {
		err = safefs.CreateFile(root, manifest.FileName, data)
	} else {
		current, found, readErr := manifest.ReadFromRoot(root)
		if readErr != nil {
			return readErr
		}
		changed, cmpErr := manifestChanged(b.before, current)
		if cmpErr != nil {
			return cmpErr
		}
		if !found || changed {
			return errors.New(".faber.json changed since planning")
		}
		err = manifest.WriteToRoot(root, b.after)
	}
	if err == nil {
		r.Applied = append(r.Applied, manifest.FileName)
	}
	return err
}

// Check the closest existing parent without creating probe files. Actual I/O
// can still fail after planning, for example after a permissions change.
func (b *batch) checkParents(root *os.Root) error {
	paths := append([]string{}, b.report.Workspace...)
	if b.report.ManifestUpdated {
		paths = append(paths, manifest.FileName)
	}
	for _, op := range b.ops {
		if op.change.Action != ActionUnchanged {
			paths = append(paths, op.file.Path)
		}
	}
	for _, file := range paths {
		for parent := path.Dir(file); ; parent = path.Dir(parent) {
			info, err := root.Lstat(parent)
			if parent != "." && errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err != nil {
				return err
			}
			if !info.IsDir() || info.Mode().Perm()&0o222 == 0 {
				return fmt.Errorf("cannot write %s under %s", file, parent)
			}
			break
		}
	}
	return nil
}
