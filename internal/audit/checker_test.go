package audit_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/audit"
	"github.com/opus-domini/faber/internal/updater"
)

func TestCheckUnadoptedRepoPointsHarnessRulesAtInit(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# Existing project\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// `faber update` refuses a repository without .faber.json, so no hint may send users there.
	if _, err := updater.Update(dir, updater.Options{}); err == nil || !strings.Contains(err.Error(), "missing .faber.json") {
		t.Fatalf("expected update to refuse an unadopted repository, got err=%v", err)
	}

	rep, err := audit.Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]audit.Finding{}
	for _, f := range rep.Findings {
		byID[f.ID] = f
		if strings.Contains(f.Hint, "faber update") {
			t.Errorf("finding %s hints `faber update` on an unadopted repository: %q", f.ID, f.Hint)
		}
	}
	for _, id := range []string{"faber-skills", "specs-contract", "faber-manifest"} {
		f, ok := byID[id]
		if !ok {
			t.Fatalf("finding %s not found in %+v", id, rep.Findings)
		}
		if f.Passed || !strings.Contains(f.Hint, "Run `faber init`") {
			t.Errorf("expected %s to fail with the `faber init` hint, got %+v", id, f)
		}
	}
}

// The report is where a person, a script or a skill reads the harness version and the
// content languages, so nobody has to open the manifest for them.
func TestCheckNamesHarnessAndLanguages(t *testing.T) {
	bare, err := audit.Check(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if bare.HarnessVersion != "" || bare.Project != nil {
		t.Fatalf("a directory nobody adopted has no harness to name: %q %+v", bare.HarnessVersion, bare.Project)
	}

	dir := filepath.Join(t.TempDir(), "project")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	put(t, dir, ".gitignore", ".work/\n")
	if _, err := updater.Init(dir, updater.InitOptions{DocsLang: "en", SpecsLang: "pt-BR"}); err != nil {
		t.Fatal(err)
	}
	rep, err := audit.Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	if rep.HarnessVersion != "dev" || rep.Project == nil || rep.Project.DocsLang != "en" || rep.Project.SpecsLang != "pt-BR" {
		t.Fatalf("got harness %q and project %+v, want dev, en and pt-BR", rep.HarnessVersion, rep.Project)
	}

	// A manifest nobody can read names nothing, and its own finding says why.
	put(t, dir, ".faber.json", "{")
	broken, err := audit.Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	if broken.HarnessVersion != "" || broken.Project != nil || findByID(t, broken, "faber-manifest").Passed {
		t.Fatalf("an unreadable manifest must not be quoted: %+v", broken)
	}
}

// A harness older than the binary still passes, because nothing is damaged. Its skills
// may name commands that changed since, so the report says how to catch up.
func TestCheckPointsOutdatedHarnessAtUpdate(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "project")
	if _, err := adopt(t, dir); err != nil {
		t.Fatal(err)
	}
	if f := findByID(t, check(t, dir), "faber-manifest"); !f.Passed || f.Hint != "" {
		t.Fatalf("a current harness needs no next step: %+v", f)
	}

	// An earlier release shipped other text for this file and recorded its hash.
	const earlier = "# specs/\n\nText from an earlier release.\n"
	put(t, dir, "specs/README.md", earlier)
	raw, err := os.ReadFile(filepath.Join(dir, ".faber.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(earlier))
	m["managed_files"].(map[string]any)["specs/README.md"] = "sha256:" + hex.EncodeToString(sum[:])
	updated, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	put(t, dir, ".faber.json", string(updated))

	f := findByID(t, check(t, dir), "faber-manifest")
	if !f.Passed || !strings.Contains(f.Message, "managed files to update: 1") {
		t.Fatalf("an older intact harness passes and counts what changed: %+v", f)
	}
	if f.Hint != "Run `faber update --dry-run` to see what this version changes" {
		t.Fatalf("hint = %q", f.Hint)
	}

	// The same file edited by the team is damage, with the hint that protects the edit.
	put(t, dir, "specs/README.md", earlier+"A local note.\n")
	if f := findByID(t, check(t, dir), "faber-manifest"); f.Passed || !strings.Contains(f.Hint, "Preserve local edits first") {
		t.Fatalf("a local edit must fail with its own hint: %+v", f)
	}
}

func check(t *testing.T, dir string) audit.Report {
	t.Helper()
	rep, err := audit.Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	return rep
}

func TestCheckInvalidPaths(t *testing.T) {
	if _, err := audit.Check(filepath.Join(t.TempDir(), "does-not-exist")); err == nil {
		t.Fatal("expected error for missing directory")
	}

	filePath := filepath.Join(t.TempDir(), "plain-file")
	if err := os.WriteFile(filePath, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := audit.Check(filePath); err == nil {
		t.Fatal("expected error for non-directory path")
	}
}

func TestCheckWorkGitignoredAndSpecsNoBinaries(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "artifacts-guard")
	if _, err := adopt(t, dir); err != nil {
		t.Fatalf("adopt: %v", err)
	}

	clean, err := audit.Check(dir)
	if err != nil || !clean.Passed {
		t.Fatalf("expected clean baseline repo to pass: err=%v rep=%+v", err, clean)
	}
	if len(clean.Findings) != 6 {
		t.Fatalf("expected 6 baseline findings, got %d (%+v)", len(clean.Findings), clean.Findings)
	}

	// 1. Missing .work/ in standard .gitignore fails work-gitignored with hint.
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("/bin/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	missingWork, err := audit.Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	fWork := findByID(t, missingWork, "work-gitignored")
	if fWork.Passed || !strings.Contains(fWork.Hint, ".work/") {
		t.Fatalf("expected work-gitignored failure with hint, got %+v", fWork)
	}

	// 2. Allowlist mode (*) passes work-gitignored, while negating !/.work/ fails it.
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("*\n!/.gitignore\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	allowRep, err := audit.Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !findByID(t, allowRep, "work-gitignored").Passed {
		t.Fatalf("expected allowlist .gitignore to pass work-gitignored, got %+v", allowRep)
	}
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("*\n!/.work/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	negWork, err := audit.Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	if findByID(t, negWork, "work-gitignored").Passed {
		t.Fatalf("expected negated !/.work/ to fail work-gitignored, got %+v", negWork)
	}

	// Restore clean .gitignore for specs-no-binaries checks.
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(".work/\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// 3. Binary media and HTML previews committed inside specs/ (including uppercase extensions) fail specs-no-binaries.
	nestedSpec := filepath.Join(dir, "specs", "2026-12", "06-demo")
	if err := os.MkdirAll(nestedSpec, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nestedSpec, "shot.PNG"), []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nestedSpec, "deck.pdf"), []byte("pdf"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nestedSpec, "mockup.html"), []byte("<html></html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nestedSpec, "page.HTM"), []byte("<html></html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	binRep, err := audit.Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	fBin := findByID(t, binRep, "specs-no-binaries")
	if fBin.Passed || !strings.Contains(fBin.Message, "shot.PNG") || !strings.Contains(fBin.Message, "deck.pdf") || !strings.Contains(fBin.Message, "mockup.html") || !strings.Contains(fBin.Message, "page.HTM") || !strings.Contains(fBin.Hint, "docs/assets/") {
		t.Fatalf("expected specs-no-binaries failure listing binaries and HTML previews, got %+v", fBin)
	}

	// 4. Symlink inside specs/ is rejected.
	for _, fname := range []string{"shot.PNG", "deck.pdf", "mockup.html", "page.HTM"} {
		if err := os.Remove(filepath.Join(nestedSpec, fname)); err != nil {
			t.Fatal(err)
		}
	}
	outside := filepath.Join(t.TempDir(), "outside.md")
	if err := os.WriteFile(outside, []byte("# hi\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(nestedSpec, "link.md")); err != nil {
		t.Fatal(err)
	}
	symRep, err := audit.Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	if findByID(t, symRep, "specs-no-binaries").Passed {
		t.Fatalf("expected symlink under specs/ to fail specs-no-binaries, got %+v", symRep)
	}
}

func TestCheckStructuredSkillsFrontmatterAndExecutableBit(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "structured-skills")
	if _, err := adopt(t, dir); err != nil {
		t.Fatalf("adopt: %v", err)
	}

	lookupFinding := func(t *testing.T, rep audit.Report, id string) audit.Finding {
		t.Helper()
		for _, f := range rep.Findings {
			if f.ID == id {
				return f
			}
		}
		t.Fatalf("finding %s not found in %+v", id, rep.Findings)
		return audit.Finding{}
	}

	t.Run("missing executable bit on managed skill script fails faber-manifest", func(t *testing.T) {
		scriptPath := filepath.Join(dir, ".agents", "skills", "faber-preview", "scripts", "check-preview.sh")
		if err := os.Chmod(scriptPath, 0o644); err != nil {
			t.Fatal(err)
		}
		defer func() { _ = os.Chmod(scriptPath, 0o755) }()

		rep, err := audit.Check(dir)
		if err != nil {
			t.Fatalf("Check: %v", err)
		}
		f := lookupFinding(t, rep, "faber-manifest")
		if f.Passed || !strings.Contains(f.Message, "check-preview.sh") || !strings.Contains(f.Message, "+x") {
			t.Fatalf("expected faber-manifest to fail on missing +x for check-preview.sh, got %+v", f)
		}
	})

	t.Run("missing description in SKILL.md frontmatter fails faber-skills", func(t *testing.T) {
		skillPath := filepath.Join(dir, ".agents", "skills", "faber-challenge", "SKILL.md")
		orig, err := os.ReadFile(skillPath)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = os.WriteFile(skillPath, orig, 0o644) }()

		broken := "---\nname: faber-challenge\n---\n\n# Broken\n"
		if err := os.WriteFile(skillPath, []byte(broken), 0o644); err != nil {
			t.Fatal(err)
		}
		rep, err := audit.Check(dir)
		if err != nil {
			t.Fatalf("Check: %v", err)
		}
		f := lookupFinding(t, rep, "faber-skills")
		if f.Passed || !strings.Contains(f.Message, "faber-challenge") {
			t.Fatalf("expected faber-skills failure on missing description frontmatter, got %+v", f)
		}
	})

	t.Run("claude skills symlinks pass faber-skills and faber-manifest", func(t *testing.T) {
		claudeDir := filepath.Join(t.TempDir(), "claude-linked")
		if _, err := adopt(t, claudeDir); err != nil {
			t.Fatalf("adopt: %v", err)
		}
		// Mirror the relative links used in this checkout.
		skills, err := os.ReadDir(filepath.Join(claudeDir, ".agents", "skills"))
		if err != nil {
			t.Fatal(err)
		}
		linkDir := filepath.Join(claudeDir, ".claude", "skills")
		if err := os.MkdirAll(linkDir, 0o750); err != nil {
			t.Fatal(err)
		}
		for _, skill := range skills {
			if err := os.Symlink(filepath.Join("..", "..", ".agents", "skills", skill.Name()), filepath.Join(linkDir, skill.Name())); err != nil {
				t.Fatal(err)
			}
		}
		rep, err := audit.Check(claudeDir)
		if err != nil {
			t.Fatalf("Check: %v", err)
		}
		if !rep.Passed {
			t.Fatalf("expected audit.Check to pass with .claude/skills symlinks, got %+v", rep.Findings)
		}
	})
}

func TestCheckEphemeralArtifactsInWork(t *testing.T) {
	// The rule list must match exactly what `make clean` removes at the repository root.
	rootArtifacts := []string{"test-results", "coverage.txt", "coverage.out", "cover.out", "coverage.html"}
	const (
		passMsg = "no root test/coverage artifacts found"
		failMsg = "ephemeral test/coverage artifacts at repo root: "
	)

	type entry struct {
		rel string
		dir bool
	}
	type artifactCase struct {
		name     string
		entries  []entry
		wantPass bool
		wantMsg  string
	}
	cases := []artifactCase{
		{
			name:     "empty root passes",
			wantPass: true,
			wantMsg:  passMsg,
		},
		{
			name: "artifacts under .work/tmp/ pass",
			entries: []entry{
				{rel: ".work/tmp/test-results", dir: true},
				{rel: ".work/tmp/coverage.txt"},
				{rel: ".work/tmp/coverage.out"},
				{rel: ".work/tmp/cover.out"},
				{rel: ".work/tmp/coverage.html"},
			},
			wantPass: true,
			wantMsg:  passMsg,
		},
		{
			name: "nested artifacts, near-miss names, and build dirs are not root artifacts",
			entries: []entry{
				{rel: "internal/pkg/coverage.out"},
				{rel: "web/test-results", dir: true},
				{rel: "coverage.txt.parts.abc", dir: true},
				{rel: "coverage.out.bak"},
				{rel: "Coverage.out"},
				{rel: "bin", dir: true},
				{rel: "dist", dir: true},
			},
			wantPass: true,
			wantMsg:  passMsg,
		},
		{
			name:    "multiple root artifacts are reported sorted",
			entries: []entry{{rel: "test-results", dir: true}, {rel: "coverage.out"}, {rel: "cover.out"}},
			wantMsg: failMsg + "cover.out, coverage.out, test-results/",
		},
	}
	for _, name := range rootArtifacts {
		cases = append(cases,
			artifactCase{name: "root file " + name + " fails", entries: []entry{{rel: name}}, wantMsg: failMsg + name},
			artifactCase{name: "root dir " + name + " fails", entries: []entry{{rel: name, dir: true}}, wantMsg: failMsg + name + "/"},
		)
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			for _, e := range tc.entries {
				p := filepath.Join(dir, filepath.FromSlash(e.rel))
				if e.dir {
					if err := os.MkdirAll(p, 0o750); err != nil {
						t.Fatal(err)
					}
					continue
				}
				if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, []byte("mode: atomic\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			rep, err := audit.Check(dir)
			if err != nil {
				t.Fatalf("Check: %v", err)
			}
			f := findByID(t, rep, "ephemeral-artifacts-in-work")
			if f.Category != "harness" {
				t.Errorf("category = %q, want harness", f.Category)
			}
			if f.Passed != tc.wantPass {
				t.Fatalf("ephemeral-artifacts-in-work passed=%v, want %v (finding=%+v)", f.Passed, tc.wantPass, f)
			}
			if f.Message != tc.wantMsg {
				t.Errorf("message = %q, want %q", f.Message, tc.wantMsg)
			}
			if tc.wantPass {
				if f.Hint != "" {
					t.Errorf("passing finding carries hint %q", f.Hint)
				}
				return
			}
			if !strings.Contains(f.Hint, "Remove") || !strings.Contains(f.Hint, ".work/tmp/") {
				t.Errorf("failure hint %q must instruct removing root files and writing under .work/tmp/", f.Hint)
			}
		})
	}

	t.Run("Assess reports root artifacts before adoption", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "coverage.out"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		root, err := os.OpenRoot(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = root.Close() }()
		residual := audit.Assess(root)
		f := findByID(t, residual, "ephemeral-artifacts-in-work")
		if f.Passed || !strings.Contains(f.Message, "coverage.out") {
			t.Fatalf("expected Assess to fail ephemeral-artifacts-in-work on coverage.out, got %+v", f)
		}
		if !strings.Contains(f.Hint, "Remove") || !strings.Contains(f.Hint, ".work/tmp/") {
			t.Fatalf("hint %q must guide removal without assuming the project has a clean target", f.Hint)
		}
	})
}

func adopt(t *testing.T, dir string) (updater.Report, error) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(".work/\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return updater.Init(dir, updater.InitOptions{})
}

func findByID(t *testing.T, rep audit.Report, id string) audit.Finding {
	t.Helper()
	for _, f := range rep.Findings {
		if f.ID == id {
			return f
		}
	}
	t.Fatalf("finding %s not found in %+v", id, rep.Findings)
	return audit.Finding{}
}

func gitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	git(t, dir, "init", "-q")
	return dir
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = dir
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_CONFIG_NOSYSTEM=1"}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
}

func put(t *testing.T, dir, name, content string) {
	t.Helper()
	full := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestIgnoredRootArtifacts(t *testing.T) {
	const rule = "ephemeral-artifacts-in-work"
	check := func(t *testing.T, dir string) audit.Finding {
		t.Helper()
		rep, err := audit.Check(dir)
		if err != nil {
			t.Fatal(err)
		}
		return findByID(t, rep, rule)
	}

	t.Run("ignored by Git", func(t *testing.T) {
		dir := gitRepo(t)
		put(t, dir, ".gitignore", "coverage.out\n/test-results/\n")
		put(t, dir, "coverage.out", "mode: atomic\n")
		put(t, dir, "test-results/junit.xml", "<testsuite/>")
		f := check(t, dir)
		if !f.Passed || f.Message != "Git ignores the root test/coverage artifacts: coverage.out, test-results/" {
			t.Fatalf("ignored artifacts failed the rule: %+v", f)
		}
		r, err := updater.Init(dir, updater.InitOptions{})
		if err != nil || !r.OK {
			t.Fatalf("ignored artifacts blocked adoption: %+v %v", r, err)
		}
	})
	t.Run("untracked and not ignored", func(t *testing.T) {
		dir := gitRepo(t)
		put(t, dir, ".gitignore", "coverage.out\n")
		put(t, dir, "coverage.out", "mode: atomic\n")
		put(t, dir, "coverage.html", "<html>")
		f := check(t, dir)
		if f.Passed || f.Message != "ephemeral test/coverage artifacts at repo root: coverage.html" {
			t.Fatalf("expected only the visible artifact to fail: %+v", f)
		}
		r, err := updater.Init(dir, updater.InitOptions{})
		if err != nil || r.OK || len(r.Blockers) != 1 || !strings.Contains(r.Blockers[0], "coverage.html") || strings.Contains(r.Blockers[0], "coverage.out") {
			t.Fatalf("expected adoption to stop on coverage.html only: %+v %v", r, err)
		}
	})
	t.Run("tracked despite an ignore rule", func(t *testing.T) {
		dir := gitRepo(t)
		put(t, dir, "coverage.out", "mode: atomic\n")
		put(t, dir, "test-results/junit.xml", "<testsuite/>")
		git(t, dir, "add", "--", "coverage.out", "test-results/junit.xml")
		put(t, dir, ".gitignore", "coverage.out\n/test-results/\n")
		f := check(t, dir)
		if f.Passed || f.Message != "ephemeral test/coverage artifacts at repo root: coverage.out, test-results/" {
			t.Fatalf("tracked artifacts must fail: %+v", f)
		}
	})
	t.Run("outside Git an ignore file changes nothing", func(t *testing.T) {
		dir := t.TempDir()
		put(t, dir, ".gitignore", "coverage.out\n")
		put(t, dir, "coverage.out", "mode: atomic\n")
		f := check(t, dir)
		if f.Passed || f.Message != "ephemeral test/coverage artifacts at repo root: coverage.out" {
			t.Fatalf("expected the rule to fail outside Git: %+v", f)
		}
	})
	t.Run("project below the checkout root", func(t *testing.T) {
		top := gitRepo(t)
		put(t, top, ".gitignore", "coverage.out\n")
		put(t, top, "service/coverage.out", "mode: atomic\n")
		put(t, top, "service/cover.out", "mode: atomic\n")
		f := check(t, filepath.Join(top, "service"))
		if f.Passed || f.Message != "ephemeral test/coverage artifacts at repo root: cover.out" {
			t.Fatalf("expected the parent rule to cover coverage.out only: %+v", f)
		}
	})
}

func TestSpecsRejectBinaryContent(t *testing.T) {
	const base = "specs/2026-12/06-demo/"
	binary := map[string]string{
		"dump.bin":     "\x7fELF\x02\x01\x01\x00",
		"archive.zip":  "PK\x03\x04\x14\x00\x00\x00",
		"clip.mov":     "\x00\x00\x00\x14ftypqt  ",
		"photo.avif":   "\x00\x00\x00\x1cftypavif",
		"latin1.md":    "# Decis\xe3o\n",
		"utf16.md":     "\xff\xfe#\x00 \x00T\x00",
		"late-nul.txt": strings.Repeat("a", 5000) + "\x00",
		"notes":        "plain name\x00binary content",
	}
	text := map[string]string{
		"spec.md":       "# Especificação — ação\n\n```mermaid\nflowchart LR\n  A --> B\n```\n",
		"data.csv":      "id,name\n1,Zoë\n",
		"diagram.svg":   "<svg xmlns=\"http://www.w3.org/2000/svg\"/>\n",
		"empty.md":      "",
		"emoji.md":      "Done ✅\n",
		"boundary.md":   strings.Repeat("a", 8191) + "é" + strings.Repeat("b", 100),
		"boundary-2.md": strings.Repeat("a", 8190) + "✅" + strings.Repeat("b", 100),
		"long.md":       strings.Repeat("é", 20000),
	}
	check := func(t *testing.T, dir string) audit.Finding {
		t.Helper()
		rep, err := audit.Check(dir)
		if err != nil {
			t.Fatal(err)
		}
		return findByID(t, rep, "specs-no-binaries")
	}

	dir := t.TempDir()
	for name, content := range text {
		put(t, dir, base+name, content)
	}
	if f := check(t, dir); !f.Passed || f.Message != "no binary files or HTML previews under specs/" {
		t.Fatalf("text records failed the rule: %+v", f)
	}
	for name, content := range binary {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			for other, body := range text {
				put(t, dir, base+other, body)
			}
			put(t, dir, base+name, content)
			f := check(t, dir)
			if f.Passed || f.Message != "binary files or HTML previews under specs/: "+base+name || !strings.Contains(f.Hint, "docs/assets/") {
				t.Fatalf("expected only %s to fail: %+v", name, f)
			}
			r, err := updater.Init(dir, updater.InitOptions{})
			if err != nil || r.OK || len(r.Blockers) != 1 || !strings.Contains(r.Blockers[0], base+name) {
				t.Fatalf("binary content did not stop adoption: %+v %v", r, err)
			}
		})
	}
}

