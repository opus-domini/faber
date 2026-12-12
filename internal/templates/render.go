// Package templates embeds and deterministically renders Golden Path project files
// and canonical SDLC harness assets.
package templates

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"go/format"
	"html"
	"io/fs"
	"slices"
	"strconv"
	"strings"
	"text/template"
	"time"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/spec"
	"github.com/opus-domini/faber/pkg/faber"
)

//go:embed all:assets
var assetsFS embed.FS

// File represents a single rendered output file ready to write to disk.
type File struct {
	Path       string
	Content    []byte
	Executable bool
}

type templateData struct {
	spec.ProjectConfig
	PackageName          string
	Title                string
	EnvPrefix            string
	OmarchyPluginID      string
	DocsIsPTBR           bool
	SpecsIsPTBR          bool
	HasStorage           bool
	HasSQLite            bool
	HasPostgres          bool
	HasMySQL             bool
	HasMariaDB           bool
	StoragePackage       string
	StorageDriverModule  string
	StorageDriverVersion string
	StorageDisplayName   string
	StorageDSNFlag       string
	StorageDSNEnvVar     string
	StorageDSNDefault    string
	StorageDSNHelp       string
	HasHTTP              bool
	CobraVersion         string
	NodeVersion          string
	NPMVersion           string
	GolangCILintVersion  string
	GovulncheckVersion   string
	Date                 string
}

var templateFuncs = template.FuncMap{
	"goQuote":    strconv.Quote,
	"htmlEscape": html.EscapeString,
	"jsonQuote": func(s string) (string, error) {
		b, err := json.Marshal(s)
		if err != nil {
			return "", err
		}
		return string(b), nil
	},
}

type entry struct {
	src        string
	dst        func(spec.ProjectConfig) string
	when       func(spec.ProjectConfig) bool
	executable bool
	raw        bool
}

func fixed(path string) func(spec.ProjectConfig) string {
	return func(spec.ProjectConfig) string { return path }
}

func always(spec.ProjectConfig) bool { return true }

var canonicalCoreHarnessEntries = []entry{
	{src: "assets/harness/specs/README.md", dst: fixed("specs/README.md"), when: always, raw: true},
	{src: "assets/harness/scripts/go-test-nonempty.sh", dst: fixed("scripts/go-test-nonempty.sh"), when: always, executable: true, raw: true},
	{src: "assets/harness/contract/docs_test.go.tmpl", dst: fixed("internal/contract/docs_test.go"), when: always, raw: true},
}

