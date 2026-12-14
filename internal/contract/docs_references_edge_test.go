package contract_test

import (
	"bytes"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/templates"
)

// docsifyCases are the edge cases of the two ports, in a file that the portal
// check also reads: scripts/test-portal.sh compiles each of them with the
// Docsify that the loader names and compares what it gives with this file.
type docsifyCases struct {
	Headings []struct {
		Name     string   `json:"name"`
		Headings []string `json:"headings"`
		Docsify  []string `json:"docsify"`
		GitHub   []string `json:"github"` // absent when the case is about Docsify alone
	} `json:"headings"`
	Links []struct {
		Name   string `json:"name"`
		Page   string `json:"page"`
		Link   string `json:"link"`
		Href   string `json:"href"` // what Docsify writes for a link, absent for an image
		File   string `json:"file"`
		Anchor string `json:"anchor"`
	} `json:"links"`
}

func readDocsifyCases(t *testing.T) docsifyCases {
	t.Helper()
	raw, err := os.ReadFile("testdata/docsify.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases docsifyCases
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&cases); err != nil {
		t.Fatalf("testdata/docsify.json: %v", err)
	}
	if len(cases.Headings) == 0 || len(cases.Links) == 0 {
		t.Fatalf("testdata/docsify.json has %d heading cases and %d link cases", len(cases.Headings), len(cases.Links))
	}
	return cases
}

// TestDocsReferencesHeadingIDs pins both slug functions. The Docsify column is
// what the portal check reads in a browser.
func TestDocsReferencesHeadingIDs(t *testing.T) {
	for _, tc := range readDocsifyCases(t).Headings {
		t.Run(tc.Name, func(t *testing.T) {
			src := ""
			for _, h := range tc.Headings {
				src += "## " + h + "\n\n"
			}
			doc := parseMarkdown("case.md", src)
			if len(doc.headings) != len(tc.Headings) {
				t.Fatalf("parsed %d headings, want %d", len(doc.headings), len(tc.Headings))
			}
			for _, h := range doc.headings {
				if r, found := docsifyUnported(h.text); found {
					t.Fatalf("the port does not answer for %q in %q", r, h.text)
				}
			}
			if got := docsifyHeadingIDs(doc.headings); !slices.Equal(got, tc.Docsify) {
				t.Errorf("Docsify ids = %q, want %q", got, tc.Docsify)
			}
			if tc.GitHub == nil {
				return
			}
			if got := githubHeadingIDs(doc.headings); !slices.Equal(got, tc.GitHub) {
				t.Errorf("GitHub ids = %q, want %q", got, tc.GitHub)
			}
		})
	}
}

// TestDocsReferencesLinkTargets pins the file and the heading that a link or
// an image of a page reaches, and that the address Docsify writes for the
// link reaches the same ones.
func TestDocsReferencesLinkTargets(t *testing.T) {
	for _, tc := range readDocsifyCases(t).Links {
		t.Run(tc.Name, func(t *testing.T) {
			doc := parseMarkdown("docs/"+tc.Page, tc.Link+"\n")
			if len(doc.refs) != 1 || len(doc.problems) != 0 {
				t.Fatalf("parsed %d references with problems %q, want one reference", len(doc.refs), doc.problems)
			}
			want := refTarget{file: "docs/" + tc.File, anchor: tc.Anchor}
			if doc.refs[0].kind == refLink {
				want.flavor = docsifySlugs
			}
			got, err := resolveDocsifyRef(tc.Page, false, doc.refs[0])
			if err != nil || got != want {
				t.Errorf("%s on %s reaches %+v (%v), want %+v", tc.Link, tc.Page, got, err, want)
			}
			if (tc.Href == "") != (doc.refs[0].kind == refImage) {
				t.Fatalf("a link names the address Docsify writes for it and an image names none: %q", tc.Href)
			}
			if tc.Href == "" {
				return
			}
			route, found := strings.CutPrefix(tc.Href, "#")
			if !found {
				t.Fatalf("the address %q does not start with #", tc.Href)
			}
			if got, err := resolveDocsifyRoute(route); err != nil || got != want {
				t.Errorf("the address %s reaches %+v (%v), want %+v", tc.Href, got, err, want)
			}
		})
	}
}

