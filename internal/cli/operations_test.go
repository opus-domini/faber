package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/internal/templates"
	"github.com/opus-domini/faber/pkg/faber"
)

func putFile(t *testing.T, name, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func assertFile(t *testing.T, name, want string) {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil || string(b) != want {
		t.Fatalf("%s = %s, want %s, err %v", name, b, want, err)
	}
}

func assertMissing(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("expected no %s, got %v", path, err)
	}
}

func TestSpecFlow(t *testing.T) {
	t.Chdir(t.TempDir())
	const slug = "expire-stale-reservations"
	const id = "2026-01/24-" + slug
	const dir = "specs/" + id
	cliResult(t, 1, "spec", "new", slug, "-C", ".", "--json")
	cliResult(t, 0, "init", "--specs-lang", "pt-BR")
	cliResult(t, 64, "spec", "new", "--json")
	cliResult(t, 64, "spec", "new", "unsafe-../-folder", "--json")
	cliResult(t, 64, "spec", "new", slug, "--date", "2025-02-29")
	if out := cliResult(t, 0, "spec", "new", slug, "--dry-run"); !strings.Contains(out, time.Now().Format("2006-01/02-")+slug) {
		t.Fatal(out)
	}
	cliResult(t, 0, "spec", "new", slug, "--date", "2026-01-24", "--dry-run", "--json")
	assertMissing(t, dir)
	cliResult(t, 0, "spec", "new", slug, "--date", "2026-01-24", "--compact")
	if out := cliResult(t, 0, "requirements", "list"); out != id+"\n" {
		t.Fatal(out)
	}
	if out := cliResult(t, 0, "requirements", "show", slug); strings.Count(out, "\n## ") != 4 || !strings.Contains(out, "<!-- faber:requirements v7 pt-BR -->") {
		t.Fatal(out)
	}
	putFile(t, dir+"/requirements.md", "my approved scope")
	// A spec is created once: the same day, or no day at all, finds the one that exists.
	cliResult(t, 1, "spec", "new", slug, "--date", "2026-01-24")
	cliResult(t, 1, "spec", "new", slug)
	cliResult(t, 0, "spec", "new", slug, "--date", "2026-01-25", "--json")
	cliResult(t, 0, "requirements", "list", "--json")
	cliResult(t, 1, "requirements", "show", slug, "--json")
	cliResult(t, 64, "requirements", "show", "../../.faber.json", "--json")
	if out := cliResult(t, 0, "requirements", "show", id, "--json"); !strings.Contains(out, "my approved scope") {
		t.Fatal(out)
	}
	assertFile(t, dir+"/requirements.md", "my approved scope")
}

func TestOptionalPortal(t *testing.T) {
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init", "--docs-lang", "pt-BR")
	// Without a portal every docs and adr command names the missing piece and the way out.
	for _, args := range [][]string{{"docs", "check"}, {"adr", "list"}, {"adr", "new", "adopt-fake-clock"}, {"adr", "show", "0001"}} {
		out := cliResult(t, 1, append(args, "--json")...)
		if !strings.Contains(out, `"message": "no documentation portal: docs/`) || !strings.Contains(out, "\"hint\": \"Run `faber docs init` to create the documentation portal\"") {
			t.Fatal(out)
		}
	}
	if out := cliResult(t, 0, "docs", "init", "--dry-run", "--json"); !strings.Contains(out, `"unlinked": []`) {
		t.Fatal(out)
	}
	if out := cliResult(t, 0, "docs", "init", "--dry-run"); !strings.HasPrefix(out, "Faber docs init · ") || !strings.Contains(out, "\n  Would create  docs/_sidebar.md\n") || !strings.HasSuffix(out, "\nDry run. No files written.\n") {
		t.Fatal(out)
	}
	assertMissing(t, "docs")
	cliResult(t, 0, "docs", "init")
	cliResult(t, 0, "docs", "check")
	page, err := os.ReadFile("docs/index.html")
	if err != nil || !strings.Contains(string(page), `<html lang="pt-BR">`) || !strings.Contains(string(page), "Documentação de ") || strings.Contains(string(page), "[[") {
		t.Fatalf("site language: %v", err)
	}
	putFile(t, "docs/README.md", "team")
	if out := cliResult(t, 0, "docs", "init", "--json"); !strings.Contains(out, `"files": []`) {
		t.Fatal(out)
	}
	assertFile(t, "docs/README.md", "team")
	putFile(t, "docs/_sidebar.md", "- [Broken](/lost.md)")
	if out := cliResult(t, 1, "docs", "check", "--json"); !strings.Contains(out, "lost.md") || !strings.Contains(out, "is orphaned") {
		t.Fatal(out)
	}
	cliResult(t, 64, "docs", "serve", "--port", "65536")
}

// A site Faber did not write stays as it is: docs init refuses it before any write and
// names the way to hand it over. The steps it names then work.
func TestExistingSite(t *testing.T) {
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init")
	recorded := readFile(t, ".faber.json")
	putFile(t, "docs/index.html", "custom site")
	for _, args := range [][]string{{"docs", "init"}, {"docs", "init", "--dry-run"}} {
		told := cliError(t, args...)
		if !strings.Contains(told, "Error: docs/index.html is not the file faber docs init creates, and .faber.json records no portal\n") ||
			!strings.Contains(told, "Hint: To hand the site to Faber, rename docs/index.html, run `faber docs init` again and move your title, logo and links into the new file\n") {
			t.Fatalf("%v: %s", args, told)
		}
		assertMissing(t, "docs/assets")
		assertFile(t, "docs/index.html", "custom site")
		assertFile(t, ".faber.json", recorded)
	}
	cliResult(t, 1, "docs", "init", "--json")

	// A file inside Faber's directory that Faber did not install is never taken over.
	if err := os.Remove("docs/index.html"); err != nil {
		t.Fatal(err)
	}
	putFile(t, "docs/assets/faber/theme.css", "the team's theme")
	for _, args := range [][]string{{"docs", "init"}, {"docs", "init", "--dry-run"}} {
		told := cliError(t, args...)
		if !strings.Contains(told, "Error: docs/assets/faber/ holds files that differ from the ones Faber ships, and .faber.json does not record them: docs/assets/faber/theme.css\n") ||
			!strings.Contains(told, "Hint: Move the named files out of that directory, which belongs to Faber, then run `faber docs init` again\n") {
			t.Fatalf("%v: %s", args, told)
		}
		assertMissing(t, "docs/index.html")
		assertMissing(t, "docs/assets/faber/portal.js")
		assertFile(t, "docs/assets/faber/theme.css", "the team's theme")
		assertFile(t, ".faber.json", recorded)
	}

	// Following both hints hands the site over, around the Markdown the team already has.
	if err := os.Rename("docs/assets/faber/theme.css", "docs/assets/theme.css"); err != nil {
		t.Fatal(err)
	}
	putFile(t, "docs/_sidebar.md", "- [Intro](/intro.md)")
	putFile(t, "docs/intro.md", "intro")
	cliResult(t, 0, "docs", "init")
	assertMissing(t, "docs/internals")
	assertFile(t, "docs/assets/theme.css", "the team's theme")
	if !strings.Contains(readFile(t, ".faber.json"), `"docs/assets/faber/theme.css"`) {
		t.Fatal("the portal was not recorded")
	}
	cliResult(t, 0, "check")
	assertFile(t, "docs/_sidebar.md", "- [Intro](/intro.md)")
	cliResult(t, 0, "docs", "check", "--json")
	// A page the sidebar does not link never fails docs init. A dry run and a
	// real run list it the same way, and docs check still fails on it.
	putFile(t, "docs/guides/setup.md", "setup")
	project, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if project, err = filepath.EvalSymlinks(project); err != nil {
		t.Fatal(err)
	}
	const hint = "Hint: Link the pages marked Not linked in docs/_sidebar.md, then run `faber docs check`\n"
	listing := "Faber docs init · " + project + "\n  Not linked  docs/guides/setup.md\n"
	if out := cliResult(t, 0, "docs", "init", "--dry-run"); out != listing+"Dry run. Nothing to create.\n"+hint {
		t.Fatal(out)
	}
	// The run does not claim a verified navigation while a page is still unlinked.
	if out := cliResult(t, 0, "docs", "init"); out != listing+"Nothing to create.\n"+hint {
		t.Fatal(out)
	}
	if out := cliResult(t, 0, "docs", "init", "--json"); !strings.Contains(out, "\"unlinked\": [\n    \"docs/guides/setup.md\"\n  ]") {
		t.Fatal(out)
	}
	cliResult(t, 1, "docs", "check")
	putFile(t, "docs/_sidebar.md", "- [Intro](/intro.md)\n- [Setup](/guides/setup.md)")
	if out := cliResult(t, 0, "docs", "init"); out != "Faber docs init · "+project+"\nNothing to create. Navigation verified.\n" {
		t.Fatal(out)
	}
	cliResult(t, 0, "docs", "check")
}

