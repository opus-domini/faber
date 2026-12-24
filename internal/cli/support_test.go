package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/templates"
)

func TestCatalogCommands(t *testing.T) {
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init", "--docs-lang", "pt-BR")
	cliResult(t, 1, "adr", "new", "limit-work")
	cliResult(t, 0, "docs", "init")
	if err := os.Rename("docs/internals/adr", "docs/decisions"); err != nil {
		t.Fatal(err)
	}
	const sidebar = "docs/_sidebar.md"
	const index = "docs/decisions/README.md"
	const link = "- [Decisions](/decisions/) <!-- adr -->\n"
	putFile(t, sidebar, link)
	before, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	cliResult(t, 0, "adr", "new", "limit-work", "--dry-run", "--json")
	assertFile(t, index, string(before))
	first := "docs/decisions/0001-limit-work.md"
	assertMissing(t, first)
	cliResult(t, 64, "adr", "new", "../outside")
	cliResult(t, 64, "adr", "new", "limit-work", "--title", "bad|title")
	cliResult(t, 0, "adr", "new", "limit-work", "--title", "Limite de trabalho")
	b, err := os.ReadFile(first)
	if err != nil || !strings.Contains(string(b), "## 1. Contexto") {
		t.Fatal(err, string(b))
	}
	cliResult(t, 1, "adr", "new", "limit-work")
	cliResult(t, 0, "adr", "new", "other", "--json")
	if out := cliResult(t, 0, "adr", "list", "--json"); !strings.Contains(out, "0002-other.md") || !strings.Contains(out, "Limite de trabalho") {
		t.Fatal(out)
	}
	cliResult(t, 0, "adr", "list")
	cliResult(t, 0, "docs", "check")
	assertFile(t, first, string(b))
	putFile(t, "docs/decisions/0003-orphan.md", "orphan")
	cliResult(t, 1, "adr", "new", "more")
	putFile(t, index, string(before)+"| 0001 | broken |\n")
	cliResult(t, 1, "adr", "list")
	putFile(t, sidebar, link+link)
	cliResult(t, 1, "adr", "list")
	putFile(t, sidebar, "- [Other](/../private/) <!-- adr -->\n")
	cliResult(t, 1, "adr", "new", "more")
}

func TestNativePreview(t *testing.T) {
	t.Chdir(t.TempDir())
	const base = ".work/tmp/previews/"
	const path = base + "check this.html"
	const banner = `<header data-faber-preview="non-authoritative">Non-Authoritative Preview. Source: specs/2026-12/13-expire-stale-reservations/requirements.md</header>`
	putFile(t, ".agents/skills/faber-preview/scripts/check-preview.sh", "touch unexpected")
	putFile(t, "specs/2026-12/13-expire-stale-reservations/requirements.md", "# Scope")
	putFile(t, path, banner)
	refusal := func(target string) string {
		t.Helper()
		var diag bytes.Buffer
		if code := execute(t.Context(), strings.NewReader(""), io.Discard, &diag, []string{"preview", "check", target}, defaultDeps()); code != 1 {
			t.Fatalf("%s: exit=%d %s", target, code, diag.String())
		}
		return diag.String()
	}
	// A preview is vouched for only where Git ignores .work/, so it cannot reach a commit.
	if got := refusal(path); got != "Error: .gitignore does not protect .work/. Run `faber work prepare` to add the rule\n" {
		t.Fatal(got)
	}
	putFile(t, ".gitignore", ".work/\n")
	if out := cliResult(t, 0, "preview", "check", path, "--json"); !strings.Contains(out, "check%20this.html") {
		t.Fatal(out)
	}
	cliResult(t, 0, "preview", "check", path)
	assertMissing(t, "unexpected")
	cliResult(t, 1, "preview", "check", base+"../previews/check this.html")
	// Each refusal is said in Faber's words, once, without the guard's own label.
	for content, want := range map[string]string{
		`<header data-faber-preview="non-authoritative">Non-Authoritative Preview. Source: specs/{YYYY-MM}/{DD}-{slug}/plan.md</header>`: "Error: the banner still shows the placeholder source. Name the record this preview comes from: ",
		"<header>Source: specs/2026-12/13-expire-stale-reservations/requirements.md</header>":                                            "Error: missing required banner marker ",
	} {
		putFile(t, path, content)
		if got := refusal(path); !strings.HasPrefix(got, want) {
			t.Fatalf("got %q, want prefix %q", got, want)
		}
	}
	if got := refusal(base + "absent/view.html"); got != "Error: no preview at "+base+"absent/view.html\n" {
		t.Fatal(got)
	}
	for _, bad := range []string{"", "missing", banner + `<script src="https://example.org"></script>`, banner + `<script src = "https://example.org/lib.js"></script>`,
		banner + "<script\n src='//example.org/script'></script>", banner + `<img src='https://example.org/image'>`,
		banner + `<style>div { background: url( "//example.org/x" ) }</style>`,
		banner + `<script>fetch('/')</script>`} {
		putFile(t, path, bad)
		cliResult(t, 1, "preview", "check", path, "--json")
	}
	if err := os.Symlink("..", base+"link"); err != nil {
		t.Fatal(err)
	}
	cliResult(t, 1, "preview", "check", base+"link/previews/check this.html")
}

