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
// browser; the first cases are real headings from docs/ and CONTRIBUTING.md.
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
			name:     "parenthesized count",
			headings: []string{"Base Invariants (14 Rules)"},
			docsify:  []string{"base-invariants-14-rules"},
			github:   []string{"base-invariants-14-rules"},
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
			headings: []string{"5. Empty `go test -run`, Initial `make tidy`, and `GOTOOLCHAIN`"},
			docsify:  []string{"_5-empty-go-test-run-initial-make-tidy-and-gotoolchain"},
			github:   []string{"5-empty-go-test--run-initial-make-tidy-and-gotoolchain"},
		},
		{
			name:     "dotted section number",
			headings: []string{"2.1 Unified Local Workspace (`.work/`) and 3-Bucket Artifact Policy"},
			docsify:  []string{"_21-unified-local-workspace-work-and-3-bucket-artifact-policy"},
			github:   []string{"21-unified-local-workspace-work-and-3-bucket-artifact-policy"},
		},
		{
			name:     "underscore and equals sign inside a code span",
			headings: []string{"3. SQLite Starter Omits `WAL` Mode and `foreign_keys = ON`"},
			docsify:  []string{"_3-sqlite-starter-omits-wal-mode-and-foreign_keys-on"},
			github:   []string{"3-sqlite-starter-omits-wal-mode-and-foreign_keys--on"},
		},
		{
			name:     "hash sign in text",
			headings: []string{"1. Hitting `depguard` or Strict Linters on Feature #1"},
			docsify:  []string{"_1-hitting-depguard-or-strict-linters-on-feature-1"},
			github:   []string{"1-hitting-depguard-or-strict-linters-on-feature-1"},
		},
		{
			name:     "asterisk in a code span",
			headings: []string{"Add Behavioral Tests and Your First Native `Fuzz*` Target"},
			docsify:  []string{"add-behavioral-tests-and-your-first-native-fuzz-target"},
			github:   []string{"add-behavioral-tests-and-your-first-native-fuzz-target"},
		},
		{
			name:     "ampersand becomes amp in Docsify",
			headings: []string{"Workflow & Proportionality Tracks"},
			docsify:  []string{"workflow-amp-proportionality-tracks"},
			github:   []string{"workflow--proportionality-tracks"},
		},
		{
			name:     "escaped angle brackets in a code span",
			headings: []string{"`pkg/<pkg>` Layout"},
			docsify:  []string{"pkgltpkggt-layout"},
			github:   []string{"pkgpkg-layout"},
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
			"Read the [Guide](/guide/setup.md#setup-1), the [ADRs](/adr/), and [this section](#start-here).",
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
			"Portal: https://opus-domini.github.io/faber/#/guide/setup?id=setup and [repo](https://github.com/opus-domini/faber/blob/main/CONTRIBUTING.md#workflow--tracks).",
			"External: [Go](https://go.dev) and [mail](mailto:dev@example.com).",
		}, "\n"),
		"docs/index.html":      "<script>window.$docsify = { relativePath: true };</script>\n<script src=\"https://cdn.jsdelivr.net/npm/docsify@4.13.1/lib/docsify.min.js\"></script>\n",
		"docs/_sidebar.md":     "- [Home](/)\n- [Guide](/guide/setup.md)\n- [ADRs](/adr/)\n",
		"docs/_404.md":         "# Page Not Found\n\nStart from the [Overview](/).\n",
		"docs/assets/logo.png": "png",
		"docs/guide/setup.md": strings.Join([]string{
			"# Setup Guide",
			"",
			"## Setup",
			"",
			"## Setup",
			"",
			"![diagram](../assets/logo.png) Back to [ADR 0001](../adr/0001-first.md#_1-context).",
		}, "\n"),
		"docs/adr/README.md":     "# ADRs\n\n| ID | Decision |\n|---|---|\n| 0001 | [First](0001-first.md) |\n",
		"docs/adr/0001-first.md": "# ADR 0001: First\n\n## 1. Context\n\nBack to [ADR Index](./)\n",
		"docs/architecture/overview.md": strings.Join([]string{
			"# Internals",
			"",
			"### Claims and Their Proofs",
			"",
			"| Claim | Proof (package) |",
			"|---|---|",
			"| Alpha works | `TestAlpha` and `FuzzBeta` (`internal/alpha`) |",
		}, "\n"),
		"docs/reference/manifest.md": strings.Join([]string{
			"# Manifest",
			"",
			"## Managed Files",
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
			"See [Setup](docs/guide/setup.md#setup-1), [Contributing](CONTRIBUTING.md#workflow--tracks), and the [portal](https://opus-domini.github.io/faber/#/adr/0001-first?id=_1-context).",
		}, "\n"),
		"CONTRIBUTING.md":                   "# Contributing\n\n## Workflow & Tracks\n",
		"AGENTS.md":                         "# Agents\n",
		"SECURITY.md":                       "# Security\n",
		"internal/alpha/alpha_test.go":      "package alpha\n\nfunc TestAlpha(t *testing.T) {}\n\nfunc FuzzBeta(f *testing.F) {}\n",
		"internal/gamma/gamma_test.go":      "package gamma\n\nfunc TestGamma(t *testing.T) {}\n",
		"internal/templates/x_test.go.tmpl": "package x\n\nfunc TestGenerated(t *testing.T) {}\n",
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
			file: "docs/guide/setup.md",
			edit: func(s string) string { return s + "\nSee [Gone](/guide/gone.md).\n" },
			want: []string{"docs/guide/setup.md:8: link \"/guide/gone.md\": target docs/guide/gone.md does not exist"},
		},
		{
			name: "missing anchor",
			file: "docs/README.md",
			edit: func(s string) string { return s + "\n[x](/guide/setup.md#install)\n" },
			want: []string{"docs/guide/setup.md has no heading with Docsify id \"install\""},
		},
		{
			name: "duplicate heading suffix beyond the last duplicate",
			file: "docs/README.md",
			edit: func(s string) string { return s + "\n[x](/guide/setup.md?id=setup-2)\n" },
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
			file: "docs/guide/setup.md",
			edit: func(s string) string { return s + "\n![x](/assets/logo.png)\n" },
			want: []string{"image \"/assets/logo.png\": target docs/guide/assets/logo.png does not exist"},
		},
		{
			name: "portal route and repository path",
			file: "README.md",
			edit: func(s string) string {
				return s + "\n[a](https://opus-domini.github.io/faber/#/guide/gone) [b](https://github.com/opus-domini/faber/tree/main/missing-dir)\n"
			},
			want: []string{"target docs/guide/gone.md does not exist", "target missing-dir does not exist"},
		},
		{
			name: "non-canonical portal URLs",
			file: "README.md",
			edit: func(s string) string {
				return s + "\n[a](https://opus-domini.github.io/faber#/guide/gone) [b](http://opus-domini.github.io/faber/#/guide/gone)\n"
			},
			want: []string{
				`link "https://opus-domini.github.io/faber#/guide/gone": portal URLs take the form`,
				`link "http://opus-domini.github.io/faber/#/guide/gone": portal URLs take the form`,
			},
		},
		{
			name: "unknown test name",
			file: "docs/guide/setup.md",
			edit: func(s string) string { return s + "\nAlso `TestUnknown`.\n" },
			want: []string{"docs/guide/setup.md:8: `TestUnknown` names no Test or Fuzz function"},
		},
		{
			name: "test in the wrong package",
			file: "docs/architecture/overview.md",
			edit: func(s string) string { return s + "\n| Gamma works | `TestGamma` (`internal/alpha`) |\n" },
			want: []string{"`TestGamma` is cited for package internal/alpha but is defined in internal/gamma"},
		},
		{
			name: "template test does not prove a faber claim",
			file: "docs/architecture/overview.md",
			edit: func(s string) string { return s + "\n| Generated | `TestGenerated` (`internal/templates`) |\n" },
			want: []string{"`TestGenerated` is cited for package internal/templates but is defined in no *_test.go file"},
		},
		{
			name: "claims row without a package",
			file: "docs/architecture/overview.md",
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
			file: "docs/guide/setup.md",
			edit: func(s string) string {
				return s + "\n[a](ftp://host/x) [b](//host/x) [c](page.html) [d](</guide/setup.md> \":ignore\") [e](has space.md)\n[ref]: /guide/setup.md\n<a href=\"setup.md\">raw</a>\n"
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
			name: "route-dependent links on pages rendered on any route",
			file: "docs/_sidebar.md",
			edit: func(s string) string { return s + "- [Relative](guide/setup.md)\n- [Here](#top)\n" },
			want: []string{"start the path with /", "same-page anchor on a page rendered on any route"},
		},
		{
			name: "escaping the root",
			file: "docs/adr/0001-first.md",
			edit: func(s string) string { return s + "\n[up](../../README.md) ![up](../../logo.png)\n" },
			want: []string{"path escapes the docs root", "path escapes its root"},
		},
		{
			name: "Docsify configuration drift",
			file: "docs/index.html",
			edit: func(s string) string {
				return strings.NewReplacer("relativePath: true", "relativePath: false", "docsify@4.13.1/lib", "docsify@5.0.0/dist").Replace(s)
			},
			want: []string{
				`docs/index.html: "/docsify@4.13.1/" not found`,
				`docs/index.html: "relativePath: true" not found`,
			},
		},
		{
			name: "setext heading",
			file: "docs/guide/setup.md",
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