func readFile(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// siteOutcome is what docs init reports with --json.
type siteOutcome struct {
	Files, Recorded, Unlinked []string
}

func docsInit(t *testing.T, args ...string) siteOutcome {
	t.Helper()
	var outcome siteOutcome
	if err := json.Unmarshal([]byte(cliResult(t, 0, append([]string{"docs", "init", "--json"}, args...)...)), &outcome); err != nil {
		t.Fatal(err)
	}
	return outcome
}

// managedFiles returns the digests the manifest of the working directory records.
func managedFiles(t *testing.T) map[string]string {
	t.Helper()
	var m struct {
		ManagedFiles map[string]string `json:"managed_files"`
	}
	if err := json.Unmarshal([]byte(readFile(t, ".faber.json")), &m); err != nil {
		t.Fatal(err)
	}
	return m.ManagedFiles
}

// siteFiles returns the bytes of every file below docs/, keyed by slash path.
func siteFiles(t *testing.T) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir("docs", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		files[filepath.ToSlash(name)] = readFile(t, name)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// docs init creates the portal in two parts and records only Faber's: every portal file
// with its digest, and no file of the team.
func TestDocsInitRecordsThePortal(t *testing.T) {
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init")
	adopted := readFile(t, ".faber.json")
	if out := cliResult(t, 0, "check"); !strings.Contains(out, "10 managed files verified") {
		t.Fatal(out)
	}
	shipped, err := templates.PortalFiles()
	if err != nil || len(shipped) < 2 {
		t.Fatalf("portal files: %d %v", len(shipped), err)
	}
	// A portal file that is already there with the shipped bytes is recorded, not created.
	present := shipped[0]
	putFile(t, present.Path, string(present.Content))

	preview := docsInit(t, "--dry-run")
	if len(preview.Recorded) != len(shipped) || slices.Contains(preview.Files, present.Path) || !slices.Contains(preview.Files, "docs/index.html") {
		t.Fatalf("dry run: %+v", preview)
	}
	if text := cliResult(t, 0, "docs", "init", "--dry-run"); !strings.Contains(text, "\n  Would create  "+shipped[1].Path+"\n") ||
		strings.Contains(text, present.Path) || !strings.HasSuffix(text, "\n  Would write   .faber.json\nDry run. No files written.\n") {
		t.Fatal(text)
	}
	assertMissing(t, "docs/index.html")
	assertMissing(t, shipped[1].Path)
	assertFile(t, ".faber.json", adopted)

	created := docsInit(t)
	if !slices.Equal(created.Files, preview.Files) || !slices.Equal(created.Recorded, preview.Recorded) {
		t.Fatalf("the real run differs from the dry run:\n%+v\n%+v", created, preview)
	}
	managed, site := managedFiles(t), siteFiles(t)
	if len(managed) != 10+len(shipped) || len(site) != len(created.Files)+1 {
		t.Fatalf("%d managed files, %d site files", len(managed), len(site))
	}
	for _, file := range shipped {
		if managed[file.Path] != manifest.HashContent([]byte(site[file.Path])) || site[file.Path] != string(file.Content) || !slices.Contains(created.Recorded, file.Path) {
			t.Errorf("%s is not recorded with the digest of the shipped file", file.Path)
		}
		delete(site, file.Path)
	}
	if len(site) == 0 {
		t.Fatal("docs init wrote no file of the team")
	}
	for name := range site {
		if _, recorded := managed[name]; recorded {
			t.Errorf("the manifest records %s, which belongs to the team", name)
		}
	}
	if out := cliResult(t, 0, "check"); !strings.Contains(out, fmt.Sprintf("%d managed files verified", len(managed))) {
		t.Fatal(out)
	}

	// A second run finds nothing to create and nothing to record.
	recorded := readFile(t, ".faber.json")
	if again := docsInit(t); len(again.Files) != 0 || len(again.Recorded) != 0 || again.Files == nil || again.Recorded == nil {
		t.Fatalf("second run: %+v", again)
	}
	if text := cliResult(t, 0, "docs", "init"); !strings.HasSuffix(text, "\nNothing to create. Navigation verified.\n") || strings.Contains(text, "Recorded") {
		t.Fatal(text)
	}
	if text := cliResult(t, 0, "docs", "init", "--dry-run"); !strings.HasSuffix(text, "\nDry run. Nothing to create.\n") {
		t.Fatal(text)
	}
	assertFile(t, ".faber.json", recorded)

	// The report of a first run names both parts.
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init")
	want := fmt.Sprintf("Created %d documentation files. Navigation verified.\nRecorded %d portal files in .faber.json.\n", len(created.Files)+1, len(shipped)) +
		"Hint: Set the title, the logo and the repository link in docs/index.html, then run `faber docs serve`\n"
	if text := cliResult(t, 0, "docs", "init"); !strings.HasPrefix(text, "Faber docs init · ") || !strings.HasSuffix(text, "\n"+want) || strings.Count(text, "\n") != 4 {
		t.Fatalf("%s\nwant the report to end with:\n%s", text, want)
	}
}

// What a team loses, it gets back from the command that owns it: docs init returns a
// missing starter file with its defaults, and update returns a missing portal file.
func TestPortalRecovery(t *testing.T) {
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init")
	first := docsInit(t)
	defaults := siteFiles(t)
	putFile(t, "docs/index.html", "<title>Order Service</title>\n")
	putFile(t, "docs/README.md", "# Order Service\n")

	// The page held the customization. It returns as Faber writes it, and nothing else moves.
	if err := os.Remove("docs/index.html"); err != nil {
		t.Fatal(err)
	}
	before, recorded := siteFiles(t), readFile(t, ".faber.json")
	if restored := docsInit(t); !slices.Equal(restored.Files, []string{"docs/index.html"}) || len(restored.Recorded) != 0 {
		t.Fatalf("deleted page: %+v", restored)
	}
	assertFile(t, "docs/index.html", defaults["docs/index.html"])
	assertFile(t, ".faber.json", recorded)
	before["docs/index.html"] = defaults["docs/index.html"]
	if after := siteFiles(t); !maps.Equal(after, before) {
		t.Fatal("restoring the page changed another file")
	}

	// A first run that stopped after it recorded the portal left no starter file. The
	// next run writes them all and records nothing twice.
	for name := range before {
		if !strings.HasPrefix(name, "docs/assets/faber/") {
			if err := os.Remove(name); err != nil {
				t.Fatal(err)
			}
		}
	}
	if resumed := docsInit(t); len(resumed.Recorded) != 0 || len(resumed.Files) != len(first.Files)-len(first.Recorded) {
		t.Fatalf("resumed run: %+v", resumed)
	}
	assertFile(t, ".faber.json", recorded)
	if after := siteFiles(t); !maps.Equal(after, defaults) {
		t.Fatal("the resumed run did not return the site to its defaults")
	}
	cliResult(t, 0, "check")

	// A portal file is Faber's to restore. docs init leaves it to update.
	const lost = "docs/assets/faber/sidebar.js"
	if err := os.Remove(lost); err != nil {
		t.Fatal(err)
	}
	if untouched := docsInit(t); len(untouched.Files) != 0 || len(untouched.Recorded) != 0 {
		t.Fatalf("docs init took over a recorded portal file: %+v", untouched)
	}
	assertMissing(t, lost)
	if out := cliResult(t, 1, "check"); !strings.Contains(out, "managed files missing on disk: "+lost) {
		t.Fatal(out)
	}
	if out := cliResult(t, 0, "update", "--dry-run"); !strings.Contains(out, "\n  Would create  "+lost+"\n") {
		t.Fatal(out)
	}
	cliResult(t, 0, "update")
	assertFile(t, lost, defaults[lost])
	cliResult(t, 0, "check")

	// A deleted catalog breaks the navigation until docs init returns it.
	const catalog = "docs/internals/adr/README.md"
	if err := os.Remove(catalog); err != nil {
		t.Fatal(err)
	}
	cliResult(t, 1, "docs", "check")
	if restored := docsInit(t); !slices.Equal(restored.Files, []string{catalog}) {
		t.Fatalf("deleted catalog: %+v", restored)
	}
	cliResult(t, 0, "docs", "check")
	// A sidebar the team broke is the team's to fix: the run stops and keeps it.
	putFile(t, "docs/_sidebar.md", "- [Missing](/missing.md)")
	cliResult(t, 1, "docs", "init", "--json")
	assertFile(t, "docs/_sidebar.md", "- [Missing](/missing.md)")
}

// The portal files carry nothing of the project. The directory name and the docs
// language reach the team's page and nothing else.
func TestPortalFilesAreTheSameEverywhere(t *testing.T) {
	base := t.TempDir()
	sites := map[string]map[string]string{}
	for name, language := range map[string]string{"orders": "en", "pedidos": "pt-BR"} {
		dir := filepath.Join(base, name)
		if err := os.Mkdir(dir, 0o750); err != nil {
			t.Fatal(err)
		}
		t.Chdir(dir)
		cliResult(t, 0, "init", "--docs-lang", language)
		cliResult(t, 0, "docs", "init")
		sites[name] = siteFiles(t)
		for path, digest := range managedFiles(t) {
			sites[name]["recorded:"+path] = digest
		}
		page := sites[name]["docs/index.html"]
		if !strings.Contains(page, `<html lang="`+language+`">`) || !strings.Contains(page, `name: "`+name+`"`) {
			t.Fatalf("%s: the page lacks its name or language:\n%s", name, page)
		}
	}
	orders, pedidos := sites["orders"], sites["pedidos"]
	shipped := 0
	for path, content := range orders {
		if !strings.Contains(path, "docs/assets/faber/") {
			continue
		}
		shipped++
		if other, ok := pedidos[path]; !ok || other != content {
			t.Errorf("%s depends on the directory name or the docs language", path)
		}
	}
	if shipped == 0 || len(orders) != len(pedidos) {
		t.Fatalf("%d portal entries compared, %d and %d files", shipped, len(orders), len(pedidos))
	}
	if orders["docs/index.html"] == pedidos["docs/index.html"] || orders["docs/README.md"] == pedidos["docs/README.md"] {
		t.Fatal("the team's files do not carry the name of each project")
	}
}

// A recorded portal holds nothing of the directory it was created in, so a clone under
// another name has nothing to update. The report names the portal beside the harness.
func TestUpdateIgnoresTheDirectoryName(t *testing.T) {
	base := t.TempDir()
	orders, pedidos := filepath.Join(base, "orders"), filepath.Join(base, "pedidos")
	if err := os.Mkdir(orders, 0o750); err != nil {
		t.Fatal(err)
	}
	t.Chdir(orders)
	cliResult(t, 0, "init")
	cliResult(t, 0, "docs", "init")
	if err := os.CopyFS(pedidos, os.DirFS(orders)); err != nil {
		t.Fatal(err)
	}
	for _, clone := range []string{orders, pedidos} {
		t.Chdir(clone)
		out := cliResult(t, 0, "update", "--dry-run")
		if !strings.Contains(out, "\nHarness and portal dev\n") || !strings.HasSuffix(out, "\nDry run. Nothing to change.\n") || strings.Contains(out, "Would") {
			t.Fatalf("%s:\n%s", clone, out)
		}
		if out := cliResult(t, 0, "update", "--dry-run", "--json"); !strings.Contains(out, `"portal": true`) || !strings.Contains(out, `"manifest_updated": false`) {
			t.Fatalf("%s:\n%s", clone, out)
		}
		if out := cliResult(t, 0, "update"); !strings.HasSuffix(out, "\nAlready verified. No changes required.\nAll 6 checks passed. Faber is ready.\n") {
			t.Fatalf("%s:\n%s", clone, out)
		}
	}
	// Without a recorded portal the report names the harness alone.
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init")
	if out := cliResult(t, 0, "update", "--dry-run"); !strings.Contains(out, "\nHarness dev\n") || strings.Contains(out, "portal") {
		t.Fatal(out)
	}
	if out := cliResult(t, 0, "update", "--json"); !strings.Contains(out, `"portal": false`) {
		t.Fatal(out)
	}
}

// eject hands the portal back: the manifest stops recording it and no file moves. From
// then on the check does not read the portal and an update writes nothing under docs/.
func TestEjectHandsThePortalBack(t *testing.T) {
	const (
		theme = "docs/assets/faber/theme.css"
		skill = ".agents/skills/faber-plan/SKILL.md"
	)
	t.Chdir(t.TempDir())
	project, err := filepath.EvalSymlinks(".")
	if err != nil {
		t.Fatal(err)
	}
	if project, err = filepath.Abs(project); err != nil {
		t.Fatal(err)
	}
	cliResult(t, 0, "init")
	const nothing = "Error: nothing to eject: .faber.json records no portal\n"
	if told := cliError(t, "docs", "eject"); told != nothing {
		t.Fatal(told)
	}
	cliResult(t, 0, "docs", "init")
	site, recorded := siteFiles(t), readFile(t, ".faber.json")
	var portal []string
	for name := range managedFiles(t) {
		if strings.HasPrefix(name, "docs/") {
			portal = append(portal, name)
		}
	}
	slices.Sort(portal)
	if len(portal) == 0 {
		t.Fatal("docs init recorded no portal file")
	}

	// The preview names every file the manifest would stop recording, and writes nothing.
	rows := ""
	for _, name := range portal {
		rows += "  Would stop recording  " + name + "\n"
	}
	want := "Faber docs eject · " + project + "\n" + rows + "  Would write           .faber.json\nDry run. No files written.\nHint: Run `faber docs eject` to apply\n"
	if out := cliResult(t, 0, "docs", "eject", "--dry-run"); out != want {
		t.Fatalf("%s\nwant:\n%s", out, want)
	}
	var preview struct {
		Ejected []string
		DryRun  bool `json:"dry_run"`
	}
	if err := json.Unmarshal([]byte(cliResult(t, 0, "docs", "eject", "--dry-run", "--json")), &preview); err != nil || !preview.DryRun || !slices.Equal(preview.Ejected, portal) {
		t.Fatalf("%+v %v", preview, err)
	}
	assertFile(t, ".faber.json", recorded)

	want = fmt.Sprintf("Faber docs eject · %s\nStopped recording %d portal files in .faber.json. Every file under docs/ is still in place.\n", project, len(portal))
	if out := cliResult(t, 0, "docs", "eject"); out != want {
		t.Fatalf("%s\nwant:\n%s", out, want)
	}
	managed := managedFiles(t)
	for name := range managed {
		if strings.HasPrefix(name, "docs/") {
			t.Errorf("the manifest still records %s", name)
		}
	}
	if len(managed) != 10 || !maps.Equal(siteFiles(t), site) {
		t.Fatalf("%d managed files, or a file under docs/ changed", len(managed))
	}
	if out := cliResult(t, 0, "check"); !strings.Contains(out, "10 managed files verified") {
		t.Fatal(out)
	}
	if told := cliError(t, "docs", "eject"); told != nothing {
		t.Fatal(told)
	}

	// The files are the team's now: an edit passes the check, and an update across a
	// release leaves docs/ alone while it still moves the skill.
	putFile(t, theme, "ours now\n")
	cliResult(t, 0, "check")
	shipped := readFile(t, skill)
	earlier := shipped + "\nAs an earlier release wrote it.\n"
	putFile(t, skill, earlier)
	var m map[string]any
	if err := json.Unmarshal([]byte(readFile(t, ".faber.json")), &m); err != nil {
		t.Fatal(err)
	}
	m["managed_files"].(map[string]any)[skill] = manifest.HashContent([]byte(earlier))
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	putFile(t, ".faber.json", string(raw)+"\n")
	ours := siteFiles(t)
	if out := cliResult(t, 0, "update", "--dry-run"); !strings.Contains(out, "\nHarness dev\n") || !strings.Contains(out, "Would update  "+skill) || strings.Contains(out, "docs/") {
		t.Fatal(out)
	}
	cliResult(t, 0, "update")
	assertFile(t, skill, shipped)
	cliResult(t, 0, "update", "--force")
	if !maps.Equal(siteFiles(t), ours) {
		t.Fatal("an update wrote under docs/ after the eject")
	}

	// Handing the portal back to Faber goes through docs init, which never takes over
	// the file the team edited in the meantime.
	if told := cliError(t, "docs", "init"); !strings.Contains(told, "does not record them: "+theme+"\n") {
		t.Fatal(told)
	}
	assertFile(t, theme, "ours now\n")
}

// names rewrites the release the manifest names, as a release build would have left it.
func names(t *testing.T, version string) string {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(readFile(t, ".faber.json")), &m); err != nil {
		t.Fatal(err)
	}
	m["faber_version"] = version
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	putFile(t, ".faber.json", string(raw)+"\n")
	return string(raw) + "\n"
}

// docs init and docs eject change what the manifest records, so the version rule of an
// update holds for both. This binary is a dev build: it never writes over a harness
// that a release installed, not even a missing file of the team.
func TestPortalCommandsRefuseAnotherRelease(t *testing.T) {
	const told = "Error: a dev build cannot write to a harness installed by a release\n" +
		"Hint: Install the recorded faber release or a newer one before writing\n"
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init")
	cliResult(t, 0, "docs", "init")
	if err := os.Remove("docs/index.html"); err != nil {
		t.Fatal(err)
	}
	released := names(t, "0.3.0")
	site := siteFiles(t)
	for _, args := range [][]string{{"docs", "eject"}, {"docs", "eject", "--dry-run"}, {"docs", "init"}, {"docs", "init", "--dry-run"}} {
		if got := cliError(t, args...); got != told {
			t.Fatalf("%v:\n%s", args, got)
		}
		assertFile(t, ".faber.json", released)
		if !maps.Equal(siteFiles(t), site) {
			t.Fatalf("%v wrote under docs/", args)
		}
	}

	// A binary newer than the harness is sent to the update, with the command to repeat.
	docs, _, err := newRoot(defaultDeps()).Find([]string{"docs", "init"})
	if err != nil {
		t.Fatal(err)
	}
	other := manifest.CheckSameRelease("0.2.0", "0.3.0")
	if _, hint := errorCodeAndHint(other, docs); !errors.Is(other, manifest.ErrOtherRelease) || hint != "Run `faber update` to bring the harness to this binary's release, then run `faber docs init` again" {
		t.Fatalf("%v: %q", other, hint)
	}
}

// Every destination is checked before the first write, the team's files included. A
// directory that cannot take one of them stops docs init before the portal is recorded.
func TestDocsInitChecksEveryDestinationFirst(t *testing.T) {
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init")
	if err := os.MkdirAll("docs/internals/adr", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod("docs/internals/adr", 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod("docs/internals/adr", 0o755) })
	adopted := readFile(t, ".faber.json")
	for _, args := range [][]string{{"docs", "init", "--dry-run"}, {"docs", "init"}} {
		if got := cliError(t, args...); got != "Error: cannot write docs/internals/adr/README.md under docs/internals/adr\n" {
			t.Fatalf("%v:\n%s", args, got)
		}
		assertFile(t, ".faber.json", adopted)
		if files := siteFiles(t); len(files) != 0 {
			t.Fatalf("%v created %v", args, slices.Sorted(maps.Keys(files)))
		}
	}
	if err := os.Chmod("docs/internals/adr", 0o755); err != nil {
		t.Fatal(err)
	}
	if out := cliResult(t, 0, "docs", "init"); !strings.Contains(out, "Created 14 documentation files. Navigation verified.") {
		t.Fatal(out)
	}
}

// A run that stops while writing lists what it wrote and leaves the result to the error,
// in text and in JSON. Nothing in the report claims that the portal was recorded.
func TestDocsInitReportsAStoppedRun(t *testing.T) {
	stopped := errors.New("docs/assets/faber/mermaid.js changed since planning")
	written := siteReport{files: []string{"docs/assets/faber/adr.js", "docs/assets/faber/copy-code.js"}}
	run := func(t *testing.T, args ...string) (string, error) {
		t.Helper()
		root := newRoot(defaultDeps())
		var out bytes.Buffer
		root.SetOut(&out)
		root.SetErr(io.Discard)
		root.SetArgs(append(args, "docs", "init"))
		cmd, _, err := root.Find([]string{"docs", "init"})
		if err != nil {
			t.Fatal(err)
		}
		cmd.RunE = func(cmd *cobra.Command, _ []string) error {
			return finishSite(cmd, "/home/you/service", "en", false, written, stopped)
		}
		err = root.ExecuteContext(t.Context())
		return out.String(), err
	}
	text, err := run(t)
	if !errors.Is(err, stopped) || text != "Faber docs init · /home/you/service\n  Applied  docs/assets/faber/adr.js\n  Applied  docs/assets/faber/copy-code.js\n" {
		t.Fatalf("%v\n%s", err, text)
	}
	raw, err := run(t, "--json")
	var report struct {
		OK       bool
		Files    []string
		Recorded []string
		Failure  string
	}
	if !errors.Is(err, faber.ErrCheckFailed) || json.Unmarshal([]byte(raw), &report) != nil {
		t.Fatalf("%v\n%s", err, raw)
	}
	if report.OK || !slices.Equal(report.Files, written.files) || len(report.Recorded) != 0 || report.Failure != stopped.Error() {
		t.Fatalf("%+v", report)
	}
}

func TestWorkClean(t *testing.T) {
	t.Chdir(t.TempDir())
	putFile(t, ".gitignore", "/.work/\n")
	putFile(t, ".work/tmp/sub/file", "discard")
	putFile(t, ".work/notes/note", "mine")
	putFile(t, ".work/refs/source", "reference")
	cliResult(t, 1, "work", "clean", "-C", ".")
	cliResult(t, 1, "init")
	assertFile(t, ".work/tmp/sub/file", "discard")
	assertMissing(t, ".faber.json")
	if err := os.Rename(".work/tmp", "prior"); err != nil {
		t.Fatal(err)
	}
	cliResult(t, 0, "init")
	putFile(t, ".work/tmp/sub/file", "discard")
	if err := os.Symlink("../refs", ".work/tmp/shortcut"); err != nil {
		t.Fatal(err)
	}
	cliResult(t, 0, "work", "clean", "--dry-run", "--json")
	assertFile(t, ".work/tmp/sub/file", "discard")
	cliResult(t, 0, "work", "clean")
	assertMissing(t, ".work/tmp")
	cliResult(t, 0, "work", "clean")
	assertFile(t, ".work/notes/note", "mine")
	assertFile(t, ".work/refs/source", "reference")
}

func TestRejectSymlinks(t *testing.T) {
	for _, path := range []string{".work", ".work/tmp", "docs", "docs/assets", "specs/2026-02"} {
		t.Run(path, func(t *testing.T) {
			t.Chdir(t.TempDir())
			cliResult(t, 0, "init")
			putFile(t, "safe/tmp/source", "keep")
			target, err := filepath.Abs("safe")
			if err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
				t.Fatal(err)
			}
			if path == ".work" || path == ".work/tmp" {
				if err := os.RemoveAll(path); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Symlink(target, path); err != nil {
				t.Fatal(err)
			}
			switch {
			case strings.HasPrefix(path, ".work"):
				cliResult(t, 1, "work", "clean", "--json")
			case strings.HasPrefix(path, "docs"):
				cliResult(t, 1, "docs", "init")
			default:
				cliResult(t, 1, "spec", "new", "reject-directory-links", "--date", "2026-02-01")
			}
			assertMissing(t, "safe/css")
			assertMissing(t, "safe/01-reject-directory-links")
			assertFile(t, "safe/tmp/source", "keep")
		})
	}
}

func TestInstallerWalkthrough(t *testing.T) {
	script, err := os.ReadFile("../../install.sh")
	if err != nil {
		t.Fatal(err)
	}
	var commands []string
	for _, line := range strings.Split(string(script), "\n") {
		if command, ok := strings.CutPrefix(line, "  ${APP} "); ok {
			commands = append(commands, command)
		}
	}
	if len(commands) != 1 || commands[0] != "init" {
		t.Fatalf("expected one-step adoption, got %v", commands)
	}
	// Both entry pages show the step the installer suggests, spelled the same way.
	for name, want := range map[string]string{
		"../../README.md":                        "\n$ faber " + commands[0] + "\n",
		"../../docs/getting-started/adoption.md": "```bash\nfaber " + commands[0] + "\n```",
	} {
		body, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(body), want) {
			t.Fatalf("%s does not show the installer's next step %q", name, want)
		}
	}
	t.Chdir(t.TempDir())
	t.Setenv("PATH", "")
	if out := cliResult(t, 0, commands...); !strings.Contains(out, "All 6 checks passed") {
		t.Fatal(out)
	}
	assertFile(t, ".gitignore", "/.work/\n")
	cliResult(t, 0, "check")
}

