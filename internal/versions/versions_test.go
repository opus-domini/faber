package versions

import (
	"io/fs"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

const (
	sha1 = "3d3c42e5aac5ba805825da76410c181273ba90b1"
	sha2 = "d8cbb8045d7f43706b9177cceb36c1f91a6644d5"
)

// repository is the tree these tests live in.
func repository() fs.FS { return os.DirFS("../..") }

func tree(files map[string]string) fstest.MapFS {
	out := fstest.MapFS{}
	for name, text := range files {
		out[name] = &fstest.MapFile{Data: []byte(text)}
	}
	return out
}

func said(problems []Problem) []string {
	out := make([]string, 0, len(problems))
	for _, p := range problems {
		out = append(out, p.String())
	}
	return out
}

func mustRead(t *testing.T, fsys fs.FS, inventory []Entry) []Listed {
	t.Helper()
	listed, err := Read(fsys, inventory)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	return listed
}

func expect(t *testing.T, got []Problem, want ...string) {
	t.Helper()
	if !slices.Equal(said(got), want) {
		t.Errorf("problems:\n  got  %q\n  want %q", said(got), want)
	}
}

// portal is a small repository: one library the portal loads, one tool with a
// copy for mise, and one workflow.
func portal() map[string]string {
	return map[string]string{
		"shipped/portal.js": "const src = 'https://cdn.example/npm/docsify@4.13.1/lib/docsify.min.js';\n",
		"Makefile":          "LINT_VERSION ?= v2.15.0\nDOCS_HOST ?= 127.0.0.1\n",
		"mise.toml":         "[tools]\nlint = \"2.15.0\"\n",
		"flows/ci.yml":      "jobs:\n  ci:\n    runs-on: ubuntu-latest\n    steps:\n      - uses: actions/checkout@" + sha1 + " # v7.0.1\n",
		"scripts/check.sh":  "#!/usr/bin/env bash\n",
	}
}

func portalInventory() []Entry {
	return []Entry{
		{Name: "Docsify", Kind: NPM, Package: "docsify", Browser: true, Places: []Place{{File: "shipped/portal.js", Before: "/npm/docsify@"}}},
		{Name: "lint", Kind: GitHubRelease, Package: "example/lint", Module: "example.org/lint", Places: []Place{
			{File: "Makefile", Before: "LINT_VERSION ?= "},
			{File: "mise.toml", Before: `lint = "`},
		}},
		{Name: "GitHub Actions", Kind: GitHubRelease, Workflows: "flows"},
		{Name: "Fonts", Floats: "the address carries no version", Addresses: []string{"https://fonts.example"}},
	}
}

func portalScope() Scope {
	return Scope{
		Files:     []string{"shipped", "flows", "scripts", "Makefile", "mise.toml"},
		Shipped:   "shipped",
		Names:     []string{"http://www.w3.org/2000/svg"},
		Workflows: "flows",
		Runner:    "ubuntu-latest",
	}
}

func TestEveryWrittenVersionIsListed(t *testing.T) {
	t.Run("in this repository", func(t *testing.T) {
		listed := mustRead(t, repository(), Inventory())
		problems, err := Unlisted(repository(), listed, Repository())
		if err != nil {
			t.Fatal(err)
		}
		expect(t, problems)
	})

	cases := []struct {
		name   string
		change func(files map[string]string, scope *Scope)
		want   []string
	}{
		{name: "the small repository as it is"},
		{
			name: "a library added to a portal file",
			change: func(files map[string]string, _ *Scope) {
				files["shipped/portal.js"] += "import x from 'https://cdn.example/npm/chart@3.2.1/dist/chart.mjs';\n"
			},
			want: []string{"shipped/portal.js:2: https://cdn.example/npm/chart@3.2.1/dist/chart.mjs: a version that the inventory does not list"},
		},
		{
			name: "a tool installed by a workflow at a version of its own",
			change: func(files map[string]string, _ *Scope) {
				files["flows/ci.yml"] += "      - run: go install example.org/lint/cmd/lint@v2.15.0\n"
			},
			want: []string{"flows/ci.yml:6: example.org/lint/cmd/lint@v2.15.0: a version that the inventory does not list"},
		},
		{
			name: "a tool installed at its latest tag",
			change: func(files map[string]string, _ *Scope) {
				files["Makefile"] += "\tgo install golang.org/x/tools/cmd/goimports@latest\n"
			},
			want: []string{"Makefile:3: golang.org/x/tools/cmd/goimports@latest: a reference with no exact version, so what it fetches can change without an edit"},
		},
		{
			name: "a tool installed at a version of two parts",
			change: func(files map[string]string, _ *Scope) {
				files["flows/ci.yml"] += "      - run: go install example.org/lint/v2/cmd/lint@v2.16\n"
			},
			want: []string{"flows/ci.yml:6: example.org/lint/v2/cmd/lint@v2.16: a reference with no exact version, so what it fetches can change without an edit"},
		},
		{
			name: "a library loaded at its major version or a range",
			change: func(files map[string]string, _ *Scope) {
				files["scripts/check.sh"] = "curl -fsS https://cdn.example/npm/chart@4/dist/chart.mjs\nnpm install chart@^4.5.1 left@next\n"
			},
			want: []string{
				"scripts/check.sh:1: https://cdn.example/npm/chart@4: a reference with no exact version, so what it fetches can change without an edit",
				"scripts/check.sh:2: chart@^4.5.1: a version that the inventory does not list",
				"scripts/check.sh:2: chart@^4.5.1: a reference with no exact version, so what it fetches can change without an edit",
				"scripts/check.sh:2: left@next: a reference with no exact version, so what it fetches can change without an edit",
			},
		},
		{
			name: "a package that a runner fetches with no version",
			change: func(files map[string]string, _ *Scope) {
				files["scripts/check.sh"] = "npx --yes prettier --check docs\ncd docs && pnpm dlx markdownlint-cli2 '**/*.md'\nuvx ruff check\n"
			},
			want: []string{
				"scripts/check.sh:1: npx --yes prettier: a reference with no exact version, so what it fetches can change without an edit",
				"scripts/check.sh:2: pnpm dlx markdownlint-cli2: a reference with no exact version, so what it fetches can change without an edit",
				"scripts/check.sh:3: uvx ruff: a reference with no exact version, so what it fetches can change without an edit",
			},
		},
		{
			name: "a runner with an exact version is a version like any other",
			change: func(files map[string]string, _ *Scope) {
				files["scripts/check.sh"] = "npx --yes prettier@3.3.3 --check docs\n"
			},
			want: []string{"scripts/check.sh:1: prettier@3.3.3: a version that the inventory does not list"},
		},
		{
			name: "an at sign that names no version",
			change: func(files map[string]string, _ *Scope) {
				files["shipped/theme.css"] = "@media (min-width: 768px) { .logo { background: url(logo@2x.png); } }\n/* questions to team@example.org */\n"
				files["scripts/check.sh"] = "git log @{u}..HEAD\necho \"$@\"\nbrowser network route '**/chart@*' --abort\n"
			},
		},
		{
			name: "the listed version repeated on another line",
			change: func(files map[string]string, _ *Scope) {
				files["shipped/portal.js"] += "// tested with docsify 4.13.1\n"
			},
			want: []string{"shipped/portal.js:2: 4.13.1: a version that the inventory does not list"},
		},
		{
			name: "a prerelease is still the listed version",
			change: func(files map[string]string, _ *Scope) {
				files["shipped/portal.js"] = "const src = 'https://cdn.example/npm/docsify@5.0.0-rc.4/dist/docsify.min.js';\n"
			},
		},
		{
			name: "an exception covers its version and no other",
			change: func(files map[string]string, scope *Scope) {
				files["flows/release.json"] = "{\"first\": \"0.0.1\", \"tool\": \"9.9.9\"}\n"
				scope.Exceptions = []Exception{{File: "flows/release.json", Version: "0.0.1", Reason: "our own"}}
			},
			want: []string{"flows/release.json:1: 9.9.9: a version that the inventory does not list"},
		},
		{
			name: "an exception without a version covers its whole file",
			change: func(files map[string]string, scope *Scope) {
				files["flows/release.json"] = "{\"first\": \"0.0.1\", \"tool\": \"v9.9.9\"}\n"
				scope.Exceptions = []Exception{{File: "flows/release.json", Reason: "our own"}}
			},
		},
		{
			name: "an exception that matches nothing",
			change: func(_ map[string]string, scope *Scope) {
				scope.Exceptions = []Exception{{File: "Makefile", Version: "0.0.0", Reason: "gone"}}
			},
			want: []string{"Makefile: 0.0.0: an exception that no longer matches anything"},
		},
		{
			name: "a path of the scope that is gone",
			change: func(_ map[string]string, scope *Scope) {
				scope.Files = append(scope.Files, "install.sh")
			},
			want: []string{"install.sh: the check for unlisted versions reads this path, and it is gone or empty"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files, scope := portal(), portalScope()
			if c.change != nil {
				c.change(files, &scope)
			}
			fsys := tree(files)
			problems, err := Unlisted(fsys, mustRead(t, fsys, portalInventory()), scope)
			if err != nil {
				t.Fatal(err)
			}
			expect(t, problems, c.want...)
		})
	}
}

func TestCopiesOfAVersionAgree(t *testing.T) {
	t.Run("in this repository", func(t *testing.T) {
		listed := mustRead(t, repository(), Inventory())
		expect(t, Disagreements(listed))
		for _, name := range []string{"Docsify", "Mermaid", "Go", "golangci-lint", "govulncheck", "agent-browser"} {
			i := slices.IndexFunc(listed, func(l Listed) bool { return l.Entry.Name == name })
			if i < 0 || len(listed[i].Written) < 2 {
				t.Errorf("%s: the inventory must read its copy too, so that this test compares something", name)
			}
		}
	})

	cases := []struct {
		name   string
		change func(files map[string]string)
		want   []string
	}{
		{name: "a v before the number is no difference"},
		{
			name:   "the copy for mise is left behind",
			change: func(files map[string]string) { files["mise.toml"] = "[tools]\nlint = \"2.14.0\"\n" },
			want:   []string{"mise.toml:2: 2.14.0: lint is v2.15.0 in Makefile:1"},
		},
		{
			name: "one action at two versions",
			change: func(files map[string]string) {
				files["flows/release.yml"] = "jobs:\n  r:\n    runs-on: ubuntu-latest\n    steps:\n      - uses: actions/checkout@" + sha2 + " # v7.0.2\n"
			},
			want: []string{"flows/release.yml:5: v7.0.2 at d8cbb8045d7f: actions/checkout is v7.0.1 at 3d3c42e5aac5 in flows/ci.yml:5"},
		},
		{
			name: "one version comment over two commits",
			change: func(files map[string]string) {
				files["flows/release.yml"] = "jobs:\n  r:\n    runs-on: ubuntu-latest\n    steps:\n      - uses: actions/checkout@" + sha2 + " # v7.0.1\n"
			},
			want: []string{"flows/release.yml:5: v7.0.1 at d8cbb8045d7f: actions/checkout is v7.0.1 at 3d3c42e5aac5 in flows/ci.yml:5"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := portal()
			if c.change != nil {
				c.change(files)
			}
			fsys := tree(files)
			expect(t, Disagreements(mustRead(t, fsys, portalInventory())), c.want...)
		})
	}
}

func TestEveryShippedAddressNamesAnExactVersion(t *testing.T) {
	t.Run("in this repository", func(t *testing.T) {
		listed := mustRead(t, repository(), Inventory())
		problems, err := Inexact(repository(), listed, Repository())
		if err != nil {
			t.Fatal(err)
		}
		expect(t, problems)
	})

	const why = ": an address with no exact version, which the inventory does not list as floating"
	cases := []struct {
		name string
		line string
		file string
		want []string
	}{
		{name: "a major version alone", line: "import m from 'https://cdn.example/npm/mermaid@11/dist/mermaid.mjs';",
			want: []string{"shipped/extra.js:1: https://cdn.example/npm/mermaid@11/dist/mermaid.mjs" + why}},
		{name: "a range", line: "import m from 'https://cdn.example/npm/mermaid@^11.4/dist/mermaid.mjs';",
			want: []string{"shipped/extra.js:1: https://cdn.example/npm/mermaid@^11.4/dist/mermaid.mjs" + why}},
		{name: "the tag of the newest release", line: `<script src="https://cdn.example/npm/docsify@latest"></script>`,
			want: []string{"shipped/extra.js:1: https://cdn.example/npm/docsify@latest" + why}},
		{name: "no version at all", line: `<script src="//x" data-from="https://cdn.example/npm/docsify"></script>`,
			want: []string{"shipped/extra.js:1: https://cdn.example/npm/docsify" + why}},
		{name: "the address of something that floats", line: `link.href = "https://fonts.example/css2?family=Inter:wght@400..700";`},
		{name: "the bare host of something that floats", line: `preconnect("https://fonts.example");`},
		{name: "a host that only starts like one that floats", line: `preconnect("https://fonts.example.attacker.test/a.css");`,
			want: []string{"shipped/extra.js:1: https://fonts.example.attacker.test/a.css" + why}},
		{name: "a namespace that nothing fetches", line: `<svg xmlns="http://www.w3.org/2000/svg">`},
		{name: "a file that does not ship", file: "flows/notes.txt", line: "see https://cdn.example/npm/docsify@latest"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := portal()
			file := c.file
			if file == "" {
				file = "shipped/extra.js"
			}
			files[file] = c.line + "\n"
			fsys := tree(files)
			problems, err := Inexact(fsys, mustRead(t, fsys, portalInventory()), portalScope())
			if err != nil {
				t.Fatal(err)
			}
			expect(t, problems, c.want...)
		})
	}
}

