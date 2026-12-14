package updater

import (
	"errors"
	"maps"
	"os"
	"slices"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/templates"
	"github.com/opus-domini/faber/pkg/faber"
)

// PortalReport names what handing the documentation portal to Faber writes.
type PortalReport struct {
	// Created lists the portal files the run creates.
	Created []string
	// Conflicts lists files that exist, differ from the shipped ones and were never
	// recorded. Faber never takes over a file it did not install.
	Conflicts []string
	// Recorded lists the portal files the manifest gains. It is empty for a portal that
	// is already recorded: faber update keeps that one current.
	Recorded []string
}

// RecordPortal installs the portal files and records them in the manifest, for a caller
// that holds the project lock. A file that already equals the shipped one is recorded as
// it is. Nothing is written with preview, or when a file conflicts. After an error the
// report lists only what the run wrote before it stopped.
func RecordPortal(root *os.Root, preview bool) (PortalReport, error) {
	return recordPortal(root, faber.Version(), preview)
}

// recordPortal is RecordPortal as a binary of the release target would run it.
func recordPortal(root *os.Root, target string, preview bool) (PortalReport, error) {
	none := PortalReport{Created: []string{}, Conflicts: []string{}, Recorded: []string{}}
	before, recorded, err := portalBaseline(root, target)
	if err != nil || recorded {
		return none, err
	}
	b, planned, err := planPortal(root, before)
	if err != nil {
		return none, err
	}
	if len(planned.Conflicts) > 0 {
		none.Conflicts = planned.Conflicts
		return none, nil
	}
	if err := b.checkParents(root); err != nil {
		return none, err
	}
	if preview {
		return planned, nil
	}
	return writePortal(root, &b, planned)
}

// writePortal applies a planned portal. The manifest is written last, so a run that
// stops recorded nothing: its report lists the files it wrote and no more.
func writePortal(root *os.Root, b *batch, planned PortalReport) (PortalReport, error) {
	if err := b.apply(root); err != nil {
		return PortalReport{Created: append([]string{}, b.report.Applied...), Conflicts: []string{}, Recorded: []string{}}, err
	}
	return planned, nil
}

// portalBaseline reads the manifest the portal would be recorded in. A manifest of
// another release than target is refused before anything else, so no binary creates a
// file of the site beside a harness it did not install. recorded is true when the
// manifest already names the portal, which faber update then keeps current.
func portalBaseline(root *os.Root, target string) (before manifest.Manifest, recorded bool, err error) {
	before, found, err := manifest.ReadFromRoot(root)
	if err != nil {
		return before, false, err
	}
	if !found {
		return before, false, manifest.ErrMissing
	}
	if err := manifest.CheckSameRelease(before.FaberVersion, target); err != nil {
		return before, false, err
	}
	return before, before.RecordsPortal(), nil
}

// planPortal plans every portal file against a manifest that records none of them, and
// the manifest that records them all.
func planPortal(root *os.Root, before manifest.Manifest) (batch, PortalReport, error) {
	planned := PortalReport{Created: []string{}, Conflicts: []string{}, Recorded: []string{}}
	b := batch{before: before, after: before}
	b.report.ManifestUpdated = true
	b.after.SchemaVersion = manifest.CurrentSchemaVersion
	b.after.ManagedFiles = maps.Clone(before.ManagedFiles)
	if b.after.ManagedFiles == nil {
		b.after.ManagedFiles = map[string]string{}
	}
	files, err := templates.PortalFiles()
	if err != nil {
		return b, planned, err
	}
	for _, file := range files {
		// No baseline and no force: a file that differs is a conflict.
		op, err := planFile(root, file, "", true, false)
		if err != nil {
			return b, planned, err
		}
		if op.change.Action == ActionConflict {
			planned.Conflicts = append(planned.Conflicts, file.Path)
		}
		if op.change.Action == ActionCreated {
			planned.Created = append(planned.Created, file.Path)
		}
		planned.Recorded = append(planned.Recorded, file.Path)
		b.ops = append(b.ops, op)
		b.after.ManagedFiles[file.Path] = op.nextHash
	}
	return b, planned, nil
}

// ErrPortalNotRecorded reports that there is no portal to hand back.
var ErrPortalNotRecorded = errors.New("nothing to eject: .faber.json records no portal")

// EjectPortal hands the portal back to the team, for a caller that holds the project
// lock. The manifest stops recording the portal files, and no file is touched: from then
// on an update writes nothing under docs/ and the check does not read the portal. It
// returns the paths the manifest no longer records. With preview nothing is written.
//
// The version rule is the one of an update. A newer binary may eject, because a team
// that edited a portal file must be able to leave before the update that would stop on
// it. An older binary and a dev build over a release never rewrite the manifest.
func EjectPortal(root *os.Root, preview bool) ([]string, error) {
	return ejectPortal(root, faber.Version(), preview)
}

// ejectPortal is EjectPortal as a binary of the release target would run it.
func ejectPortal(root *os.Root, target string, preview bool) ([]string, error) {
	before, found, err := manifest.ReadFromRoot(root)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, manifest.ErrMissing
	}
	if !before.RecordsPortal() {
		return nil, ErrPortalNotRecorded
	}
	if err := manifest.CheckTransition(before.FaberVersion, target); err != nil {
		return nil, err
	}
	b := batch{before: before, after: before}
	b.report.ManifestUpdated = true
	b.after.ManagedFiles = map[string]string{}
	var ejected []string
	for _, name := range slices.Sorted(maps.Keys(before.ManagedFiles)) {
		if manifest.PortalFile(name) {
			ejected = append(ejected, name)
		} else {
			b.after.ManagedFiles[name] = before.ManagedFiles[name]
		}
	}
	if err := b.checkParents(root); err != nil {
		return nil, err
	}
	if preview {
		return ejected, nil
	}
	return ejected, b.apply(root)
}
