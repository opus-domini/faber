package contract_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/templates"
)

func TestSkillsCanonicalSync(t *testing.T) {
	canonical, err := templates.CanonicalHarnessFiles()
	if err != nil {
		t.Fatalf("CanonicalHarnessFiles: %v", err)
	}

	rawManifest, err := os.ReadFile(filepath.Join("../..", manifest.FileName))
	if err != nil {
		t.Fatalf("read faber repo %s: %v", manifest.FileName, err)
	}
	m, err := manifest.Parse(rawManifest)
	if err != nil {
		t.Fatalf("parse faber repo %s: %v", manifest.FileName, err)
	}
	if len(m.ManagedFiles) != len(canonical) {
		t.Errorf("faber repo %s managed_files count = %d, want %d", manifest.FileName, len(m.ManagedFiles), len(canonical))
	}

	for _, f := range canonical {
		repoPath := filepath.Join("../..", filepath.FromSlash(f.Path))
		got, readErr := os.ReadFile(repoPath)
		if readErr != nil {
			t.Errorf("missing canonical file %s in faber repo: %v", f.Path, readErr)
			continue
		}
		if !bytes.Equal(got, f.Content) {
			t.Errorf("drift detected between faber repo %s and embedded template asset", f.Path)
		}
		wantHash := manifest.HashContent(f.Content)
		if recorded := m.ManagedFiles[f.Path]; recorded != wantHash {
			t.Errorf("faber repo %s digest mismatch for %s: got %q, want %q", manifest.FileName, f.Path, recorded, wantHash)
		}
	}
}