func TestFindingMessagesNameTheProblem(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "project")
	if _, err := adopt(t, dir); err != nil {
		t.Fatal(err)
	}
	messages := func(t *testing.T) map[string]audit.Finding {
		t.Helper()
		rep, err := audit.Check(dir)
		if err != nil {
			t.Fatal(err)
		}
		byID := map[string]audit.Finding{}
		for _, f := range rep.Findings {
			byID[f.ID] = f
			for _, raw := range []string{"lstat", "openat", "statat", "no such file or directory", "syscall"} {
				if strings.Contains(f.Message, raw) {
					t.Errorf("%s: system call text in %q", f.ID, f.Message)
				}
			}
			if strings.HasSuffix(f.Message, ".") {
				t.Errorf("%s: message ends with a period: %q", f.ID, f.Message)
			}
		}
		return byID
	}

	clean := messages(t)
	for id, want := range map[string]string{
		"work-gitignored":             "root .gitignore protects .work/ (structural check outside Git)",
		"ephemeral-artifacts-in-work": "no root test/coverage artifacts found",
		"specs-no-binaries":           "no binary files or HTML previews under specs/",
		"faber-skills":                "all 8 canonical faber-* skills valid",
		"specs-contract":              "found specs/README.md",
	} {
		if f := clean[id]; !f.Passed || f.Message != want {
			t.Errorf("%s: got %+v, want %q", id, f, want)
		}
	}

	// Each damage below is reported in Faber's own words, never the operating system's.
	if err := os.RemoveAll(filepath.Join(dir, "specs")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, ".agents", "skills", "faber-plan", "SKILL.md")); err != nil {
		t.Fatal(err)
	}
	put(t, dir, ".agents/skills/faber-docs/SKILL.md", "no frontmatter\n")
	missing := messages(t)
	for id, want := range map[string]string{
		"specs-contract":    "missing specs/README.md",
		"specs-no-binaries": "no binary files or HTML previews under specs/",
		"faber-skills":      "missing or invalid skills: faber-docs (invalid frontmatter), faber-plan (missing)",
	} {
		if f := missing[id]; f.Message != want || f.Passed != (id == "specs-no-binaries") {
			t.Errorf("%s: got %+v, want %q", id, f, want)
		}
	}
	if f := missing["faber-manifest"]; f.Passed || !strings.HasPrefix(f.Message, "managed files differ from the recorded baseline: ") {
		t.Errorf("faber-manifest: %+v", f)
	}

	// A file where a directory belongs is named for what it is.
	put(t, dir, "specs", "not a directory\n")
	blocked := messages(t)
	if f := blocked["specs-contract"]; f.Passed || f.Message != "cannot use specs/README.md: expected directory at specs" {
		t.Errorf("specs-contract: %+v", f)
	}
	if f := blocked["specs-no-binaries"]; f.Passed || f.Message != "specs/ must be a real directory (not a symlink or file)" {
		t.Errorf("specs-no-binaries: %+v", f)
	}
	if err := os.RemoveAll(filepath.Join(dir, ".agents")); err != nil {
		t.Fatal(err)
	}
	if f := messages(t)["faber-skills"]; f.Passed || f.Message != "no canonical skills installed" {
		t.Errorf("faber-skills: %+v", f)
	}
}