func TestDocsNameNoPinnedVersion(t *testing.T) {
	t.Run("in this repository", func(t *testing.T) {
		problems, err := Cited(repository(), mustRead(t, repository(), Inventory()), "docs", "docs/internals/adr")
		if err != nil {
			t.Fatal(err)
		}
		expect(t, problems)
	})

	const docsify = ": the version Docsify is pinned at, which a page of the documentation never names"
	const lint = ": the version lint is pinned at, which a page of the documentation never names"
	cases := []struct {
		name string
		file string
		line string
		// more is a file and the entry that reads it, beside the small repository.
		more map[string]string
		also []Entry
		want []string
	}{
		{name: "a version in a sentence", line: "The portal loads Docsify 4.13.1.",
			want: []string{"docs/guide.md:2: 4.13.1." + docsify}},
		{name: "a version in an address", line: "See <https://cdn.example/npm/docsify@4.13.1/lib/docsify.min.js>.",
			want: []string{"docs/guide.md:2: https://cdn.example/npm/docsify@4.13.1/lib/docsify.min.js" + docsify}},
		{name: "a version written without its v", line: "Install lint 2.15.0 first.",
			want: []string{"docs/guide.md:2: 2.15.0" + lint}},
		{name: "a version written with a v it lacks", line: "`docsify` v4.13.1 and `lint` v2.15.0 together.",
			want: []string{"docs/guide.md:2: v4.13.1" + docsify, "docs/guide.md:2: v2.15.0" + lint}},
		{name: "a version in a page further down", file: "docs/guides/deep/page.md", line: "Docsify 4.13.1",
			want: []string{"docs/guides/deep/page.md:2: 4.13.1" + docsify}},
		{name: "the repository of an action", line: "Workflows check out with `actions/checkout` v7.0.1.",
			want: []string{"docs/guide.md:2: v7.0.1." + ": the version actions/checkout is pinned at, which a page of the documentation never names"}},
		{name: "the last part of the path of an action", line: "Each job runs checkout v7.0.1 first.",
			want: []string{"docs/guide.md:2: v7.0.1" + ": the version actions/checkout is pinned at, which a page of the documentation never names"}},
		{name: "a module of a later major version, by the name before its suffix", line: "The parser 2.1.0 reads every page.",
			more: map[string]string{"go.mod": "module example.org/site\n\ngo 1.27.5\n\nrequire example.org/parser/v2 v2.1.0\n"},
			also: []Entry{{Name: "Go modules", Kind: GoModule, Modules: "go.mod"}},
			want: []string{"docs/guide.md:2: 2.1.0" + ": the version example.org/parser/v2 is pinned at, which a page of the documentation never names"}},
		{name: "the first word of a longer name", line: "Prism 1.30.0 colors the code.",
			more: map[string]string{"shipped/prism.js": "load('https://cdn.example/npm/prismjs@1.30.0/prism.min.js');\n"},
			also: []Entry{{Name: "Prism components", Kind: NPM, Package: "prismjs", Places: []Place{{File: "shipped/prism.js", Before: "/npm/prismjs@"}}}},
			want: []string{"docs/guide.md:2: 1.30.0" + ": the version Prism components is pinned at, which a page of the documentation never names"}},
		{name: "another project at the same version", line: "Compared with Superpowers 7.0.1 and Lint-plus 2.15.0."},
		{name: "a version on a line that does not name its library", line: "Release 4.13.1 of the guide."},
		{name: "a version that only starts like one", line: "Docsify 4.13.10 and 14.13.1"},
		{name: "a version inside an address of a machine", line: "Reach 10.4.13.1 from the office."},
		{name: "the major version alone", line: "The portal runs on Docsify 4."},
		{name: "a version of nothing the inventory lists", line: "Faber 0.3.1 moved the portal."},
		{name: "a decision record of its day", file: "docs/internals/adr/0001-pin.md", line: "On that day the portal loaded Docsify 4.13.1."},
		{name: "the catalog beside the decision records", file: "docs/internals/adr/README.md", line: "The portal loads Docsify 4.13.1.",
			want: []string{"docs/internals/adr/README.md:2: 4.13.1." + docsify}},
		{name: "a page in a directory below the decision records", file: "docs/internals/adr/notes/0002-pin.md", line: "The portal loads Docsify 4.13.1.",
			want: []string{"docs/internals/adr/notes/0002-pin.md:2: 4.13.1." + docsify}},
		{name: "a version run into its name", line: "Build with GOTOOLCHAIN=go1.27.5 set.",
			more: map[string]string{"go.mod": "module example.org/site\n\ngo 1.27.5\n"},
			also: []Entry{{Name: "Go", Kind: GoToolchain, Places: []Place{{File: "go.mod", Before: "\ngo "}}}},
			want: []string{"docs/guide.md:2: GOTOOLCHAIN=go1.27.5: the version Go is pinned at, which a page of the documentation never names"}},
		{name: "a file that is not a page", file: "docs/assets/site.css", line: "/* docsify@4.13.1 */"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := portal()
			file := c.file
			if file == "" {
				file = "docs/guide.md"
			}
			files[file] = "# Guide\n" + c.line + "\n"
			maps.Copy(files, c.more)
			fsys := tree(files)
			inventory := append(portalInventory(), c.also...)
			problems, err := Cited(fsys, mustRead(t, fsys, inventory), "docs", "docs/internals/adr")
			if err != nil {
				t.Fatal(err)
			}
			expect(t, problems, c.want...)
		})
	}
}

