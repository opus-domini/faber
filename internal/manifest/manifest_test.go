package manifest_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/spec"
)

func TestManifestMarshalParseAndDeterminism(t *testing.T) {
	cfg := spec.ProjectConfig{
		Name:      "flag-service",
		Module:    "github.com/acme/flag-service",
		Author:    "Acme",
		DocsLang:  "en",
		SpecsLang: "pt-br",
		CLI:       true,
		API:       true,
		Storage:   spec.StorageSQLite,
	}
	managed := []manifest.ManagedEntry{
		{Path: "specs/README.md", Content: []byte("# specs\n")},
		{Path: ".agents/skills/sdlc-plan/SKILL.md", Content: []byte("# plan\n")},
	}

	m := manifest.New(cfg, "0.2.0", managed)
	raw1, err := manifest.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal 1: %v", err)
	}
	raw2, err := manifest.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal 2: %v", err)
	}
	if !bytes.Equal(raw1, raw2) {
		t.Fatal("Marshal output must be byte-for-byte deterministic")
	}
	if !strings.Contains(string(raw1), `"docs_lang": "en"`) || !strings.Contains(string(raw1), `"specs_lang": "pt-BR"`) {
		t.Fatalf("expected explicit docs_lang and normalized specs_lang in JSON, got:\n%s", string(raw1))
	}
	if strings.Contains(string(raw1), `"go_version"`) {
		t.Fatalf("manifest Marshal must not emit go_version, got:\n%s", string(raw1))
	}

	parsed, err := manifest.Parse(raw1)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if parsed.SchemaVersion != manifest.CurrentSchemaVersion || parsed.FaberVersion != "0.2.0" {
		t.Fatalf("unexpected header: %+v", parsed)
	}
	if parsed.Project.DocsLang != "en" || parsed.Project.SpecsLang != "pt-BR" {
		t.Fatalf("unexpected parsed langs: docs=%q specs=%q", parsed.Project.DocsLang, parsed.Project.SpecsLang)
	}
	if !parsed.HasCapability("storage:sqlite") || parsed.HasCapability("web") {
		t.Fatalf("unexpected capabilities: %v", parsed.Project.Capabilities)
	}
	if !strings.HasPrefix(parsed.ManagedFiles["specs/README.md"], "sha256:") {
		t.Fatalf("expected sha256 prefix, got %q", parsed.ManagedFiles["specs/README.md"])
	}
}

func TestManifestLocaleDefaultsNormalizationAndValidation(t *testing.T) {
	// Older schema v1 manifests without docs_lang/specs_lang default cleanly to "en".
	legacy := `{"schema_version":1,"faber_version":"0.1.0","project":{"name":"legacy-app","module":"example.com/legacy-app","author":"Team","go_version":"1.27.4","capabilities":[]},"managed_files":{}}`
	m, err := manifest.Parse([]byte(legacy))
	if err != nil {
		t.Fatalf("Parse legacy manifest without locale fields: %v", err)
	}
	if m.Project.DocsLang != spec.DefaultLang || m.Project.SpecsLang != spec.DefaultLang {
		t.Fatalf("expected omitted locales to default to %q, got docs=%q specs=%q", spec.DefaultLang, m.Project.DocsLang, m.Project.SpecsLang)
	}
	remarshaled, err := manifest.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal legacy manifest: %v", err)
	}
	if !strings.Contains(string(remarshaled), `"docs_lang": "en"`) || !strings.Contains(string(remarshaled), `"specs_lang": "en"`) {
		t.Fatalf("expected explicit docs_lang/specs_lang after marshal:\n%s", string(remarshaled))
	}
	if strings.Contains(string(remarshaled), `"go_version"`) {
		t.Fatalf("remarshaled legacy manifest must drop deprecated go_version:\n%s", string(remarshaled))
	}

	// Non-canonical casing is normalized on Parse.
	mixedCase := `{"schema_version":1,"faber_version":"0.2.0","project":{"name":"i18n-app","module":"example.com/i18n-app","docs_lang":"pt-br","specs_lang":"EN-us"}}`
	norm, err := manifest.Parse([]byte(mixedCase))
	if err != nil {
		t.Fatalf("Parse mixed-case locales: %v", err)
	}
	if norm.Project.DocsLang != "pt-BR" || norm.Project.SpecsLang != "en-US" {
		t.Fatalf("expected normalized locales (pt-BR, en-US), got (%q, %q)", norm.Project.DocsLang, norm.Project.SpecsLang)
	}

	// Invalid locales are rejected.
	invalidCases := []struct {
		name string
		raw  string
	}{
		{"invalid docs_lang", `{"schema_version":1,"faber_version":"0.2.0","project":{"name":"a","module":"example.com/a","docs_lang":"en_US"}}`},
		{"whitespace docs_lang", `{"schema_version":1,"faber_version":"0.2.0","project":{"name":"a","module":"example.com/a","docs_lang":"   "}}`},
		{"invalid specs_lang", `{"schema_version":1,"faber_version":"0.2.0","project":{"name":"a","module":"example.com/a","specs_lang":"english"}}`},
		{"numeric specs_lang", `{"schema_version":1,"faber_version":"0.2.0","project":{"name":"a","module":"example.com/a","specs_lang":"123"}}`},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, parseErr := manifest.Parse([]byte(tc.raw)); parseErr == nil {
				t.Fatalf("expected Parse error for %s", tc.name)
			}
		})
	}
}