// docsReferencesFixture is a minimal repository that passes every check.
func docsReferencesFixture() (map[string]string, []templates.File) {
	files := map[string]string{
		"docs/README.md": strings.Join([]string{
			"# Home",
			"",
			"## Start Here",
			"",
			`<img src="assets/logo.png" alt="logo" />`,
			"",
			"Read the [Guide](/guides/setup.md#setup-1), the [ADRs](/internals/adr/), and [this section](#start-here).",
			"Cites `TestAlpha` and `FuzzBeta`; `Fuzz*` and `go test -run TestTypo` are not names.",
			"",
			"- A list item with a fence:",
			"",
			"  ```markdown",
			"  [fenced](/missing-in-list-fence.md) `TestFencedNotChecked`",
			"  ```",
			"",
			"~~~",
			"[tilde](/missing-in-tilde-fence.md)",
			"~~~",
			"",
			"<!-- [commented](/missing-in-comment.md) -->",
			"Inline code `[code](/missing-in-code.md)` and an escaped \\[bracket](/missing-escaped.md).",
			"Portal: https://opus-domini.github.io/faber/#/guides/setup?id=setup and [repo](https://github.com/opus-domini/faber/blob/main/CONTRIBUTING.md#workflow--tracks).",
			"External: [Go](https://go.dev) and [mail](mailto:dev@example.com).",
		}, "\n"),
		"docs/assets/faber/portal.js": "const DOCSIFY = { src: 'https://cdn.jsdelivr.net/npm/docsify@5.1.0/dist/docsify.min.js' };\nconst settings = { relativePath: true };\n",
		"docs/_sidebar.md": strings.Join([]string{
			"- Get started",
			"  - [Home](/)",
			"- Project structure",
			"  - [Service](/project/service.md)",
			"- Engineering workflow",
			"  - [Sessions](/workflow/sessions.md)",
			"- Practical guides",
			"  - [Guide](/guides/setup.md)",
			"- Reference",
			"  - [Manifest](/reference/manifest.md)",
			"- Inside Faber",
			"  - [Internals](/internals/architecture.md)",
			"  - [ADRs](/internals/adr/) <!-- adr -->",
			"",
		}, "\n"),
		"docs/project/service.md":   "# Service\n",
		"docs/workflow/sessions.md": "# Sessions\n",
		"docs/_404.md":              "# Page Not Found\n\nStart from the [Overview](/).\n",
		"docs/assets/logo.png":      "png",
		"docs/guides/setup.md": strings.Join([]string{
			"# Setup Guide",
			"",
			"## Setup",
			"",
			"## Setup",
			"",
			"![diagram](../assets/logo.png) Back to [ADR 0001](../internals/adr/0001-first.md#_1-context).",
		}, "\n"),
		"docs/internals/adr/README.md":     "# ADRs\n\n| ID | Decision |\n|---|---|\n| 0001 | [First](0001-first.md) |\n",
		"docs/internals/adr/0001-first.md": "# ADR 0001: First\n\n## 1. Context\n\nBack to [ADR Index](./)\n",
		"docs/internals/architecture.md": strings.Join([]string{
			"# Internals",
			"",
			"### Claims and their proofs",
			"",
			"| Claim | Proof (package) |",
			"|---|---|",
			"| Alpha works | `TestAlpha` and `FuzzBeta` (`internal/alpha`) |",
		}, "\n"),
		"docs/reference/manifest.md": strings.Join([]string{
			"# Manifest",
			"",
			"## Managed files",
			"",
			"| Path | Role |",
			"|---|---|",
			"| `scripts/run.sh` | Executable (`+x`): runs things |",
			"| `specs/README.md` | Layout and rules |",
			"",
			"## Editing Rules",
		}, "\n"),
		"README.md": strings.Join([]string{
			"# Fixture",
			"",
			"## Try It",
			"",
			`<a href="#try-it">Try</a> <img src="docs/assets/logo.png" alt="logo" />`,
			"See [Setup](docs/guides/setup.md#setup-1), [Contributing](CONTRIBUTING.md#workflow--tracks), and the [portal](https://opus-domini.github.io/faber/#/internals/adr/0001-first?id=_1-context).",
		}, "\n"),
		"CONTRIBUTING.md":              "# Contributing\n\n## Workflow & Tracks\n",
		"AGENTS.md":                    "# Agents\n",
		"SECURITY.md":                  "# Security\n",
		"internal/alpha/alpha_test.go": "package alpha\n\nfunc TestAlpha(t *testing.T) {}\n\nfunc FuzzBeta(f *testing.F) {}\n",
		"internal/gamma/gamma_test.go": "package gamma\n\nfunc TestGamma(t *testing.T) {}\n",
	}
	harness := []templates.File{
		{Path: "scripts/run.sh", Executable: true},
		{Path: "specs/README.md"},
	}
	return files, harness
}