func TestRejectInvalidOperations(t *testing.T) {
	t.Chdir(t.TempDir())
	putFile(t, ".gitignore", ".work/\n")
	cliResult(t, 0, "init")
	putFile(t, ".work/tmp/keep", "keep")
	for _, args := range [][]string{{"work", "clean", ""}, {"work", "clean", " "}, {"-C", "", "work", "clean"}, {"work", "clean", "--dir= "}, {"work", "clena"}, {"docs", "chek"}, {"spec", "typo", "--json"}, {"help", "docs", "bad"}, {"help", "bogus"}, {"bogus", "--json"}} {
		cliResult(t, 64, args...)
	}
	// The ownership marker guards the deletion. The state of the manifest does not.
	putFile(t, ".work/.faber-tmp", "someone else")
	cliResult(t, 1, "work", "clean", "--json")
	assertFile(t, ".work/tmp/keep", "keep")
}

func TestUnifiedProjectSelection(t *testing.T) {
	t.Chdir(t.TempDir())
	dir := "two words"
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	cliResult(t, 0, "--json", "-C", dir, "init", "--lang", "es")
	assertMissing(t, ".faber.json")
	out := cliResult(t, 0, "spec", "--json", "new", "make-target-reusable", "-C", dir, "--date", "2026-01-01")
	for _, key := range []string{`"id": "2026-01/01-make-target-reusable"`, `"language": "es"`, `"template_language": "en"`} {
		if !strings.Contains(out, key) {
			t.Fatal(out)
		}
	}
	id := strings.TrimSpace(cliResult(t, 0, "spec", "new", "make-target-reusable", "-C", dir, "--date", "2026-01-02"))
	if id != "2026-01/02-make-target-reusable" {
		t.Fatal(id)
	}
	cliResult(t, 0, "-C", dir, "requirements", "show", id)
	cliResult(t, 0, "--dir", dir, "requirements", "list", "--json")
	ambiguous := cliResult(t, 1, "requirements", "show", "make-target-reusable", "--dir", dir, "--json")
	if !strings.Contains(ambiguous, id) || !strings.Contains(ambiguous, "01-make-target-reusable") {
		t.Fatal(ambiguous)
	}
	cliResult(t, 0, "docs", "--json", "init", "-C", dir)
	cliResult(t, 0, "-C", dir, "docs", "check")
	body, err := os.ReadFile(dir + "/docs/index.html")
	if err != nil || !strings.Contains(string(body), `lang="en"`) {
		t.Fatalf("portal locale: %v", err)
	}
	assertMissing(t, "docs")
	cliResult(t, 0, "work", "clean", "--dir", dir)
	assertMissing(t, dir+"/.work/tmp")
}

