package updater_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/updater"
)

func TestIndependentAdoption(t *testing.T) {
	t.Setenv("PATH", "")
	for _, marker := range []string{"README.md", "main.py", "package.json", "go.mod"} {
		t.Run(marker, func(t *testing.T) {
			dir := t.TempDir()
			for path, contents := range map[string]string{marker: "existing", ".gitignore": ".work/\n", "AGENTS.md": "native policy", "docs/index.html": "existing portal", ".agents/skills/team/SKILL.md": "local"} {
				if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, path)), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, path), []byte(contents), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			r, err := updater.Init(dir, updater.InitOptions{DryRun: true})
			if err != nil || len(r.Applied) != 0 || r.Created != 11 || r.Verification != nil || !r.CanApply || len(r.CustomSkills) != 1 {
				t.Fatalf("%+v %v", r, err)
			}
			if _, err := os.Stat(filepath.Join(dir, "specs")); !os.IsNotExist(err) {
				t.Fatalf("dry run wrote files: %v", err)
			}
			r, err = updater.Init(dir, updater.InitOptions{SpecsLang: "pt-br"})
			if err != nil || !r.OK || r.Verification == nil || !r.Verification.Passed || r.Project.SpecsLang != "pt-BR" {
				t.Fatalf("%+v %v", r, err)
			}
			if got, err := updater.Init(dir, updater.InitOptions{}); err != nil || !got.OK || len(got.Applied) != 0 || got.Project.SpecsLang != "pt-BR" {
				t.Fatalf("repeat adoption: %+v %v", got, err)
			}
			r, err = updater.Init(dir, updater.InitOptions{DocsLang: "es"})
			if err != nil || r.Project.DocsLang != "es" || r.Project.SpecsLang != "pt-BR" || r.Unchanged != 11 {
				t.Fatalf("%+v %v", r, err)
			}
			for path, contents := range map[string]string{marker: "existing", "AGENTS.md": "native policy", "docs/index.html": "existing portal", ".agents/skills/team/SKILL.md": "local"} {
				if b, err := os.ReadFile(filepath.Join(dir, path)); err != nil || string(b) != contents {
					t.Fatalf("changed %s: %s %v", path, b, err)
				}
			}
		})
	}
}
func TestInitPreflightAndTeamOwnership(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "specs"), 0o700); err != nil {
		t.Fatal(err)
	}
	for path, contents := range map[string]string{".gitignore": "*\n", "specs/README.md": "preserve"} {
		if err := os.WriteFile(filepath.Join(dir, path), []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	r, err := updater.Init(dir, updater.InitOptions{})
	if err != nil || r.Conflicts != 1 || len(r.Applied) != 0 || r.Verification != nil || r.OK {
		t.Fatalf("%+v %v", r, err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".agents")); !os.IsNotExist(err) {
		t.Fatal("partial writes")
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(dir, ".agents")); err != nil {
		t.Fatal(err)
	}
	if _, err := updater.Init(dir, updater.InitOptions{}); err == nil || !strings.Contains(err.Error(), "symlink") {
		t.Fatalf("symlink: %v", err)
	}
}
