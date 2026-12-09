package audit_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/audit"
	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/scaffold"
	"github.com/opus-domini/faber/internal/spec"
	"github.com/opus-domini/faber/internal/updater"
)

func TestCheckGeneratedRepoPassesAndDetectsDrift(t *testing.T) {
	target := filepath.Join(t.TempDir(), "checked-app")
	cfg := spec.Default("checked-app")
	cfg.CLI = true
	cfg.API = true
	cfg.Storage = spec.StorageSQLite
	cfg.GitInit = false

	if _, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: target}); err != nil {
		t.Fatalf("Generate: %v", err)
	}

	rep, err := audit.Check(target)
	if err != nil {
		t.Fatalf("Check(clean): %v", err)
	}
	if !rep.Passed || rep.FailedCount != 0 {
		t.Fatalf("expected clean repo to pass all checks, got %+v", rep)
	}

	// Introduce drift: empty a skill, comment out depguard, remove mise.toml, and strip exec bit.
	if err := os.Remove(filepath.Join(target, "mise.toml")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, ".agents", "skills", "sdlc-review", "SKILL.md"), []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, ".golangci.yml"), []byte("version: \"2\"\n# depguard\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(target, "scripts", "go-test-nonempty.sh"), 0o644); err != nil {
		t.Fatal(err)
	}

	drifted, err := audit.Check(target)
	if err != nil {
		t.Fatalf("Check(drifted): %v", err)
	}
	if drifted.Passed {
		t.Fatal("expected drifted repo to fail check")
	}
	if drifted.FailedCount != 6 {
		t.Fatalf("expected 6 failed checks (including cap-sqlite-depguard and faber-manifest disk drift), got %d (%+v)", drifted.FailedCount, drifted.Findings)
	}
}

func TestCheckDetectsMissingManifestAndCapabilityDrift(t *testing.T) {
	target := filepath.Join(t.TempDir(), "cap-app")
	cfg := spec.ProjectConfig{
		Name:    "cap-app",
		Module:  "github.com/acme/cap-app",
		CLI:     true,
		API:     true,
		Storage: spec.StorageSQLite,
		Web:     true,
		Omarchy: true,
		GitInit: false,
	}
	if _, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: target}); err != nil {
		t.Fatalf("Generate: %v", err)
	}

	rep, err := audit.Check(target)
	if err != nil || !rep.Passed {
		t.Fatalf("expected full capability repo to pass: err=%v rep=%+v", err, rep)
	}

	// Remove SQLite depguard rule while keeping generic depguard: capability check must catch it.
	if err := os.WriteFile(filepath.Join(target, ".golangci.yml"), []byte("version: \"2\"\nlinters:\n  enable:\n    - depguard\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Also remove web embed.go, web/package.json, and omarchy manifest.json to verify capability checks fail.
	if err := os.Remove(filepath.Join(target, "internal", "ui", "embed.go")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(target, "web", "package.json")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(target, "internal", "omarchy", "plugin", "manifest.json")); err != nil {
		t.Fatal(err)
	}
	drifted, err := audit.Check(target)
	if err != nil {
		t.Fatal(err)
	}
	if drifted.Passed || drifted.FailedCount != 4 {
		t.Fatalf("expected exactly 4 capability checks to fail, got %+v", drifted)
	}
	failedIDs := map[string]bool{}
	for _, f := range drifted.Findings {
		if !f.Passed {
			failedIDs[f.ID] = true
		}
	}
	for _, id := range []string{"cap-sqlite-depguard", "cap-web-embed", "cap-web-package", "cap-omarchy-manifest"} {
		if !failedIDs[id] {
			t.Errorf("expected capability check %s to fail", id)
		}
	}

	// Missing .faber.json must fail faber-manifest.
	if err := os.Remove(filepath.Join(target, ".faber.json")); err != nil {
		t.Fatal(err)
	}
	noManifest, err := audit.Check(target)
	if err != nil {
		t.Fatal(err)
	}
	if noManifest.Passed {
		t.Fatal("expected missing .faber.json to fail check")
	}
}

func TestCheckUnadoptedRepoPointsHarnessRulesAtInit(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/brownfield\n\ngo 1.26\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// `faber update` refuses a repository without .faber.json, so no hint may send users there.
	if _, err := updater.Update(dir, updater.Options{}); err == nil || !strings.Contains(err.Error(), "missing .faber.json") {
		t.Fatalf("expected update to refuse an unadopted repository, got err=%v", err)
	}

	rep, err := audit.Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]audit.Finding{}
	for _, f := range rep.Findings {
		byID[f.ID] = f
		if strings.Contains(f.Hint, "faber update") {
			t.Errorf("finding %s hints `faber update` on an unadopted repository: %q", f.ID, f.Hint)
		}
	}
	for _, id := range []string{"sdlc-skills", "specs-contract", "docs-contract-test", "nonempty-test-script", "faber-manifest"} {
		f, ok := byID[id]
		if !ok {
			t.Fatalf("finding %s not found in %+v", id, rep.Findings)
		}
		if f.Passed || !strings.Contains(f.Hint, "Run `faber init`") {
			t.Errorf("expected %s to fail with the `faber init` hint, got %+v", id, f)
		}
	}
}

