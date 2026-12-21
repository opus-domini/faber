package portal_test

import (
	"bufio"
	"context"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/opus-domini/faber/internal/portal"
)

// serveDocs serves the portal of a new project on a free port and returns its
// address, the project and a stop that reports how the server ended.
func serveDocs(t *testing.T) (string, *os.Root, func() error) {
	t.Helper()
	root := openProject(t)
	if _, _, err := portal.Init(root, "en", false, false); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	r, w := io.Pipe()
	done := make(chan error, 1)
	go func() {
		err := portal.Serve(ctx, root, 0, w)
		_ = w.CloseWithError(err)
		done <- err
	}()
	line, err := bufio.NewReader(r).ReadString('\n')
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	_ = r.Close()
	addr := strings.TrimSpace(strings.TrimPrefix(line, "Serving documentation at "))
	if !strings.HasPrefix(addr, "http://127.0.0.1:") {
		cancel()
		t.Fatalf("unexpected binding %s", addr)
	}
	return addr, root, func() error {
		cancel()
		return <-done
	}
}

// ask sends one request to the docs server, naming host in its Host header.
func ask(t *testing.T, method, addr, host string) (int, string, http.Header) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, addr, nil)
	if err != nil {
		t.Fatal(err)
	}
	if host != "" {
		req.Host = host
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, string(data), res.Header
}