func canonicalHarnessEntries() ([]entry, error) {
	entries := make([]entry, 0, len(canonicalCoreHarnessEntries)+12)
	entries = append(entries, canonicalCoreHarnessEntries...)

	const skillsRoot = "assets/harness/skills"
	err := fs.WalkDir(assetsFS, skillsRoot, func(srcPath string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		rel, ok := strings.CutPrefix(srcPath, skillsRoot+"/")
		if !ok || rel == "" {
			return nil
		}
		entries = append(entries, entry{
			src:        srcPath,
			dst:        fixed(".agents/skills/" + rel),
			when:       always,
			executable: isSkillScript(rel),
			raw:        true,
		})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk canonical skills: %w", err)
	}
	return entries, nil
}

func isSkillScript(rel string) bool {
	parts := strings.Split(rel, "/")
	return len(parts) >= 3 && parts[1] == "scripts"
}

var projectEntries = []entry{
	// Base Golden Path
	{src: "assets/base/go.mod.tmpl", dst: fixed("go.mod"), when: always},
	{src: "assets/base/mise.toml.tmpl", dst: fixed("mise.toml"), when: always},
	{src: "assets/base/editorconfig.tmpl", dst: fixed(".editorconfig"), when: always},
	{src: "assets/base/gitignore.tmpl", dst: fixed(".gitignore"), when: always},
	{src: "assets/base/golangci.yml.tmpl", dst: fixed(".golangci.yml"), when: always},
	{src: "assets/base/Makefile.tmpl", dst: fixed("Makefile"), when: always},
	{src: "assets/base/ci.yml.tmpl", dst: fixed(".github/workflows/ci.yml"), when: always},
	{src: "assets/base/LICENSE.tmpl", dst: fixed("LICENSE"), when: always},
	{src: "assets/base/AGENTS.md.tmpl", dst: fixed("AGENTS.md"), when: always},
	{src: "assets/base/README.md.tmpl", dst: fixed("README.md"), when: always},
	{src: "assets/base/docs/nojekyll.tmpl", dst: fixed("docs/.nojekyll"), when: always},
	{src: "assets/base/docs/index.html.tmpl", dst: fixed("docs/index.html"), when: always},
	{src: "assets/base/docs/assets/css/theme.css", dst: fixed("docs/assets/css/theme.css"), when: always, raw: true},
	{src: "assets/base/docs/assets/js/mermaid.js", dst: fixed("docs/assets/js/mermaid.js"), when: always, raw: true},
	{src: "assets/base/docs/assets/js/sidebar.js", dst: fixed("docs/assets/js/sidebar.js"), when: always, raw: true},
	{src: "assets/base/docs/assets/js/copy-code.js", dst: fixed("docs/assets/js/copy-code.js"), when: always, raw: true},
	{src: "assets/base/docs/assets/js/zoom-image.js", dst: fixed("docs/assets/js/zoom-image.js"), when: always, raw: true},
	{src: "assets/base/docs/assets/js/search.js", dst: fixed("docs/assets/js/search.js"), when: always, raw: true},
	{src: "assets/base/docs/assets/js/adr.js", dst: fixed("docs/assets/js/adr.js"), when: always, raw: true},
	{src: "assets/base/docs/_sidebar.md.tmpl", dst: fixed("docs/_sidebar.md"), when: always},
	{src: "assets/base/docs/_404.md.tmpl", dst: fixed("docs/_404.md"), when: always},
	{src: "assets/base/docs/README.md.tmpl", dst: fixed("docs/README.md"), when: always},
	{src: "assets/base/docs/getting-started/quickstart.md.tmpl", dst: fixed("docs/getting-started/quickstart.md"), when: always},
	{src: "assets/base/docs/architecture/overview.md.tmpl", dst: fixed("docs/architecture/overview.md"), when: always},
	{src: "assets/base/docs/adr/README.md.tmpl", dst: fixed("docs/adr/README.md"), when: always},
	{src: "assets/base/docs/adr/0001-initial-architecture.md.tmpl", dst: fixed("docs/adr/0001-initial-architecture.md"), when: always},
	{
		src:  "assets/base/pkg/version.go.tmpl",
		dst:  func(c spec.ProjectConfig) string { return "pkg/" + c.PackageName() + "/version.go" },
		when: always,
	},
	{
		src:  "assets/base/pkg/version_test.go.tmpl",
		dst:  func(c spec.ProjectConfig) string { return "pkg/" + c.PackageName() + "/version_test.go" },
		when: always,
	},
	{src: "assets/base/internal/health/health.go.tmpl", dst: fixed("internal/health/health.go"), when: always},
	{src: "assets/base/internal/health/health_test.go.tmpl", dst: fixed("internal/health/health_test.go"), when: always},
	{
		src:  "assets/base/cmd/main.go.tmpl",
		dst:  func(c spec.ProjectConfig) string { return "cmd/" + c.Name + "/main.go" },
		when: always,
	},

	// CLI capability
	{src: "assets/cli/cli.go.tmpl", dst: fixed("internal/cli/cli.go"), when: func(c spec.ProjectConfig) bool { return c.CLI }},
	{src: "assets/cli/help.go.tmpl", dst: fixed("internal/cli/help.go"), when: func(c spec.ProjectConfig) bool { return c.CLI }},
	{src: "assets/cli/version.go.tmpl", dst: fixed("internal/cli/version.go"), when: func(c spec.ProjectConfig) bool { return c.CLI }},
	{src: "assets/cli/doctor.go.tmpl", dst: fixed("internal/cli/doctor.go"), when: func(c spec.ProjectConfig) bool { return c.CLI }},
	{src: "assets/cli/completion.go.tmpl", dst: fixed("internal/cli/completion.go"), when: func(c spec.ProjectConfig) bool { return c.CLI }},
	{src: "assets/cli/cli_test.go.tmpl", dst: fixed("internal/cli/cli_test.go"), when: func(c spec.ProjectConfig) bool { return c.CLI }},

	// HTTP API capability
	{src: "assets/api/dto.go.tmpl", dst: fixed("internal/api/dto.go"), when: func(c spec.ProjectConfig) bool { return c.HasHTTP() }},
	{src: "assets/api/server.go.tmpl", dst: fixed("internal/api/server.go"), when: func(c spec.ProjectConfig) bool { return c.HasHTTP() }},
	{src: "assets/api/server_test.go.tmpl", dst: fixed("internal/api/server_test.go"), when: func(c spec.ProjectConfig) bool { return c.HasHTTP() }},

	// Storage capability (port + engine adapter)
	{src: "assets/base/internal/health/storage.go.tmpl", dst: fixed("internal/health/storage.go"), when: func(c spec.ProjectConfig) bool { return c.HasStorage() }},
	{src: "assets/storage/sqlite/store.go.tmpl", dst: fixed("internal/storage/sqlite/store.go"), when: func(c spec.ProjectConfig) bool { return c.HasSQLite() }},
	{src: "assets/storage/sqlite/store_test.go.tmpl", dst: fixed("internal/storage/sqlite/store_test.go"), when: func(c spec.ProjectConfig) bool { return c.HasSQLite() }},
	{src: "assets/storage/postgres/store.go.tmpl", dst: fixed("internal/storage/postgres/store.go"), when: func(c spec.ProjectConfig) bool { return c.HasPostgres() }},
	{src: "assets/storage/postgres/store_test.go.tmpl", dst: fixed("internal/storage/postgres/store_test.go"), when: func(c spec.ProjectConfig) bool { return c.HasPostgres() }},
	{src: "assets/storage/mysql/store.go.tmpl", dst: fixed("internal/storage/mysql/store.go"), when: func(c spec.ProjectConfig) bool { return c.HasMySQL() }},
	{src: "assets/storage/mysql/store_test.go.tmpl", dst: fixed("internal/storage/mysql/store_test.go"), when: func(c spec.ProjectConfig) bool { return c.HasMySQL() }},
	{src: "assets/storage/mariadb/store.go.tmpl", dst: fixed("internal/storage/mariadb/store.go"), when: func(c spec.ProjectConfig) bool { return c.HasMariaDB() }},
	{src: "assets/storage/mariadb/store_test.go.tmpl", dst: fixed("internal/storage/mariadb/store_test.go"), when: func(c spec.ProjectConfig) bool { return c.HasMariaDB() }},

	// Web SPA capability
	{src: "assets/web/ui/embed.go.tmpl", dst: fixed("internal/ui/embed.go"), when: func(c spec.ProjectConfig) bool { return c.Web }},
	{src: "assets/web/ui/dist/index.html.tmpl", dst: fixed("internal/ui/dist/index.html"), when: func(c spec.ProjectConfig) bool { return c.Web }},
	{src: "assets/web/spa/package.json.tmpl", dst: fixed("web/package.json"), when: func(c spec.ProjectConfig) bool { return c.Web }},
	{src: "assets/web/spa/tsconfig.json.tmpl", dst: fixed("web/tsconfig.json"), when: func(c spec.ProjectConfig) bool { return c.Web }},
	{src: "assets/web/spa/vite.config.ts.tmpl", dst: fixed("web/vite.config.ts"), when: func(c spec.ProjectConfig) bool { return c.Web }},
	{src: "assets/web/spa/vitest.config.ts.tmpl", dst: fixed("web/vitest.config.ts"), when: func(c spec.ProjectConfig) bool { return c.Web }},
	{src: "assets/web/spa/index.html.tmpl", dst: fixed("web/index.html"), when: func(c spec.ProjectConfig) bool { return c.Web }},
	{src: "assets/web/spa/gitignore.tmpl", dst: fixed("web/.gitignore"), when: func(c spec.ProjectConfig) bool { return c.Web }},
	{src: "assets/web/spa/src/main.tsx.tmpl", dst: fixed("web/src/main.tsx"), when: func(c spec.ProjectConfig) bool { return c.Web }},
	{src: "assets/web/spa/src/App.tsx.tmpl", dst: fixed("web/src/App.tsx"), when: func(c spec.ProjectConfig) bool { return c.Web }},
	{src: "assets/web/spa/src/App.test.tsx.tmpl", dst: fixed("web/src/App.test.tsx"), when: func(c spec.ProjectConfig) bool { return c.Web }},

	// Daemon capability
	{src: "assets/daemon/daemon.go.tmpl", dst: fixed("internal/daemon/daemon.go"), when: func(c spec.ProjectConfig) bool { return c.Daemon }},
	{src: "assets/daemon/daemon_test.go.tmpl", dst: fixed("internal/daemon/daemon_test.go"), when: func(c spec.ProjectConfig) bool { return c.Daemon }},
	{
		src:  "assets/daemon/systemd.service.tmpl",
		dst:  func(c spec.ProjectConfig) string { return "packaging/systemd/" + c.Name + ".service" },
		when: func(c spec.ProjectConfig) bool { return c.Daemon },
	},

	// Omarchy plugin capability (not linked into the binary; make install-omarchy copies plugin/ from the source tree)
	{src: "assets/omarchy/embed.go.tmpl", dst: fixed("internal/omarchy/embed.go"), when: func(c spec.ProjectConfig) bool { return c.Omarchy }},
	{src: "assets/omarchy/embed_test.go.tmpl", dst: fixed("internal/omarchy/embed_test.go"), when: func(c spec.ProjectConfig) bool { return c.Omarchy }},
	{src: "assets/omarchy/manifest.json.tmpl", dst: fixed("internal/omarchy/plugin/manifest.json"), when: func(c spec.ProjectConfig) bool { return c.Omarchy }},
	{src: "assets/omarchy/Service.qml.tmpl", dst: fixed("internal/omarchy/plugin/Service.qml"), when: func(c spec.ProjectConfig) bool { return c.Omarchy }},
	{src: "assets/omarchy/BarWidget.qml.tmpl", dst: fixed("internal/omarchy/plugin/BarWidget.qml"), when: func(c spec.ProjectConfig) bool { return c.Omarchy }},
}

// CanonicalSkillNames returns the sorted list of canonical SDLC skill names
// managed under .agents/skills/<name>/SKILL.md.
func CanonicalSkillNames() []string {
	entries, err := canonicalHarnessEntries()
	if err != nil {
		return nil
	}
	const prefix = ".agents/skills/"
	const suffix = "/SKILL.md"
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		dst := e.dst(spec.ProjectConfig{})
		if rest, ok := strings.CutPrefix(dst, prefix); ok {
			if name, ok := strings.CutSuffix(rest, suffix); ok && name != "" && !strings.Contains(name, "/") {
				names = append(names, name)
			}
		}
	}
	slices.Sort(names)
	return names
}

