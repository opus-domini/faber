package templates_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/spec"
	"github.com/opus-domini/faber/internal/templates"
)

func TestRenderProjectBase(t *testing.T) {
	cfg := spec.Default("acme-core")
	files, err := templates.RenderProject(cfg)
	if err != nil {
		t.Fatalf("RenderProject(base): %v", err)
	}

	byPath := map[string]templates.File{}
	for _, f := range files {
		byPath[f.Path] = f
	}

	required := []string{
		".agents/skills/sdlc-challenge/SKILL.md",
		".agents/skills/sdlc-docs/SKILL.md",
		".agents/skills/sdlc-implement/SKILL.md",
		".agents/skills/sdlc-plan/SKILL.md",
		".agents/skills/sdlc-preview/SKILL.md",
		".agents/skills/sdlc-preview/assets/preview-shell.html",
		".agents/skills/sdlc-preview/scripts/check-preview.sh",
		".agents/skills/sdlc-research/SKILL.md",
		".agents/skills/sdlc-review/SKILL.md",
		".agents/skills/sdlc-specify/SKILL.md",
		".github/workflows/ci.yml",
		".faber.json",
		".golangci.yml",
		"AGENTS.md",
		"Makefile",
		"cmd/acme-core/main.go",
		"docs/_sidebar.md",
		"docs/assets/css/theme.css",
		"docs/assets/js/adr.js",
		"docs/assets/js/copy-code.js",
		"docs/assets/js/mermaid.js",
		"docs/assets/js/search.js",
		"docs/assets/js/sidebar.js",
		"docs/assets/js/zoom-image.js",
		"docs/index.html",
		"go.mod",
		"internal/contract/docs_test.go",
		"internal/domain/health.go",
		"mise.toml",
		"pkg/acmecore/version.go",
		"scripts/go-test-nonempty.sh",
		"specs/README.md",
	}
	for _, path := range required {
		if _, ok := byPath[path]; !ok {
			t.Errorf("missing expected file %s", path)
		}
	}
	if _, ok := byPath["CLAUDE.md"]; ok {
		t.Error("CLAUDE.md must not be rendered (AGENTS.md is the single root agent contract)")
	}

	if !byPath["scripts/go-test-nonempty.sh"].Executable {
		t.Error("scripts/go-test-nonempty.sh must be marked executable")
	}
	if !byPath[".agents/skills/sdlc-preview/scripts/check-preview.sh"].Executable {
		t.Error(".agents/skills/sdlc-preview/scripts/check-preview.sh must be marked executable")
	}

	ciYML := string(byPath[".github/workflows/ci.yml"].Content)
	if !strings.Contains(ciYML, "${{ github.workflow }}") {
		t.Error("ci.yml must preserve GitHub Actions ${{ }} expressions intact")
	}

	docsHTML := string(byPath["docs/index.html"].Content)
	for _, want := range []string{
		`href="assets/css/theme.css"`,
		`src="assets/js/mermaid.js"`,
		`src="assets/js/sidebar.js"`,
		`src="assets/js/copy-code.js"`,
		`src="assets/js/zoom-image.js"`,
		`src="assets/js/search.js"`,
		`src="assets/js/adr.js"`,
	} {
		if !strings.Contains(docsHTML, want) {
			t.Errorf("docs/index.html missing %s", want)
		}
	}
	for _, forbidden := range []string{
		"docsify-themeable",
		"docsify-copy-code",
		"plugins/search.min.js",
		"plugins/zoom-image.min.js",
	} {
		if strings.Contains(docsHTML, forbidden) {
			t.Errorf("docs/index.html must not depend on external %s CDN", forbidden)
		}
	}

	assertRenderedManifest(t, cfg, byPath)
}