func TestCheckManifestValidationDriftSymlinksAndOutdated(t *testing.T) {
	newRepo := func(t *testing.T) string {
		t.Helper()
		dir := filepath.Join(t.TempDir(), "manifest-audit")
		cfg := spec.Default("manifest-audit")
		cfg.GitInit = false
		if _, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: dir}); err != nil {
			t.Fatalf("Generate: %v", err)
		}
		return dir
	}

	findByID := func(t *testing.T, rep audit.Report, id string) audit.Finding {
		t.Helper()
		for _, f := range rep.Findings {
			if f.ID == id {
				return f
			}
		}
		t.Fatalf("finding %s not found in %+v", id, rep.Findings)
		return audit.Finding{}
	}

	t.Run("corrupted json", func(t *testing.T) {
		dir := newRepo(t)
		if err := os.WriteFile(filepath.Join(dir, manifest.FileName), []byte("{bad"), 0o644); err != nil {
			t.Fatal(err)
		}
		rep, err := audit.Check(dir)
		if err != nil {
			t.Fatal(err)
		}
		f := findByID(t, rep, "faber-manifest")
		if f.Passed {
			t.Fatal("expected corrupted .faber.json to fail")
		}
		if !strings.Contains(f.Hint, "faber init --force") || strings.Contains(f.Hint, "faber update") {
			t.Fatalf("expected corrupted .faber.json hint to suggest repair or faber init --force, not faber update: got %q", f.Hint)
		}
	})

	t.Run("future schema version", func(t *testing.T) {
		dir := newRepo(t)
		raw := `{"schema_version":99,"faber_version":"9.0.0","project":{"name":"manifest-audit","module":"example.com/manifest-audit"},"managed_files":{}}`
		if err := os.WriteFile(filepath.Join(dir, manifest.FileName), []byte(raw), 0o644); err != nil {
			t.Fatal(err)
		}
		rep, err := audit.Check(dir)
		if err != nil {
			t.Fatal(err)
		}
		f := findByID(t, rep, "faber-manifest")
		if f.Passed || !strings.Contains(f.Message, "schema_version 99") {
			t.Fatalf("expected future schema_version failure, got %+v", f)
		}
	})

	t.Run("incomplete managed_files", func(t *testing.T) {
		dir := newRepo(t)
		raw := `{"schema_version":1,"faber_version":"0.1.0","project":{"name":"manifest-audit","module":"example.com/manifest-audit","capabilities":[]},"managed_files":{}}`
		if err := os.WriteFile(filepath.Join(dir, manifest.FileName), []byte(raw), 0o644); err != nil {
			t.Fatal(err)
		}
		rep, err := audit.Check(dir)
		if err != nil {
			t.Fatal(err)
		}
		f := findByID(t, rep, "faber-manifest")
		if f.Passed || !strings.Contains(f.Message, "missing managed_files entries") {
			t.Fatalf("expected missing managed_files entries failure, got %+v", f)
		}
		// Plain `faber update` adds the missing entries, so this branch keeps the update hint.
		if !strings.Contains(f.Hint, "Run `faber update`") || strings.Contains(f.Hint, "--force") {
			t.Fatalf("expected plain faber update hint for missing entries, got %q", f.Hint)
		}
	})

	t.Run("local edit hints revert or update --force, not plain update", func(t *testing.T) {
		dir := newRepo(t)
		readme := filepath.Join(dir, "specs", "README.md")
		data, err := os.ReadFile(readme)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(readme, append(data, []byte("\nTeam-specific note.\n")...), 0o644); err != nil {
			t.Fatal(err)
		}
		rep, err := audit.Check(dir)
		if err != nil {
			t.Fatal(err)
		}
		f := findByID(t, rep, "faber-manifest")
		if f.Passed || !strings.Contains(f.Message, "specs/README.md") {
			t.Fatalf("expected local edit of specs/README.md to fail faber-manifest, got %+v", f)
		}
		// Plain `faber update` reports the edit as a conflict and exits 1, so neither the
		// message nor the hint may send the user there without --force.
		for _, text := range []string{f.Message, f.Hint} {
			if !strings.Contains(text, "faber update --force") || !strings.Contains(strings.ToLower(text), "revert") {
				t.Errorf("expected revert or `faber update --force` guidance, got %q", text)
			}
		}

		// The guidance must match updater behavior: plain update leaves the finding red,
		// update --force clears it.
		plain, err := updater.Update(dir, updater.Options{})
		if err != nil || plain.Conflicts != 1 {
			t.Fatalf("plain update: err=%v conflicts=%d, want 1 conflict", err, plain.Conflicts)
		}
		if rep, err = audit.Check(dir); err != nil || findByID(t, rep, "faber-manifest").Passed {
			t.Fatalf("expected faber-manifest to stay red after plain update: err=%v", err)
		}
		if _, err := updater.Update(dir, updater.Options{Force: true}); err != nil {
			t.Fatalf("update --force: %v", err)
		}
		if rep, err = audit.Check(dir); err != nil || !findByID(t, rep, "faber-manifest").Passed {
			t.Fatalf("expected faber-manifest to pass after update --force: err=%v", err)
		}
	})

	t.Run("deleted managed file hints plain update, not --force", func(t *testing.T) {
		dir := newRepo(t)
		if err := os.Remove(filepath.Join(dir, "specs", "README.md")); err != nil {
			t.Fatal(err)
		}
		rep, err := audit.Check(dir)
		if err != nil {
			t.Fatal(err)
		}
		f := findByID(t, rep, "faber-manifest")
		if f.Passed || !strings.Contains(f.Message, "missing on disk") || !strings.Contains(f.Message, "specs/README.md") {
			t.Fatalf("expected missing-on-disk failure for specs/README.md, got %+v", f)
		}
		if !strings.Contains(f.Hint, "Run `faber update`") || strings.Contains(f.Hint, "--force") {
			t.Fatalf("expected plain faber update hint for deleted managed file, got %q", f.Hint)
		}
		plain, err := updater.Update(dir, updater.Options{})
		if err != nil || plain.Conflicts != 0 || plain.Created != 1 {
			t.Fatalf("plain update: err=%v conflicts=%d created=%d, want 0 conflicts and 1 created", err, plain.Conflicts, plain.Created)
		}
		if rep, err = audit.Check(dir); err != nil || !rep.Passed {
			t.Fatalf("expected clean audit after plain update restores deleted file: err=%v findings=%+v", err, rep.Findings)
		}
	})

	t.Run("harness rule hints match what plain update fixes", func(t *testing.T) {
		dir := newRepo(t)
		// Local edits: strip the sdlc-plan frontmatter, drop TestDocsSidebar, and empty
		// the test guard script.
		skill := filepath.Join(dir, ".agents", "skills", "sdlc-plan", "SKILL.md")
		data, err := os.ReadFile(skill)
		if err != nil {
			t.Fatal(err)
		}
		_, body, ok := strings.Cut(strings.TrimPrefix(string(data), "---\n"), "\n---\n")
		if !ok {
			t.Fatalf("sdlc-plan SKILL.md has no frontmatter to strip")
		}
		if err := os.WriteFile(skill, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "internal", "contract", "docs_test.go"), []byte("package contract\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "scripts", "go-test-nonempty.sh"), nil, 0o755); err != nil {
			t.Fatal(err)
		}
		// Deletion: plain `faber update` re-creates a missing managed file.
		if err := os.Remove(filepath.Join(dir, "specs", "README.md")); err != nil {
			t.Fatal(err)
		}

		rep, err := audit.Check(dir)
		if err != nil {
			t.Fatal(err)
		}
		edited := []string{"sdlc-skills", "docs-contract-test", "nonempty-test-script"}
		for _, id := range edited {
			if f := findByID(t, rep, id); f.Passed || !strings.Contains(f.Hint, "faber update --force") || !strings.Contains(f.Hint, "revert") {
				t.Errorf("expected %s to fail with revert or `faber update --force` guidance, got %+v", id, f)
			}
		}
		if f := findByID(t, rep, "specs-contract"); f.Passed || !strings.Contains(f.Hint, "Run `faber update`") || strings.Contains(f.Hint, "--force") {
			t.Errorf("expected specs-contract to fail with the plain update hint, got %+v", f)
		}

		// Plain update re-creates specs/README.md but reports every edit as a conflict.
		plain, err := updater.Update(dir, updater.Options{})
		if err != nil || plain.Conflicts != len(edited) || plain.Created != 1 {
			t.Fatalf("plain update: err=%v conflicts=%d created=%d, want %d conflicts and 1 created", err, plain.Conflicts, plain.Created, len(edited))
		}
		if rep, err = audit.Check(dir); err != nil {
			t.Fatal(err)
		}
		if !findByID(t, rep, "specs-contract").Passed {
			t.Errorf("expected specs-contract to pass after plain update")
		}
		for _, id := range edited {
			if findByID(t, rep, id).Passed {
				t.Errorf("expected %s to stay red after plain update", id)
			}
		}

		if _, err := updater.Update(dir, updater.Options{Force: true}); err != nil {
			t.Fatalf("update --force: %v", err)
		}
		if rep, err = audit.Check(dir); err != nil || !rep.Passed {
			t.Fatalf("expected a clean audit after update --force: err=%v findings=%+v", err, rep.Findings)
		}
	})

	t.Run("outdated upstream baseline still passes with notice", func(t *testing.T) {
		dir := newRepo(t)
		rel := ".agents/skills/sdlc-plan/SKILL.md"
		oldContent := []byte("---\nname: sdlc-plan\n---\nolder release\n")
		if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(rel)), oldContent, 0o644); err != nil {
			t.Fatal(err)
		}
		root, err := os.OpenRoot(dir)
		if err != nil {
			t.Fatal(err)
		}
		m, _, err := manifest.ReadFromRoot(root)
		if err != nil {
			t.Fatal(err)
		}
		m.ManagedFiles[rel] = manifest.HashContent(oldContent)
		if err := manifest.WriteToRoot(root, m); err != nil {
			t.Fatal(err)
		}
		_ = root.Close()

		rep, err := audit.Check(dir)
		if err != nil {
			t.Fatal(err)
		}
		f := findByID(t, rep, "faber-manifest")
		if !f.Passed || !strings.Contains(f.Message, "1 managed file update(s) available") {
			t.Fatalf("expected passing outdated notice, got %+v", f)
		}
	})

	t.Run("symlinks rejected on manifest and managed skill", func(t *testing.T) {
		dir := newRepo(t)
		outside := filepath.Join(t.TempDir(), "outside.md")
		if err := os.WriteFile(outside, []byte("---\nname: sdlc-docs\n---\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		skillPath := filepath.Join(dir, ".agents", "skills", "sdlc-docs", "SKILL.md")
		if err := os.Remove(skillPath); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, skillPath); err != nil {
			t.Fatal(err)
		}
		rep, err := audit.Check(dir)
		if err != nil {
			t.Fatal(err)
		}
		if findByID(t, rep, "sdlc-skills").Passed || findByID(t, rep, "faber-manifest").Passed {
			t.Fatalf("expected symlinked skill to fail both sdlc-skills and faber-manifest, got %+v", rep.Findings)
		}

		// Symlink at .faber.json also fails faber-manifest.
		if err := os.Remove(filepath.Join(dir, manifest.FileName)); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, filepath.Join(dir, manifest.FileName)); err != nil {
			t.Fatal(err)
		}
		rep2, err := audit.Check(dir)
		if err != nil {
			t.Fatal(err)
		}
		if findByID(t, rep2, "faber-manifest").Passed {
			t.Fatal("expected symlink .faber.json to fail")
		}
	})
}

