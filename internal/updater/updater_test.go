package updater_test

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/scaffold"
	"github.com/opus-domini/faber/internal/spec"
	"github.com/opus-domini/faber/internal/updater"
)

func TestUpdateUntouchedFileUpdatesAutomatically(t *testing.T) {
	target := filepath.Join(t.TempDir(), "auto-update")
	cfg := spec.Default("auto-update")
	cfg.GitInit = false

	if _, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: target}); err != nil {
		t.Fatalf("Generate: %v", err)
	}

	// Simulate an older faber release: replace sdlc-plan with old content AND record its hash in .faber.json.
	planSkillRel := ".agents/skills/sdlc-plan/SKILL.md"
	oldContent := []byte("---\nname: sdlc-plan\n---\nold version\n")
	if err := os.WriteFile(filepath.Join(target, filepath.FromSlash(planSkillRel)), oldContent, 0o644); err != nil {
		t.Fatal(err)
	}

	root, err := os.OpenRoot(target)
	if err != nil {
		t.Fatal(err)
	}
	m, found, err := manifest.ReadFromRoot(root)
	if err != nil || !found {
		t.Fatalf("ReadFromRoot: found=%v err=%v", found, err)
	}
	m.ManagedFiles[planSkillRel] = manifest.HashContent(oldContent)
	if err := manifest.WriteToRoot(root, m); err != nil {
		t.Fatal(err)
	}
	_ = root.Close()

	// Dry-run reports 1 update without writing.
	dry, err := updater.Update(target, updater.Options{DryRun: true})
	if err != nil {
		t.Fatalf("Update(dry-run): %v", err)
	}
	if !dry.ManifestFound || dry.PreviousVersion != m.FaberVersion || dry.Updated != 1 || dry.Conflicts != 0 {
		t.Fatalf("unexpected dry-run report: %+v", dry)
	}

	// Apply updates the untouched file automatically and updates .faber.json.
	applied, err := updater.Update(target, updater.Options{})
	if err != nil {
		t.Fatalf("Update(apply): %v", err)
	}
	if applied.Updated != 1 || applied.Conflicts != 0 || !applied.ManifestUpdated {
		t.Fatalf("unexpected apply report: %+v", applied)
	}

	// Second run is strictly idempotent.
	noop, err := updater.Update(target, updater.Options{})
	if err != nil {
		t.Fatalf("Update(idempotent): %v", err)
	}
	if noop.Created != 0 || noop.Updated != 0 || noop.Conflicts != 0 || noop.ManifestUpdated {
		t.Fatalf("expected idempotent update, got %+v", noop)
	}
}

func TestUpdateProtectsLocalModificationAndRespectsForce(t *testing.T) {
	target := filepath.Join(t.TempDir(), "conflict-app")
	cfg := spec.Default("conflict-app")
	cfg.GitInit = false

	if _, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: target}); err != nil {
		t.Fatalf("Generate: %v", err)
	}

	// Capture the baseline before a local edit.
	root, err := os.OpenRoot(target)
	if err != nil {
		t.Fatal(err)
	}
	origManifest, found, err := manifest.ReadFromRoot(root)
	if err != nil || !found {
		t.Fatalf("ReadFromRoot: found=%v err=%v", found, err)
	}
	origReviewHash := origManifest.ManagedFiles[".agents/skills/sdlc-review/SKILL.md"]
	_ = root.Close()

	// Team customizes sdlc-review locally without editing .faber.json.
	reviewPath := filepath.Join(target, ".agents", "skills", "sdlc-review", "SKILL.md")
	customContent := []byte("# Custom team review rules\n")
	if err := os.WriteFile(reviewPath, customContent, 0o644); err != nil {
		t.Fatal(err)
	}

	// Update without --force must report conflict, leave local edit untouched,
	// keep faber_version unchanged, and preserve the original baseline hash.
	rep, err := updater.Update(target, updater.Options{})
	if err != nil {
		t.Fatalf("Update(safe): %v", err)
	}
	if rep.Conflicts != 1 || rep.Updated != 0 || rep.ManifestUpdated {
		t.Fatalf("expected 1 conflict, 0 updates, ManifestUpdated=false; got %+v", rep)
	}
	got, err := os.ReadFile(reviewPath)
	if err != nil || string(got) != string(customContent) {
		t.Fatalf("local customization was overwritten without --force: %v %q", err, string(got))
	}
	afterRaw, err := os.ReadFile(filepath.Join(target, manifest.FileName))
	if err != nil {
		t.Fatal(err)
	}
	afterManifest, err := manifest.Parse(afterRaw)
	if err != nil {
		t.Fatal(err)
	}
	if afterManifest.FaberVersion != origManifest.FaberVersion {
		t.Fatalf("faber_version was promoted despite conflict: got %q, want %q", afterManifest.FaberVersion, origManifest.FaberVersion)
	}
	if afterManifest.ManagedFiles[".agents/skills/sdlc-review/SKILL.md"] != origReviewHash {
		t.Fatalf("baseline hash changed despite conflict")
	}

	// Update with --force overwrites and records the new canonical hash.
	forced, err := updater.Update(target, updater.Options{Force: true})
	if err != nil {
		t.Fatalf("Update(force): %v", err)
	}
	if forced.Conflicts != 0 || forced.Updated != 1 || forced.ManifestUpdated {
		t.Fatalf("expected 1 forced restore with the original baseline still valid; got %+v", forced)
	}
}