func runDocsReferencesFixture(t *testing.T, files map[string]string, harness []templates.File) docsReferenceReport {
	t.Helper()
	root := writeDocsFixture(t, files)
	repo, err := os.OpenRoot(root)
	if err != nil {
		t.Fatalf("open fixture root: %v", err)
	}
	defer func() { _ = repo.Close() }()
	report, err := checkDocsReferences(repo.FS(), harness)
	if err != nil {
		t.Fatalf("checkDocsReferences: %v", err)
	}
	return report
}

func TestDocsReferencesFixtureIsClean(t *testing.T) {
	files, harness := docsReferencesFixture()
	report := runDocsReferencesFixture(t, files, harness)
	if len(report.problems) != 0 {
		t.Fatalf("expected no problems, got:\n%s", strings.Join(report.problems, "\n"))
	}
	if report.links < 15 || report.anchors < 8 || report.citedTests != 4 {
		t.Fatalf("fixture under-counted: %d links, %d anchors, %d cited tests", report.links, report.anchors, report.citedTests)
	}
}

func TestDocsReferencesDetectsBreakage(t *testing.T) {
	cases := []struct {
		name  string
		file  string
		edit  func(string) string
		drift []templates.File
		want  []string
	}{
		{
			name: "missing page",
			file: "docs/guides/setup.md",
			edit: func(s string) string { return s + "\nSee [Gone](/guides/gone.md).\n" },
			want: []string{"docs/guides/setup.md:8: link \"/guides/gone.md\": target docs/guides/gone.md does not exist"},
		},
		{
			name: "missing anchor",
			file: "docs/README.md",
			edit: func(s string) string { return s + "\n[x](/guides/setup.md#install)\n" },
			want: []string{"docs/guides/setup.md has no heading with Docsify id \"install\""},
		},
		{
			name: "duplicate heading suffix beyond the last duplicate",
			file: "docs/README.md",
			edit: func(s string) string { return s + "\n[x](/guides/setup.md?id=setup-2)\n" },
			want: []string{"has no heading with Docsify id \"setup-2\""},
		},
		{
			name: "Docsify and GitHub slugs differ",
			file: "README.md",
			edit: func(s string) string { return s + "\n[x](CONTRIBUTING.md#workflow-amp-tracks)\n" },
			want: []string{"CONTRIBUTING.md has no heading with GitHub id \"workflow-amp-tracks\""},
		},
		{
			name: "missing image",
			file: "docs/guides/setup.md",
			edit: func(s string) string { return s + "\n![x](/assets/logo.png)\n" },
			want: []string{"image \"/assets/logo.png\": target docs/guides/assets/logo.png does not exist"},
		},
		{
			name: "portal route and repository path",
			file: "README.md",
			edit: func(s string) string {
				return s + "\n[a](https://opus-domini.github.io/faber/#/guides/gone) [b](https://github.com/opus-domini/faber/tree/main/missing-dir)\n"
			},
			want: []string{"target docs/guides/gone.md does not exist", "target missing-dir does not exist"},
		},
		{
			name: "non-canonical portal URLs",
			file: "README.md",
			edit: func(s string) string {
				return s + "\n[a](https://opus-domini.github.io/faber#/guides/gone) [b](http://opus-domini.github.io/faber/#/guides/gone)\n"
			},
			want: []string{
				`link "https://opus-domini.github.io/faber#/guides/gone": portal URLs take the form`,
				`link "http://opus-domini.github.io/faber/#/guides/gone": portal URLs take the form`,
			},
		},
		{
			name: "unknown test name",
			file: "docs/guides/setup.md",
			edit: func(s string) string { return s + "\nAlso `TestUnknown`.\n" },
			want: []string{"docs/guides/setup.md:8: `TestUnknown` names no Test or Fuzz function"},
		},
		{
			name: "test in the wrong package",
			file: "docs/internals/architecture.md",
			edit: func(s string) string { return s + "\n| Gamma works | `TestGamma` (`internal/alpha`) |\n" },
			want: []string{"`TestGamma` is cited for package internal/alpha but is defined in internal/gamma"},
		},
		{
			name: "claims row without a package",
			file: "docs/internals/architecture.md",
			edit: func(s string) string { return s + "\n| Alpha again | `TestAlpha` |\n" },
			want: []string{"row must name one or more tests and exactly one package"},
		},
		{
			name:  "managed file missing from the table",
			drift: []templates.File{{Path: "scripts/run.sh", Executable: true}, {Path: "specs/README.md"}, {Path: "internal/contract/docs_test.go"}},
			want:  []string{"table is missing the managed file `internal/contract/docs_test.go`"},
		},
		{
			name: "extra row and wrong executable marker",
			file: "docs/reference/manifest.md",
			edit: func(s string) string {
				s = strings.Replace(s, "| `specs/README.md` | Layout and rules |", "| `specs/README.md` | Executable (`+x`): layout |\n| `.faber.json` | Manifest |", 1)
				return strings.Replace(s, "| `scripts/run.sh` | Executable (`+x`): runs things |", "| `scripts/run.sh` | Runs things |", 1)
			},
			want: []string{
				"`.faber.json` is not a managed file",
				"`specs/README.md` is not executable (File.Executable)",
				"`scripts/run.sh` is executable (File.Executable)",
			},
		},
		{
			name: "unknown link forms",
			file: "docs/guides/setup.md",
			edit: func(s string) string {
				return s + "\n[a](ftp://host/x) [b](//host/x) [c](page.html) [d](</guides/setup.md> \":ignore\") [e](has space.md)\n[ref]: /guides/setup.md\n<a href=\"setup.md\">raw</a>\n"
			},
			want: []string{
				"link \"ftp://host/x\": unknown link form",
				"link \"//host/x\": unknown link form",
				"Docsify renders an .html target as Markdown",
				"carries Docsify options",
				"malformed inline link",
				"reference-style link definition",
				"Docsify does not compile raw HTML hrefs",
			},
		},
		{
			name: "existing pages swapped between sections",
			file: "docs/_sidebar.md",
			edit: func(s string) string {
				return strings.NewReplacer(
					"/project/service.md", "/workflow/sessions.md",
					"/workflow/sessions.md", "/project/service.md",
				).Replace(s)
			},
			want: []string{
				`"Project structure" expects /project/`,
				`"Engineering workflow" expects /workflow/`,
			},
		},
		{
			name: "home and decision index under the wrong sections",
			file: "docs/_sidebar.md",
			edit: func(s string) string {
				return strings.NewReplacer("(/)", "(/internals/adr/)", "(/internals/adr/)", "(/)").Replace(s)
			},
			want: []string{`"Get started" expects /getting-started/`, `"Inside Faber" expects /internals/`},
		},
		{
			name: "a path beginning in the correct directory can escape it",
			file: "docs/_sidebar.md",
			edit: func(s string) string {
				return strings.Replace(s, "/guides/setup.md", "/guides/../reference/manifest.md", 1)
			},
			want: []string{`"Practical guides" expects /guides/`},
		},
		{
			name: "unmarked ADR index would disable the catalog",
			file: "docs/_sidebar.md",
			edit: func(s string) string {
				return strings.Replace(s, " <!-- adr -->", "", 1)
			},
			want: []string{"mark only the decision index with <!-- adr -->"},
		},
		{
			name: "ordinary article also marked as the ADR index",
			file: "docs/_sidebar.md",
			edit: func(s string) string {
				return strings.Replace(s, "(/guides/setup.md)", "(/guides/setup.md) <!-- adr -->", 1)
			},
			want: []string{"mark only the decision index with <!-- adr -->"},
		},
		{
			name: "individual ADR replaces the directory index",
			file: "docs/_sidebar.md",
			edit: func(s string) string {
				return strings.Replace(s, "/internals/adr/", "/internals/adr/0001-first.md", 1)
			},
			want: []string{`"Inside Faber" expects /internals/`, "missing sidebar entry /internals/adr/"},
		},
		{
			name: "duplicate section hides a missing group",
			file: "docs/_sidebar.md",
			edit: func(s string) string {
				return strings.Replace(s, "- Reference", "- Practical guides", 1)
			},
			want: []string{`duplicate sidebar section "Practical guides"`, `missing sidebar section "Reference"`},
		},
		{
			name: "unknown section and repeated page",
			file: "docs/_sidebar.md",
			edit: func(s string) string {
				return s + "- Misplaced\n  - [Again](/guides/setup.md)\n"
			},
			want: []string{`unknown sidebar section "Misplaced"`, "duplicate sidebar entry /guides/setup.md"},
		},
		{
			name: "link before any section",
			file: "docs/_sidebar.md",
			edit: func(s string) string {
				return "  - [Unsorted](/project/service.md)\n" + s
			},
			want: []string{"docs/_sidebar.md:1: expected one page link nested under a sidebar section"},
		},
		{
			name: "route-dependent links on pages rendered on any route",
			file: "docs/_sidebar.md",
			edit: func(s string) string { return s + "- [Relative](guides/setup.md)\n- [Here](#top)\n" },
			want: []string{"start the path with /", "same-page anchor on a page rendered on any route"},
		},
		{
			name: "escaping the root",
			file: "docs/internals/adr/0001-first.md",
			edit: func(s string) string { return s + "\n[up](../../../README.md) ![up](../../../logo.png)\n" },
			want: []string{"path escapes the docs root", "path escapes its root"},
		},
		{
			name: "Docsify configuration drift",
			file: "docs/assets/faber/portal.js",
			edit: func(s string) string {
				return strings.NewReplacer("relativePath: true", "relativePath: false", "docsify@5.1.0/", "docsify@5.2.0/").Replace(s)
			},
			want: []string{
				`docs/assets/faber/portal.js: "/docsify@5.1.0/" not found`,
				`docs/assets/faber/portal.js: "relativePath: true" not found`,
			},
		},
		{
			name: "setext heading",
			file: "docs/guides/setup.md",
			edit: func(s string) string { return s + "\n\nUnderlined\n---\n" },
			want: []string{"setext heading underline"},
		},
		{
			name: "a line that is a heading only once its comment is blanked",
			file: "docs/guides/setup.md",
			edit: func(s string) string { return s + "\n\n#<!-- note -->Tight\n\n[tight](#tight)\n" },
			want: []string{`docs/guides/setup.md has no heading with Docsify id "tight"`},
		},
		{
			name: "a comment in a heading leaves a hyphen at the end of its id",
			file: "docs/guides/setup.md",
			edit: func(s string) string {
				return s + "\n\n## Quiet <!-- {docsify-ignore} -->\n\n[quiet](#quiet)\n"
			},
			want: []string{`docs/guides/setup.md has no heading with Docsify id "quiet"`},
		},
		{
			name: "a heading with a character the port does not answer for",
			file: "docs/guides/setup.md",
			edit: func(s string) string { return s + "\n\n## Launch 🚀 Day\n\n## From A → B\n\n## Café com Ação\n" },
			want: []string{
				`docs/guides/setup.md:`,
				`the heading has '🚀', whose place in an anchor depends on Unicode tables`,
				`the heading has '→', whose place in an anchor depends on Unicode tables`,
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files, harness := docsReferencesFixture()
			if tc.edit != nil {
				files[tc.file] = tc.edit(files[tc.file])
			}
			if tc.drift != nil {
				harness = tc.drift
			}
			report := runDocsReferencesFixture(t, files, harness)
			for _, want := range tc.want {
				assertContainsError(t, report.problems, want)
			}
		})
	}
}
