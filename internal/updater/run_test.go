package updater

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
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

// A file can change between the plan and the write. The plan decided for the content it
// read, so the batch stops at that file and keeps the newer content, and the manifest
// still describes what was installed before.
func TestFileChangedAfterPlanning(t *testing.T) {
	for _, tc := range []struct{ name, rel, earlier string }{
		{"a file to update", "specs/README.md", "# specs/\n\nText from an earlier release.\n"},
		{"a file to remove", ".agents/skills/faber-retired/SKILL.md", "---\nname: faber-retired\ndescription: Shipped earlier.\n---\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if _, err := Init(dir, InitOptions{}); err != nil {
				t.Fatal(err)
			}
			root, err := os.OpenRoot(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			// An earlier release installed this content and recorded it.
			name := filepath.Join(dir, filepath.FromSlash(tc.rel))
			if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(name, []byte(tc.earlier), 0o644); err != nil {
				t.Fatal(err)
			}
			m, _, err := manifest.ReadFromRoot(root)
			if err != nil {
				t.Fatal(err)
			}
			m.ManagedFiles[tc.rel] = manifest.HashContent([]byte(tc.earlier))
			if err := manifest.WriteToRoot(root, m); err != nil {
				t.Fatal(err)
			}
			recorded, err := root.ReadFile(manifest.FileName)
			if err != nil {
				t.Fatal(err)
			}

			b := batch{report: Report{Path: dir, TargetVersion: faber.Version()}}
			if err := b.prepare(root, request{}); err != nil || b.report.Conflicts != 0 || !b.report.ManifestUpdated {
				t.Fatalf("the plan must take the untouched file: %+v %v", b.report, err)
			}
			const newer = "written after the plan\n"
			if err := os.WriteFile(name, []byte(newer), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := b.apply(root); err == nil || !strings.Contains(err.Error(), tc.rel+" changed since planning") {
				t.Fatalf("apply: %v", err)
			}
			if data, err := os.ReadFile(name); err != nil || string(data) != newer {
				t.Fatalf("the newer content was lost: %q %v", data, err)
			}
			if after, err := root.ReadFile(manifest.FileName); err != nil || !bytes.Equal(after, recorded) {
				t.Fatalf("the manifest moved on without the file: %v", err)
			}
			if slices.Contains(b.report.Applied, tc.rel) || slices.Contains(b.report.Applied, manifest.FileName) {
				t.Fatal(b.report.Applied)
			}
		})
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