// CanonicalHarnessFiles returns the verbatim SDLC harness files managed by faber update.
func CanonicalHarnessFiles() ([]File, error) {
	entries, err := canonicalHarnessEntries()
	if err != nil {
		return nil, err
	}
	files := make([]File, 0, len(entries))
	for _, e := range entries {
		content, readErr := fs.ReadFile(assetsFS, e.src)
		if readErr != nil {
			return nil, fmt.Errorf("read canonical asset %s: %w", e.src, readErr)
		}
		files = append(files, File{
			Path:       e.dst(spec.ProjectConfig{}),
			Content:    content,
			Executable: e.executable,
		})
	}
	sortFiles(files)
	return files, nil
}

// RenderProject renders the complete, deterministically ordered set of files for cfg.
func RenderProject(cfg spec.ProjectConfig) ([]File, error) {
	cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	data := buildTemplateData(cfg)

	harness, err := CanonicalHarnessFiles()
	if err != nil {
		return nil, err
	}
	files := make([]File, 0, len(harness)+len(projectEntries)+1)
	files = append(files, harness...)

	managed := make([]manifest.ManagedEntry, 0, len(harness))
	for _, f := range harness {
		managed = append(managed, manifest.ManagedEntry{Path: f.Path, Content: f.Content})
	}
	m := manifest.New(cfg, faber.Version(), managed)
	manifestBytes, err := manifest.Marshal(m)
	if err != nil {
		return nil, err
	}
	files = append(files, File{Path: manifest.FileName, Content: manifestBytes})

	for _, e := range projectEntries {
		if !e.when(cfg) {
			continue
		}
		rendered, renderErr := renderEntry(e, cfg, data)
		if renderErr != nil {
			return nil, renderErr
		}
		files = append(files, rendered)
	}

	sortFiles(files)
	return files, nil
}