func TestRenderProjectFullCapabilities(t *testing.T) {
	cfg := spec.ProjectConfig{
		Name:    "pulse-hub",
		Module:  "github.com/acme/pulse-hub",
		CLI:     true,
		API:     true,
		Storage: spec.StorageSQLite,
		Web:     true,
		Daemon:  true,
		Omarchy: true,
	}

	files, err := templates.RenderProject(cfg)
	if err != nil {
		t.Fatalf("RenderProject(full): %v", err)
	}

	byPath := map[string]templates.File{}
	for _, f := range files {
		byPath[f.Path] = f
	}

	expected := []string{
		"internal/cli/cli.go",
		"internal/api/server.go",
		"internal/storage/store.go",
		"internal/storage/sqlite/store.go",
		"internal/ui/embed.go",
		"internal/ui/dist/index.html",
		"web/package.json",
		"web/vite.config.ts",
		"web/.gitignore",
		"internal/daemon/daemon.go",
		"packaging/systemd/pulse-hub.service",
		"internal/omarchy/embed.go",
		"internal/omarchy/embed_test.go",
		"internal/omarchy/plugin/manifest.json",
		"internal/omarchy/plugin/Service.qml",
		"internal/omarchy/plugin/BarWidget.qml",
	}
	for _, path := range expected {
		if _, ok := byPath[path]; !ok {
			t.Errorf("missing capability file %s", path)
		}
	}

	for _, f := range files {
		if strings.HasPrefix(f.Path, "frontend/") {
			t.Errorf("unexpected legacy frontend/ path %s (expected web/)", f.Path)
		}
	}

	lintCfg := string(byPath[".golangci.yml"].Content)
	if !strings.Contains(lintCfg, "sqlite-adapter-boundary") || !strings.Contains(lintCfg, "modernc.org/sqlite") {
		t.Error("expected sqlite depguard rule in .golangci.yml")
	}

	makefile := string(byPath["Makefile"].Content)
	if !strings.Contains(makefile, "WEB_DIR       := web") || !strings.Contains(makefile, "build-web:") {
		t.Error("expected web Makefile targets (WEB_DIR := web, build-web) when Web=true")
	}
	if !strings.Contains(makefile, "build: check-go build-web") {
		t.Error("expected Makefile build target to depend on build-web when Web=true")
	}
	if !strings.Contains(makefile, "test-web build-web") {
		t.Error("expected Makefile ci-fast target to run test-web build-web when Web=true")
	}
	if !strings.Contains(makefile, "docs-serve:") || !strings.Contains(makefile, "COVERAGE_MIN     ?= 65") || !strings.Contains(makefile, ".work/tmp/coverage.out") {
		t.Error("expected Makefile to include docs-serve target, COVERAGE_MIN ?= 65, and .work/tmp/coverage.out")
	}
	gitignore := string(byPath[".gitignore"].Content)
	if !strings.Contains(gitignore, "web/node_modules/") || !strings.Contains(gitignore, ".work/") {
		t.Error("expected web/node_modules/ and .work/ in .gitignore when Web=true")
	}
	for _, legacy := range []string{"\n.refs/\n", "\n.tmp/\n", "\n.notes/\n"} {
		if strings.Contains(gitignore, legacy) {
			t.Errorf("generated .gitignore must consolidate local dirs under .work/, found legacy entry %q", strings.TrimSpace(legacy))
		}
	}

	miseCfg := string(byPath["mise.toml"].Content)
	if !strings.Contains(miseCfg, "node =") {
		t.Error("expected node version pinned in mise.toml when Web=true")
	}

	ciYML := string(byPath[".github/workflows/ci.yml"].Content)
	if !strings.Contains(ciYML, "actions/setup-node@v7") {
		t.Error("expected ci.yml to keep Setup Node step when Web=true")
	}
	if strings.Contains(ciYML, "make test-web build-web") {
		t.Error("ci.yml must not duplicate `make test-web build-web` now that ci-fast runs them")
	}
	if !strings.Contains(ciYML, "GITHUB_STEP_SUMMARY") || !strings.Contains(ciYML, "actions/upload-artifact@v7") || !strings.Contains(ciYML, ".work/tmp/coverage.out") {
		t.Error("expected ci.yml to publish coverage summary and upload .work/tmp/coverage.out artifact")
	}

	assertRenderedManifest(t, cfg, byPath)
}

func assertRenderedManifest(t *testing.T, cfg spec.ProjectConfig, byPath map[string]templates.File) {
	t.Helper()
	cfg.Normalize()

	m, err := manifest.Parse(byPath[manifest.FileName].Content)
	if err != nil {
		t.Fatalf("parse rendered %s: %v", manifest.FileName, err)
	}
	if m.Project.Name != cfg.Name || m.Project.Module != cfg.Module {
		t.Fatalf("manifest project mismatch: got %+v", m.Project)
	}
	if m.Project.DocsLang != cfg.DocsLang || m.Project.SpecsLang != cfg.SpecsLang {
		t.Fatalf("manifest locales = (%q, %q), want (%q, %q)", m.Project.DocsLang, m.Project.SpecsLang, cfg.DocsLang, cfg.SpecsLang)
	}
	if !slices.Equal(m.Project.Capabilities, cfg.Capabilities()) {
		t.Fatalf("manifest capabilities = %v, want %v", m.Project.Capabilities, cfg.Capabilities())
	}
	canonical, err := templates.CanonicalHarnessFiles()
	if err != nil {
		t.Fatalf("CanonicalHarnessFiles: %v", err)
	}
	if len(m.ManagedFiles) != len(canonical) {
		t.Fatalf("manifest managed_files count = %d, want %d", len(m.ManagedFiles), len(canonical))
	}
	for _, c := range canonical {
		rendered, ok := byPath[c.Path]
		if !ok {
			t.Fatalf("rendered project missing canonical file %s", c.Path)
		}
		want := manifest.HashContent(rendered.Content)
		if got := m.ManagedFiles[c.Path]; got != want {
			t.Errorf("manifest digest mismatch for %s: got %q, want %q", c.Path, got, want)
		}
	}
}

