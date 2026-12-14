package audit_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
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

// The fix for an unprotected workspace depends on what the repository is. Adoption protects
// it where nobody adopted yet. An adopted project gets the rule back from work prepare,
// because init runs once.
func TestUnprotectedWorkspaceNamesTheCommandThatFixesIt(t *testing.T) {
	bare := findByID(t, check(t, t.TempDir()), "work-gitignored")
	if bare.Passed || bare.Hint != "Run `faber init` to adopt this repository and create .faber.json" {
		t.Fatalf("an unadopted repository is protected by adopting it: %+v", bare)
	}

	dir := filepath.Join(t.TempDir(), "project")
	if _, err := adopt(t, dir); err != nil {
		t.Fatal(err)
	}
	if f := findByID(t, check(t, dir), "work-gitignored"); !f.Passed || f.Hint != "" {
		t.Fatalf("a fresh adoption protects the workspace: %+v", f)
	}
	put(t, dir, ".gitignore", "node_modules/\n")
	lost := findByID(t, check(t, dir), "work-gitignored")
	if lost.Passed || lost.Hint != "Run `faber work prepare` to protect .work/ before storing local material" {
		t.Fatalf("an adopted project that lost the rule is sent to work prepare: %+v", lost)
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

// recordManagedFiles edits the baseline of an adopted project, as a different release
// of Faber would have written it.
func recordManagedFiles(t *testing.T, dir string, edit func(files map[string]any)) {
	t.Helper()
	editManifest(t, dir, func(m map[string]any) { edit(m["managed_files"].(map[string]any)) })
}

// writtenBy stamps the manifest with the release that wrote it. A test adopts with a
// dev build, and what a release accepts depends on which one the manifest names.
func writtenBy(t *testing.T, dir, version string) {
	t.Helper()
	editManifest(t, dir, func(m map[string]any) { m["faber_version"] = version })
}

func editManifest(t *testing.T, dir string, edit func(m map[string]any)) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, ".faber.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	edit(m)
	updated, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	put(t, dir, ".faber.json", string(updated))
}

// checkAs audits as a released binary would.
func checkAs(t *testing.T, dir, version string) audit.Report {
	t.Helper()
	rep, err := audit.CheckAs(dir, version)
	if err != nil {
		t.Fatal(err)
	}
	return rep
}

func digestOf(content string) string {
	sum := sha256.Sum256([]byte(content))
	return "sha256:" + hex.EncodeToString(sum[:])
}

// A release can add a skill and retire another. A project still on the earlier release
// is intact: it has what that release installed. Upgrading the binary must not turn its
// check red before anyone runs faber update.
func TestCheckAcceptsAHarnessFromAnEarlierRelease(t *testing.T) {
	const (
		added   = ".agents/skills/faber-plan/SKILL.md"
		retired = ".agents/skills/faber-retired/SKILL.md"
		earlier = "---\nname: faber-retired\ndescription: Shipped by an earlier release.\n---\n"
	)
	dir := filepath.Join(t.TempDir(), "project")
	if _, err := adopt(t, dir); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(dir, ".agents", "skills", "faber-plan")); err != nil {
		t.Fatal(err)
	}
	put(t, dir, retired, earlier)
	recordManagedFiles(t, dir, func(files map[string]any) {
		delete(files, added)
		files[retired] = digestOf(earlier)
	})
	writtenBy(t, dir, "0.1.0")
	check := func(t *testing.T, dir string) audit.Report { return checkAs(t, dir, "0.2.0") }

	rep := check(t, dir)
	if !rep.Passed {
		t.Fatalf("an intact earlier harness must pass: %+v", rep.Findings)
	}
	if f := findByID(t, rep, "faber-skills"); !strings.Contains(f.Message, "all 7 canonical") {
		t.Fatalf("skills: %+v", f)
	}
	f := findByID(t, rep, "faber-manifest")
	if !strings.Contains(f.Message, "managed files to update: 2") || f.Hint != "Run `faber update --dry-run` to see what this version changes" {
		t.Fatalf("manifest: %+v", f)
	}

	// What the earlier release installed is still held to its baseline.
	put(t, dir, retired, earlier+"A local note.\n")
	if f := findByID(t, check(t, dir), "faber-manifest"); f.Passed || !strings.Contains(f.Message, retired) || !strings.Contains(f.Hint, "Preserve local edits first") {
		t.Fatalf("an edited retired file must fail with the hint that protects the edit: %+v", f)
	}
	put(t, dir, retired, earlier)

	// A skill the baseline records is missing when it is gone, whatever the release.
	if err := os.RemoveAll(filepath.Join(dir, ".agents", "skills", "faber-review")); err != nil {
		t.Fatal(err)
	}
	rep = check(t, dir)
	if f := findByID(t, rep, "faber-skills"); f.Passed || !strings.Contains(f.Message, "faber-review (missing)") || strings.Contains(f.Message, "faber-plan") {
		t.Fatalf("skills: %+v", f)
	}
	if f := findByID(t, rep, "faber-manifest"); f.Passed || !strings.Contains(f.Message, "missing on disk") {
		t.Fatalf("manifest: %+v", f)
	}
}

