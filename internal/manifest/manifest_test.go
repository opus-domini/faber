package manifest_test

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/lang"
	"github.com/opus-domini/faber/internal/manifest"
)

const valid = `{"schema_version":3,"faber_version":"0.1.0","project":{"docs_lang":"pt-br","specs_lang":"en"},"managed_files":{}}`

func TestManifestRoundTrip(t *testing.T) {
	m, err := manifest.Parse([]byte(valid))
	if err != nil || m.Project.DocsLang != "pt-BR" {
		t.Fatalf("%+v %v", m, err)
	}
	m.ManagedFiles["specs/README.md"] = manifest.HashContent([]byte("test"))
	out, err := manifest.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	re, err := manifest.Parse(out)
	if err != nil {
		t.Fatal(err)
	}
	again, err := manifest.Marshal(re)
	if err != nil || !bytes.Equal(out, again) {
		t.Fatalf("%s %v", again, err)
	}
	for _, key := range []string{"", "..", "/tmp/x", "../escape", "a/../../b", "a/./b", "back\\slash"} {
		if _, err := manifest.Parse(bytes.Replace(out, []byte("specs/README.md"), []byte(key), 1)); err == nil {
			t.Errorf("accepted %q", key)
		}
	}
	if _, err := manifest.Parse(bytes.Replace(out, []byte("sha256:"), []byte("sha1:"), 1)); err == nil {
		t.Error("accepted wrong algorithm")
	}
	for _, bad := range []string{"", "[]", "{}", valid + valid, strings.Replace(valid, "pt-br", "en_US", 1), strings.Replace(valid, "0.1.0", "nightly", 1), strings.Replace(valid, "3", "2", 1), strings.Replace(valid, "docs_lang", "stack", 1)} {
		if _, err := manifest.Parse([]byte(bad)); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

// The manifest names what Faber owns in a project, and an update may replace or remove
// exactly that. Only a file of one of Faber's own skills, the records guide, or a file
// directly inside the portal directory fits. Every other path under docs/ is the team's.
func TestManagedNamespace(t *testing.T) {
	for name, want := range map[string]bool{
		"docs/assets/faber/theme.css":                true,
		"docs/assets/faber/portal.js":                true,
		"docs/assets/faber/retired-plugin.js":        true,
		"docs/assets/faber":                          false,
		"docs/assets/faber/":                         false,
		"docs/assets/faber/vendor/lib.js":            false,
		"docs/assets/faberge/theme.css":              false,
		"docs/assets/faber.css":                      false,
		"docs/assets/css/theme.css":                  false,
		"docs/assets/images/logo.png":                false,
		"docs/index.html":                            false,
		"docs/_sidebar.md":                           false,
		"docs/README.md":                             false,
		"docs/internals/adr/README.md":               false,
		"docs/.nojekyll":                             false,
		"specs/README.md":                            true,
		".agents/skills/faber-plan/SKILL.md":         true,
		".agents/skills/faber-preview/assets/a.html": true,
		".agents/skills/faber-/SKILL.md":             false,
		".agents/skills/faber-plan":                  false,
		".agents/skills/faber-plan/":                 false,
		".agents/skills/team/SKILL.md":               false,
		".agents/skills/SKILL.md":                    false,
		"specs/2026-12/13-a-b-c/requirements.md":     false,
		"specs/readme.md":                            false,
		"src/main.go":                                false,
		".git/description":                           false,
		".env":                                       false,
		"AGENTS.md":                                  false,
	} {
		if got := manifest.Managed(name); got != want {
			t.Errorf("Managed(%q) = %v, want %v", name, got, want)
		}
		claimed := strings.Replace(valid, `"managed_files":{}`, `"managed_files":{"`+name+`":"`+manifest.HashContent(nil)+`"}`, 1)
		m, err := manifest.Parse([]byte(claimed))
		if (err == nil) != want {
			t.Errorf("Parse with %q: %v, want accepted = %v", name, err, want)
		}
		if portal := strings.HasPrefix(name, "docs/") && want; m.RecordsPortal() != portal || manifest.PortalFile(name) != portal {
			t.Errorf("%q: RecordsPortal = %v, PortalFile = %v, want %v", name, m.RecordsPortal(), manifest.PortalFile(name), portal)
		}
	}
}

// A release that changes the schema still reads the one before it, so faber update works
// from the earlier release. Anything newer asks for an upgrade, never for a repair.
func TestManifestReadsThePreviousSchema(t *testing.T) {
	for schema, problem := range map[string]string{
		"3": "", "4": "",
		"2": "this build reads schema 3 to 4",
		"0": "this build reads schema 3 to 4",
		"5": "this faber supports up to 4, upgrade faber first",
	} {
		m, err := manifest.Parse([]byte(strings.Replace(valid, `"schema_version":3`, `"schema_version":`+schema, 1)))
		switch {
		case problem == "" && (err != nil || strconv.Itoa(m.SchemaVersion) != schema):
			t.Errorf("schema %s: read as %d, %v", schema, m.SchemaVersion, err)
		case problem != "" && (err == nil || !strings.Contains(err.Error(), problem)):
			t.Errorf("schema %s: %v, want %q", schema, err, problem)
		}
		if newer := schema == "5"; errors.Is(err, manifest.ErrUnsupportedSchema) != newer {
			t.Errorf("schema %s: asks for an upgrade = %v, want %v", schema, !newer, newer)
		}
	}
}

func FuzzParse(f *testing.F) {
	seeds := []string{
		valid, "", "[]", `{"schema_version":999}`, valid + valid,
		strings.Replace(valid, `{}}`, `{"specs/README.md":"`+manifest.HashContent(nil)+`"}}`, 1),
		strings.Replace(valid, `{}}`, `{"src/main.go":"`+manifest.HashContent(nil)+`"}}`, 1),
		strings.Replace(valid, `{}}`, `{"docs/assets/faber/theme.css":"`+manifest.HashContent(nil)+`"}}`, 1),
		strings.Replace(valid, `{}}`, `{"docs/assets/faber/vendor/lib.js":"`+manifest.HashContent(nil)+`"}}`, 1),
		strings.Replace(valid, `"schema_version":3`, `"schema_version":4`, 1),
	}
	for _, s := range seeds {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		m, err := manifest.Parse(raw)
		if err != nil {
			return
		}
		if m.SchemaVersion < 3 || m.SchemaVersion > manifest.CurrentSchemaVersion {
			t.Fatalf("parsed unsupported schema_version %d", m.SchemaVersion)
		}
		if strings.TrimSpace(m.FaberVersion) == "" {
			t.Fatalf("parsed manifest missing required metadata: %+v", m)
		}
		if err := lang.Validate(m.Project.DocsLang); err != nil {
			t.Fatalf("parsed invalid docs_lang %q: %v", m.Project.DocsLang, err)
		}
		if err := lang.Validate(m.Project.SpecsLang); err != nil {
			t.Fatalf("parsed invalid specs_lang %q: %v", m.Project.SpecsLang, err)
		}
		for k, v := range m.ManagedFiles {
			if k == "" || k == "." || k == ".." || strings.HasPrefix(k, "/") || strings.Contains(k, `\`) || strings.HasPrefix(k, "../") {
				t.Fatalf("parsed unsafe managed_files key %q", k)
			}
			if !manifest.Managed(k) {
				t.Fatalf("parsed a managed_files key outside what Faber installs: %q", k)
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

// One release has more than one spelling: a published binary is 0.2.0 and a build from
// the tag is v0.2.0. A dev build names no release, so it equals nothing, itself included.
func TestSameRelease(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want bool
	}{
		{"0.2.0", "0.2.0", true},
		{"0.2.0", "v0.2.0", true},
		{"0.2.0+local", "v0.2.0", true},
		{"0.2.0", "0.2.1", false},
		{"0.2.0", "0.2.0-rc.1", false},
		{"dev", "dev", false},
		{"dev", "0.2.0", false},
		{"0.2.0", "not-a-version", false},
	} {
		if got := manifest.SameRelease(tc.a, tc.b); got != tc.want {
			t.Errorf("SameRelease(%q, %q) = %v, want %v", tc.a, tc.b, got, tc.want)
		}
		if got := manifest.SameRelease(tc.b, tc.a); got != tc.want {
			t.Errorf("SameRelease(%q, %q) = %v, want %v", tc.b, tc.a, got, tc.want)
		}
	}
}

// Changing a language touches the two settings and nothing else, and only when asked to
// write. A project nobody adopted has no settings to change.
func TestSetLanguages(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	if _, _, err := manifest.SetLanguages(root, "es", "", false); !errors.Is(err, manifest.ErrMissing) {
		t.Fatalf("expected a missing manifest, got %v", err)
	}
	if _, err := root.Stat(manifest.FileName); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("a refused change created the manifest: %v", err)
	}

	m, err := manifest.Parse([]byte(valid))
	if err != nil {
		t.Fatal(err)
	}
	m.ManagedFiles["specs/README.md"] = manifest.HashContent([]byte("test"))
	if err := manifest.WriteToRoot(root, m); err != nil {
		t.Fatal(err)
	}
	stored := func() string {
		t.Helper()
		raw, err := root.ReadFile(manifest.FileName)
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	original := stored()
	was := manifest.ProjectInfo{DocsLang: "pt-BR", SpecsLang: "en"}

	// A preview, an empty request, the stored values and a tag that is no language write nothing.
	for name, tc := range map[string]struct {
		docs, specs string
		preview     bool
		want        manifest.ProjectInfo
		fails       bool
	}{
		"preview":        {"es", "fr", true, manifest.ProjectInfo{DocsLang: "es", SpecsLang: "fr"}, false},
		"nothing asked":  {"", "", false, was, false},
		"already stored": {"pt-br", "EN", false, was, false},
		"not a language": {"en_US", "", false, was, true},
	} {
		before, after, err := manifest.SetLanguages(root, tc.docs, tc.specs, tc.preview)
		if (err != nil) != tc.fails || before != was || after != tc.want {
			t.Fatalf("%s: before %+v, after %+v, err %v", name, before, after, err)
		}
		if got := stored(); got != original {
			t.Fatalf("%s wrote the manifest:\n%s", name, got)
		}
	}

	before, after, err := manifest.SetLanguages(root, "", "pt-br", false)
	if err != nil || before != was || after != (manifest.ProjectInfo{DocsLang: "pt-BR", SpecsLang: "pt-BR"}) {
		t.Fatalf("before %+v, after %+v, err %v", before, after, err)
	}
	got, _, err := manifest.ReadFromRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	m.Project = after
	if !reflect.DeepEqual(got, m) {
		t.Fatalf("the change touched more than the languages:\n%+v\n%+v", got, m)
	}

	// Somebody broke a tag by hand, and every read now refuses the manifest. Naming a
	// language for that field repairs it. A request for the other field does not.
	broken := strings.Replace(stored(), `"docs_lang": "pt-BR"`, `"docs_lang": "not a tag"`, 1)
	if err := root.WriteFile(manifest.FileName, []byte(broken), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := manifest.ReadFromRoot(root); err == nil {
		t.Fatal("read a manifest with an invalid language")
	}
	if _, _, err := manifest.SetLanguages(root, "", "en", false); err == nil || !strings.Contains(err.Error(), "project.docs_lang") {
		t.Fatalf("expected the broken field to be named, got %v", err)
	}
	if stored() != broken {
		t.Fatal("a refused change wrote the manifest")
	}
	before, after, err = manifest.SetLanguages(root, "es", "", false)
	if err != nil || before.DocsLang != "not a tag" || after != (manifest.ProjectInfo{DocsLang: "es", SpecsLang: "pt-BR"}) {
		t.Fatalf("before %+v, after %+v, err %v", before, after, err)
	}
	m.Project = after
	if got, _, err := manifest.ReadFromRoot(root); err != nil || !reflect.DeepEqual(got, m) {
		t.Fatalf("the repair touched more than the languages: %+v %v", got, err)
	}
}

// A command that adds files to a harness needs the binary on the release the manifest
// names. Each other case is refused with its own reason, because each has its own fix.
func TestSameReleaseRule(t *testing.T) {
	for _, tc := range []struct {
		previous, target string
		want             error
	}{
		{"0.3.0", "0.3.0", nil},
		{"0.3.0", "v0.3.0", nil},
		{"dev", "dev", nil},
		{"0.2.0", "0.3.0", manifest.ErrOtherRelease},
		{"dev", "0.3.0", manifest.ErrOtherRelease},
		{"0.3.0-rc.1", "0.3.0", manifest.ErrOtherRelease},
		{"0.4.0", "0.3.0", manifest.ErrDowngrade},
		{"0.3.0", "0.3.0-rc.1", manifest.ErrDowngrade},
		{"0.3.0", "dev", manifest.ErrDevelopmentBuild},
	} {
		err := manifest.CheckSameRelease(tc.previous, tc.target)
		if !errors.Is(err, tc.want) || (tc.want == nil && err != nil) {
			t.Errorf("%s under a %s binary: got %v, want %v", tc.previous, tc.target, err, tc.want)
		}
	}
	const told = "the harness is on another faber release: .faber.json names 0.2.0 and this binary is 0.3.0"
	if err := manifest.CheckSameRelease("0.2.0", "0.3.0"); err == nil || err.Error() != told {
		t.Errorf("message: %v", err)
	}
	if err := manifest.CheckSameRelease("0.3.0", "not a version"); err == nil || errors.Is(err, manifest.ErrOtherRelease) {
		t.Errorf("an invalid version: %v", err)
	}
}