// Every command but init works on the nearest adopted ancestor, as Git does.
func TestNearestProjectSelection(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(base)
	if out := cliResult(t, 1, "status", "--json"); !strings.Contains(out, "faber init") {
		t.Fatal(out)
	}
	cliResult(t, 0, "init", "--specs-lang", "pt-BR")
	const slug = "find-project-from-subdirectory"
	id := strings.TrimSpace(cliResult(t, 0, "spec", "new", slug))
	if err := os.MkdirAll("src/deep", 0o700); err != nil {
		t.Fatal(err)
	}
	t.Chdir("src/deep")
	if out := cliResult(t, 0, "status"); !strings.Contains(out, id) {
		t.Fatal(out)
	}
	if out := cliResult(t, 0, "check", "--json"); !strings.Contains(out, `"path": "`+base+`"`) {
		t.Fatal(out)
	}
	// The manifest is not in this directory, and nobody has to find it: config show prints
	// the languages the project chose, and config set changes them where they are stored.
	assertMissing(t, ".faber.json")
	if out := cliResult(t, 0, "config", "show"); out != "docs-lang   en\nspecs-lang  pt-BR\n" {
		t.Fatal(out)
	}
	if out := cliResult(t, 0, "config", "set", "--docs-lang", "es"); !strings.HasPrefix(out, "Faber config set · "+base+"\n  Updated  docs-lang  en → es\n") {
		t.Fatal(out)
	}
	assertMissing(t, ".faber.json")
	if out := cliResult(t, 0, "config", "show", "--json"); !strings.Contains(out, `"docs_lang": "es"`) || !strings.Contains(out, `"specs_lang": "pt-BR"`) {
		t.Fatal(out)
	}
	// The workspace belongs to the project too, so a new clone is prepared from anywhere
	// inside it.
	if err := os.RemoveAll(filepath.Join(base, ".work")); err != nil {
		t.Fatal(err)
	}
	if out := cliResult(t, 0, "work", "prepare"); !strings.HasPrefix(out, "Faber work prepare · "+base+"\n  Prepared  .work\n") {
		t.Fatal(out)
	}
	assertMissing(t, ".work")
	if _, err := os.Stat(filepath.Join(base, ".work", ".faber-tmp")); err != nil {
		t.Fatal(err)
	}
	// A check states integrity. It carries no settings, in text or in JSON.
	if out := cliResult(t, 0, "check"); !strings.HasPrefix(out, "Faber check · "+base+"\n  PASS  ") {
		t.Fatal(out)
	}
	var checked map[string]json.RawMessage
	if err := json.Unmarshal([]byte(cliResult(t, 0, "check", "--json")), &checked); err != nil {
		t.Fatal(err)
	}
	for _, setting := range []string{"project", "harness_version"} {
		if _, found := checked[setting]; found {
			t.Fatalf("check --json carries %q", setting)
		}
	}
	cliResult(t, 0, "research", "new", slug)
	assertMissing(t, "specs")
	if _, err := os.Stat(filepath.Join(base, "specs", id, "research.md")); err != nil {
		t.Fatal(err)
	}
	// A suggested command stays short when the plain one reaches the same project.
	var diag bytes.Buffer
	if code := execute(t.Context(), strings.NewReader(""), io.Discard, &diag, []string{"spec", "new", slug}, defaultDeps()); code != 1 ||
		!strings.Contains(diag.String(), "See where it stands with `faber status "+id+"`") {
		t.Fatalf("exit=%d %s", code, diag.String())
	}
	// init adopts exactly the directory it is given, never an ancestor.
	if out := cliResult(t, 0, "init", "--dry-run", "--json"); !strings.Contains(out, `"path": "`+filepath.Join(base, "src", "deep")+`"`) {
		t.Fatal(out)
	}
	assertMissing(t, ".faber.json")
	// An explicit -C is never replaced by discovery.
	if out := cliResult(t, 1, "-C", t.TempDir(), "status", "--json"); !strings.Contains(out, "missing .faber.json") {
		t.Fatal(out)
	}
}