// An earlier release explains a manifest that lacks what the binary ships. The same
// release explains nothing: there, a skill deleted together with its entry, an edit
// recorded as the baseline and an entry nobody shipped are all damage. The version in
// the manifest is the only thing that tells the two apart.
func TestCheckHoldsAReleaseToItsOwnManifest(t *testing.T) {
	const (
		review  = ".agents/skills/faber-review/SKILL.md"
		retired = ".agents/skills/faber-retired/SKILL.md"
		skill   = "---\nname: faber-retired\ndescription: Shipped by no release.\n---\n"
		mine    = "0.2.0"
		later   = "0.3.0"
	)
	intact := func(t *testing.T) string {
		t.Helper()
		dir := filepath.Join(t.TempDir(), "project")
		if _, err := adopt(t, dir); err != nil {
			t.Fatal(err)
		}
		writtenBy(t, dir, mine)
		if rep := checkAs(t, dir, mine); !rep.Passed {
			t.Fatalf("an intact harness passes its own release: %+v", rep.Findings)
		}
		f := findByID(t, checkAs(t, dir, mine), "faber-manifest")
		if !strings.Contains(f.Message, "(faber 0.2.0, 11 managed files verified)") || f.Hint != "" {
			t.Fatalf("manifest: %+v", f)
		}
		return dir
	}
	refused := func(t *testing.T, dir string, paths ...string) {
		t.Helper()
		rep := checkAs(t, dir, mine)
		f := findByID(t, rep, "faber-manifest")
		want := ".faber.json no longer records what faber 0.2.0 installed: " + strings.Join(paths, ", ")
		if rep.Passed || f.Passed || f.Message != want || !strings.Contains(f.Hint, "faber update --dry-run") {
			t.Fatalf("the same release must refuse it: %+v", f)
		}
	}

	t.Run("a skill deleted with its entry", func(t *testing.T) {
		dir := intact(t)
		if err := os.RemoveAll(filepath.Join(dir, ".agents", "skills", "faber-review")); err != nil {
			t.Fatal(err)
		}
		recordManagedFiles(t, dir, func(files map[string]any) { delete(files, review) })
		refused(t, dir, review)
		if f := findByID(t, checkAs(t, dir, mine), "faber-skills"); f.Passed || !strings.Contains(f.Message, "faber-review (missing)") {
			t.Fatalf("skills: %+v", f)
		}
		// A later release reads the very same files as an earlier, intact harness.
		rep := checkAs(t, dir, later)
		if f := findByID(t, rep, "faber-manifest"); !rep.Passed || !strings.Contains(f.Message, "managed files to update: 1") {
			t.Fatalf("a later release: %+v", rep.Findings)
		}
		// A dev build can only preview, and counts what it really verified.
		rep = checkAs(t, dir, "dev")
		if f := findByID(t, rep, "faber-manifest"); !rep.Passed || !strings.Contains(f.Message, "(faber 0.2.0, 10 managed files verified, 1 differ from this dev build") {
			t.Fatalf("a dev build: %+v", rep.Findings)
		}
		// A build from the tag and a published binary spell one release in two ways.
		for _, spelling := range []string{"v0.2.0", "0.2.0+local"} {
			if rep := checkAs(t, dir, spelling); rep.Passed {
				t.Fatalf("%s is the release that wrote the manifest: %+v", spelling, rep.Findings)
			}
		}
	})
	t.Run("an edited skill whose entry was dropped", func(t *testing.T) {
		dir := intact(t)
		put(t, dir, review, "---\nname: faber-review\ndescription: Edited by the team.\n---\n")
		recordManagedFiles(t, dir, func(files map[string]any) { delete(files, review) })
		refused(t, dir, review)
	})
	t.Run("an edit recorded as the baseline", func(t *testing.T) {
		dir := intact(t)
		const edited = "---\nname: faber-review\ndescription: Edited by the team.\n---\n"
		put(t, dir, review, edited)
		recordManagedFiles(t, dir, func(files map[string]any) { files[review] = digestOf(edited) })
		refused(t, dir, review)
	})
	t.Run("an entry no release shipped", func(t *testing.T) {
		dir := intact(t)
		put(t, dir, retired, skill)
		recordManagedFiles(t, dir, func(files map[string]any) { files[retired] = digestOf(skill) })
		refused(t, dir, retired)
	})
	t.Run("no skill at all", func(t *testing.T) {
		dir := intact(t)
		if err := os.RemoveAll(filepath.Join(dir, ".agents")); err != nil {
			t.Fatal(err)
		}
		recordManagedFiles(t, dir, func(files map[string]any) {
			for name := range files {
				if name != "specs/README.md" {
					delete(files, name)
				}
			}
		})
		if rep := checkAs(t, dir, mine); rep.Passed {
			t.Fatalf("its own release: %+v", rep.Findings)
		}
		// No release ever installed a harness without skills, whatever the manifest says.
		rep := checkAs(t, dir, later)
		if f := findByID(t, rep, "faber-skills"); rep.Passed || f.Passed || f.Message != "no canonical skills installed" {
			t.Fatalf("a later release: %+v", rep.Findings)
		}
	})
}