func TestRenderProjectDeterministicOrder(t *testing.T) {
	cfg := spec.Default("order-check")
	cfg.CLI = true
	cfg.API = true

	a, err := templates.RenderProject(cfg)
	if err != nil {
		t.Fatalf("first render: %v", err)
	}
	b, err := templates.RenderProject(cfg)
	if err != nil {
		t.Fatalf("second render: %v", err)
	}
	if len(a) != len(b) {
		t.Fatalf("file counts differ: %d vs %d", len(a), len(b))
	}
	for i := range a {
		if a[i].Path != b[i].Path || string(a[i].Content) != string(b[i].Content) {
			t.Fatalf("mismatch at index %d (%s vs %s)", i, a[i].Path, b[i].Path)
		}
	}
}

func TestCanonicalHarnessFiles(t *testing.T) {
	files, err := templates.CanonicalHarnessFiles()
	if err != nil {
		t.Fatalf("CanonicalHarnessFiles: %v", err)
	}
	if len(files) != 13 {
		t.Fatalf("expected 13 canonical harness files (8 skills with assets/scripts + specs/README.md + go-test-nonempty.sh + docs_test.go), got %d", len(files))
	}

	skillRoots := map[string]bool{}
	allowedCompanionDirs := map[string]bool{"assets": true, "references": true, "scripts": true}

	for _, f := range files {
		if strings.Contains(string(f.Content), "—") {
			t.Errorf("canonical harness file %s must not contain em-dashes", f.Path)
		}
		rest, ok := strings.CutPrefix(f.Path, ".agents/skills/")
		if !ok {
			continue
		}
		parts := strings.Split(rest, "/")
		if len(parts) < 2 {
			t.Errorf("invalid skill path %s", f.Path)
			continue
		}
		skillName := parts[0]
		if len(parts) == 2 && parts[1] == "SKILL.md" {
			skillRoots[skillName] = true
			body := string(f.Content)
			if !strings.HasPrefix(body, "---\n") || !strings.Contains(body, "name: "+skillName+"\n") || !strings.Contains(body, "description: ") {
				t.Errorf("skill %s missing valid YAML frontmatter (---, name: %s, description:)", f.Path, skillName)
			}
			continue
		}
		if len(parts) < 3 || !allowedCompanionDirs[parts[1]] {
			t.Errorf("skill companion file %s must live under assets/, references/, or scripts/", f.Path)
		}
		if parts[1] == "scripts" && !f.Executable {
			t.Errorf("skill script %s must be marked executable", f.Path)
		}
		if parts[1] != "scripts" && f.Executable {
			t.Errorf("non-script skill file %s must not be marked executable", f.Path)
		}
	}

	skills := templates.CanonicalSkillNames()
	want := []string{
		"sdlc-challenge",
		"sdlc-docs",
		"sdlc-implement",
		"sdlc-plan",
		"sdlc-preview",
		"sdlc-research",
		"sdlc-review",
		"sdlc-specify",
	}
	if !slices.Equal(skills, want) {
		t.Fatalf("CanonicalSkillNames() = %v, want %v", skills, want)
	}
	for _, s := range skills {
		if !skillRoots[s] {
			t.Errorf("canonical skill %s missing root SKILL.md", s)
		}
	}
}