func TestUpdateRequiresManifestAndProtectsSymlinks(t *testing.T) {
	target := filepath.Join(t.TempDir(), "legacy-app")
	cfg := spec.Default("legacy-app")
	cfg.GitInit = false

	if _, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: target}); err != nil {
		t.Fatalf("Generate: %v", err)
	}

	// Removing .faber.json makes Update refuse and direct callers to `faber init`.
	if err := os.Remove(filepath.Join(target, manifest.FileName)); err != nil {
		t.Fatal(err)
	}
	if _, err := updater.Update(target, updater.Options{}); err == nil || !strings.Contains(err.Error(), "missing .faber.json") {
		t.Fatalf("expected Update to require .faber.json, got %v", err)
	}

	// Re-adopt via Init, then verify leaf symlink rejection on Update.
	if _, err := updater.Init(target, updater.InitOptions{}); err != nil {
		t.Fatalf("Init: %v", err)
	}

	outside := filepath.Join(t.TempDir(), "outside.txt")
	if err := os.WriteFile(outside, []byte("untouched"), 0o600); err != nil {
		t.Fatal(err)
	}
	skillPath := filepath.Join(target, ".agents", "skills", "sdlc-review", "SKILL.md")
	if err := os.Remove(skillPath); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, skillPath); err != nil {
		t.Fatal(err)
	}
	if _, err := updater.Update(target, updater.Options{Force: true}); err == nil {
		t.Fatal("expected Update to reject symlink")
	}
	got, err := os.ReadFile(outside)
	if err != nil || string(got) != "untouched" {
		t.Fatalf("external file modified via symlink: %v %q", err, string(got))
	}
}

func TestUpdateRejectsFutureSchemaCorruptManifestAndUntrackedKey(t *testing.T) {
	target := filepath.Join(t.TempDir(), "schema-app")
	cfg := spec.Default("schema-app")
	cfg.GitInit = false
	if _, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: target}); err != nil {
		t.Fatalf("Generate: %v", err)
	}

	manifestPath := filepath.Join(target, manifest.FileName)

	// Future schema_version returns a clear upgrade error.
	future := `{"schema_version":99,"faber_version":"9.0.0","project":{"name":"schema-app","module":"example.com/schema-app"},"managed_files":{}}`
	if err := os.WriteFile(manifestPath, []byte(future), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := updater.Update(target, updater.Options{}); err == nil || !strings.Contains(err.Error(), "schema_version 99") {
		t.Fatalf("expected future schema_version error, got %v", err)
	}

	// Corrupted JSON returns parse error.
	if err := os.WriteFile(manifestPath, []byte("{not-json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := updater.Update(target, updater.Options{}); err == nil {
		t.Fatal("expected error for corrupted .faber.json")
	}

	// Valid manifest missing one key in managed_files + local edit yields specific "not tracked" conflict reason.
	partial := `{"schema_version":1,"faber_version":"dev","project":{"name":"schema-app","module":"example.com/schema-app","capabilities":[]},"managed_files":{}}`
	if err := os.WriteFile(manifestPath, []byte(partial), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "specs", "README.md"), []byte("custom"), 0o644); err != nil {
		t.Fatal(err)
	}
	rep, err := updater.Update(target, updater.Options{DryRun: true})
	if err != nil {
		t.Fatalf("Update(untracked key): %v", err)
	}
	if rep.Conflicts != 1 {
		t.Fatalf("expected 1 conflict, got %+v", rep)
	}
	foundReason := false
	for _, c := range rep.Changes {
		if c.Path == "specs/README.md" && strings.Contains(c.Reason, "not tracked in .faber.json baseline") {
			foundReason = true
		}
	}
	if !foundReason {
		t.Fatalf("expected 'not tracked in .faber.json baseline' reason, got %+v", rep.Changes)
	}
}

