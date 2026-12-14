package contract_test

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/templates"
)

// TestDocsReferencesHeadingIDs pins both slug functions. The Docsify column
// was confirmed by compiling each case with Docsify 4.13.1's own compiler in a
// browser.
func TestDocsReferencesHeadingIDs(t *testing.T) {
	cases := []struct {
		name     string
		headings []string
		docsify  []string
		github   []string
	}{
		{
			name:     "code spans lose their punctuation",
			headings: []string{"ADR 0002: `.faber.json` Manifest and Safe Evolution (`faber update`)"},
			docsify:  []string{"adr-0002-faberjson-manifest-and-safe-evolution-faber-update"},
			github:   []string{"adr-0002-faberjson-manifest-and-safe-evolution-faber-update"},
		},
		{
			name:     "leading digit gets an underscore in Docsify only",
			headings: []string{"3. Adopt an Existing Repository"},
			docsify:  []string{"_3-adopt-an-existing-repository"},
			github:   []string{"3-adopt-an-existing-repository"},
		},
		{
			name:     "leading digit before a hyphen",
			headings: []string{"3-Way SHA-256 Decision Tree"},
			docsify:  []string{"_3-way-sha-256-decision-tree"},
			github:   []string{"3-way-sha-256-decision-tree"},
		},
		{
			name:     "path in a code span",
			headings: []string{"Why `internal/cli/style.go` (Zero-Dep ANSI) over a TUI Framework"},
			docsify:  []string{"why-internalclistylego-zero-dep-ansi-over-a-tui-framework"},
			github:   []string{"why-internalclistylego-zero-dep-ansi-over-a-tui-framework"},
		},
		{
			name:     "Docsify collapses hyphen runs and GitHub does not",
			headings: []string{"5. Using `faber -C path`, Running `faber check`, and `NO_COLOR`"},
			docsify:  []string{"_5-using-faber-c-path-running-faber-check-and-no_color"},
			github:   []string{"5-using-faber--c-path-running-faber-check-and-no_color"},
		},
		{
			name:     "dotted section number",
			headings: []string{"2.1 Unified Local Workspace (`.work/`) and 3-Bucket Artifact Policy"},
			docsify:  []string{"_21-unified-local-workspace-work-and-3-bucket-artifact-policy"},
			github:   []string{"21-unified-local-workspace-work-and-3-bucket-artifact-policy"},
		},
		{
			name:     "underscore and equals sign inside a code span",
			headings: []string{"3. Manifest Records `SHA` Digests and `schema_version = 3`"},
			docsify:  []string{"_3-manifest-records-sha-digests-and-schema_version-3"},
			github:   []string{"3-manifest-records-sha-digests-and-schema_version--3"},
		},
		{
			name:     "hash sign in text",
			headings: []string{"1. Reading `faber check` or Record Checks for Rule #1"},
			docsify:  []string{"_1-reading-faber-check-or-record-checks-for-rule-1"},
			github:   []string{"1-reading-faber-check-or-record-checks-for-rule-1"},
		},
		{
			name:     "asterisk in a code span",
			headings: []string{"Run Focused Tests and Every Native `Fuzz*` Target"},
			docsify:  []string{"run-focused-tests-and-every-native-fuzz-target"},
			github:   []string{"run-focused-tests-and-every-native-fuzz-target"},
		},
		{
			name:     "ampersand becomes amp in Docsify",
			headings: []string{"Workflow & Proportionality Tracks"},
			docsify:  []string{"workflow-amp-proportionality-tracks"},
			github:   []string{"workflow--proportionality-tracks"},
		},
		{
			name:     "parenthesized count",
			headings: []string{"Widgets (3 Rules)"},
			docsify:  []string{"widgets-3-rules"},
			github:   []string{"widgets-3-rules"},
		},
		{
			name:     "escaped angle brackets in a code span",
			headings: []string{"`specs/<slug>` Layout"},
			docsify:  []string{"specsltsluggt-layout"},
			github:   []string{"specsslug-layout"},
		},
		{
			name:     "raw HTML tag is stripped",
			headings: []string{"Use <version> Here"},
			docsify:  []string{"use-here"},
			github:   []string{"use--here"},
		},
		{
			name:     "quotes are escaped before slugging",
			headings: []string{`Faber's "Quoted" CLI`},
			docsify:  []string{"faber39s-quotquotedquot-cli"},
			github:   []string{"fabers-quoted-cli"},
		},
		{
			name:     "existing entity is kept",
			headings: []string{"Already &amp; Encoded"},
			docsify:  []string{"already-amp-encoded"},
			github:   []string{"already--encoded"},
		},
		{
			name:     "intraword underscores are text",
			headings: []string{"snake_case_name Setting"},
			docsify:  []string{"snake_case_name-setting"},
			github:   []string{"snake_case_name-setting"},
		},
		{
			name:     "emphasis delimiters vanish",
			headings: []string{"_Emphasis_ and __Strong__ and **Bold** Words"},
			docsify:  []string{"emphasis-and-strong-and-bold-words"},
			github:   []string{"emphasis-and-strong-and-bold-words"},
		},
		{
			name:     "link keeps its label",
			headings: []string{"See [CLI Commands](/reference/cli.md) Now"},
			docsify:  []string{"see-cli-commands-now"},
			github:   []string{"see-cli-commands-now"},
		},
		{
			name:     "Docsify id option and ignore marker",
			headings: []string{"Custom Anchor :id=my-anchor", "Ignored Sub-Headings {docsify-ignore}"},
			docsify:  []string{"my-anchor", "ignored-sub-headings"},
			github:   []string{"custom-anchor-idmy-anchor", "ignored-sub-headings-docsify-ignore"},
		},
		{
			name:     "closing hashes and a hash inside a word",
			headings: []string{"Closing Hashes ##", "C# Notes"},
			docsify:  []string{"closing-hashes", "c-notes"},
			github:   []string{"closing-hashes", "c-notes"},
		},
		{
			name:     "Unicode punctuation and case",
			headings: []string{"Em—Dash “Quotes”", "Ünïcödé Heading", "2024 Roadmap"},
			docsify:  []string{"emdash-quotes", "Ünïcödé-heading", "_2024-roadmap"},
			github:   []string{"emdash-quotes", "ünïcödé-heading", "2024-roadmap"},
		},
		{
			name:     "duplicate counters differ",
			headings: []string{"Setup", "Setup", "Setup-1", "Setup"},
			docsify:  []string{"setup", "setup-1", "setup-1", "setup-2"},
			github:   []string{"setup", "setup-1", "setup-1-1", "setup-2"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := ""
			for _, h := range tc.headings {
				src += "## " + h + "\n\n"
			}
			doc := parseMarkdown("case.md", src)
			if len(doc.headings) != len(tc.headings) {
				t.Fatalf("parsed %d headings, want %d", len(doc.headings), len(tc.headings))
			}
			if got := docsifyHeadingIDs(doc.headings); !slices.Equal(got, tc.docsify) {
				t.Errorf("Docsify ids = %q, want %q", got, tc.docsify)
			}
			if got := githubHeadingIDs(doc.headings); !slices.Equal(got, tc.github) {
				t.Errorf("GitHub ids = %q, want %q", got, tc.github)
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
		"docs/assets/faber/portal.js": "const DOCSIFY = { src: 'https://cdn.jsdelivr.net/npm/docsify@4.13.1/lib/docsify.min.js' };\nconst settings = { relativePath: true };\n",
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
			want:  []string{"table is missing the managed harness file `internal/contract/docs_test.go`"},
		},
		{
			name: "extra row and wrong executable marker",
			file: "docs/reference/manifest.md",
			edit: func(s string) string {
				s = strings.Replace(s, "| `specs/README.md` | Layout and rules |", "| `specs/README.md` | Executable (`+x`): layout |\n| `.faber.json` | Manifest |", 1)
				return strings.Replace(s, "| `scripts/run.sh` | Executable (`+x`): runs things |", "| `scripts/run.sh` | Runs things |", 1)
			},
			want: []string{
				"`.faber.json` is not a managed harness file",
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
				return strings.NewReplacer("relativePath: true", "relativePath: false", "docsify@4.13.1/lib", "docsify@5.0.0/dist").Replace(s)
			},
			want: []string{
				`docs/assets/faber/portal.js: "/docsify@4.13.1/" not found`,
				`docs/assets/faber/portal.js: "relativePath: true" not found`,
			},
		},
		{
			name: "setext heading",
			file: "docs/guides/setup.md",
			edit: func(s string) string { return s + "\n\nUnderlined\n---\n" },
			want: []string{"setext heading underline"},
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
