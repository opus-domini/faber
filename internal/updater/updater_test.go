package updater_test

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/updater"
	"github.com/opus-domini/faber/internal/workspace"
	"github.com/opus-domini/faber/pkg/faber"
)

func TestUpdateUntouchedFileUpdatesAutomatically(t *testing.T) {
	target := t.TempDir()

	if _, err := updater.Init(target, updater.InitOptions{}); err != nil {
		t.Fatalf("adopt: %v", err)
	}

	// Simulate an older faber release: replace faber-plan with old content AND record its hash in .faber.json.
	planSkillRel := ".agents/skills/faber-plan/SKILL.md"
	oldContent := []byte("---\nname: faber-plan\n---\nold version\n")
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
	if dry.PreviousVersion != m.FaberVersion || dry.Updated != 1 || dry.Conflicts != 0 {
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
	target := t.TempDir()

	if _, err := updater.Init(target, updater.InitOptions{}); err != nil {
		t.Fatalf("adopt: %v", err)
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
	origReviewHash := origManifest.ManagedFiles[".agents/skills/faber-review/SKILL.md"]
	_ = root.Close()

	// Team customizes faber-review locally without editing .faber.json.
	reviewPath := filepath.Join(target, ".agents", "skills", "faber-review", "SKILL.md")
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
	if afterManifest.ManagedFiles[".agents/skills/faber-review/SKILL.md"] != origReviewHash {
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
	target := t.TempDir()

	if _, err := updater.Init(target, updater.InitOptions{}); err != nil {
		t.Fatalf("adopt: %v", err)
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
	skillPath := filepath.Join(target, ".agents", "skills", "faber-review", "SKILL.md")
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
	target := t.TempDir()
	if _, err := updater.Init(target, updater.InitOptions{}); err != nil {
		t.Fatalf("adopt: %v", err)
	}

	manifestPath := filepath.Join(target, manifest.FileName)

	// Future schema_version returns a clear upgrade error.
	future := `{"schema_version":99,"faber_version":"9.0.0","project":{"docs_lang":"en","specs_lang":"en"},"managed_files":{}}`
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
	partial := `{"schema_version":3,"faber_version":"dev","project":{"docs_lang":"en","specs_lang":"en"},"managed_files":{}}`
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
	forced, err := updater.Update(target, updater.Options{Force: true})
	if err != nil || forced.OK || forced.Conflicts != 1 || len(forced.Applied) > 0 {
		t.Fatal("force claimed an untracked edit", forced, err)
	}
	if !foundReason {
		t.Fatalf("expected 'not tracked in .faber.json baseline' reason, got %+v", rep.Changes)
	}
}

func TestUpdateRestoresExecutableBitAndRejectsAncestorSymlinkTwoPhase(t *testing.T) {
	target := t.TempDir()
	if _, err := updater.Init(target, updater.InitOptions{}); err != nil {
		t.Fatalf("adopt: %v", err)
	}

	scriptPath := filepath.Join(target, ".agents/skills/faber-preview/scripts/check-preview.sh")
	if err := os.Chmod(scriptPath, 0o644); err != nil {
		t.Fatal(err)
	}
	external := filepath.Join(t.TempDir(), "team-copy")
	if err := os.Link(scriptPath, external); err != nil {
		t.Fatal(err)
	}
	rep, err := updater.Update(target, updater.Options{})
	if err != nil {
		t.Fatalf("Update(chmod): %v", err)
	}
	if rep.Updated != 1 || rep.Conflicts != 0 {
		t.Fatalf("expected 1 permission repair, got %+v", rep)
	}
	other, err := os.Stat(external)
	if err != nil || other.Mode().Perm() != 0o644 {
		t.Fatalf("affected external hard link: %v %v", other, err)
	}
	info, err := os.Stat(scriptPath)
	if err != nil || info.Mode().Perm()&0o111 == 0 {
		t.Fatalf("expected executable bit restored, err=%v mode=%v", err, info.Mode())
	}

	// Remove an alphabetically earlier file AND replace `scripts` with a symlink dir.
	// Phase 1 preflight must abort BEFORE recreating the earlier file.
	docsSkill := filepath.Join(target, ".agents", "skills", "faber-docs", "SKILL.md")
	if err := os.Remove(docsSkill); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Dir(scriptPath)); err != nil {
		t.Fatal(err)
	}
	externalDir := t.TempDir()
	if err := os.Symlink(externalDir, filepath.Dir(scriptPath)); err != nil {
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
	const base = `{"schema_version":3,"faber_version":"dev","project":{"docs_lang":"en","specs_lang":"en"}}`
	for _, tc := range []struct {
		name, raw, want string
	}{
		{"future", `{"extra":true,"schema_version":4,"project":{"new_key":true}}`, "schema_version 4"},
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
			_, initErr := updater.Init(dir, updater.InitOptions{})
			refused := []error{updateErr, initErr}
			if tc.name == "dev over release" {
				// A manifest that reads well means the project is adopted: init stops there,
				// before any rule about versions.
				if !errors.Is(initErr, updater.ErrAdopted) {
					t.Fatalf("expected init to refuse an adopted project, got %v", initErr)
				}
				refused = refused[:1]
			}
			for _, err := range refused {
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
				if err != nil || r.CanApply || r.NextAction != "Preview only. Install faber 1.0.0 or newer to apply" {
					t.Fatalf("expected preview: %+v %v", r, err)
				}
			}
		})
	}
}

// released rewrites the manifest as if a release had adopted the project.
func released(t *testing.T, dir, version string) {
	t.Helper()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	m, found, err := manifest.ReadFromRoot(root)
	if err != nil || !found {
		t.Fatalf("manifest: %v %v", found, err)
	}
	m.FaberVersion = version
	if err := manifest.WriteToRoot(root, m); err != nil {
		t.Fatal(err)
	}
}

func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(name)
		files[name] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestDevBuildPreviewsAReleasedHarness(t *testing.T) {
	if faber.Version() != "dev" {
		t.Skip("needs an unversioned test binary")
	}
	dir := t.TempDir()
	if r, err := updater.Init(dir, updater.InitOptions{}); err != nil || !r.OK {
		t.Fatalf("adopt: %+v %v", r, err)
	}
	released(t, dir, "1.2.3")
	before := snapshot(t, dir)
	const advice = "Preview only. Install faber 1.2.3 or newer to apply"

	r, err := updater.Update(dir, updater.Options{DryRun: true})
	if err != nil {
		t.Fatalf("update --dry-run was refused: %v", err)
	}
	if !r.OK || r.CanApply || len(r.Blockers) != 0 || len(r.Applied) != 0 || r.NextAction != advice || r.PreviousVersion != "1.2.3" {
		t.Fatalf("update --dry-run: %+v", r)
	}
	// Writing stays refused, with or without --force, and changes nothing.
	for _, force := range []bool{false, true} {
		_, err := updater.Update(dir, updater.Options{Force: force})
		if !errors.Is(err, manifest.ErrDevelopmentBuild) || err.Error() != "a dev build cannot write to a harness installed by a release" {
			t.Fatalf("force=%v: expected a refusal to write, got %v", force, err)
		}
	}
	if after := snapshot(t, dir); !maps.Equal(after, before) {
		t.Fatal("a refused or previewed run changed the project")
	}
}

func TestStoppedRunsNameTheNextStep(t *testing.T) {
	const (
		force  = "Keep local edits in a team skill or the team's instructions, then run `faber update --force`"
		move   = "Move or rename the listed files, then run `faber update` again"
		adopt  = "Move or rename the listed files, then run `faber init` again"
		skill  = ".agents/skills/faber-review/SKILL.md"
		readme = "specs/README.md"
	)
	write := func(t *testing.T, dir, name, content string) {
		t.Helper()
		full := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	adopted := func(t *testing.T) string {
		t.Helper()
		dir := t.TempDir()
		if r, err := updater.Init(dir, updater.InitOptions{}); err != nil || !r.OK || r.NextAction != "" {
			t.Fatalf("adopt: %+v %v", r, err)
		}
		return dir
	}

	t.Run("update over a local edit", func(t *testing.T) {
		dir := adopted(t)
		write(t, dir, skill, "team rules\n")
		for _, dry := range []bool{true, false} {
			r, err := updater.Update(dir, updater.Options{DryRun: dry})
			if err != nil || r.OK || r.Conflicts != 1 || len(r.Applied) != 0 || r.NextAction != force {
				t.Fatalf("dry=%v: %+v %v", dry, r, err)
			}
		}
		// The advice works: the forced run finishes and has nothing left to say.
		r, err := updater.Update(dir, updater.Options{Force: true})
		if err != nil || !r.OK || r.Conflicts != 0 || r.NextAction != "" {
			t.Fatalf("forced: %+v %v", r, err)
		}
	})
	t.Run("update over a file the manifest does not record", func(t *testing.T) {
		dir := adopted(t)
		root, err := os.OpenRoot(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = root.Close() }()
		m, _, err := manifest.ReadFromRoot(root)
		if err != nil {
			t.Fatal(err)
		}
		delete(m.ManagedFiles, readme)
		if err := manifest.WriteToRoot(root, m); err != nil {
			t.Fatal(err)
		}
		write(t, dir, readme, "team contract\n")
		// --force cannot take this file, so the advice must not suggest it.
		for _, forced := range []bool{false, true} {
			r, err := updater.Update(dir, updater.Options{Force: forced})
			if err != nil || r.OK || r.Conflicts != 1 || r.NextAction != move {
				t.Fatalf("force=%v: %+v %v", forced, r, err)
			}
		}
		if err := os.Rename(filepath.Join(dir, readme), filepath.Join(dir, "specs", "TEAM.md")); err != nil {
			t.Fatal(err)
		}
		if r, err := updater.Update(dir, updater.Options{}); err != nil || !r.OK || r.NextAction != "" {
			t.Fatalf("after moving the file: %+v %v", r, err)
		}
	})
	t.Run("init over team files", func(t *testing.T) {
		dir := t.TempDir()
		write(t, dir, readme, "team contract\n")
		for _, dry := range []bool{true, false} {
			r, err := updater.Init(dir, updater.InitOptions{DryRun: dry})
			if err != nil || r.OK || r.Conflicts != 1 || len(r.Applied) != 0 || r.NextAction != adopt {
				t.Fatalf("dry=%v: %+v %v", dry, r, err)
			}
		}
		if err := os.Rename(filepath.Join(dir, readme), filepath.Join(dir, "specs", "TEAM.md")); err != nil {
			t.Fatal(err)
		}
		if r, err := updater.Init(dir, updater.InitOptions{}); err != nil || !r.OK || r.NextAction != "" {
			t.Fatalf("after moving the file: %+v %v", r, err)
		}
	})
	t.Run("update without the ignore rule", func(t *testing.T) {
		const prepare = "run `faber work prepare` to protect .work/ before updating"
		dir := adopted(t)
		write(t, dir, ".gitignore", "dist/\n")
		for _, dry := range []bool{true, false} {
			r, err := updater.Update(dir, updater.Options{DryRun: dry})
			if err != nil || r.OK || len(r.Applied) != 0 || len(r.Blockers) != 1 || r.Blockers[0] != prepare {
				t.Fatalf("dry=%v: %+v %v", dry, r, err)
			}
		}
		// The blocker names the command that removes it.
		root, err := os.OpenRoot(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = root.Close() }()
		if _, err := workspace.Prepare(root, false); err != nil {
			t.Fatal(err)
		}
		if r, err := updater.Update(dir, updater.Options{}); err != nil || !r.OK || len(r.Blockers) != 0 {
			t.Fatalf("after preparing: %+v %v", r, err)
		}
	})
	t.Run("a blocker alone gets no conflict advice", func(t *testing.T) {
		// A stray artifact stops the run without any conflict, so --force would not help
		// and the report must not suggest it.
		dir := adopted(t)
		write(t, dir, "coverage.out", "mode: atomic\n")
		r, err := updater.Update(dir, updater.Options{Force: true})
		if err != nil || r.OK || len(r.Blockers) != 1 || r.Conflicts != 0 || r.NextAction != "" {
			t.Fatalf("blocked update: %+v %v", r, err)
		}
	})
}