func TestUpdateRestoresExecutableBitAndRejectsAncestorSymlinkTwoPhase(t *testing.T) {
	target := filepath.Join(t.TempDir(), "exec-app")
	cfg := spec.Default("exec-app")
	cfg.GitInit = false
	if _, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: target}); err != nil {
		t.Fatalf("Generate: %v", err)
	}

	scriptPath := filepath.Join(target, "scripts", "go-test-nonempty.sh")
	if err := os.Chmod(scriptPath, 0o644); err != nil {
		t.Fatal(err)
	}
	rep, err := updater.Update(target, updater.Options{})
	if err != nil {
		t.Fatalf("Update(chmod): %v", err)
	}
	if rep.Updated != 1 || rep.Conflicts != 0 {
		t.Fatalf("expected 1 chmod update, got %+v", rep)
	}
	info, err := os.Stat(scriptPath)
	if err != nil || info.Mode().Perm()&0o111 == 0 {
		t.Fatalf("expected executable bit restored, err=%v mode=%v", err, info.Mode())
	}

	// Remove an alphabetically earlier file AND replace `scripts` with a symlink dir.
	// Phase 1 preflight must abort BEFORE recreating the earlier file.
	docsSkill := filepath.Join(target, ".agents", "skills", "sdlc-docs", "SKILL.md")
	if err := os.Remove(docsSkill); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(target, "scripts")); err != nil {
		t.Fatal(err)
	}
	externalDir := t.TempDir()
	if err := os.Symlink(externalDir, filepath.Join(target, "scripts")); err != nil {
		t.Fatal(err)
	}

	if _, err := updater.Update(target, updater.Options{Force: true}); err == nil {
		t.Fatal("expected ancestor symlink directory to be rejected")
	}
	if _, err := os.Stat(docsSkill); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("two-phase violation: earlier file %s was written before preflight rejected scripts symlink", docsSkill)
	}
}

func TestManifestWriteGuards(t *testing.T) {
	const base = `{"schema_version":1,"faber_version":"dev","project":{"name":"demo","module":"example.com/demo","capabilities":["cli"]}}`
	for _, tc := range []struct {
		name, raw, want string
	}{
		{"future", `{"extra":true,"schema_version":2,"project":{"new_key":true}}`, "schema_version 2"},
		{"duplicate", strings.Replace(base, `"cli"`, `"cli","cli"`, 1), "duplicate capability"},
		{"typo", strings.Replace(base, `"cli"`, `"storage:sqllite"`, 1), "unknown capability"},
		{"bad version", strings.Replace(base, "dev", "broken", 1), "faber_version"},
		{"dev over release", strings.Replace(base, "dev", "1.0.0", 1), "dev build"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			fixtures := map[string]string{manifest.FileName: tc.raw, "go.mod": "module example.com/demo\n", "AGENTS.md": "keep"}
			for path, contents := range fixtures {
				if err := os.WriteFile(filepath.Join(dir, path), []byte(contents), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			_, updateErr := updater.Update(dir, updater.Options{Force: true})
			_, initErr := updater.Init(dir, updater.InitOptions{Force: true})
			cfg := spec.Default("demo")
			cfg.GitInit = false
			_, newErr := scaffold.Generate(t.Context(), cfg, scaffold.Options{TargetDir: dir, Force: true})
			for _, err := range []error{updateErr, initErr, newErr} {
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("expected %q, got %v", tc.want, err)
				}
				if tc.name == "future" && !errors.Is(err, manifest.ErrUnsupportedSchema) {
					t.Errorf("lost schema error: %v", err)
				}
			}
			files, err := os.ReadDir(dir)
			if err != nil || len(files) != 3 {
				t.Fatalf("unexpected writes: %v, %v", files, err)
			}
			for path, want := range fixtures {
				raw, err := os.ReadFile(filepath.Join(dir, path))
				if err != nil || string(raw) != want {
					t.Errorf("%s modified: %s (%v)", path, raw, err)
				}
			}
			if tc.name == "dev over release" {
				r, err := updater.Update(dir, updater.Options{DryRun: true})
				if err != nil || !r.PreviewOnly || !strings.Contains(r.NextAction, "Preview only") {
					t.Fatalf("expected preview: %+v %v", r, err)
				}
			}
		})
	}
}