func TestManifestParseErrors(t *testing.T) {
	validDigest := manifest.HashContent([]byte("ok"))
	cases := []struct {
		name string
		raw  string
	}{
		{"empty", ""},
		{"null", "null"},
		{"unknown field", `{"schema_version":1,"faber_version":"0.1.0","project":{"name":"a","module":"example.com/a"},"extra":true}`},
		{"trailing content", `{"schema_version":1,"faber_version":"0.1.0","project":{"name":"a","module":"example.com/a"}}{}`},
		{"schema zero", `{"schema_version":0,"faber_version":"0.1.0","project":{"name":"a","module":"example.com/a"}}`},
		{"future schema", `{"schema_version":99,"faber_version":"0.1.0","project":{"name":"a","module":"example.com/a"}}`},
		{"missing faber_version", `{"schema_version":1,"project":{"name":"a","module":"example.com/a"}}`},
		{"missing project name", `{"schema_version":1,"faber_version":"0.1.0","project":{"module":"example.com/a"}}`},
		{"missing project module", `{"schema_version":1,"faber_version":"0.1.0","project":{"name":"a"}}`},
		{"invalid digest algorithm", `{"schema_version":1,"faber_version":"0.1.0","project":{"name":"a","module":"example.com/a"},"managed_files":{"specs/README.md":"md5:1234"}}`},
		{"short sha256 digest", `{"schema_version":1,"faber_version":"0.1.0","project":{"name":"a","module":"example.com/a"},"managed_files":{"specs/README.md":"sha256:abcd"}}`},
		{"uppercase sha256 digest", `{"schema_version":1,"faber_version":"0.1.0","project":{"name":"a","module":"example.com/a"},"managed_files":{"specs/README.md":"sha256:` + strings.ToUpper(strings.TrimPrefix(validDigest, "sha256:")) + `"}}`},
		{"traversal managed key", `{"schema_version":1,"faber_version":"0.1.0","project":{"name":"a","module":"example.com/a"},"managed_files":{"../escape":"` + validDigest + `"}}`},
		{"absolute managed key", `{"schema_version":1,"faber_version":"0.1.0","project":{"name":"a","module":"example.com/a"},"managed_files":{"/etc/passwd":"` + validDigest + `"}}`},
		{"backslash managed key", `{"schema_version":1,"faber_version":"0.1.0","project":{"name":"a","module":"example.com/a"},"managed_files":{"specs\\README.md":"` + validDigest + `"}}`},
		{"unclean managed key", `{"schema_version":1,"faber_version":"0.1.0","project":{"name":"a","module":"example.com/a"},"managed_files":{"specs/../specs/README.md":"` + validDigest + `"}}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := manifest.Parse([]byte(tc.raw))
			if err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
			// Only a newer schema means "upgrade faber"; every other failure is a broken file.
			wantUnsupported := tc.name == "future schema"
			if got := errors.Is(err, manifest.ErrUnsupportedSchema); got != wantUnsupported {
				t.Fatalf("errors.Is(%v, ErrUnsupportedSchema) = %v, want %v", err, got, wantUnsupported)
			}
		})
	}
}

func TestManifestRootReadWriteSymlinkAndInfer(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	// Missing manifest returns found=false, err=nil.
	if _, found, err := manifest.ReadFromRoot(root); err != nil || found {
		t.Fatalf("expected found=false, err=nil; got found=%v err=%v", found, err)
	}

	// Infer from brownfield repo.
	if err := root.WriteFile("go.mod", []byte("module github.com/acme/legacy\n\ngo 1.27.4\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := root.MkdirAll("internal/cli", 0o750); err != nil {
		t.Fatal(err)
	}
	if err := root.MkdirAll("internal/storage/sqlite", 0o750); err != nil {
		t.Fatal(err)
	}
	if err := root.MkdirAll("internal/ui", 0o750); err != nil {
		t.Fatal(err)
	}
	if err := root.MkdirAll("web", 0o750); err != nil {
		t.Fatal(err)
	}

	inferred := manifest.InferFromRepo(root, dir)
	if inferred.Project.Module != "github.com/acme/legacy" {
		t.Errorf("inferred module = %q", inferred.Project.Module)
	}
	if inferred.Project.DocsLang != spec.DefaultLang || inferred.Project.SpecsLang != spec.DefaultLang {
		t.Errorf("inferred langs = (%q, %q), want (%q, %q)", inferred.Project.DocsLang, inferred.Project.SpecsLang, spec.DefaultLang, spec.DefaultLang)
	}
	if !slices.Equal(inferred.Project.Capabilities, []string{"cli", "storage:sqlite", "web"}) {
		t.Errorf("inferred capabilities = %v", inferred.Project.Capabilities)
	}

	// Round-trip WriteToRoot + ReadFromRoot (and verify no leftover temp files).
	if err := manifest.WriteToRoot(root, inferred); err != nil {
		t.Fatalf("WriteToRoot: %v", err)
	}
	rootEntries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range rootEntries {
		if strings.HasPrefix(entry.Name(), ".faber-tmp-") || entry.Name() == manifest.FileName+".tmp" {
			t.Fatalf("expected atomic WriteToRoot to leave no temporary file behind, found %s", entry.Name())
		}
	}
	got, found, err := manifest.ReadFromRoot(root)
	if err != nil || !found {
		t.Fatalf("ReadFromRoot: found=%v err=%v", found, err)
	}
	if got.Project.Module != "github.com/acme/legacy" {
		t.Fatalf("round-trip mismatch: %+v", got)
	}

	// Symlink at .faber.json must be rejected.
	outside := filepath.Join(t.TempDir(), "outside.json")
	if err := os.WriteFile(outside, []byte(`{"schema_version":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, manifest.FileName)); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, manifest.FileName)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := manifest.ReadFromRoot(root); err == nil {
		t.Fatal("expected ReadFromRoot to reject symlink")
	}
	if err := manifest.WriteToRoot(root, inferred); err == nil {
		t.Fatal("expected WriteToRoot to reject symlink")
	}
}