func TestEveryJobRunsOnTheFloatingRunner(t *testing.T) {
	t.Run("in this repository", func(t *testing.T) {
		problems, err := Runners(repository(), nil, Repository())
		if err != nil {
			t.Fatal(err)
		}
		expect(t, problems)
	})
	t.Run("a job on an image named by its version", func(t *testing.T) {
		files := portal()
		files["flows/ci.yml"] = strings.Replace(files["flows/ci.yml"], "ubuntu-latest", "ubuntu-24.04", 1)
		problems, err := Runners(tree(files), nil, portalScope())
		if err != nil {
			t.Fatal(err)
		}
		expect(t, problems, "flows/ci.yml:3: ubuntu-24.04: the inventory lists the runner image as floating on ubuntu-latest")
	})
}

func TestCheckRunsEveryOfflineCheck(t *testing.T) {
	files := portal()
	files["mise.toml"] = "[tools]\nlint = \"2.14.0\"\n"
	files["shipped/extra.js"] = "import a from 'https://cdn.example/npm/a@1.2.3/a.mjs';\nimport b from 'https://cdn.example/npm/b@2/b.mjs';\n"
	files["flows/ci.yml"] = strings.Replace(files["flows/ci.yml"], "ubuntu-latest", "ubuntu-24.04", 1)
	files["web/package-lock.json"] = lock(t, map[string]map[string]any{
		"":                   {},
		"node_modules/react": {"version": "19.3.1", "resolved": "https://mirror.example/react/-/react-19.3.1.tgz", "integrity": "sha512-x"},
	})
	fsys := tree(files)
	inventory := portalInventory()
	inventory[0].Holds = []Hold{{Version: "4.12.0", Reason: "the theme is not ported", Until: "2027-01-31"}}
	scope := portalScope()
	scope.Lockfile = "web/package-lock.json"
	problems, err := Check(fsys, mustRead(t, fsys, inventory), scope)
	if err != nil {
		t.Fatal(err)
	}
	expect(t, problems,
		"mise.toml:2: 2.14.0: lint is v2.15.0 in Makefile:1",
		"shipped/portal.js:1: the hold of Docsify: it keeps 4.12.0 and the file has 4.13.1, so it has ended: remove it from the inventory",
		"shipped/extra.js:1: https://cdn.example/npm/a@1.2.3/a.mjs: a version that the inventory does not list",
		"shipped/extra.js:2: https://cdn.example/npm/b@2/b.mjs: an address with no exact version, which the inventory does not list as floating",
		"flows/ci.yml:3: ubuntu-24.04: the inventory lists the runner image as floating on ubuntu-latest",
		`web/package-lock.json:6: react@19.3.1: fetched from "https://mirror.example/react/-/react-19.3.1.tgz", and every package comes from https://registry.npmjs.org/`,
	)
}