// A run that writes nothing says why: a dry run, or a stop before the first write.
func TestPlanWording(t *testing.T) {
	t.Chdir(t.TempDir())
	preview := cliResult(t, 0, "init", "--dry-run")
	for _, want := range []string{"\n  Would create   specs/README.md\n", "\n  Would write    .faber.json\n", "\nDry run. No files written.\nHint: Run `faber init` to apply\n"} {
		if !strings.Contains(preview, want) {
			t.Fatalf("missing %q in\n%s", want, preview)
		}
	}
	assertMissing(t, ".faber.json")
	cliResult(t, 0, "init")
	if out := cliResult(t, 0, "update", "--dry-run"); !strings.Contains(out, "Nothing to change.") || strings.Contains(out, "to apply") {
		t.Fatal(out)
	}
	if out := cliResult(t, 0, "config", "set", "--specs-lang", "pt-BR", "--dry-run"); !strings.Contains(out, "Hint: Run `faber config set --specs-lang pt-BR` to apply\n") {
		t.Fatal(out)
	}
	if err := os.RemoveAll(".work/tmp"); err != nil {
		t.Fatal(err)
	}
	if out := cliResult(t, 0, "work", "prepare", "--dry-run"); !strings.Contains(out, "\n  Would prepare  .work/tmp\nDry run. No files written.\nHint: Run `faber work prepare` to apply\n") {
		t.Fatal(out)
	}
	assertMissing(t, ".work/tmp")
	putFile(t, "specs/README.md", "team")
	stopped := cliResult(t, 1, "update")
	if !strings.Contains(stopped, "Stopped before writing. No files changed.") || strings.Contains(stopped, "Dry run") ||
		!strings.Contains(stopped, "\n  Conflict  specs/README.md  ") {
		t.Fatal(stopped)
	}
	assertFile(t, "specs/README.md", "team")
	if out := cliResult(t, 1, "update", "--dry-run"); !strings.Contains(out, "Dry run. No files written.") || strings.Contains(out, "to apply") {
		t.Fatal(out)
	}
	if out := cliResult(t, 0, "update", "--dry-run", "--force"); !strings.Contains(out, "Hint: Run `faber update --force` to apply\n") {
		t.Fatal(out)
	}
	assertFile(t, "specs/README.md", "team")
}