func TestCheckStorageEngineCapabilities(t *testing.T) {
	cases := []struct {
		kind      spec.StorageKind
		findingID string
	}{
		{spec.StoragePostgres, "cap-postgres-depguard"},
		{spec.StorageMySQL, "cap-mysql-depguard"},
		{spec.StorageMariaDB, "cap-mariadb-depguard"},
	}
	for _, tc := range cases {
		t.Run(string(tc.kind), func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "svc-"+string(tc.kind))
			cfg := spec.Default("svc-" + string(tc.kind))
			cfg.API = true
			cfg.Storage = tc.kind
			cfg.GitInit = false
			if _, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: dir}); err != nil {
				t.Fatalf("Generate: %v", err)
			}
			rep, err := audit.Check(dir)
			if err != nil || !rep.Passed {
				t.Fatalf("expected clean %s repo to pass: err=%v rep=%+v", tc.kind, err, rep)
			}

			// Removing engine boundary while leaving generic depguard must fail that engine's check.
			if err := os.WriteFile(filepath.Join(dir, ".golangci.yml"), []byte("version: \"2\"\nlinters:\n  enable:\n    - depguard\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			drifted, err := audit.Check(dir)
			if err != nil {
				t.Fatal(err)
			}
			if drifted.Passed || drifted.FailedCount != 1 || drifted.Findings[len(drifted.Findings)-1].ID != tc.findingID {
				t.Fatalf("expected %s to fail, got %+v", tc.findingID, drifted.Findings)
			}
		})
	}
}