func TestReadGivesEveryModuleAndAction(t *testing.T) {
	fsys := tree(map[string]string{
		"go.mod": "module example.org/m\n\ngo 1.27.5\n\nrequire (\n\texample.org/b v1.2.3\n\texample.org/a v0.4.0\n)\n\nrequire example.org/c v0.0.0-20260101000000-0123456789ab // indirect\n",
		"flows/a.yml": "steps:\n  - uses: actions/checkout@" + sha1 + " # v7.0.1\n  - uses: ./local/action\n" +
			"  - name: Syft\n    uses: anchore/sbom-action/download-syft@" + sha2 + " # v0.24.4\n",
		"flows/b.yaml": "steps:\n  - uses: actions/checkout@" + sha1 + " # v7.0.1\n",
	})
	listed := mustRead(t, fsys, []Entry{
		{Name: "Go", Kind: GoToolchain, Places: []Place{{File: "go.mod", Before: "\ngo "}}},
		{Name: "Go modules", Kind: GoModule, Modules: "go.mod"},
		{Name: "GitHub Actions", Kind: GitHubRelease, Workflows: "flows"},
	})
	var got []string
	for _, l := range listed {
		line := l.Entry.Name + " " + l.Entry.Package
		for _, w := range l.Written {
			line += " " + place(w.File, w.Line) + "=" + w.Version
		}
		got = append(got, line)
	}
	want := []string{
		"Go  go.mod:3=1.27.5",
		"example.org/a example.org/a go.mod:7=v0.4.0",
		"example.org/b example.org/b go.mod:6=v1.2.3",
		"example.org/c example.org/c go.mod:10=v0.0.0-20260101000000-0123456789ab",
		"actions/checkout actions/checkout flows/a.yml:2=v7.0.1 flows/b.yaml:2=v7.0.1",
		"anchore/sbom-action anchore/sbom-action flows/a.yml:5=v0.24.4",
	}
	if !slices.Equal(got, want) {
		t.Errorf("listed:\n  got  %q\n  want %q", got, want)
	}
	if listed[4].Written[0].Commit != sha1 {
		t.Errorf("the commit of an action: got %q, want %q", listed[4].Written[0].Commit, sha1)
	}
	scope := Scope{Files: []string{"go.mod", "flows"}, Shipped: "flows", Workflows: "flows", Runner: "ubuntu-latest"}
	problems, err := Unlisted(fsys, listed, scope)
	if err != nil {
		t.Fatal(err)
	}
	expect(t, problems)
}