func TestDocsServeShowsOnlyDocumentation(t *testing.T) {
	addr, root, stop := serveDocs(t)
	if err := root.WriteFile("private.txt", []byte("private"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := root.Symlink("../private.txt", "docs/link"); err != nil {
		t.Fatal(err)
	}
	if code, body, _ := ask(t, http.MethodGet, addr, ""); code != http.StatusOK || !strings.Contains(body, "window.$docsify") {
		t.Fatalf("missing site, status %d", code)
	}
	for _, path := range []string{"private.txt", "link"} {
		if code, body, _ := ask(t, http.MethodGet, addr+path, ""); code == http.StatusOK || body == "private" {
			t.Fatalf("exposed private file at %s", path)
		}
	}
	if err := stop(); err != nil {
		t.Fatal(err)
	}
}

// A page of another site reaches a server on loopback through a name of its
// own that resolves to 127.0.0.1: the server answers its own host alone, and
// only to a request that reads.
func TestDocsServeAnswersItsOwnHostAndOnlyReads(t *testing.T) {
	addr, _, stop := serveDocs(t)
	port := strings.TrimSuffix(strings.TrimPrefix(addr, "http://127.0.0.1:"), "/")
	for _, host := range []string{"127.0.0.1:" + port, "localhost:" + port, "LOCALHOST:" + port} {
		if code, body, _ := ask(t, http.MethodGet, addr, host); code != http.StatusOK || !strings.Contains(body, "window.$docsify") {
			t.Errorf("Host %s: status %d", host, code)
		}
	}
	if code, _, _ := ask(t, http.MethodHead, addr, ""); code != http.StatusOK {
		t.Errorf("HEAD: status %d", code)
	}
	for _, host := range []string{"attacker.example:" + port, "attacker.example", "127.0.0.1", "localhost:1", "127.0.0.1.attacker.example:" + port} {
		if code, body, _ := ask(t, http.MethodGet, addr, host); code != http.StatusForbidden || strings.Contains(body, "docsify") {
			t.Errorf("Host %s: status %d, want 403 with no page", host, code)
		}
	}
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch, http.MethodOptions} {
		code, body, header := ask(t, method, addr, "")
		if code != http.StatusMethodNotAllowed || header.Get("Allow") != "GET, HEAD" || strings.Contains(body, "docsify") {
			t.Errorf("%s: status %d, Allow %q", method, code, header.Get("Allow"))
		}
	}
	if err := stop(); err != nil {
		t.Fatal(err)
	}
}

func openProject(t *testing.T) *os.Root {
	t.Helper()
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	return root
}

// newPortal creates a portal in a directory with the given name, which becomes the site name.
func newPortal(t *testing.T, name, lang string) *os.Root {
	t.Helper()
	dir := filepath.Join(t.TempDir(), name)
	if err := os.Mkdir(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	if _, _, err := portal.Init(root, lang, false, false); err != nil {
		t.Fatal(err)
	}
	return root
}

func put(t *testing.T, root *os.Root, name, body string) {
	t.Helper()
	if err := root.MkdirAll(path.Dir(name), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := root.WriteFile(name, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func tree(t *testing.T, root *os.Root) []string {
	t.Helper()
	var names []string
	err := fs.WalkDir(root.FS(), ".", func(name string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			names = append(names, name)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return names
}

func TestInitReportsUnlinkedPages(t *testing.T) {
	root := openProject(t)
	put(t, root, "docs/guides/setup.md", "# Setup\n")
	put(t, root, "docs/faq.md", "# FAQ\n")
	put(t, root, "docs/assets/notes.md", "not a page\n")
	before := tree(t, root)

	planned, unlinked, err := portal.Init(root, "en", false, true)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"docs/faq.md", "docs/guides/setup.md"}
	if !slices.Equal(unlinked, want) || !slices.Contains(planned, "docs/_sidebar.md") {
		t.Fatalf("dry run: files %v, unlinked %v", planned, unlinked)
	}
	if after := tree(t, root); !slices.Equal(after, before) {
		t.Fatalf("dry run wrote files: %v", after)
	}

	created, unlinked, err := portal.Init(root, "en", false, false)
	if err != nil {
		t.Fatalf("existing pages failed the run after it wrote: %v", err)
	}
	if !slices.Equal(created, planned) || !slices.Equal(unlinked, want) {
		t.Fatalf("real run differs from the dry run: files %v, unlinked %v", created, unlinked)
	}
	// The check stays strict: the same pages fail it until the sidebar links them.
	issues, err := portal.CheckSidebar(filepath.Join(root.Name(), "docs"))
	if err != nil || len(issues) != 2 || !strings.Contains(issues[0], "faq.md is orphaned") || !strings.Contains(issues[1], "guides/setup.md is orphaned") {
		t.Fatalf("check: %v %v", issues, err)
	}
	sidebar, err := root.ReadFile("docs/_sidebar.md")
	if err != nil {
		t.Fatal(err)
	}
	put(t, root, "docs/_sidebar.md", string(sidebar)+"- [FAQ](/faq.md)\n- [Setup](/guides/setup.md)\n")
	if issues, err := portal.CheckSidebar(filepath.Join(root.Name(), "docs")); err != nil || len(issues) != 0 {
		t.Fatalf("linked pages still fail: %v %v", issues, err)
	}
	if files, unlinked, err := portal.Init(root, "en", false, false); err != nil || len(files) != 0 || len(unlinked) != 0 || files == nil || unlinked == nil {
		t.Fatalf("complete portal: files %v, unlinked %v, %v", files, unlinked, err)
	}
}

// The starter files are the team's from the first day. Init creates the ones that are
// missing and never replaces one that exists, so a deleted page returns with its
// defaults and everything else keeps its bytes.
func TestStarterFilesBelongToTheTeam(t *testing.T) {
	root := newPortal(t, "orders", "en")
	defaults := map[string]string{}
	for _, name := range tree(t, root) {
		raw, err := root.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		defaults[name] = string(raw)
		if strings.HasPrefix(name, "docs/assets/faber/") {
			t.Fatalf("Init wrote %s, which is not a starter file", name)
		}
	}
	for _, name := range []string{"docs/index.html", "docs/README.md", "docs/_sidebar.md", "docs/_404.md", "docs/internals/adr/README.md", "docs/.nojekyll"} {
		if _, ok := defaults[name]; !ok {
			t.Fatalf("no starter file %s among %v", name, tree(t, root))
		}
	}

	// The team makes every starter file its own, and adds a page of its own.
	edited := map[string]string{
		"docs/index.html":  "<title>Order Service</title>\n",
		"docs/README.md":   "# Order Service\n",
		"docs/_sidebar.md": "- [Home](/)\n- [Missing page](/_404.md)\n- [Decisions](/internals/adr/) <!-- adr -->\n- [Setup](/guides/setup.md)\n",
		"docs/.nojekyll":   "kept\n",
	}
	for name, body := range edited {
		put(t, root, name, body)
	}
	put(t, root, "docs/guides/setup.md", "# Setup\n")
	before := tree(t, root)
	// Once the manifest records the portal, a page that differs is simply the team's.
	for _, preview := range []bool{true, false} {
		files, unlinked, err := portal.Init(root, "en", true, preview)
		if err != nil || len(files) != 0 || len(unlinked) != 0 {
			t.Fatalf("preview=%v: complete site: %v %v %v", preview, files, unlinked, err)
		}
	}
	for name, body := range edited {
		if raw, err := root.ReadFile(name); err != nil || string(raw) != body {
			t.Fatalf("%s was replaced: %q %v", name, raw, err)
		}
	}

	// A deleted page returns as Faber writes it, and nothing else changes.
	if err := root.Remove("docs/index.html"); err != nil {
		t.Fatal(err)
	}
	for _, preview := range []bool{true, false} {
		files, _, err := portal.Init(root, "en", true, preview)
		if err != nil || !slices.Equal(files, []string{"docs/index.html"}) {
			t.Fatalf("preview=%v: deleted page: %v %v", preview, files, err)
		}
	}
	if raw, err := root.ReadFile("docs/index.html"); err != nil || string(raw) != defaults["docs/index.html"] {
		t.Fatalf("the page did not return with its defaults: %v", err)
	}
	if !slices.Equal(tree(t, root), before) {
		t.Fatalf("restoring the page changed the file list: %v", tree(t, root))
	}
	for name, body := range edited {
		if name == "docs/index.html" {
			continue
		}
		if raw, err := root.ReadFile(name); err != nil || string(raw) != body {
			t.Fatalf("%s changed while the page was restored: %q %v", name, raw, err)
		}
	}

	// Without a recorded portal the same edited page is somebody's own site.
	put(t, root, "docs/index.html", edited["docs/index.html"])
	if err := root.Remove("docs/_404.md"); err != nil {
		t.Fatal(err)
	}
	for _, preview := range []bool{true, false} {
		files, unlinked, err := portal.Init(root, "en", false, preview)
		if !errors.Is(err, portal.ErrOwnPage) || len(files) != 0 || len(unlinked) != 0 {
			t.Fatalf("preview=%v: own page: %v %v %v", preview, files, unlinked, err)
		}
		if _, err := root.Stat("docs/_404.md"); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("preview=%v: a refused run restored a file: %v", preview, err)
		}
	}
	// The file as docs init creates it is nobody's customization yet, so the run goes on.
	put(t, root, "docs/index.html", defaults["docs/index.html"])
	if files, _, err := portal.Init(root, "en", false, false); err != nil || !slices.Equal(files, []string{"docs/_404.md"}) {
		t.Fatalf("default page without a record: %v %v", files, err)
	}
}

func TestTeamPageCarriesStaticMetadata(t *testing.T) {
	raw, err := newPortal(t, "pedidos", "pt-BR").ReadFile("docs/index.html")
	if err != nil {
		t.Fatal(err)
	}
	page := string(raw)
	// A crawler or a link preview reads these without running a script.
	for _, text := range []string{
		`<html lang="pt-BR">`,
		`<title>pedidos Docs</title>`,
		`<meta name="description" content="Documentação de pedidos">`,
		`<meta property="og:title" content="pedidos Docs">`,
		`<meta property="og:description" content="Documentação de pedidos">`,
		`<link rel="icon" type="image/svg+xml" href="data:image/svg+xml,`,
		`<link rel="stylesheet" href="assets/faber/theme.css">`,
		`<script src="assets/faber/portal.js"></script>`,
	} {
		if !strings.Contains(page, text) {
			t.Errorf("the page lacks %s", text)
		}
	}
	// Whatever Faber may change in a release stays out of the team's page.
	for _, shipped := range []string{"cdn.jsdelivr.net", "integrity", "loadSidebar", "relativePath", "search", "I18n", "copyCode", "fonts.googleapis.com", "[["} {
		if strings.Contains(page, shipped) {
			t.Errorf("the page holds the shipped setting %q", shipped)
		}
	}
	if scripts := strings.Count(page, "<script src="); scripts != 1 {
		t.Errorf("the page loads %d scripts, want the loader alone", scripts)
	}

	// The directory names the site, so its name never reaches the page as markup.
	raw, err = newPortal(t, `x"><img src=y>`, "en").ReadFile("docs/index.html")
	if err != nil {
		t.Fatal(err)
	}
	if hostile := string(raw); strings.Contains(hostile, "<img") || !strings.Contains(hostile, `<title>x-img src-y- Docs</title>`) {
		t.Fatalf("hostile directory name:\n%s", hostile)
	}
}

func TestInitNeverWritesBeforeFailing(t *testing.T) {
	for name, sidebar := range map[string]string{
		"broken link":   "- [Home](/)\n- [Lost](/lost.md)\n",
		"no links":      "Nothing here yet.\n",
		"escaping link": "- [Out](/../secret.md)\n",
	} {
		t.Run(name, func(t *testing.T) {
			root := openProject(t)
			put(t, root, "docs/_sidebar.md", sidebar)
			before := tree(t, root)
			for _, preview := range []bool{true, false} {
				files, unlinked, err := portal.Init(root, "en", false, preview)
				if err == nil || len(files) != 0 || len(unlinked) != 0 {
					t.Fatalf("preview=%v: expected a refusal, got %v %v %v", preview, files, unlinked, err)
				}
				if after := tree(t, root); !slices.Equal(after, before) {
					t.Fatalf("preview=%v: refused run wrote %v", preview, after)
				}
			}
		})
	}
	// A sidebar link may point at a page the same run creates.
	root := openProject(t)
	put(t, root, "docs/_sidebar.md", "- [Home](/README.md)\n- [Missing page](/_404.md)\n")
	files, unlinked, err := portal.Init(root, "en", false, false)
	if err != nil || !slices.Contains(files, "docs/README.md") || len(unlinked) != 0 {
		t.Fatalf("planned target: %v %v %v", files, unlinked, err)
	}
}

func TestMissingPortal(t *testing.T) {
	root := openProject(t)
	docs := filepath.Join(root.Name(), "docs")
	calls := map[string]func() error{
		"check": func() error { _, err := portal.CheckSidebar(docs); return err },
		"serve": func() error { return portal.Serve(t.Context(), root, 0, io.Discard) },
		"list":  func() error { _, err := portal.Decisions(root); return err },
		"show":  func() error { _, _, err := portal.ReadDecision(root, "0001"); return err },
		"new":   func() error { _, err := portal.NewDecision(root, "adopt-fake-clock", "", "en", false); return err },
	}
	expect := func(stage string, want map[string]string) {
		t.Helper()
		for name, call := range calls {
			err := call()
			if !errors.Is(err, portal.ErrNoPortal) || err.Error() != "no documentation portal: "+want[name]+" is missing" {
				t.Errorf("%s, %s: %v", stage, name, err)
			}
			for _, raw := range []string{"stat", "open", "no such file"} {
				if err != nil && strings.Contains(err.Error(), raw) {
					t.Errorf("%s, %s: system call text in %q", stage, name, err)
				}
			}
		}
	}
	expect("no docs", map[string]string{"check": "docs/", "serve": "docs/index.html", "list": "docs/_sidebar.md", "show": "docs/_sidebar.md", "new": "docs/_sidebar.md"})
	put(t, root, "docs/guide.md", "# Guide\n")
	expect("no sidebar", map[string]string{"check": "docs/_sidebar.md", "serve": "docs/index.html", "list": "docs/_sidebar.md", "show": "docs/_sidebar.md", "new": "docs/_sidebar.md"})
	if names := tree(t, root); !slices.Equal(names, []string{"docs/guide.md"}) {
		t.Fatalf("failed commands wrote %v", names)
	}

	// An existing portal with another problem is not reported as missing.
	put(t, root, "docs/_sidebar.md", "- [Guide](/guide.md)\n")
	if _, err := portal.Decisions(root); err == nil || errors.Is(err, portal.ErrNoPortal) || !strings.Contains(err.Error(), "<!-- adr -->") {
		t.Fatalf("unmarked catalog: %v", err)
	}
	if issues, err := portal.CheckSidebar(docs); err != nil || len(issues) != 0 {
		t.Fatalf("valid sidebar: %v %v", issues, err)
	}
}

func TestCatalogToleratesTextAfterTheTable(t *testing.T) {
	root := openProject(t)
	if _, _, err := portal.Init(root, "en", false, false); err != nil {
		t.Fatal(err)
	}
	const index = "docs/internals/adr/README.md"
	shipped, err := root.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	const footer = "\nSuperseded decisions stay listed.\n\n| Not | a | decision | row | here |\n"
	put(t, root, index, "\n\n"+string(shipped)+footer)
	if entries, err := portal.Decisions(root); err != nil || len(entries) != 0 {
		t.Fatalf("empty catalog with a footer: %v %v", entries, err)
	}
	for i, slug := range []string{"adopt-fake-clock", "retire-legacy-queue"} {
		d, err := portal.NewDecision(root, slug, "", "en", false)
		if err != nil || d.ID != []string{"0001", "0002"}[i] {
			t.Fatalf("%s: %+v %v", slug, d, err)
		}
	}
	got, err := root.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	today := time.Now().Format(time.DateOnly)
	rows := "| 0001 | [adopt fake clock](0001-adopt-fake-clock.md) | Proposed | " + today + " | — |\n" +
		"| 0002 | [retire legacy queue](0002-retire-legacy-queue.md) | Proposed | " + today + " | — |\n"
	if string(got) != "\n\n"+string(shipped)+rows+footer {
		t.Fatalf("rows are not inside the table:\n%s", got)
	}
	entries, err := portal.Decisions(root)
	if err != nil || len(entries) != 2 || entries[1].Path != "docs/internals/adr/0002-retire-legacy-queue.md" {
		t.Fatalf("catalog after two decisions: %+v %v", entries, err)
	}

	// A malformed row is still refused, at its real line in the file.
	line := strings.Count("\n\n"+string(shipped)+rows, "\n") + 1
	put(t, root, index, "\n\n"+string(shipped)+rows+"| 0003 | broken |\n"+footer)
	if _, err := portal.Decisions(root); err == nil || !strings.Contains(err.Error(), index+":"+strconv.Itoa(line)+": expected one catalog row") {
		t.Fatalf("malformed row at line %d: %v", line, err)
	}
	// A listed decision without its file names the file, not a system call.
	if err := root.Remove("docs/internals/adr/0002-retire-legacy-queue.md"); err != nil {
		t.Fatal(err)
	}
	put(t, root, index, "\n\n"+string(shipped)+rows+footer)
	_, err = portal.Decisions(root)
	if err == nil || err.Error() != index+":"+strconv.Itoa(line-1)+": docs/internals/adr/0002-retire-legacy-queue.md is missing" {
		t.Fatalf("missing decision file: %v", err)
	}
}

func TestCatalogRequiresVisibleTable(t *testing.T) {
	root := openProject(t)
	if _, _, err := portal.Init(root, "en", false, false); err != nil {
		t.Fatal(err)
	}
	const index = "docs/internals/adr/README.md"
	const table = "| ID | Decision | Status | Date | Relationships |\n| --- | --- | --- | --- | --- |\n"
	const example = "<div hidden>\n\nExample\n" + table + "\n</div>\n\n"
	put(t, root, index, example)
	if _, err := portal.NewDecision(root, "use-utc", "Use UTC", "en", false); err == nil {
		t.Fatal("registered a decision in a hidden example")
	}
	const live = example + "Current decisions\n" + table
	put(t, root, index, live)
	d, err := portal.NewDecision(root, "use-utc", "Use UTC", "en", false)
	if err != nil {
		t.Fatal(err)
	}
	got, err := root.ReadFile(index)
	if err != nil || string(got) != live+"| 0001 | [Use UTC](0001-use-utc.md) | Proposed | "+d.Date+" | — |\n" {
		t.Fatalf("expected the new row only in the visible table: %q (%v)", got, err)
	}
}

func TestCatalogKeepsWindowsLineEndings(t *testing.T) {
	root := openProject(t)
	if _, _, err := portal.Init(root, "en", false, false); err != nil {
		t.Fatal(err)
	}
	const index = "docs/internals/adr/README.md"
	shipped, err := root.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	// No final newline after the rule, and text follows only after a blank line.
	body := strings.ReplaceAll(strings.TrimSuffix(string(shipped), "\n"), "\n", "\r\n")
	put(t, root, index, body)
	if _, err := portal.NewDecision(root, "adopt-fake-clock", "Adopt a fake clock", "en", false); err != nil {
		t.Fatal(err)
	}
	got, err := root.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	row := "| 0001 | [Adopt a fake clock](0001-adopt-fake-clock.md) | Proposed | " + time.Now().Format(time.DateOnly) + " | — |\r\n"
	if string(got) != body+"\r\n"+row {
		t.Fatalf("unexpected catalog:\n%q", got)
	}
}

func TestPortalNavigationExamples(t *testing.T) {
	root := openProject(t)
	if _, _, err := portal.Init(root, "en", false, false); err != nil {
		t.Fatal(err)
	}
	const marked = "- [Decisions](/internals/adr/) <!-- adr -->"
	const sample = "- [Example](/other/) <!-- adr -->"
	const sidebar = "docs/_sidebar.md"
	for _, example := range []string{
		"    " + sample,
		"~~~markdown\n" + sample + "\n~~~",
		"- [Example](/other/) `<!-- adr -->`",
	} {
		put(t, root, sidebar, example+"\n\n"+marked+"\n")
		if _, err := portal.Decisions(root); err != nil {
			t.Errorf("a marker inside code competed with the live catalog: %s: %v", example, err)
		}
	}
	put(t, root, sidebar, "- Decisions <!-- adr -->\n  [Another](/internals/adr/)\n")
	if _, err := portal.Decisions(root); err == nil {
		t.Fatal("a marker on the previous line selected an unrelated link")
	}
	put(t, root, sidebar, marked+"\n\n<!-- [Hidden](/guide.md) -->\n")
	put(t, root, "docs/guide.md", "# A guide\n")
	issues, err := portal.CheckSidebar(filepath.Join(root.Name(), "docs"))
	if err != nil || len(issues) != 1 || !strings.Contains(issues[0], "guide.md is orphaned") {
		t.Fatal("a commented-out link kept a page reachable", issues, err)
	}
}