// A new preview is a copy of the shipped template that names its source. It never
// replaces a file, leaves its directory or repeats what the record says.
func TestNewPreview(t *testing.T) {
	draftProject(t)
	const view = ".work/tmp/previews/dates/view.html"
	create := func(args ...string) []string { return append([]string{"preview", "new"}, args...) }
	before := projectTree(t)
	contains(t, cliResult(t, 0, create(view, "--source", scopeFile, "--dry-run")...), "Dry run. No files written.")
	for _, args := range [][]string{
		{"docs/test/view.html", "--source", scopeFile},
		{".work/tmp/previews/view.html", "--source", scopeFile},
		{".work/tmp/previews/dates/../view.html", "--source", scopeFile},
		{".work/tmp/previews/dates/view.md", "--source", scopeFile},
		{view, "--source", testADR},
		{view, "--source", strings.Replace(scopeFile, "requirements", "review", 1)},
		{view},
	} {
		cliFailure(t, create(args...)...)
	}
	cliError(t, create(view, "--source", strings.Replace(scopeFile, "requirements", "plan", 1))...)
	if !maps.Equal(before, projectTree(t)) {
		t.Fatal("a refused preview changed the project")
	}

	var created struct {
		URL    string `json:"url"`
		Source string `json:"source"`
	}
	if err := json.Unmarshal([]byte(cliResult(t, 0, create(view, "--source", scopeFile, "--json")...)), &created); err != nil || created.Source != scopeFile || !strings.HasSuffix(created.URL, "/"+view) {
		t.Fatal(err, created)
	}
	shell := readFile(t, view)
	contains(t, shell, `data-faber-preview="non-authoritative"`, "Non-Authoritative Preview", "<code>"+scopeFile+"</code>")
	without(t, shell, "{YYYY-MM}", "Protect the customer.")
	contains(t, cliResult(t, 0, "preview", "check", view), created.URL)
	contains(t, cliError(t, create(view, "--source", scopeFile)...), view+" exists. Choose another name")
	assertFile(t, view, shell)

	if err := os.Symlink("../../../docs", ".work/tmp/previews/out"); err != nil {
		t.Fatal(err)
	}
	cliError(t, create(".work/tmp/previews/out/view.html", "--source", scopeFile)...)
	assertMissing(t, "docs/view.html")
	putFile(t, ".gitignore", "")
	contains(t, cliError(t, create(".work/tmp/previews/dates/next.html", "--source", scopeFile)...), "faber work prepare")
}

func TestAdvertisedOperations(t *testing.T) {
	var result versionOutput
	if err := json.Unmarshal([]byte(cliResult(t, 0, "version", "--json")), &result); err != nil {
		t.Fatal(err)
	}
	if !slices.IsSorted(result.Capabilities) || slices.Contains(result.Capabilities, "spec") {
		t.Fatal(result)
	}
	for _, operation := range []string{"spec new", "requirements check", "execution record", "review record", "preview check", "status", "ui", "research new", "adr new", "docs serve", "work clean"} {
		if !slices.Contains(result.Capabilities, operation) {
			t.Fatalf("missing %s in %v", operation, result)
		}
	}
}

func TestShippedSkillOperations(t *testing.T) {
	files, err := templates.CanonicalHarnessFiles()
	if err != nil {
		t.Fatal(err)
	}
	root := newRoot(defaultDeps())
	supported := capabilities(root)
	commands := regexp.MustCompile("(?m)(?:^|`)faber (?:-C \"<root>\" )?([a-z]+(?: [a-z]+)?)([^`\\n]*)")
	flags := regexp.MustCompile(`(?:^| )--([a-z-]+)`)
	used := map[string]bool{}
	for _, file := range files {
		if !strings.HasSuffix(file.Path, ".md") {
			continue
		}
		for _, m := range commands.FindAllStringSubmatch(string(file.Content), -1) {
			if !slices.Contains(supported, m[1]) {
				// A record is also named by its command group alone, as in `faber plan`.
				// Nothing may be left over: `faber plan mend` names no command at all.
				if group, rest, err := root.Find(strings.Fields(m[1])); err != nil || len(rest) != 0 || group == root || !group.HasSubCommands() || m[2] != "" {
					t.Errorf("%s: unknown command %s", file.Path, m[1])
				}
				continue
			}
			used[m[1]] = true
			cmd, _, err := root.Find(strings.Fields(m[1]))
			if err != nil {
				t.Fatal(err)
			}
			// A skill may send the agent to a command's own help, which every command has.
			cmd.InitDefaultHelpFlag()
			for _, flag := range flags.FindAllStringSubmatch(m[2], -1) {
				if cmd.Flag(flag[1]) == nil {
					t.Errorf("%s: unknown %s flag %s", file.Path, m[1], flag[1])
				}
			}
		}
	}
	for _, kind := range artifactKinds {
		for _, action := range operationsOf(kind) {
			if !used[kind+" "+action] {
				t.Errorf("missing skill command %s %s", kind, action)
			}
		}
	}
	for _, op := range []string{"spec new", "execution record", "review record",
		"docs init", "docs serve", "docs check", "adr list", "adr show", "adr new", "adr check", "preview check", "status", "ui", "check", "config show", "work prepare"} {
		if !used[op] {
			t.Errorf("missing skill operation %s", op)
		}
	}
}