func TestReadRefusesWhatItCannotPlace(t *testing.T) {
	uses := func(ref string) map[string]string {
		return map[string]string{"flows/ci.yml": "steps:\n  - uses: " + ref + "\n"}
	}
	actions := []Entry{{Name: "GitHub Actions", Kind: GitHubRelease, Workflows: "flows"}}
	docsify := func(before string) []Entry {
		return []Entry{{Name: "Docsify", Kind: NPM, Places: []Place{{File: "portal.js", Before: before}}}}
	}
	loader := map[string]string{"portal.js": "a = 'docsify@4.13.1/x';\nb = 'docsify@4.13.1/y';\nc = 'prism@next';\n"}
	cases := []struct {
		name      string
		files     map[string]string
		inventory []Entry
		want      string
	}{
		{"the file of a place is gone", map[string]string{}, docsify("docsify@"), "portal.js: the version of Docsify is written here and the file cannot be read"},
		{"the text before the version is gone", loader, docsify("docsify-next@"), `portal.js: the version of Docsify comes after "docsify-next@", and the file no longer has that text`},
		{"the text before the version comes twice", loader, docsify("docsify@"), `portal.js: the version of Docsify comes after "docsify@", and the file has that text more than once`},
		{"no version comes after the text", loader, docsify("prism@"), `portal.js:3: no version of Docsify comes after "prism@"`},
		{"an action named by a tag", uses("actions/checkout@v7"), actions, "flows/ci.yml:2: actions/checkout@v7 is not named by a commit hash with its exact version in a comment"},
		{"an action named by a hash alone", uses("actions/checkout@" + sha1), actions, "flows/ci.yml:2: actions/checkout@" + sha1 + " is not named by a commit hash"},
		{"an action whose comment names a major version", uses("actions/checkout@" + sha1 + " # v7"), actions, "flows/ci.yml:2: actions/checkout@" + sha1 + " is not named by a commit hash with its exact version in a comment"},
		{"an action named by a short hash", uses("actions/checkout@3d3c42e # v7.0.1"), actions, "flows/ci.yml:2: actions/checkout@3d3c42e is not named by a commit hash"},
		{"an image instead of an action", uses("docker://alpine:3.20"), actions, "flows/ci.yml:2: docker://alpine:3.20 is not named by a commit hash"},
		{"a directory without a workflow", map[string]string{"flows/readme.txt": "x"}, actions, "flows: no workflow to read"},
		{"a go.mod that does not parse", map[string]string{"go.mod": "module\nrequire (\n"}, []Entry{{Name: "Go modules", Modules: "go.mod"}}, "go.mod:"},
		{"an entry with nothing to read", loader, []Entry{{Name: "Nothing"}}, "inventory: Nothing must have places, a go.mod, a directory of workflows, a lockfile or a reason to float, and only one of them"},
		{"a tool published on GitHub that names no module", map[string]string{"Makefile": "TOOL_VERSION ?= v3.4.0\n"},
			[]Entry{{Name: "Tool", Kind: GitHubRelease, Package: "example/tool", Places: []Place{{File: "Makefile", Before: "TOOL_VERSION ?= "}}}},
			"inventory: Tool is published on GitHub and names no Go module, which is where the advisories about it are published"},
		{"an entry that floats and has a place", loader, []Entry{{Name: "Both", Floats: "why", Places: []Place{{File: "portal.js", Before: "prism@"}}}}, "inventory: Both must have places"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := Read(tree(c.files), c.inventory)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("Read: got %v, want an error with %q", err, c.want)
			}
		})
	}
}

