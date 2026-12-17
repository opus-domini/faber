package contract_test

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/templates"
)

func TestResearchChallengeSections(t *testing.T) {
	for _, skill := range []string{"faber-challenge", "faber-research"} {
		body, err := os.ReadFile(filepath.Join("../..", ".agents", "skills", skill, "SKILL.md"))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(body, []byte("sections 3 and 4")) || bytes.Contains(body, []byte("sections 5 and 7")) || bytes.Contains(body, []byte("section 7 (recommendations)")) {
			t.Errorf("%s must use the comparison and recommendation in the four-section research record", skill)
		}
	}
}

func TestSkillCatalog(t *testing.T) {
	want := []string{
		"faber-challenge", "faber-docs", "faber-execution", "faber-plan",
		"faber-preview", "faber-requirements", "faber-research", "faber-review",
	}
	if got := templates.CanonicalSkillNames(); !slices.Equal(got, want) {
		t.Fatalf("installation catalog = %v, want %v", got, want)
	}

	for _, name := range want {
		link := filepath.Join("../..", ".claude", "skills", name)
		target, err := os.Readlink(link)
		if err != nil || target != filepath.Join("../..", ".agents", "skills", name) {
			t.Errorf("repository skill link %s points to %q: %v", name, target, err)
		}
	}
}

// This repository uses Faber as any project does, with one more duty: its managed files
// are the files it ships. A skill or a portal file edited here and not in the embedded
// assets, or the other way round, would ship one text and document another.
func TestOwnManagedFilesAreTheShippedOnes(t *testing.T) {
	shipped, err := templates.InstalledFiles(true)
	if err != nil {
		t.Fatalf("InstalledFiles: %v", err)
	}
	harness, err := templates.CanonicalHarnessFiles()
	if err != nil {
		t.Fatalf("CanonicalHarnessFiles: %v", err)
	}
	if len(shipped) <= len(harness) {
		t.Fatalf("%d shipped files hold no portal file beside the %d of the harness", len(shipped), len(harness))
	}

	rawManifest, err := os.ReadFile(filepath.Join("../..", manifest.FileName))
	if err != nil {
		t.Fatalf("read faber repo %s: %v", manifest.FileName, err)
	}
	m, err := manifest.Parse(rawManifest)
	if err != nil {
		t.Fatalf("parse faber repo %s: %v", manifest.FileName, err)
	}
	if !m.RecordsPortal() {
		t.Errorf("faber repo %s does not record its own portal", manifest.FileName)
	}
	if len(m.ManagedFiles) != len(shipped) {
		t.Errorf("faber repo %s managed_files count = %d, want %d", manifest.FileName, len(m.ManagedFiles), len(shipped))
	}

	for _, f := range shipped {
		if !manifest.Managed(f.Path) {
			t.Errorf("%s is shipped outside the files a manifest may record", f.Path)
		}
		repoPath := filepath.Join("../..", filepath.FromSlash(f.Path))
		got, readErr := os.ReadFile(repoPath)
		if readErr != nil {
			t.Errorf("missing shipped file %s in faber repo: %v", f.Path, readErr)
			continue
		}
		if !bytes.Equal(got, f.Content) {
			t.Errorf("drift detected between faber repo %s and the embedded asset", f.Path)
		}
		if f.Executable {
			info, statErr := os.Stat(repoPath)
			if statErr != nil || info.Mode().Perm()&0o111 == 0 {
				t.Errorf("executable %s in faber repo must have +x permission", f.Path)
			}
		}
		wantHash := manifest.HashContent(f.Content)
		if recorded := m.ManagedFiles[f.Path]; recorded != wantHash {
			t.Errorf("faber repo %s digest mismatch for %s: got %q, want %q", manifest.FileName, f.Path, recorded, wantHash)
		}
	}

	// The team's files of a new portal are never something a manifest may record.
	starters, err := templates.StarterFiles("orders", "en")
	if err != nil || len(starters) == 0 {
		t.Fatalf("StarterFiles: %d %v", len(starters), err)
	}
	for _, f := range starters {
		if manifest.Managed(f.Path) {
			t.Errorf("%s is a starter file, and a manifest may record it", f.Path)
		}
	}
}