// A project that handed its portal to Faber is held to the portal files as it is to the
// skills. One that did not is never asked for a portal, whatever it keeps under docs/.
func TestCheckHoldsThePortalToItsBaseline(t *testing.T) {
	const (
		theme   = "docs/assets/faber/theme.css"
		sidebar = "docs/assets/faber/sidebar.js"
		mine    = "0.3.0"
	)
	manifestOf := func(t *testing.T, dir, version string) audit.Finding {
		t.Helper()
		return findByID(t, checkAs(t, dir, version), "faber-manifest")
	}
	dir := filepath.Join(t.TempDir(), "project")
	if _, err := adopt(t, dir); err != nil {
		t.Fatal(err)
	}
	// Without a recorded portal the check counts the harness alone, even beside a site.
	put(t, dir, "docs/index.html", "the team's own site\n")
	put(t, dir, theme, "the team's own theme\n")
	if f := manifestOf(t, dir, "dev"); !f.Passed || !strings.Contains(f.Message, "11 managed files verified") {
		t.Fatalf("no portal recorded: %+v", f)
	}
	if err := os.RemoveAll(filepath.Join(dir, "docs")); err != nil {
		t.Fatal(err)
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	recorded, err := updater.RecordPortal(root, false)
	if err != nil || len(recorded.Recorded) == 0 {
		t.Fatalf("record the portal: %+v %v", recorded, err)
	}
	shipped, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(theme)))
	if err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintf("%d managed files verified", 11+len(recorded.Recorded))
	if f := manifestOf(t, dir, "dev"); !f.Passed || !strings.Contains(f.Message, want) {
		t.Fatalf("recorded portal, want %q: %+v", want, f)
	}

	// One appended byte is an edit, and the finding names the file.
	put(t, dir, theme, string(shipped)+"\n")
	if f := manifestOf(t, dir, "dev"); f.Passed || f.Message != "managed files differ from the recorded baseline: "+theme {
		t.Fatalf("edited portal file: %+v", f)
	}
	put(t, dir, theme, string(shipped))
	if err := os.Remove(filepath.Join(dir, filepath.FromSlash(sidebar))); err != nil {
		t.Fatal(err)
	}
	if f := manifestOf(t, dir, "dev"); f.Passed || f.Message != "managed files missing on disk: "+sidebar {
		t.Fatalf("deleted portal file: %+v", f)
	}

	// The release that wrote the manifest must find every portal file recorded: a file
	// deleted together with its entry is still missing.
	writtenBy(t, dir, mine)
	recordManagedFiles(t, dir, func(files map[string]any) { delete(files, sidebar) })
	if f := manifestOf(t, dir, mine); f.Passed || f.Message != ".faber.json no longer records what faber 0.3.0 installed: "+sidebar {
		t.Fatalf("a portal file dropped from the manifest: %+v", f)
	}
	// With no portal entry left the portal is the team's again, edits and all.
	recordManagedFiles(t, dir, func(files map[string]any) {
		for name := range files {
			if strings.HasPrefix(name, "docs/") {
				delete(files, name)
			}
		}
	})
	put(t, dir, theme, "the team's own theme\n")
	if f := manifestOf(t, dir, mine); !f.Passed || !strings.Contains(f.Message, "11 managed files verified") {
		t.Fatalf("a portal nobody records: %+v", f)
	}
}

// The manifest may only claim the files Faber installs. An entry for a file of the
// project is refused as a whole, so no command acts on it.
func TestCheckRefusesAManifestThatClaimsProjectFiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "project")
	if _, err := adopt(t, dir); err != nil {
		t.Fatal(err)
	}
	put(t, dir, "src/main.go", "package main\n")
	recordManagedFiles(t, dir, func(files map[string]any) { files["src/main.go"] = digestOf("package main\n") })
	f := findByID(t, check(t, dir), "faber-manifest")
	if f.Passed || !strings.Contains(f.Message, `"src/main.go" is outside the files Faber installs`) || !strings.Contains(f.Hint, "restore a known good .faber.json") {
		t.Fatalf("manifest: %+v", f)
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
		"requirements.md": "# Requisitos — ação\n\n```mermaid\nflowchart LR\n  A --> B\n```\n",
		"data.csv":        "id,name\n1,Zoë\n",
		"diagram.svg":     "<svg xmlns=\"http://www.w3.org/2000/svg\"/>\n",
		"empty.md":        "",
		"emoji.md":        "Done ✅\n",
		"boundary.md":     strings.Repeat("a", 8191) + "é" + strings.Repeat("b", 100),
		"boundary-2.md":   strings.Repeat("a", 8190) + "✅" + strings.Repeat("b", 100),
		"long.md":         strings.Repeat("é", 20000),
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