func TestReadGivesEachHoldToWhatItKeeps(t *testing.T) {
	files := portal()
	hold := Hold{Version: "4.13.1", Reason: "the theme is not ported", Until: "2027-01-31"}
	inventory := func(docsify, actions []Hold) []Entry {
		in := portalInventory()
		in[0].Holds, in[2].Holds = docsify, actions
		return in
	}
	t.Run("an entry and one action", func(t *testing.T) {
		action := Hold{Package: "actions/checkout", Version: "v7.0.1", Reason: "v8 needs a newer runner", Until: "2027-01-31"}
		listed := mustRead(t, tree(files), inventory([]Hold{hold}, []Hold{action}))
		for _, l := range listed {
			var want *Hold
			switch l.Entry.Name {
			case "Docsify":
				want = &hold
			case "actions/checkout":
				want = &action
			}
			if (l.Hold == nil) != (want == nil) || (want != nil && *l.Hold != *want) {
				t.Errorf("%s: hold %v, want %v", l.Entry.Name, l.Hold, want)
			}
		}
	})
	refused := []struct {
		name             string
		docsify, actions []Hold
		want             string
	}{
		{"a hold of the actions that names none", nil, []Hold{hold}, "inventory: a hold of GitHub Actions must name the module or the action it keeps"},
		{"a hold of an action the workflows do not run", nil, []Hold{{Package: "actions/cache", Version: "v4.0.0"}}, "inventory: a hold of GitHub Actions names actions/cache, which the repository does not use"},
		{"a hold of one thing that names a package", []Hold{{Package: "docsify", Version: "4.13.1"}}, nil, "inventory: the hold of Docsify names docsify, and the entry is one thing"},
		{"two holds of one thing", []Hold{hold, hold}, nil, "inventory: Docsify has two holds"},
	}
	for _, c := range refused {
		t.Run(c.name, func(t *testing.T) {
			_, err := Read(tree(files), inventory(c.docsify, c.actions))
			if err == nil || err.Error() != c.want {
				t.Errorf("Read: got %v, want %q", err, c.want)
			}
		})
	}
}