func TestCheckInvalidPaths(t *testing.T) {
	if _, err := audit.Check(filepath.Join(t.TempDir(), "does-not-exist")); err == nil {
		t.Fatal("expected error for missing directory")
	}

	filePath := filepath.Join(t.TempDir(), "plain-file")
	if err := os.WriteFile(filePath, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := audit.Check(filePath); err == nil {
		t.Fatal("expected error for non-directory path")
	}
}

func TestCheckAllowlistGitignoreEmbeddedOmarchyAndResidual(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "brownfield-app")
	cfg := spec.ProjectConfig{
		Name:    "brownfield-app",
		Module:  "github.com/acme/brownfield-app",
		CLI:     true,
		Omarchy: true,
		GitInit: false,
	}
	if _, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: dir}); err != nil {
		t.Fatalf("Generate: %v", err)
	}

	// Switch .gitignore to allowlist mode (*): work-gitignored must pass.
	allowlist := "*\n!/.gitignore\n!/cmd\n!/internal\n"
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(allowlist), 0o644); err != nil {
		t.Fatal(err)
	}
	// Move Omarchy manifest from canonical internal/omarchy/plugin/ to legacy packaging/omarchy/ layout.
	if err := os.RemoveAll(filepath.Join(dir, "internal", "omarchy")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "packaging", "omarchy"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "packaging", "omarchy", "manifest.json"), []byte(`{"id":"acme.brownfield-app"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	rep, err := audit.Check(dir)
	if err != nil || !rep.Passed {
		t.Fatalf("expected allowlist gitignore + legacy packaging/omarchy manifest to pass: err=%v rep=%+v", err, rep)
	}

	// Negating .work/ inside allowlist mode must fail work-gitignored.
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(allowlist+"!/.work/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	negated, err := audit.Check(dir)
	if err != nil || negated.Passed {
		t.Fatalf("expected negated .work/ to fail audit: err=%v rep=%+v", err, negated)
	}

	// Missing .faber.json must hint `faber init`.
	if err := os.Remove(filepath.Join(dir, manifest.FileName)); err != nil {
		t.Fatal(err)
	}
	noMan, err := audit.Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	foundInitHint := false
	for _, f := range noMan.Findings {
		if f.ID == "faber-manifest" && !f.Passed && strings.Contains(f.Hint, "faber init") {
			foundInitHint = true
		}
	}
	if !foundInitHint {
		t.Fatalf("expected missing .faber.json finding hint to mention `faber init`, got %+v", noMan.Findings)
	}

	// CheckResidual omits the 5 managed harness checks even when skills/manifest are deleted,
	// while still catching non-harness issues (negated .refs/) and checking planned capabilities.
	if err := os.RemoveAll(filepath.Join(dir, ".agents")); err != nil {
		t.Fatal(err)
	}
	planned := manifest.Manifest{
		SchemaVersion: manifest.CurrentSchemaVersion,
		FaberVersion:  "dev",
		Project: manifest.ProjectInfo{
			Name:         "brownfield-app",
			Module:       "github.com/acme/brownfield-app",
			Capabilities: []string{"cli", "omarchy"},
		},
	}
	residual, err := audit.CheckResidual(dir, planned)
	if err != nil {
		t.Fatalf("CheckResidual: %v", err)
	}
	if residual.Passed || residual.FailedCount != 1 {
		t.Fatalf("expected exactly 1 residual failure (work-gitignored), got %+v", residual)
	}
	for _, f := range residual.Findings {
		switch f.ID {
		case "sdlc-skills", "specs-contract", "docs-contract-test", "nonempty-test-script", "faber-manifest":
			t.Errorf("CheckResidual must omit harness-managed check %s", f.ID)
		}
	}
}

func TestCheckWorkGitignoredBrownfieldGuardAndSpecsNoBinaries(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "artifacts-guard")
	cfg := spec.Default("artifacts-guard")
	cfg.GitInit = false
	if _, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: dir}); err != nil {
		t.Fatalf("Generate: %v", err)
	}

	clean, err := audit.Check(dir)
	if err != nil || !clean.Passed {
		t.Fatalf("expected clean baseline repo to pass: err=%v rep=%+v", err, clean)
	}
	if len(clean.Findings) != 15 {
		t.Fatalf("expected 15 baseline findings, got %d (%+v)", len(clean.Findings), clean.Findings)
	}

	findByID := func(t *testing.T, rep audit.Report, id string) audit.Finding {
		t.Helper()
		for _, f := range rep.Findings {
			if f.ID == id {
				return f
			}
		}
		t.Fatalf("finding %s not found in %+v", id, rep.Findings)
		return audit.Finding{}
	}

	// 1. Missing .work/ in standard .gitignore fails work-gitignored with hint.
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("/bin/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	missingWork, err := audit.Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	fWork := findByID(t, missingWork, "work-gitignored")
	if fWork.Passed || !strings.Contains(fWork.Hint, ".work/") {
		t.Fatalf("expected work-gitignored failure with hint, got %+v", fWork)
	}

	// 2. Brownfield leak guard: legacy root .refs/ or .tmp/ on disk must also be ignored.
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(".work/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, ".refs"), 0o750); err != nil {
		t.Fatal(err)
	}
	exposedLegacy, err := audit.Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	fLegacy := findByID(t, exposedLegacy, "work-gitignored")
	if fLegacy.Passed || !strings.Contains(fLegacy.Message, ".refs/") {
		t.Fatalf("expected brownfield leak guard to flag unignored .refs/, got %+v", fLegacy)
	}
	// Ignoring legacy .refs/ explicitly (or using allowlist *) satisfies the leak guard.
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(".work/\n.refs/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	guardedLegacy, err := audit.Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !findByID(t, guardedLegacy, "work-gitignored").Passed {
		t.Fatalf("expected ignored legacy .refs/ to pass work-gitignored, got %+v", guardedLegacy)
	}
	if err := os.RemoveAll(filepath.Join(dir, ".refs")); err != nil {
		t.Fatal(err)
	}

	// 3. Allowlist mode (*) passes work-gitignored, while negating !/.work/ fails it.
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("*\n!/.gitignore\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	allowRep, err := audit.Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !findByID(t, allowRep, "work-gitignored").Passed {
		t.Fatalf("expected allowlist .gitignore to pass work-gitignored, got %+v", allowRep)
	}
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("*\n!/.work/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	negWork, err := audit.Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	if findByID(t, negWork, "work-gitignored").Passed {
		t.Fatalf("expected negated !/.work/ to fail work-gitignored, got %+v", negWork)
	}

	// Restore clean .gitignore for specs-no-binaries checks.
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(".work/\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// 4. Binary media and HTML previews committed inside specs/ (including uppercase extensions) fail specs-no-binaries.
	nestedSpec := filepath.Join(dir, "specs", "2026-12", "06-demo")
	if err := os.MkdirAll(nestedSpec, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nestedSpec, "shot.PNG"), []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nestedSpec, "deck.pdf"), []byte("pdf"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nestedSpec, "mockup.html"), []byte("<html></html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nestedSpec, "legacy.HTM"), []byte("<html></html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	binRep, err := audit.Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	fBin := findByID(t, binRep, "specs-no-binaries")
	if fBin.Passed || !strings.Contains(fBin.Message, "shot.PNG") || !strings.Contains(fBin.Message, "deck.pdf") || !strings.Contains(fBin.Message, "mockup.html") || !strings.Contains(fBin.Message, "legacy.HTM") || !strings.Contains(fBin.Hint, "docs/assets/") {
		t.Fatalf("expected specs-no-binaries failure listing binaries and HTML previews, got %+v", fBin)
	}

	// 5. Symlink inside specs/ is rejected.
	for _, fname := range []string{"shot.PNG", "deck.pdf", "mockup.html", "legacy.HTM"} {
		if err := os.Remove(filepath.Join(nestedSpec, fname)); err != nil {
			t.Fatal(err)
		}
	}
	outside := filepath.Join(t.TempDir(), "outside.md")
	if err := os.WriteFile(outside, []byte("# hi\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(nestedSpec, "link.md")); err != nil {
		t.Fatal(err)
	}
	symRep, err := audit.Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	if findByID(t, symRep, "specs-no-binaries").Passed {
		t.Fatalf("expected symlink under specs/ to fail specs-no-binaries, got %+v", symRep)
	}
}

func TestCheckMiseGoVersionParity(t *testing.T) {
	cases := []struct {
		name      string
		goMod     string
		miseToml  string
		wantPass  bool
		wantInMsg string
	}{
		{
			name:      "exact match",
			goMod:     "module example.com/app\n\ngo 1.27.4\n",
			miseToml:  "[tools]\ngo = \"1.27.4\"\n",
			wantPass:  true,
			wantInMsg: `matching go.mod (1.27.4)`,
		},
		{
			name:      "single quotes and inline comment",
			goMod:     "module example.com/app\n\ngo 1.27.4 // pinned\n",
			miseToml:  "[tools]\ngo = '1.27.4' # pinned\n",
			wantPass:  true,
			wantInMsg: `matching go.mod (1.27.4)`,
		},
		{
			name:      "inline table version",
			goMod:     "module example.com/app\n\ngo 1.27.4\n",
			miseToml:  "[tools]\ngo = { version = \"1.27.4\", os = [\"linux\"] }\n",
			wantPass:  true,
			wantInMsg: `matching go.mod (1.27.4)`,
		},
		{
			name:      "minor go.mod satisfied by patch pin in mise.toml",
			goMod:     "module example.com/app\n\ngo 1.27\n",
			miseToml:  "[tools]\ngo = \"1.27.4\"\n",
			wantPass:  true,
			wantInMsg: `matching go.mod (1.27)`,
		},
		{
			name:      "toolchain directive takes precedence over go minimum",
			goMod:     "module example.com/app\n\ngo 1.27.0\ntoolchain go1.27.4\n",
			miseToml:  "[tools]\ngo = \"1.27.4\"\n",
			wantPass:  true,
			wantInMsg: `matching go.mod (1.27.4)`,
		},
		{
			name:      "drifted go version fails with clear message",
			goMod:     "module example.com/app\n\ngo 1.27.4\n",
			miseToml:  "[tools]\ngo = \"1.26.2\"\n",
			wantPass:  false,
			wantInMsg: `but go.mod expects 1.27.4`,
		},
		{
			name:      "unpinned latest fails parity",
			goMod:     "module example.com/app\n\ngo 1.27.4\n",
			miseToml:  "[tools]\ngo = \"latest\"\n",
			wantPass:  false,
			wantInMsg: `but go.mod expects 1.27.4`,
		},
		{
			name:      "go under env section is ignored",
			goMod:     "module example.com/app\n\ngo 1.27.4\n",
			miseToml:  "[env]\ngo = \"1.27.4\"\n[tools]\ngolangci-lint = \"2.15.0\"\n",
			wantPass:  false,
			wantInMsg: `missing an uncommented pinned Go version`,
		},
		{
			name:      "commented out go fails",
			goMod:     "module example.com/app\n\ngo 1.27.4\n",
			miseToml:  "[tools]\n# go = \"1.27.4\"\n",
			wantPass:  false,
			wantInMsg: `missing an uncommented pinned Go version`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "parity-app")
			cfg := spec.Default("parity-app")
			cfg.GitInit = false
			if _, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: dir}); err != nil {
				t.Fatalf("Generate: %v", err)
			}
			if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(tc.goMod), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "mise.toml"), []byte(tc.miseToml), 0o644); err != nil {
				t.Fatal(err)
			}

			rep, err := audit.Check(dir)
			if err != nil {
				t.Fatalf("Check: %v", err)
			}
			var found audit.Finding
			for _, f := range rep.Findings {
				if f.ID == "mise-toml" {
					found = f
					break
				}
			}
			if found.ID != "mise-toml" {
				t.Fatalf("mise-toml finding not found in %+v", rep.Findings)
			}
			if found.Passed != tc.wantPass {
				t.Fatalf("mise-toml passed=%v, want %v (finding=%+v)", found.Passed, tc.wantPass, found)
			}
			if !strings.Contains(found.Message, tc.wantInMsg) {
				t.Fatalf("mise-toml message=%q, want substring %q", found.Message, tc.wantInMsg)
			}
		})
	}
}

func TestCheckCIWorkflowReusableAndBrownfieldFrontend(t *testing.T) {
	ciCases := []struct {
		name      string
		yaml      string
		wantPass  bool
		wantInMsg string
	}{
		{
			name:      "sha-pinned reusable workflow with read-only permissions passes",
			yaml:      "name: CI\npermissions:\n  contents: read\njobs:\n  ci:\n    uses: acme/actions/.github/workflows/ci.yml@fe18d4fdbfe1e3a89fb62e27ffb2b58669b60176\n",
			wantPass:  true,
			wantInMsg: "delegates CI to SHA-pinned reusable workflow",
		},
		{
			name:      "sha-pinned reusable workflow without read-only permissions fails",
			yaml:      "name: CI\njobs:\n  ci:\n    uses: acme/actions/.github/workflows/ci.yml@fe18d4fdbfe1e3a89fb62e27ffb2b58669b60176\n",
			wantPass:  false,
			wantInMsg: "without read-only permissions",
		},
		{
			name:      "unpinned reusable workflow fails",
			yaml:      "name: CI\npermissions:\n  contents: read\njobs:\n  ci:\n    uses: acme/actions/.github/workflows/ci.yml@main\n",
			wantPass:  false,
			wantInMsg: "unpinned reusable workflow",
		},
		{
			name:      "ci-fast job id without a make ci-fast step fails",
			yaml:      "name: CI\njobs:\n  ci-fast:\n    steps:\n      - uses: actions/checkout@v4\n        with:\n          persist-credentials: false\n      - name: Run ci-fast\n        run: echo skipped\n",
			wantPass:  false,
			wantInMsg: "make ci-fast",
		},
		{
			name:      "commented-out make ci-fast step fails",
			yaml:      "name: CI\njobs:\n  ci-fast:\n    steps:\n      - uses: actions/checkout@v4\n        with:\n          persist-credentials: false\n      # - run: make ci-fast\n",
			wantPass:  false,
			wantInMsg: "make ci-fast",
		},
		{
			name:      "multi-line run block invoking make ci-fast passes",
			yaml:      "name: CI\njobs:\n  build:\n    steps:\n      - uses: actions/checkout@v4\n        with:\n          persist-credentials: false\n      - run: |\n          make tidy\n          make ci-fast\n",
			wantPass:  true,
			wantInMsg: "satisfies all required directives",
		},
	}

	for _, tc := range ciCases {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "reusable-ci")
			cfg := spec.Default("reusable-ci")
			cfg.GitInit = false
			if _, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: dir}); err != nil {
				t.Fatalf("Generate: %v", err)
			}
			if err := os.WriteFile(filepath.Join(dir, ".github", "workflows", "ci.yml"), []byte(tc.yaml), 0o644); err != nil {
				t.Fatal(err)
			}
			rep, err := audit.Check(dir)
			if err != nil {
				t.Fatalf("Check: %v", err)
			}
			var found audit.Finding
			for _, f := range rep.Findings {
				if f.ID == "ci-workflow" {
					found = f
					break
				}
			}
			if found.Passed != tc.wantPass || !strings.Contains(found.Message, tc.wantInMsg) {
				t.Fatalf("ci-workflow = %+v, want pass=%v msg~=%q", found, tc.wantPass, tc.wantInMsg)
			}
		})
	}

	t.Run("brownfield frontend/package.json satisfies cap-web-package", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "brownfield-web")
		cfg := spec.ProjectConfig{
			Name:    "brownfield-web",
			Module:  "github.com/acme/brownfield-web",
			API:     true,
			Web:     true,
			GitInit: false,
		}
		if _, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: dir}); err != nil {
			t.Fatalf("Generate: %v", err)
		}
		if err := os.Rename(filepath.Join(dir, "web"), filepath.Join(dir, "frontend")); err != nil {
			t.Fatal(err)
		}
		rep, err := audit.Check(dir)
		if err != nil || !rep.Passed {
			t.Fatalf("expected brownfield frontend/package.json to satisfy cap-web-package: err=%v rep=%+v", err, rep)
		}
	})
}

func TestCheckStorageDepguardCustomAndInvalidRules(t *testing.T) {
	cases := []struct {
		name      string
		config    string
		wantPass  bool
		wantInMsg string
	}{
		{
			name: "custom depguard rule denying modernc.org/sqlite passes",
			config: `version: "2"
linters:
  enable:
    - depguard
  settings:
    depguard:
      rules:
        sqlite-driver:
          files:
            - "$all"
            - "!**/internal/store/**"
          deny:
            - pkg: "modernc.org/sqlite"
              desc: "isolate sqlite"
`,
			wantPass:  true,
			wantInMsg: "custom rule name; canonical name is sqlite-adapter-boundary",
		},
		{
			name: "flush-indented yaml list under deny passes",
			config: `version: "2"
linters:
  enable:
    - depguard
  settings:
    depguard:
      rules:
        sqlite-adapter-boundary:
          deny:
          - pkg: 'modernc.org/sqlite'
            desc: "isolate sqlite"
`,
			wantPass:  true,
			wantInMsg: "enforces sqlite-adapter-boundary for modernc.org/sqlite",
		},
		{
			name: "allow instead of deny fails",
			config: `version: "2"
linters:
  enable:
    - depguard
  settings:
    depguard:
      rules:
        sqlite-driver:
          allow:
            - "modernc.org/sqlite"
`,
			wantPass:  false,
			wantInMsg: "missing a depguard deny rule for modernc.org/sqlite",
		},
		{
			name: "commented out deny fails",
			config: `version: "2"
linters:
  enable:
    - depguard
  settings:
    depguard:
      rules:
        sqlite-adapter-boundary:
          deny:
            # - pkg: "modernc.org/sqlite"
            - pkg: "unsafe"
`,
			wantPass:  false,
			wantInMsg: "missing a depguard deny rule for modernc.org/sqlite",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "sqlite-depguard")
			cfg := spec.Default("sqlite-depguard")
			cfg.Storage = spec.StorageSQLite
			cfg.GitInit = false
			if _, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: dir}); err != nil {
				t.Fatalf("Generate: %v", err)
			}
			if err := os.WriteFile(filepath.Join(dir, ".golangci.yml"), []byte(tc.config), 0o644); err != nil {
				t.Fatal(err)
			}
			rep, err := audit.Check(dir)
			if err != nil {
				t.Fatalf("Check: %v", err)
			}
			var found audit.Finding
			for _, f := range rep.Findings {
				if f.ID == "cap-sqlite-depguard" {
					found = f
					break
				}
			}
			if found.Passed != tc.wantPass || !strings.Contains(found.Message, tc.wantInMsg) {
				t.Fatalf("cap-sqlite-depguard = %+v, want pass=%v msg~=%q", found, tc.wantPass, tc.wantInMsg)
			}
		})
	}
}

func TestCheckStructuredSkillsFrontmatterAndExecutableBit(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "structured-skills")
	cfg := spec.Default("structured-skills")
	cfg.GitInit = false
	if _, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: dir}); err != nil {
		t.Fatalf("Generate: %v", err)
	}

	lookupFinding := func(t *testing.T, rep audit.Report, id string) audit.Finding {
		t.Helper()
		for _, f := range rep.Findings {
			if f.ID == id {
				return f
			}
		}
		t.Fatalf("finding %s not found in %+v", id, rep.Findings)
		return audit.Finding{}
	}

	t.Run("missing executable bit on managed skill script fails faber-manifest", func(t *testing.T) {
		scriptPath := filepath.Join(dir, ".agents", "skills", "sdlc-preview", "scripts", "check-preview.sh")
		if err := os.Chmod(scriptPath, 0o644); err != nil {
			t.Fatal(err)
		}
		defer func() { _ = os.Chmod(scriptPath, 0o755) }()

		rep, err := audit.Check(dir)
		if err != nil {
			t.Fatalf("Check: %v", err)
		}
		f := lookupFinding(t, rep, "faber-manifest")
		if f.Passed || !strings.Contains(f.Message, "check-preview.sh") || !strings.Contains(f.Message, "+x") {
			t.Fatalf("expected faber-manifest to fail on missing +x for check-preview.sh, got %+v", f)
		}
	})

	t.Run("missing description in SKILL.md frontmatter fails sdlc-skills", func(t *testing.T) {
		skillPath := filepath.Join(dir, ".agents", "skills", "sdlc-challenge", "SKILL.md")
		orig, err := os.ReadFile(skillPath)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = os.WriteFile(skillPath, orig, 0o644) }()

		broken := "---\nname: sdlc-challenge\n---\n\n# Broken\n"
		if err := os.WriteFile(skillPath, []byte(broken), 0o644); err != nil {
			t.Fatal(err)
		}
		rep, err := audit.Check(dir)
		if err != nil {
			t.Fatalf("Check: %v", err)
		}
		f := lookupFinding(t, rep, "sdlc-skills")
		if f.Passed || !strings.Contains(f.Message, "sdlc-challenge") {
			t.Fatalf("expected sdlc-skills failure on missing description frontmatter, got %+v", f)
		}
	})

	t.Run("claude skills symlinks pass sdlc-skills and faber-manifest", func(t *testing.T) {
		claudeDir := filepath.Join(t.TempDir(), "claude-linked")
		claudeCfg := spec.Default("claude-linked")
		claudeCfg.API = true
		claudeCfg.GitInit = false
		if _, err := scaffold.Generate(context.Background(), claudeCfg, scaffold.Options{TargetDir: claudeDir}); err != nil {
			t.Fatalf("Generate: %v", err)
		}
		// Mirror `make skills-link`: relative .claude/skills/<skill> -> ../../.agents/skills/<skill>.
		skills, err := os.ReadDir(filepath.Join(claudeDir, ".agents", "skills"))
		if err != nil {
			t.Fatal(err)
		}
		linkDir := filepath.Join(claudeDir, ".claude", "skills")
		if err := os.MkdirAll(linkDir, 0o750); err != nil {
			t.Fatal(err)
		}
		for _, skill := range skills {
			if err := os.Symlink(filepath.Join("..", "..", ".agents", "skills", skill.Name()), filepath.Join(linkDir, skill.Name())); err != nil {
				t.Fatal(err)
			}
		}
		rep, err := audit.Check(claudeDir)
		if err != nil {
			t.Fatalf("Check: %v", err)
		}
		if !rep.Passed {
			t.Fatalf("expected audit.Check to pass with .claude/skills symlinks, got %+v", rep.Findings)
		}
	})
}

func TestCheckEphemeralArtifactsInWork(t *testing.T) {
	newRepo := func(t *testing.T) string {
		t.Helper()
		dir := filepath.Join(t.TempDir(), "ephemeral-guard")
		cfg := spec.Default("ephemeral-guard")
		cfg.GitInit = false
		if _, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: dir}); err != nil {
			t.Fatalf("Generate: %v", err)
		}
		return dir
	}

	findByID := func(t *testing.T, rep audit.Report, id string) audit.Finding {
		t.Helper()
		for _, f := range rep.Findings {
			if f.ID == id {
				return f
			}
		}
		t.Fatalf("finding %s not found in %+v", id, rep.Findings)
		return audit.Finding{}
	}

	makefileCases := []struct {
		name      string
		makefile  string
		removeMk  bool
		wantPass  bool
		wantInMsg []string
	}{
		{
			name: "clean .work/tmp/ targets pass",
			makefile: `COVERAGE_PROFILE ?= .work/tmp/coverage.out
COVERAGE_HTML    ?= .work/tmp/coverage.html
ci-fast:
ci-full:
docs-check:
`,
			wantPass:  true,
			wantInMsg: []string{"Makefile coverage targets use .work/tmp/"},
		},
		{
			name: "relative ./, CURDIR, quoted, commented, recipe, multiline, and both-branch $(if ...) under .work/tmp/ pass",
			makefile: `# COVERAGE_PROFILE ?= coverage.txt
COVERAGE_PROFILE ?= ./.work/tmp/coverage.out # inline comment
COVERAGE_HTML := "$(CURDIR)/.work/tmp/coverage.html"
export COVERAGE_PROFILE := $(if $(CI),.work/tmp/ci-coverage.out,.work/tmp/coverage.out)
COVERAGE_HTML ?= \
  .work/tmp/coverage.html
ci-fast:
	COVERAGE_PROFILE=coverage.txt go test ./...
	@echo ok \
	  COVERAGE_HTML=coverage.html
ci-full:
docs-check:
`,
			wantPass:  true,
			wantInMsg: []string{"Makefile coverage targets use .work/tmp/"},
		},
		{
			name: "omitted COVERAGE_PROFILE and COVERAGE_HTML pass vacuously",
			makefile: `ci-fast:
ci-full:
docs-check:
`,
			wantPass:  true,
			wantInMsg: []string{"no root test/coverage artifacts found"},
		},
		{
			name:      "missing Makefile passes vacuously without duplicating makefile-gates",
			removeMk:  true,
			wantPass:  true,
			wantInMsg: []string{"no root test/coverage artifacts found"},
		},
		{
			name: "root COVERAGE_PROFILE ?= coverage.txt fails",
			makefile: `COVERAGE_PROFILE ?= coverage.txt
COVERAGE_HTML ?= .work/tmp/coverage.html
ci-fast:
ci-full:
docs-check:
`,
			wantPass:  false,
			wantInMsg: []string{"Makefile:1: COVERAGE_PROFILE ?= coverage.txt"},
		},
		{
			name: "root COVERAGE_HTML ?= coverage.html fails",
			makefile: `COVERAGE_PROFILE ?= .work/tmp/coverage.out
COVERAGE_HTML ?= coverage.html
ci-fast:
ci-full:
docs-check:
`,
			wantPass:  false,
			wantInMsg: []string{"Makefile:2: COVERAGE_HTML ?= coverage.html"},
		},
		{
			name: "path outside .work/tmp/ or escaping via .. fails",
			makefile: `COVERAGE_PROFILE ?= .work/coverage.out
COVERAGE_HTML ?= .work/tmp/../coverage.html
ci-fast:
ci-full:
docs-check:
`,
			wantPass:  false,
			wantInMsg: []string{"Makefile:1: COVERAGE_PROFILE ?= .work/coverage.out", "Makefile:2: COVERAGE_HTML ?= .work/tmp/../coverage.html"},
		},
		{
			name: "conditional $(if $(CI),coverage.txt,.work/tmp/coverage.out) fails",
			makefile: `COVERAGE_PROFILE ?= $(if $(CI),coverage.txt,.work/tmp/coverage.out)
COVERAGE_HTML ?= .work/tmp/coverage.html
ci-fast:
ci-full:
docs-check:
`,
			wantPass:  false,
			wantInMsg: []string{"Makefile:1: COVERAGE_PROFILE ?= $(if $(CI),coverage.txt,.work/tmp/coverage.out)"},
		},
		{
			name: "conditional ${if ${CI},coverage.txt,.work/tmp/coverage.out} fails",
			makefile: `COVERAGE_PROFILE := ${if ${CI},coverage.txt,.work/tmp/coverage.out}
ci-fast:
ci-full:
docs-check:
`,
			wantPass:  false,
			wantInMsg: []string{"Makefile:1: COVERAGE_PROFILE := ${if ${CI},coverage.txt,.work/tmp/coverage.out}"},
		},
		{
			name: "2-arg $(if ...) with empty else branch fails",
			makefile: `COVERAGE_PROFILE := $(if $(CI),.work/tmp/coverage.out)
ci-fast:
ci-full:
docs-check:
`,
			wantPass:  false,
			wantInMsg: []string{"Makefile:1: COVERAGE_PROFILE := $(if $(CI),.work/tmp/coverage.out)"},
		},
		{
			name: "nested $(if ...) with root branch fails",
			makefile: `COVERAGE_PROFILE := $(if $(CI),$(if $(RACE),coverage.txt,.work/tmp/race.out),.work/tmp/local.out)
ci-fast:
ci-full:
docs-check:
`,
			wantPass:  false,
			wantInMsg: []string{"Makefile:1: COVERAGE_PROFILE :="},
		},
		{
			name: "ifdef CI override to root coverage.txt fails",
			makefile: `ifdef CI
  COVERAGE_PROFILE := coverage.txt
else
  COVERAGE_PROFILE ?= .work/tmp/coverage.out
endif
ci-fast:
ci-full:
docs-check:
`,
			wantPass:  false,
			wantInMsg: []string{"Makefile:2: COVERAGE_PROFILE := coverage.txt"},
		},
		{
			name: "ifdef CI tab-indented pre-rule override to root coverage.txt fails",
			makefile: `ifdef CI
	COVERAGE_PROFILE := coverage.txt
else
	COVERAGE_PROFILE ?= .work/tmp/coverage.out
endif
ci-fast:
ci-full:
docs-check:
`,
			wantPass:  false,
			wantInMsg: []string{"Makefile:2: COVERAGE_PROFILE := coverage.txt"},
		},
		{
			name: "private modifier and target-specific coverage assignments outside .work/tmp/ fail",
			makefile: `private COVERAGE_PROFILE := coverage.txt
test-coverage: private COVERAGE_HTML := coverage.html
%.out: COVERAGE_PROFILE = cover.out
ci-fast:
ci-full:
docs-check:
`,
			wantPass: false,
			wantInMsg: []string{
				"Makefile:1: COVERAGE_PROFILE := coverage.txt",
				"Makefile:2: COVERAGE_HTML := coverage.html",
				"Makefile:3: COVERAGE_PROFILE = cover.out",
			},
		},
		{
			name: "private and target-specific coverage assignments under .work/tmp/ pass",
			makefile: `private COVERAGE_PROFILE ?= .work/tmp/coverage.out
test-coverage: private COVERAGE_HTML := .work/tmp/coverage.html
ci-fast:
ci-full:
docs-check:
`,
			wantPass:  true,
			wantInMsg: []string{"Makefile coverage targets use .work/tmp/"},
		},
		{
			name: "define...endef macro blocks are skipped without false positives",
			makefile: `define HELP_TEXT
  COVERAGE_PROFILE=coverage.txt make test-coverage
  define INNER_TEXT
    COVERAGE_HTML := coverage.html
  endef
endef
COVERAGE_PROFILE ?= .work/tmp/coverage.out
ci-fast:
ci-full:
docs-check:
`,
			wantPass:  true,
			wantInMsg: []string{"Makefile coverage targets use .work/tmp/"},
		},
		{
			name: "top-level Make function call containing colon does not mask subsequent tab-indented pre-rule override",
			makefile: `$(info note: checking coverage config)
ifdef CI
	COVERAGE_PROFILE := coverage.txt
endif
ci-fast:
ci-full:
docs-check:
`,
			wantPass:  false,
			wantInMsg: []string{"Makefile:3: COVERAGE_PROFILE := coverage.txt"},
		},
		{
			name: "top-level Make function call containing COVERAGE_PROFILE text is not treated as assignment",
			makefile: `$(info note: COVERAGE_PROFILE := coverage.txt)
COVERAGE_PROFILE ?= .work/tmp/coverage.out
ci-fast:
ci-full:
docs-check:
`,
			wantPass:  true,
			wantInMsg: []string{"Makefile coverage targets use .work/tmp/"},
		},
	}

	for _, tc := range makefileCases {
		t.Run(tc.name, func(t *testing.T) {
			dir := newRepo(t)
			mkPath := filepath.Join(dir, "Makefile")
			if tc.removeMk {
				if err := os.Remove(mkPath); err != nil {
					t.Fatal(err)
				}
			} else if err := os.WriteFile(mkPath, []byte(tc.makefile), 0o644); err != nil {
				t.Fatal(err)
			}

			rep, err := audit.Check(dir)
			if err != nil {
				t.Fatalf("Check: %v", err)
			}
			f := findByID(t, rep, "ephemeral-artifacts-in-work")
			if f.Category != "harness" {
				t.Errorf("category = %q, want harness", f.Category)
			}
			if f.Passed != tc.wantPass {
				t.Fatalf("ephemeral-artifacts-in-work passed=%v, want %v (finding=%+v)", f.Passed, tc.wantPass, f)
			}
			for _, sub := range tc.wantInMsg {
				if !strings.Contains(f.Message, sub) {
					t.Errorf("message %q missing substring %q", f.Message, sub)
				}
			}
			if !tc.wantPass && !strings.Contains(f.Hint, ".work/tmp/") {
				t.Errorf("expected actionable .work/tmp/ hint on failure, got %q", f.Hint)
			}
		})
	}

	rootArtifactCases := []struct {
		name      string
		createDir bool
		entry     string
		wantEntry string
	}{
		{name: "root test-results dir fails", createDir: true, entry: "test-results", wantEntry: "test-results/"},
		{name: "root coverage.txt.parts.abc dir fails", createDir: true, entry: "coverage.txt.parts.abc", wantEntry: "coverage.txt.parts.abc/"},
		{name: "root coverage.txt file fails", entry: "coverage.txt", wantEntry: "coverage.txt"},
		{name: "root cover.out file fails", entry: "cover.out", wantEntry: "cover.out"},
		{name: "root coverage.out file fails", entry: "coverage.out", wantEntry: "coverage.out"},
		{name: "root coverage.html file fails", entry: "coverage.html", wantEntry: "coverage.html"},
	}

	for _, tc := range rootArtifactCases {
		t.Run(tc.name, func(t *testing.T) {
			dir := newRepo(t)
			p := filepath.Join(dir, tc.entry)
			if tc.createDir {
				if err := os.MkdirAll(p, 0o750); err != nil {
					t.Fatal(err)
				}
			} else if err := os.WriteFile(p, []byte("mode: atomic\n"), 0o644); err != nil {
				t.Fatal(err)
			}

			rep, err := audit.Check(dir)
			if err != nil {
				t.Fatalf("Check: %v", err)
			}
			f := findByID(t, rep, "ephemeral-artifacts-in-work")
			if f.Passed {
				t.Fatalf("expected %s to fail ephemeral-artifacts-in-work, got %+v", tc.entry, f)
			}
			if !strings.Contains(f.Message, tc.wantEntry) {
				t.Errorf("message %q missing %q", f.Message, tc.wantEntry)
			}
			if !strings.Contains(f.Hint, "COVERAGE_PROFILE ?= .work/tmp/coverage.out") {
				t.Errorf("unexpected hint %q", f.Hint)
			}
		})
	}

	t.Run("non-ephemeral and brownfield dotdirs are not flagged", func(t *testing.T) {
		dir := newRepo(t)
		// Keep work-gitignored green for legacy .refs/.tmp while confirming ephemeral-artifacts-in-work does not flag them.
		if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("*\n!/.gitignore\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		for _, allowed := range []string{"bin", "dist", "build", "node_modules", ".refs", ".tmp", ".notes"} {
			if err := os.MkdirAll(filepath.Join(dir, allowed), 0o750); err != nil {
				t.Fatal(err)
			}
		}
		rep, err := audit.Check(dir)
		if err != nil {
			t.Fatalf("Check: %v", err)
		}
		if f := findByID(t, rep, "ephemeral-artifacts-in-work"); !f.Passed {
			t.Fatalf("expected non-ephemeral/legacy dirs not to fail ephemeral-artifacts-in-work, got %+v", f)
		}
	})

	t.Run("combined Makefile and root artifacts fail in both Check and CheckResidual", func(t *testing.T) {
		dir := newRepo(t)
		if err := os.WriteFile(filepath.Join(dir, "Makefile"), []byte("COVERAGE_PROFILE ?= coverage.txt\nci-fast:\nci-full:\ndocs-check:\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(dir, "test-results"), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "cover.out"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}

		planned := manifest.Manifest{
			SchemaVersion: manifest.CurrentSchemaVersion,
			FaberVersion:  "dev",
			Project:       manifest.ProjectInfo{Name: "ephemeral-guard", Module: "example.com/ephemeral-guard"},
		}
		residual, err := audit.CheckResidual(dir, planned)
		if err != nil {
			t.Fatalf("CheckResidual: %v", err)
		}
		f := findByID(t, residual, "ephemeral-artifacts-in-work")
		if f.Passed {
			t.Fatalf("expected CheckResidual to fail ephemeral-artifacts-in-work, got %+v", f)
		}
		for _, want := range []string{"Makefile:1: COVERAGE_PROFILE ?= coverage.txt", "cover.out", "test-results/"} {
			if !strings.Contains(f.Message, want) {
				t.Errorf("combined failure message %q missing %q", f.Message, want)
			}
		}
	})
}