// A release can retire a skill. A project still on the earlier release passes its check,
// the preview names the file that goes, and so does the update: a deletion is the one
// change nobody can read afterwards.
func TestUpdateNamesWhatItRemoves(t *testing.T) {
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init")
	const (
		retired = ".agents/skills/faber-retired/SKILL.md"
		content = "---\nname: faber-retired\ndescription: Shipped by an earlier release.\n---\n"
	)
	putFile(t, retired, content)
	raw, err := os.ReadFile(".faber.json")
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	m["managed_files"].(map[string]any)[retired] = digest(content)
	earlier, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	putFile(t, ".faber.json", string(earlier))

	if out := cliResult(t, 0, "check"); !strings.Contains(out, "managed files to update: 1") || !strings.Contains(out, "Hint: Run `faber update --dry-run`") {
		t.Fatal(out)
	}
	preview := cliResult(t, 0, "update", "--dry-run")
	if !strings.Contains(preview, "\n  Would remove  "+retired+"  no longer shipped\n  Would write   .faber.json\nDry run. No files written.\nHint: Run `faber update` to apply\n") {
		t.Fatal(preview)
	}
	assertFile(t, retired, content)
	applied := cliResult(t, 0, "update")
	if !strings.Contains(applied, "\n  Removed  "+retired+"\nApplied 2 changes.\nAll 6 checks passed. Faber is ready.\n") {
		t.Fatal(applied)
	}
	assertMissing(t, ".agents/skills/faber-retired")
	if out := cliResult(t, 0, "update"); !strings.Contains(out, "Already verified. No changes required.") {
		t.Fatal(out)
	}
}