func TestEveryHoldKeepsTheWrittenVersion(t *testing.T) {
	t.Run("in this repository", func(t *testing.T) {
		expect(t, Holds(mustRead(t, repository(), Inventory())))
	})
	cases := []struct {
		name string
		hold Hold
		want []string
	}{
		{"a hold of the written version", Hold{Version: "4.13.1", Reason: "the theme is not ported", Until: "2027-01-31"}, nil},
		{"a hold written with a v", Hold{Version: "v4.13.1", Reason: "the theme is not ported", Until: "2027-01-31"}, nil},
		{"a hold the version has moved past", Hold{Version: "4.12.0", Reason: "the theme is not ported", Until: "2027-01-31"},
			[]string{"shipped/portal.js:1: the hold of Docsify: it keeps 4.12.0 and the file has 4.13.1, so it has ended: remove it from the inventory"}},
		{"a hold without a reason or a day", Hold{Version: "4.13.1", Reason: " ", Until: "31/01/2027"},
			[]string{"shipped/portal.js:1: the hold of Docsify: it gives no reason", `shipped/portal.js:1: the hold of Docsify: its review date "31/01/2027" is not a day written as YYYY-MM-DD`}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			inventory := portalInventory()
			inventory[0].Holds = []Hold{c.hold}
			expect(t, Holds(mustRead(t, tree(portal()), inventory)), c.want...)
		})
	}
}

