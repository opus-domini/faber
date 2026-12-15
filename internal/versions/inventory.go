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
)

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
	}
}