func TestOperationReports(t *testing.T) {
	t.Chdir(t.TempDir())
	putFile(t, "coverage.out", "owned by team")
	for _, mode := range [][]string{{"init", "--json"}, {"init", "--dry-run", "--json"}} {
		out := cliResult(t, 1, mode...)
		for _, fragment := range []string{`"can_apply": false`, `"applied": []`, `"verification": null`, "coverage.out"} {
			if !strings.Contains(out, fragment) {
				t.Fatal(out)
			}
		}
		assertMissing(t, ".faber.json")
		assertMissing(t, ".work")
		assertMissing(t, ".gitignore")
		assertFile(t, "coverage.out", "owned by team")
	}
	if err := os.Remove("coverage.out"); err != nil {
		t.Fatal(err)
	}
	out := cliResult(t, 0, "init", "--docs-lang", "pt-BR", "--json")
	for _, fragment := range []string{`"docs_lang": "pt-BR"`, `"specs_lang": "en"`, `"passed_count": 6`} {
		if !strings.Contains(out, fragment) {
			t.Fatal(out)
		}
	}
	// An update reports files and versions. The languages are not its subject.
	if out := cliResult(t, 0, "update", "--json"); strings.Contains(out, "docs_lang") || !strings.Contains(out, `"passed_count": 6`) {
		t.Fatal(out)
	}
	if out := cliResult(t, 0, "update"); strings.Contains(out, "Docs") || strings.Contains(out, "pt-BR") {
		t.Fatal(out)
	}
	// The preview names the harness under its title, and stops there.
	if out := cliResult(t, 0, "update", "--dry-run"); !strings.Contains(out, "\nHarness ") || strings.Contains(out, "Docs") || strings.Contains(out, "pt-BR") {
		t.Fatal(out)
	}
	putFile(t, "specs/README.md", "team edits")
	before, err := os.ReadFile(".faber.json")
	if err != nil {
		t.Fatal(err)
	}
	if out := cliResult(t, 1, "init", "--lang", "de", "--json"); !strings.Contains(out, "this project already uses Faber") {
		t.Fatal(out)
	}
	assertFile(t, ".faber.json", string(before))
	assertFile(t, "specs/README.md", "team edits")
	putFile(t, "coverage.out", "blocked")
	cliResult(t, 1, "update", "--force", "--json")
	assertFile(t, "specs/README.md", "team edits")
}

func TestMachineErrors(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, args := range [][]string{{"version", "--json=1", "bad"}, {"--json", "unknown"}, {"docs", "--bad", "--json"}, {"spec", "typo", "--json"}, {"docs", "serve", "--json"}, {"--json", "-C", "", "work", "clean"}} {
		out := cliResult(t, 64, args...)
		if !strings.Contains(out, `"exit_code": 64`) || !strings.Contains(out, `"usage_error"`) {
			t.Fatal(out)
		}
	}
	cliResult(t, 1, "check", "-C", "unknown command", "--json")
	putFile(t, ".faber.json", `{"schema_version":3,"faber_version":"dev","project":{"docs_lang":"_"}}`)
	cliResult(t, 1, "update", "--json")
}

