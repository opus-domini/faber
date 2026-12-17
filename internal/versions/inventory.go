package versions

const (
	shipped       = "internal/templates/assets"
	portalLoader  = shipped + "/base/docs/assets/faber/portal.js"
	portalMermaid = shipped + "/base/docs/assets/faber/mermaid.js"
	workflows     = ".github/workflows"
	releaseFlow   = workflows + "/release.yml"
	makefile      = "Makefile"
	miseFile      = "mise.toml"
	goMod         = "go.mod"
	webManifest   = "web/package.json"
	webLockfile   = "web/package-lock.json"
)

// webPackage is a package that web/package.json names at an exact version.
// The browser loads it when it is under dependencies.
func webPackage(name, repository string, browser bool) Entry {
	return Entry{
		Name: name, Kind: NPM, Package: name, Repository: repository, Browser: browser,
		Places: []Place{{File: webManifest, Before: `"` + name + `": "`}},
	}
}

// followsVitePlus is a version that Vite+ chooses: the one its manifest
// declares for dependency.
func followsVitePlus(e Entry, dependency string) Entry {
	e.Follows = &Follow{Package: "vite-plus", Dependency: dependency}
	return e
}

// Inventory lists everything third-party this repository pins or lets float.
// A version is written where its tool reads it, and this list points there.
func Inventory() []Entry {
	return []Entry{
		{
			Name: "Docsify", Kind: NPM, Package: "docsify", Repository: "docsifyjs/docsify", Browser: true,
			Places: []Place{
				{File: portalLoader, Before: "cdn.jsdelivr.net/npm/docsify@"},
				// The Go port of Docsify's link and anchor rules names the
				// version it was verified against.
				{File: "internal/contract/docs_references_test.go", Before: `var docsifyPins = []string{"/docsify@`},
			},
		},
		{
			Name: "Prism components", Kind: NPM, Package: "prismjs", Repository: "PrismJS/prism", Browser: true,
			Places: []Place{{File: portalLoader, Before: "cdn.jsdelivr.net/npm/prismjs@"}},
		},
		{
			Name: "Mermaid", Kind: NPM, Package: "mermaid", Repository: "mermaid-js/mermaid", Browser: true,
			Places: []Place{{File: portalMermaid, Before: "cdn.jsdelivr.net/npm/mermaid@"}},
		},
		{
			Name: "Go", Kind: GoToolchain,
			Places: []Place{
				{File: goMod, Before: "\ngo "},
				{File: miseFile, Before: `go = "`},
			},
		},
		{Name: "Go modules", Kind: GoModule, Modules: goMod},
		{
			Name: "golangci-lint", Kind: GitHubRelease, Package: "golangci/golangci-lint", Module: "github.com/golangci/golangci-lint",
			Places: []Place{
				{File: makefile, Before: "GOLANGCI_LINT_VERSION ?= "},
				{File: miseFile, Before: `golangci-lint = "`},
			},
		},
		{
			Name: "govulncheck", Kind: GoModule, Package: "golang.org/x/vuln",
			Places: []Place{
				{File: makefile, Before: "GOVULNCHECK_VERSION   ?= "},
				{File: miseFile, Before: `"go:golang.org/x/vuln/cmd/govulncheck" = "`},
			},
		},
		{
			Name: "GoReleaser", Kind: GitHubRelease, Package: "goreleaser/goreleaser", Module: "github.com/goreleaser/goreleaser",
			Places: []Place{{File: releaseFlow, Before: "distribution: goreleaser\n          version: "}},
		},
		{
			Name: "Syft", Kind: GitHubRelease, Package: "anchore/syft", Module: "github.com/anchore/syft",
			Places: []Place{{File: releaseFlow, Before: "syft-version: "}},
		},
		{
			Name: "Cosign", Kind: GitHubRelease, Package: "sigstore/cosign", Module: "github.com/sigstore/cosign",
			Places: []Place{{File: releaseFlow, Before: "cosign-release: "}},
		},
		{Name: "GitHub Actions", Kind: GitHubRelease, Workflows: workflows},
		{
			Name:   "Runner image",
			Floats: "the workflows ask for ubuntu-latest, a label that GitHub moves to its newest stable image",
		},
		{
			Name:      "Inter and JetBrains Mono",
			Floats:    "the address of Google Fonts carries no version, and Google serves the current files",
			Addresses: []string{"https://fonts.googleapis.com", "https://fonts.gstatic.com"},
		},
		{
			// Node builds the interface and nothing else.
			Name: "Node", Kind: Node,
			Places: []Place{
				{File: makefile, Before: "NODE_VERSION          ?= "},
				{File: miseFile, Before: `node = "`},
				{File: workflows + "/ci.yml", Before: "NODE_VERSION: "},
				{File: workflows + "/release.yml", Before: "NODE_VERSION: "},
			},
		},
		// The packages of the interface. Those under dependencies are in
		// the bundle a reader's browser loads.
		webPackage("react", "react/react", true),
		webPackage("react-dom", "react/react", true),
		webPackage("@tanstack/react-router", "TanStack/router", true),
		webPackage("@tanstack/react-query", "TanStack/query", true),
		webPackage("@tanstack/react-table", "TanStack/table", true),
		// The interface uses the DOM-free renderer. The portal loads its own bundle.
		webPackage("mermaid", "mermaid-js/mermaid", true),
		webPackage("vite-plus", "voidzero-dev/vite-plus", false),
		webPackage("@vitejs/plugin-react", "vitejs/vite-plugin-react", false),
		webPackage("@tanstack/router-plugin", "TanStack/router", false),
		webPackage("tailwindcss", "tailwindlabs/tailwindcss", false),
		webPackage("@tailwindcss/vite", "tailwindlabs/tailwindcss", false),
		webPackage("jsdom", "jsdom/jsdom", false),
		webPackage("@testing-library/react", "testing-library/react-testing-library", false),
		webPackage("@testing-library/dom", "testing-library/dom-testing-library", false),
		webPackage("@types/react", "DefinitelyTyped/DefinitelyTyped", false),
		webPackage("@types/react-dom", "DefinitelyTyped/DefinitelyTyped", false),
		// Vite+ carries its own Vite and Vitest. The overrides point every
		// plugin at them, and the coverage of Vitest goes with its version.
		followsVitePlus(Entry{
			Name: "Vite of Vite+", Kind: NPM, Package: "@voidzero-dev/vite-plus-core", Repository: "voidzero-dev/vite-plus",
			Places: []Place{{File: webManifest, Before: `"vite": "npm:@voidzero-dev/vite-plus-core@`}},
		}, "vite"),
		followsVitePlus(webPackage("vitest", "vitest-dev/vitest", false), "vitest"),
		followsVitePlus(webPackage("@vitest/coverage-v8", "vitest-dev/vitest", false), "vitest"),
		// What the bundle carries besides its direct dependencies: their advisories count.
		{Name: "Packages of the bundle", Lockfile: webLockfile},
		{
			// The driver of the browser checks. No release carries it and no reader loads it.
			Name: "agent-browser", Kind: NPM, Package: "agent-browser", Repository: "vercel-labs/agent-browser",
			Places: []Place{
				{File: makefile, Before: "AGENT_BROWSER_VERSION ?= "},
				{File: miseFile, Before: `"npm:agent-browser" = "`},
			},
		},
	}
}

// Repository says what the offline checks read in this repository.
func Repository() Scope {
	return Scope{
		Files: []string{
			shipped,
			".github",
			"scripts",
			makefile,
			miseFile,
			goMod,
			webManifest,
			"install.sh",
			".goreleaser.yaml",
		},
		Shipped:   shipped,
		Names:     []string{"http://www.w3.org/2000/svg"},
		Workflows: workflows,
		Runner:    "ubuntu-latest",
		Exceptions: []Exception{
			{File: "scripts/test-upgrade.sh", Reason: "versions of Faber itself, stamped on the binaries the upgrade check builds"},
			{File: ".github/.release-please-manifest.json", Reason: "the version of Faber, written by release-please"},
			{File: ".github/release-please-config.json", Version: "0.0.1", Reason: "the first version of Faber"},
			{File: releaseFlow, Version: "0.0.0", Reason: "the version release-please must never publish"},
			{File: "scripts/test-portal.sh", Version: "1.29.0", Reason: "an entry a team wrote for an earlier release, kept to prove that it still loads"},
		},
		Lockfile: webLockfile,
	}
}