func TestManifestInferGoModCommentsTabsAndQuotes(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	goMod := "// leading comment\nmodule\t\"github.com/acme/quoted-app\" // inline comment\n\ngo\t1.27.4 // pinned toolchain\n"
	if err := root.WriteFile("go.mod", []byte(goMod), 0o644); err != nil {
		t.Fatal(err)
	}

	inferred := manifest.InferFromRepo(root, dir)
	if inferred.Project.Module != "github.com/acme/quoted-app" {
		t.Errorf("module = %q, want github.com/acme/quoted-app", inferred.Project.Module)
	}
	if inferred.Project.LegacyGoVersion != "" {
		t.Errorf("expected LegacyGoVersion to stay empty, got %q", inferred.Project.LegacyGoVersion)
	}

	for _, omarchyDir := range []string{"packaging/omarchy", "internal/omarchy/plugin"} {
		t.Run("infer-omarchy-"+omarchyDir, func(t *testing.T) {
			repoDir := t.TempDir()
			r, openErr := os.OpenRoot(repoDir)
			if openErr != nil {
				t.Fatal(openErr)
			}
			defer r.Close()
			if err := r.MkdirAll(omarchyDir, 0o750); err != nil {
				t.Fatal(err)
			}
			got := manifest.InferFromRepo(r, repoDir)
			if !got.HasCapability("omarchy") {
				t.Fatalf("expected capability omarchy from %s, got %v", omarchyDir, got.Project.Capabilities)
			}
		})
	}

	t.Run("infer-brownfield-frontend-and-gomod-storage", func(t *testing.T) {
		repoDir := t.TempDir()
		r, openErr := os.OpenRoot(repoDir)
		if openErr != nil {
			t.Fatal(openErr)
		}
		defer r.Close()
		mod := "module github.com/acme/stack\n\ngo 1.27.4\n\nrequire (\n\tmodernc.org/sqlite v1.63.0\n\tgithub.com/jackc/pgx/v5 v5.9.0 // indirect\n)\n"
		if err := r.WriteFile("go.mod", []byte(mod), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := r.MkdirAll("internal/ui", 0o750); err != nil {
			t.Fatal(err)
		}
		if err := r.MkdirAll("frontend", 0o750); err != nil {
			t.Fatal(err)
		}
		got := manifest.InferFromRepo(r, repoDir)
		if !got.HasCapability("web") || !got.HasCapability("storage:sqlite") || got.HasCapability("storage:postgres") {
			t.Fatalf("unexpected inferred capabilities for frontend+sqlite repo: %v", got.Project.Capabilities)
		}
	})

	t.Run("infer-gomod-single-line-postgres-and-ignore-indirect", func(t *testing.T) {
		repoDir := t.TempDir()
		r, openErr := os.OpenRoot(repoDir)
		if openErr != nil {
			t.Fatal(openErr)
		}
		defer r.Close()
		mod := "module github.com/acme/pgapp\n\ngo 1.27.4\n\nrequire github.com/jackc/pgx/v5 v5.9.0\nrequire modernc.org/sqlite v1.63.0 // indirect\n"
		if err := r.WriteFile("go.mod", []byte(mod), 0o644); err != nil {
			t.Fatal(err)
		}
		got := manifest.InferFromRepo(r, repoDir)
		if !got.HasCapability("storage:postgres") || got.HasCapability("storage:sqlite") {
			t.Fatalf("unexpected inferred capabilities: %v", got.Project.Capabilities)
		}
	})

	t.Run("dir-storage-mariadb-beats-gomod-mysql-driver", func(t *testing.T) {
		repoDir := t.TempDir()
		r, openErr := os.OpenRoot(repoDir)
		if openErr != nil {
			t.Fatal(openErr)
		}
		defer r.Close()
		mod := "module github.com/acme/mdb\n\ngo 1.27.4\n\nrequire github.com/go-sql-driver/mysql v1.9.0\n"
		if err := r.WriteFile("go.mod", []byte(mod), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := r.MkdirAll("internal/storage/mariadb", 0o750); err != nil {
			t.Fatal(err)
		}
		got := manifest.InferFromRepo(r, repoDir)
		if !got.HasCapability("storage:mariadb") || got.HasCapability("storage:mysql") {
			t.Fatalf("expected storage:mariadb from directory precedence, got %v", got.Project.Capabilities)
		}
	})

	for _, engine := range []string{"postgres", "mysql", "mariadb"} {
		t.Run("infer-"+engine, func(t *testing.T) {
			repoDir := t.TempDir()
			r, openErr := os.OpenRoot(repoDir)
			if openErr != nil {
				t.Fatal(openErr)
			}
			defer r.Close()
			if err := r.MkdirAll("internal/storage/"+engine, 0o750); err != nil {
				t.Fatal(err)
			}
			got := manifest.InferFromRepo(r, repoDir)
			if !got.HasCapability("storage:" + engine) {
				t.Fatalf("expected capability storage:%s, got %v", engine, got.Project.Capabilities)
			}
		})
	}
}

func FuzzParse(f *testing.F) {
	validDigest := manifest.HashContent([]byte("ok"))
	seeds := []string{
		"",
		"null",
		"{",
		`{"schema_version":1,"faber_version":"0.1.0","project":{"name":"demo","module":"example.com/demo","capabilities":["cli"]},"managed_files":{"specs/README.md":"` + validDigest + `"}}`,
		`{"schema_version":99,"faber_version":"9.0.0","project":{"name":"demo","module":"example.com/demo"}}`,
		`{"schema_version":1,"faber_version":"0.1.0","project":{"name":"demo","module":"example.com/demo"},"managed_files":{"../escape":"` + validDigest + `"}}`,
		`{"schema_version":1,"faber_version":"0.1.0","project":{"name":"demo","module":"example.com/demo"},"extra":true}`,
	}
	for _, s := range seeds {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		m, err := manifest.Parse(raw)
		if err != nil {
			return
		}
		if m.SchemaVersion != manifest.CurrentSchemaVersion {
			t.Fatalf("parsed unsupported schema_version %d", m.SchemaVersion)
		}
		if strings.TrimSpace(m.FaberVersion) == "" || strings.TrimSpace(m.Project.Name) == "" || strings.TrimSpace(m.Project.Module) == "" {
			t.Fatalf("parsed manifest missing required metadata: %+v", m)
		}
		if err := spec.ValidateLang(m.Project.DocsLang); err != nil {
			t.Fatalf("parsed invalid docs_lang %q: %v", m.Project.DocsLang, err)
		}
		if err := spec.ValidateLang(m.Project.SpecsLang); err != nil {
			t.Fatalf("parsed invalid specs_lang %q: %v", m.Project.SpecsLang, err)
		}
		for k, v := range m.ManagedFiles {
			if k == "" || k == "." || k == ".." || strings.HasPrefix(k, "/") || strings.Contains(k, `\`) || strings.HasPrefix(k, "../") {
				t.Fatalf("parsed unsafe managed_files key %q", k)
			}
			if !strings.HasPrefix(v, "sha256:") || len(v) != len("sha256:")+64 {
				t.Fatalf("parsed invalid digest %q for %q", v, k)
			}
		}
		out, err := manifest.Marshal(m)
		if err != nil {
			t.Fatalf("Marshal(parsed) failed: %v", err)
		}
		if _, err := manifest.Parse(out); err != nil {
			t.Fatalf("Parse(Marshal(parsed)) failed: %v", err)
		}
	})
}

func TestVersionPrecedence(t *testing.T) {
	for _, tc := range []struct {
		from, to string
		want     error
	}{
		{"dev", "dev", nil},
		{"dev", "0.1.0", nil},
		{"0.1.0", "dev", manifest.ErrDevelopmentBuild},
		{"v0.9.0", "0.10.0", nil},
		{"0.10.0", "v0.9.0", manifest.ErrDowngrade},
		{"1.0.0", "1.0.0-rc.3", manifest.ErrDowngrade},
		{"1.0.0-rc.3", "1.0.0-rc.10", nil},
		{"1.0.0+build.1", "1.0.0+build.2", nil},
	} {
		if err := manifest.CheckTransition(tc.from, tc.to); !errors.Is(err, tc.want) {
			t.Errorf("%s -> %s: got %v, want %v", tc.from, tc.to, err, tc.want)
		}
	}
}