func TestPhysicalProjectSelection(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll("other/nested", 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir("base", 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../other/nested", "base/link"); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"base", "other"} {
		cliResult(t, 0, "-C", dir, "init")
		putFile(t, dir+"/.work/tmp/test", dir)
	}
	cliResult(t, 0, "-C", "other", "docs", "init")
	cliResult(t, 0, "-C", "base/link/..", "docs", "check")
	cliResult(t, 1, "-C", "base/nonexistent/..", "work", "clean", "--json")
	assertFile(t, "base/.work/tmp/test", "base")
	out := cliResult(t, 0, "-C", "base/link/..", "work", "clean", "--json")
	if !strings.Contains(out, "/other/.work/tmp") {
		t.Fatal(out)
	}
	assertFile(t, "base/.work/tmp/test", "base")
	assertMissing(t, "other/.work/tmp")
}

func TestWriterLock(t *testing.T) {
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init")
	root, err := os.OpenRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	lock, err := safefs.Lock(root)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	if err := os.RemoveAll(".work/refs"); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"spec", "new", "cannot-write-now"}, {"docs", "init"}, {"update"}, {"config", "set", "--lang", "es"},
		{"work", "prepare"}, {"work", "clean"}} {
		out := cliResult(t, 1, append(args, "--json")...)
		if !strings.Contains(out, "cannot lock project") {
			t.Fatal(out)
		}
		cliResult(t, 0, append(args, "--dry-run", "--json")...)
	}
	assertMissing(t, "docs")
	assertMissing(t, ".work/refs")
	if out := cliResult(t, 0, "config", "show"); out != "docs-lang   en\nspecs-lang  en\n" {
		t.Fatal(out)
	}
	if out := cliResult(t, 0, "requirements", "list"); out != "" {
		t.Fatal(out)
	}
}

func TestUsageWithoutAdoption(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, adopted := range []bool{false, true} {
		if adopted {
			cliResult(t, 0, "init")
		}
		for _, args := range [][]string{{"spec", "new", "x"}, {"spec", "new", "a-new-draft", "--date", "2026-02-29"}} {
			out := cliResult(t, 64, append(args, "--json")...)
			if !strings.Contains(out, `"code": "usage_error"`) {
				t.Fatal(out)
			}
		}
	}
}

func TestVersionFormats(t *testing.T) {
	want := cliResult(t, 0, "version", "--json")
	if !strings.Contains(want, `"schema_version": 4`) {
		t.Fatal(want)
	}
	for _, args := range [][]string{{"--json", "--version"}, {"--version", "--json"}, {"-v", "--json"}} {
		if got := cliResult(t, 0, args...); got != want {
			t.Fatal(got)
		}
	}
	cliResult(t, 64, "--version", "invalid-command", "--json")
}

func TestTargetedHints(t *testing.T) {
	t.Chdir(t.TempDir())
	const dir = "other project"
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if out := cliResult(t, 64, "docs", "chek", "--json"); !strings.Contains(out, "faber docs check") {
		t.Fatal(out)
	}
	if out := cliResult(t, 1, "-C", dir, "update", "--json"); !strings.Contains(out, "faber -C 'other project' init") {
		t.Fatal(out)
	}
	putFile(t, dir+"/coverage.out", "local")
	if out := cliResult(t, 1, "-C", dir, "init"); !strings.Contains(out, ".work/tmp/") {
		t.Fatal(out)
	}
	if err := os.Remove(dir + "/coverage.out"); err != nil {
		t.Fatal(err)
	}
	cliResult(t, 0, "-C", dir, "init")
	if out := cliResult(t, 1, "-C", dir, "adr", "list", "--json"); !strings.Contains(out, "other project' docs init` to create the documentation portal") {
		t.Fatal(out)
	}
	cliResult(t, 0, "-C", dir, "spec", "new", "show-previous-draft")
	if out := cliResult(t, 1, "-C", dir, "spec", "new", "show-previous-draft", "--json"); !strings.Contains(out, "/other project' status ") {
		t.Fatal(out)
	}
	putFile(t, dir+"/specs/README.md", "team")
	if out := cliResult(t, 1, "-C", dir, "check"); strings.Contains(out, "--force") || strings.Count(out, "/other project' update --dry-run") != 1 {
		t.Fatal(out)
	}
}

// Git never carries .work/, so a new clone has none. One command prepares it, says what it
// would write first, and refuses to take over files it did not put there.
func TestWorkPrepare(t *testing.T) {
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init")
	if err := os.RemoveAll(".work"); err != nil {
		t.Fatal(err)
	}
	const all = `"prepared": [
    ".work",
    ".work/tmp",
    ".work/refs",
    ".work/.faber-tmp"
  ]`
	if out := cliResult(t, 0, "work", "prepare", "--dry-run", "--json"); !strings.Contains(out, `"dry_run": true`) || !strings.Contains(out, all) {
		t.Fatal(out)
	}
	assertMissing(t, ".work")
	if out := cliResult(t, 0, "work", "prepare", "--json"); !strings.Contains(out, `"dry_run": false`) || !strings.Contains(out, all) {
		t.Fatal(out)
	}
	if out := cliResult(t, 0, "work", "prepare", "--json"); !strings.Contains(out, `"prepared": []`) {
		t.Fatal(out)
	}
	putFile(t, ".work/tmp/coverage.out", "mode: atomic\n")
	cliResult(t, 0, "work", "clean")
	assertMissing(t, ".work/tmp")

	// A tool wrote into the clone before anyone prepared it. Clean names the command, and
	// the command says what to do with the files instead of claiming them.
	if err := os.RemoveAll(".work"); err != nil {
		t.Fatal(err)
	}
	putFile(t, ".work/tmp/coverage.out", "mode: atomic\n")
	if got := cliError(t, "work", "clean"); !strings.Contains(got, "run `faber work prepare` with an empty temporary directory") {
		t.Fatal(got)
	}
	if got := cliError(t, "work", "prepare"); got != "Error: refusing to claim existing material in .work/tmp/; preserve it outside that directory first\n" {
		t.Fatal(got)
	}
	assertFile(t, ".work/tmp/coverage.out", "mode: atomic\n")
	assertMissing(t, ".work/.faber-tmp")

	// The workspace does not depend on the harness: a directory nobody adopted is prepared
	// the same way. Adopting it afterwards keeps what the person already stored there.
	t.Chdir(t.TempDir())
	cliResult(t, 0, "work", "prepare")
	assertFile(t, ".gitignore", "/.work/\n")
	putFile(t, ".work/tmp/run.log", "output\n")
	if out := cliResult(t, 0, "init"); !strings.Contains(out, "All 6 checks passed") {
		t.Fatal(out)
	}
	assertFile(t, ".work/tmp/run.log", "output\n")

	// A run that stops halfway says what it already wrote, in text and in JSON.
	if os.Geteuid() == 0 {
		return
	}
	dir := t.TempDir()
	t.Chdir(dir)
	putFile(t, ".gitignore", "dist/\n")
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	var out, diag bytes.Buffer
	if code := execute(t.Context(), strings.NewReader(""), &out, &diag, []string{"work", "prepare"}, defaultDeps()); code != 1 ||
		out.String() != "Faber work prepare · "+dir+"\n  Prepared  .gitignore\n" || !strings.HasPrefix(diag.String(), "Error: ") {
		t.Fatalf("exit=%d %q %q", code, out.String(), diag.String())
	}
	assertFile(t, ".gitignore", "dist/\n/.work/\n")
	putFile(t, ".gitignore", "dist/\n")
	if got := cliResult(t, 1, "work", "prepare", "--json"); !strings.Contains(got, `"failure": "`) || !strings.Contains(got, `"prepared": [
    ".gitignore"
  ]`) {
		t.Fatal(got)
	}
}
