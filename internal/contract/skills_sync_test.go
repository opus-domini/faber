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

func TestSkillCatalog(t *testing.T) {
	want := []string{
		"faber-challenge", "faber-docs", "faber-implement", "faber-plan",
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
		if !manifest.Managed(f.Path) {
			t.Errorf("%s is shipped outside the files a manifest may record", f.Path)
		}
		repoPath := filepath.Join("../..", filepath.FromSlash(f.Path))
		got, readErr := os.ReadFile(repoPath)
		if readErr != nil {
			t.Errorf("missing canonical file %s in faber repo: %v", f.Path, readErr)
			continue
		}
		if !bytes.Equal(got, f.Content) {
			t.Errorf("drift detected between faber repo %s and embedded template asset", f.Path)
		}
		if f.Executable {
			info, statErr := os.Stat(repoPath)
			if statErr != nil || info.Mode().Perm()&0o111 == 0 {
				t.Errorf("canonical executable %s in faber repo must have +x permission", f.Path)
			}
		}
		wantHash := manifest.HashContent(f.Content)
		if recorded := m.ManagedFiles[f.Path]; recorded != wantHash {
			t.Errorf("faber repo %s digest mismatch for %s: got %q, want %q", manifest.FileName, f.Path, recorded, wantHash)
		}
	}
}

func TestDocsAssetsSync(t *testing.T) {
	pairs := [][2]string{
		{"docs/assets/css/theme.css", "internal/templates/assets/base/docs/assets/css/theme.css"},
		{"docs/assets/js/mermaid.js", "internal/templates/assets/base/docs/assets/js/mermaid.js"},
		{"docs/assets/js/sidebar.js", "internal/templates/assets/base/docs/assets/js/sidebar.js"},
		{"docs/assets/js/copy-code.js", "internal/templates/assets/base/docs/assets/js/copy-code.js"},
		{"docs/assets/js/zoom-image.js", "internal/templates/assets/base/docs/assets/js/zoom-image.js"},
		{"docs/assets/js/search.js", "internal/templates/assets/base/docs/assets/js/search.js"},
		{"docs/assets/js/adr.js", "internal/templates/assets/base/docs/assets/js/adr.js"},
	}

	root, err := os.OpenRoot("../..")
	if err != nil {
		t.Fatalf("open repo root: %v", err)
	}
	defer func() { _ = root.Close() }()

	for _, pair := range pairs {
		repoBytes, err := root.ReadFile(pair[0])
		if err != nil {
			t.Fatalf("read %s: %v", pair[0], err)
		}
		tmplBytes, err := root.ReadFile(pair[1])
		if err != nil {
			t.Fatalf("read %s: %v", pair[1], err)
		}
		if !bytes.Equal(repoBytes, tmplBytes) {
			t.Errorf("drift detected between %s and %s", pair[0], pair[1])
		}
	}
}