func TestNumbersLeavesMachineAddressesOut(t *testing.T) {
	cases := map[string][]string{
		"DOCS_HOST ?= 127.0.0.1":                   nil,
		"listen on 10.0.0.1:3000 and 192.168.1.20": nil,
		"1.2.3.4.5.6":                              nil,
		`go = "1.27.5"`:                            {"1.27.5"},
		"lint@v2.15.0 and vuln@v1.10.0":            {"lint@v2.15.0", "vuln@v1.10.0"},
		"wght@400..700":                            nil,
		"a 1.2 b":                                  nil,
		"released 1.2.3.":                          {"1.2.3."},
	}
	for line, want := range cases {
		var got []string
		for _, n := range numbers(line) {
			got = append(got, n.word)
		}
		if !slices.Equal(got, want) {
			t.Errorf("numbers(%q): got %q, want %q", line, got, want)
		}
	}
}

func FuzzNumbers(f *testing.F) {
	for _, seed := range []string{"", "v1.2.3", "127.0.0.1", "x@1.2.3-rc.1/y", "1.2.3.4", "..1.2.3..", "\"1.2.3\"", "v1.2.3v4.5.6"} {
		f.Add(seed)
	}
	exact := regexp.MustCompile(`^v?\d+\.\d+\.\d+$`)
	f.Fuzz(func(t *testing.T, line string) {
		for _, n := range numbers(line) {
			if !exact.MatchString(n.version) {
				t.Fatalf("numbers(%q): %q is not a number of three parts", line, n.version)
			}
			if !strings.Contains(n.word, n.version) || !strings.Contains(line, n.word) {
				t.Fatalf("numbers(%q): the word %q must hold %q and come from the line", line, n.word, n.version)
			}
			if strings.ContainsAny(n.word, " \t\"'") {
				t.Fatalf("numbers(%q): the word %q goes past a space or a quote", line, n.word)
			}
		}
	})
}