func renderEntry(e entry, cfg spec.ProjectConfig, data templateData) (File, error) {
	rawBytes, err := fs.ReadFile(assetsFS, e.src)
	if err != nil {
		return File{}, fmt.Errorf("read template %s: %w", e.src, err)
	}

	dstPath := e.dst(cfg)
	if e.raw {
		return File{Path: dstPath, Content: rawBytes, Executable: e.executable}, nil
	}

	tmpl, err := template.New(e.src).Delims("[[", "]]").Funcs(templateFuncs).Option("missingkey=error").Parse(string(rawBytes))
	if err != nil {
		return File{}, fmt.Errorf("parse template %s: %w", e.src, err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return File{}, fmt.Errorf("execute template %s: %w", e.src, err)
	}

	out := buf.Bytes()
	if strings.HasSuffix(dstPath, ".go") {
		formatted, fmtErr := format.Source(out)
		if fmtErr != nil {
			return File{}, fmt.Errorf("gofmt rendered %s: %w", dstPath, fmtErr)
		}
		out = formatted
	}

	return File{Path: dstPath, Content: out, Executable: e.executable}, nil
}

func buildTemplateData(cfg spec.ProjectConfig) templateData {
	envPrefix := cfg.EnvPrefix()
	dsnFlag := "dsn"
	dsnEnvVar := envPrefix + "_DSN"
	dsnDefault := ""
	dsnHelp := ""
	switch cfg.Storage {
	case spec.StorageSQLite:
		dsnFlag = "db"
		dsnEnvVar = envPrefix + "_DB"
		dsnDefault = cfg.Name + ".db"
		dsnHelp = "SQLite database path or :memory:"
	case spec.StoragePostgres:
		dsnHelp = fmt.Sprintf("PostgreSQL connection string (or $%s)", dsnEnvVar)
	case spec.StorageMySQL:
		dsnHelp = fmt.Sprintf("MySQL DSN (or $%s)", dsnEnvVar)
	case spec.StorageMariaDB:
		dsnHelp = fmt.Sprintf("MariaDB DSN (or $%s)", dsnEnvVar)
	case spec.StorageNone:
	}

	return templateData{
		ProjectConfig:        cfg,
		PackageName:          cfg.PackageName(),
		Title:                cfg.Title(),
		EnvPrefix:            envPrefix,
		OmarchyPluginID:      cfg.OmarchyPluginID(),
		DocsIsPTBR:           cfg.DocsIsPTBR(),
		SpecsIsPTBR:          cfg.SpecsIsPTBR(),
		HasStorage:           cfg.HasStorage(),
		HasSQLite:            cfg.HasSQLite(),
		HasPostgres:          cfg.HasPostgres(),
		HasMySQL:             cfg.HasMySQL(),
		HasMariaDB:           cfg.HasMariaDB(),
		StoragePackage:       string(cfg.Storage),
		StorageDriverModule:  cfg.StorageDriverModule(),
		StorageDriverVersion: cfg.StorageDriverVersion(),
		StorageDisplayName:   cfg.StorageDisplayName(),
		StorageDSNFlag:       dsnFlag,
		StorageDSNEnvVar:     dsnEnvVar,
		StorageDSNDefault:    dsnDefault,
		StorageDSNHelp:       dsnHelp,
		HasHTTP:              cfg.HasHTTP(),
		CobraVersion:         spec.DefaultCobraVersion,
		NodeVersion:          spec.DefaultNodeVersion,
		NPMVersion:           spec.DefaultNPMVersion,
		GolangCILintVersion:  spec.DefaultGolangCILintVersion,
		GovulncheckVersion:   spec.DefaultGovulncheckVersion,
		Date:                 time.Now().UTC().Format("2006-01-02"),
	}
}

func sortFiles(files []File) {
	slices.SortFunc(files, func(a, b File) int {
		return strings.Compare(a.Path, b.Path)
	})
}