func TestRenderProjectEscapesSpecialDescription(t *testing.T) {
	cfg := spec.ProjectConfig{
		Name:        "escape-app",
		Module:      "github.com/acme/escape-app",
		Description: `Service "alpha" <beta> & {gamma}`,
		CLI:         true,
		API:         true,
		Web:         true,
		Omarchy:     true,
	}

	files, err := templates.RenderProject(cfg)
	if err != nil {
		t.Fatalf("RenderProject with special chars: %v", err)
	}
	byPath := map[string]string{}
	for _, f := range files {
		byPath[f.Path] = string(f.Content)
	}

	if !strings.Contains(byPath["internal/cli/cli.go"], `"Service \"alpha\" <beta> & {gamma}"`) {
		t.Errorf("expected Go-escaped Short in cli.go, got:\n%s", byPath["internal/cli/cli.go"])
	}
	if !strings.Contains(byPath["docs/index.html"], `Service &#34;alpha&#34; &lt;beta&gt; &amp; {gamma}`) {
		t.Errorf("expected HTML-escaped description in docs/index.html")
	}
	if !strings.Contains(byPath["internal/omarchy/plugin/manifest.json"], `"description": "Service \"alpha\"`) {
		t.Errorf("expected JSON-escaped description in manifest.json")
	}
}

func TestRenderProjectStorageEngines(t *testing.T) {
	cases := []struct {
		kind        spec.StorageKind
		adapterFile string
		driverMod   string
		depguardID  string
	}{
		{spec.StoragePostgres, "internal/storage/postgres/store.go", "github.com/jackc/pgx/v5", "postgres-adapter-boundary"},
		{spec.StorageMySQL, "internal/storage/mysql/store.go", "github.com/go-sql-driver/mysql", "mysql-adapter-boundary"},
		{spec.StorageMariaDB, "internal/storage/mariadb/store.go", "github.com/go-sql-driver/mysql", "mariadb-adapter-boundary"},
	}

	for _, tc := range cases {
		t.Run(string(tc.kind), func(t *testing.T) {
			cfg := spec.ProjectConfig{
				Name:    "db-svc",
				Module:  "github.com/acme/db-svc",
				CLI:     true,
				API:     true,
				Daemon:  true,
				Storage: tc.kind,
			}
			files, err := templates.RenderProject(cfg)
			if err != nil {
				t.Fatalf("RenderProject(%s): %v", tc.kind, err)
			}
			byPath := map[string]templates.File{}
			for _, f := range files {
				byPath[f.Path] = f
			}
			if _, ok := byPath[tc.adapterFile]; !ok {
				t.Fatalf("missing expected adapter file %s", tc.adapterFile)
			}
			if !strings.Contains(string(byPath["go.mod"].Content), tc.driverMod) {
				t.Errorf("go.mod missing driver %s", tc.driverMod)
			}
			lintCfg := string(byPath[".golangci.yml"].Content)
			if !strings.Contains(lintCfg, tc.depguardID) || !strings.Contains(lintCfg, tc.driverMod) {
				t.Errorf(".golangci.yml missing %s / %s", tc.depguardID, tc.driverMod)
			}
			assertRenderedManifest(t, cfg, byPath)
		})
	}
}

