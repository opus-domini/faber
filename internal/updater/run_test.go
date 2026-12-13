package updater

import (
	"errors"
	"io/fs"
	"os"
	"slices"
	"testing"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/pkg/faber"
)

func TestInterruptedBatch(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	b := batch{report: Report{Path: dir, TargetVersion: faber.Version()}}
	if err := b.prepare(root, request{init: &InitOptions{}}); err != nil {
		t.Fatal(err)
	}
	// The last managed file appears after preflight.
	const contract = "specs/README.md"
	if err := root.Mkdir("specs", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := root.WriteFile(contract, []byte("concurrent edit"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := b.apply(root); err == nil {
		t.Fatal("overwrote a concurrent creation")
	}
	if _, err := root.Lstat(manifest.FileName); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("manifest published after an interruption")
	}
	if len(b.report.Applied) == 0 || slices.Contains(b.report.Applied, contract) {
		t.Fatal(b.report.Applied)
	}
	for _, name := range b.report.Applied {
		if _, err := root.Lstat(name); err != nil {
			t.Fatal(name, err)
		}
	}
	data, err := root.ReadFile(contract)
	if err != nil || string(data) != "concurrent edit" {
		t.Fatal(string(data), err)
	}
	if err := root.Rename(contract, "team.md"); err != nil {
		t.Fatal(err)
	}
	r, err := Init(dir, InitOptions{})
	if err != nil || !r.OK || !slices.Equal(r.Applied, []string{contract, manifest.FileName}) {
		t.Fatal(r, err)
	}
}

func TestReadOnlyDestination(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := root.Mkdir("specs", 0o555); err != nil {
		t.Fatal(err)
	}
	defer root.Chmod("specs", 0o755)
	for _, preview := range []bool{true, false} {
		r, err := Init(dir, InitOptions{DryRun: preview})
		if err != nil || r.OK || r.CanApply || len(r.Applied) != 0 || len(r.Blockers) == 0 {
			t.Fatal(r, err)
		}
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) != 1 || entries[0].Name() != "specs" {
			t.Fatal(entries, err)
		}
	}
}