func TestRenderProjectLocalesDefaultPTBRAndHybrid(t *testing.T) {
	cases := []struct {
		name           string
		docsLang       string
		specsLang      string
		wantDocsLang   string
		wantSpecsLang  string
		wantAgentsSub  string
		wantDistLang   string
		wantDistSub    string
		wantSPALang    string
		wantQMLTooltip string
	}{
		{
			name:           "default en",
			docsLang:       "",
			specsLang:      "",
			wantDocsLang:   "en",
			wantSpecsLang:  "en",
			wantAgentsSub:  "# Repository Guidelines: locale-demo",
			wantDistLang:   `<html lang="en">`,
			wantDistSub:    "Run <code>make build-web</code>",
			wantSPALang:    `<html lang="en">`,
			wantQMLTooltip: `tooltipText: root.available ? "Locale Demo active" : "Locale Demo unavailable"`,
		},
		{
			name:           "pt-BR full",
			docsLang:       "pt-br",
			specsLang:      "pt-BR",
			wantDocsLang:   "pt-BR",
			wantSpecsLang:  "pt-BR",
			wantAgentsSub:  "# Diretrizes do Repositório: locale-demo",
			wantDistLang:   `<html lang="pt-BR">`,
			wantDistSub:    "Execute <code>make build-web</code>",
			wantSPALang:    `<html lang="pt-BR">`,
			wantQMLTooltip: `tooltipText: root.available ? "Locale Demo ativo" : "Locale Demo indisponível"`,
		},
		{
			name:           "hybrid en docs and pt-BR specs",
			docsLang:       "en",
			specsLang:      "pt-br",
			wantDocsLang:   "en",
			wantSpecsLang:  "pt-BR",
			wantAgentsSub:  "# Repository Guidelines: locale-demo",
			wantDistLang:   `<html lang="en">`,
			wantDistSub:    "Run <code>make build-web</code>",
			wantSPALang:    `<html lang="en">`,
			wantQMLTooltip: `tooltipText: root.available ? "Locale Demo active" : "Locale Demo unavailable"`,
		},
		{
			name:           "other bcp47 es",
			docsLang:       "es",
			specsLang:      "es",
			wantDocsLang:   "es",
			wantSpecsLang:  "es",
			wantAgentsSub:  "# Repository Guidelines: locale-demo",
			wantDistLang:   `<html lang="es">`,
			wantDistSub:    "Run <code>make build-web</code>",
			wantSPALang:    `<html lang="es">`,
			wantQMLTooltip: `tooltipText: root.available ? "Locale Demo active" : "Locale Demo unavailable"`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := spec.ProjectConfig{
				Name:      "locale-demo",
				Module:    "github.com/acme/locale-demo",
				DocsLang:  tc.docsLang,
				SpecsLang: tc.specsLang,
				Web:       true,
				Omarchy:   true,
			}
			files, err := templates.RenderProject(cfg)
			if err != nil {
				t.Fatalf("RenderProject(%s): %v", tc.name, err)
			}
			byPath := map[string]templates.File{}
			for _, f := range files {
				byPath[f.Path] = f
			}

			agents := string(byPath["AGENTS.md"].Content)
			if !strings.Contains(agents, tc.wantAgentsSub) {
				t.Errorf("AGENTS.md missing %q:\n%s", tc.wantAgentsSub, agents)
			}
			for _, required := range []string{
				"Code, comments, CLI, Makefile, commits:** `en`",
				"Living documentation (`docs/`):** `" + tc.wantDocsLang + "`",
				"Specifications & plans (`specs/`):** `" + tc.wantSpecsLang + "`",
			} {
				if !strings.Contains(agents, required) {
					t.Errorf("AGENTS.md missing explicit language rule %q:\n%s", required, agents)
				}
			}

			if _, hasClaude := byPath["CLAUDE.md"]; hasClaude {
				t.Errorf("CLAUDE.md must not be rendered for locale %s", tc.name)
			}

			distHTML := string(byPath["internal/ui/dist/index.html"].Content)
			if !strings.Contains(distHTML, tc.wantDistLang) || !strings.Contains(distHTML, tc.wantDistSub) {
				t.Errorf("internal/ui/dist/index.html mismatch:\n%s", distHTML)
			}
			spaHTML := string(byPath["web/index.html"].Content)
			if !strings.Contains(spaHTML, tc.wantSPALang) {
				t.Errorf("web/index.html missing %q:\n%s", tc.wantSPALang, spaHTML)
			}
			docsHTML := string(byPath["docs/index.html"].Content)
			if !strings.Contains(docsHTML, tc.wantDistLang) {
				t.Errorf("docs/index.html missing %q:\n%s", tc.wantDistLang, docsHTML)
			}
			sidebar := string(byPath["docs/_sidebar.md"].Content)
			if !strings.Contains(sidebar, "](/adr/)") || strings.Contains(sidebar, "0001-initial-architecture.md") {
				t.Errorf("docs/_sidebar.md must keep O(1) /adr/ entry without individual ADRs:\n%s", sidebar)
			}
			adrIndex := string(byPath["docs/adr/README.md"].Content)
			if !strings.Contains(adrIndex, "(0001-initial-architecture.md)") || !strings.Contains(adrIndex, "| 0001 |") {
				t.Errorf("docs/adr/README.md must render 5-column GFM table with relative ADR link:\n%s", adrIndex)
			}
			adr0001 := string(byPath["docs/adr/0001-initial-architecture.md"].Content)
			if !strings.Contains(adr0001, "](./)") {
				t.Errorf("docs/adr/0001-initial-architecture.md must include relative ./ back-link:\n%s", adr0001)
			}
			qml := string(byPath["internal/omarchy/plugin/BarWidget.qml"].Content)
			if !strings.Contains(qml, tc.wantQMLTooltip) {
				t.Errorf("internal/omarchy/plugin/BarWidget.qml missing %q:\n%s", tc.wantQMLTooltip, qml)
			}

			rawManifest := string(byPath[manifest.FileName].Content)
			if !strings.Contains(rawManifest, `"docs_lang": "`+tc.wantDocsLang+`"`) || !strings.Contains(rawManifest, `"specs_lang": "`+tc.wantSpecsLang+`"`) {
				t.Errorf(".faber.json missing explicit locales (%s, %s):\n%s", tc.wantDocsLang, tc.wantSpecsLang, rawManifest)
			}
			assertRenderedManifest(t, cfg, byPath)
		})
	}
}
