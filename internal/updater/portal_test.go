package updater_test

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/updater"
)

const (
	portalTheme   = "docs/assets/faber/theme.css"
	portalSidebar = "docs/assets/faber/sidebar.js"
	// portalRetired is a file no release ships any more.
	portalRetired = "docs/assets/faber/retired-plugin.js"
	planSkill     = ".agents/skills/faber-plan/SKILL.md"
)

// withPortal adopts a project and hands its portal to Faber.
func withPortal(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if _, err := updater.Init(dir, updater.InitOptions{}); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	if recorded, err := updater.RecordPortal(root, false); err != nil || len(recorded.Recorded) == 0 {
		t.Fatalf("record the portal: %+v %v", recorded, err)
	}
	return dir
}

func content(t *testing.T, dir, rel string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func recordedFiles(t *testing.T, dir string) map[string]string {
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
	return m.ManagedFiles
}

func actions(r updater.Report) map[string]updater.Action {
	byPath := map[string]updater.Action{}
	for _, change := range r.Changes {
		if change.Action != updater.ActionUnchanged {
			byPath[change.Path] = change.Action
		}
	}
	return byPath
}

// A recorded portal moves with the skills: the update replaces a portal file an earlier
// release wrote, restores a missing one and removes one that is no longer shipped.
func TestUpdateKeepsARecordedPortalCurrent(t *testing.T) {
	dir := withPortal(t)
	shippedTheme, shippedSidebar := content(t, dir, portalTheme), content(t, dir, portalSidebar)
	retire(t, dir, portalTheme, "/* the theme of an earlier release */\n", true)
	retire(t, dir, portalRetired, "// a plugin an earlier release shipped\n", true)
	if err := os.Remove(filepath.Join(dir, filepath.FromSlash(portalSidebar))); err != nil {
		t.Fatal(err)
	}
	want := map[string]updater.Action{portalTheme: updater.ActionUpdated, portalSidebar: updater.ActionCreated, portalRetired: updater.ActionRemoved}

	before := snapshot(t, dir)
	preview, err := updater.Update(dir, updater.Options{DryRun: true})
	if err != nil || !preview.OK || !preview.Portal || !maps.Equal(actions(preview), want) {
		t.Fatalf("dry run: portal=%v %v %v", preview.Portal, actions(preview), err)
	}
	if !maps.Equal(before, snapshot(t, dir)) {
		t.Fatal("the dry run wrote a file")
	}

	applied, err := updater.Update(dir, updater.Options{})
	if err != nil || !applied.OK || !maps.Equal(actions(applied), want) || applied.Verification == nil || !applied.Verification.Passed {
		t.Fatalf("update: %+v %v", applied, err)
	}
	if content(t, dir, portalTheme) != shippedTheme || content(t, dir, portalSidebar) != shippedSidebar {
		t.Fatal("the portal files are not the shipped ones")
	}
	if _, err := os.Lstat(filepath.Join(dir, filepath.FromSlash(portalRetired))); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("the retired portal file is still there: %v", err)
	}
	recorded := recordedFiles(t, dir)
	if _, kept := recorded[portalRetired]; kept || recorded[portalTheme] != manifest.HashContent([]byte(shippedTheme)) || recorded[portalSidebar] != manifest.HashContent([]byte(shippedSidebar)) {
		t.Fatalf("the manifest does not record the portal as shipped: %v", recorded)
	}

	// A second run finds the portal current.
	for _, opts := range []updater.Options{{DryRun: true}, {}} {
		again, err := updater.Update(dir, opts)
		if err != nil || !again.OK || len(actions(again)) != 0 || again.ManifestUpdated || len(again.Applied) != 0 {
			t.Fatalf("%+v: second run: %v %v %v", opts, actions(again), again.Applied, err)
		}
	}
}

// One edited portal file stops the whole batch before any write, the skills included.
// An update that replaced the skill first would leave the project between two releases.
func TestPortalConflictStopsTheWholeUpdate(t *testing.T) {
	const (
		portalAdvice = "Keep local edits to the portal in a style sheet or a script of your own that docs/index.html loads, then run `faber update --force`"
		bothAdvice   = "Keep local edits in a team skill or the team's instructions, and edits to the portal in a style sheet or a script of your own that docs/index.html loads. Then run `faber update --force`"
	)
	dir := withPortal(t)
	shippedTheme, shippedSkill := content(t, dir, portalTheme), content(t, dir, planSkill)
	// The new release changes the skill, and somebody appended one byte to the theme.
	retire(t, dir, planSkill, shippedSkill+"\nAs an earlier release wrote it.\n", true)
	retire(t, dir, portalTheme, shippedTheme+"\n", false)

	before := snapshot(t, dir)
	for _, dry := range []bool{true, false} {
		stopped, err := updater.Update(dir, updater.Options{DryRun: dry})
		want := map[string]updater.Action{portalTheme: updater.ActionConflict, planSkill: updater.ActionUpdated}
		if err != nil || stopped.OK || stopped.CanApply || stopped.Conflicts != 1 || !maps.Equal(actions(stopped), want) || len(stopped.Applied) != 0 {
			t.Fatalf("dry=%v: %+v %v", dry, stopped, err)
		}
		if stopped.NextAction != portalAdvice {
			t.Fatalf("dry=%v: advice %q", dry, stopped.NextAction)
		}
		if !maps.Equal(before, snapshot(t, dir)) {
			t.Fatalf("dry=%v: a stopped update wrote a file", dry)
		}
	}

	// An edited skill beside the edited portal file gets advice for both.
	retire(t, dir, planSkill, shippedSkill+"\nEdited by the team.\n", false)
	if both, err := updater.Update(dir, updater.Options{}); err != nil || both.Conflicts != 2 || both.NextAction != bothAdvice {
		t.Fatalf("two kinds of conflict: %d %q %v", both.Conflicts, both.NextAction, err)
	}

	forced, err := updater.Update(dir, updater.Options{Force: true})
	if err != nil || !forced.OK || forced.Conflicts != 0 {
		t.Fatalf("--force: %+v %v", forced, err)
	}
	if content(t, dir, portalTheme) != shippedTheme || content(t, dir, planSkill) != shippedSkill {
		t.Fatal("--force did not take the shipped files")
	}
}

// Under docs/ an update writes and removes portal files only. Whatever the team keeps
// there stays byte for byte, with and without --force, in a recorded portal and in a
// site the manifest does not record.
func TestUpdateLeavesTheTeamsFilesAlone(t *testing.T) {
	team := map[string]string{
		"docs/index.html":                "<title>Order Service</title>\n<script>window.$docsify = { name: 'Orders', repo: 'https://example.com/orders' };</script>\n",
		"docs/README.md":                 "# Order Service\n",
		"docs/_sidebar.md":               "- [Home](/)\n",
		"docs/.nojekyll":                 "",
		"docs/guides/unlinked.md":        "# A page the sidebar does not link\n",
		"docs/assets/css/site.css":       ":root { --accent: #f59e0b; }\n",
		"docs/assets/js/team.js":         "window.$docsify.plugins = [];\n",
		"docs/assets/images/logo.svg":    "<svg xmlns=\"http://www.w3.org/2000/svg\"/>\n",
		"docs/assets/faber/vendor/a.js":  "// a directory below Faber's belongs to the team\n",
		"docs/assets/faber.css":          "/* beside Faber's directory */\n",
		"docs/internals/adr/README.md":   "# Decisions\n",
		"docs/internals/adr/0001-one.md": "# 1. One\n",
	}
	underDocs := func(t *testing.T, dir string) map[string]string {
		t.Helper()
		files := map[string]string{}
		for name, body := range snapshot(t, dir) {
			rel, err := filepath.Rel(dir, name)
			if err != nil {
				t.Fatal(err)
			}
			if rel = filepath.ToSlash(rel); strings.HasPrefix(rel, "docs/") {
				files[rel] = body
			}
		}
		return files
	}

	t.Run("a recorded portal", func(t *testing.T) {
		for _, opts := range []updater.Options{{}, {Force: true}} {
			dir := withPortal(t)
			for name, body := range team {
				retire(t, dir, name, body, false)
			}
			// The new release changes one portal file and retires another.
			retire(t, dir, portalTheme, "/* the theme of an earlier release */\n", true)
			retire(t, dir, portalRetired, "// a plugin an earlier release shipped\n", true)
			before := underDocs(t, dir)
			r, err := updater.Update(dir, opts)
			if err != nil || !r.OK || len(r.Applied) == 0 {
				t.Fatalf("%+v: %+v %v", opts, r, err)
			}
			after := underDocs(t, dir)
			changed := 0
			for name := range before {
				if after[name] == before[name] {
					continue
				}
				changed++
				if !manifest.PortalFile(name) {
					t.Errorf("%+v: the update changed %s, which is not a portal file", opts, name)
				}
			}
			for name := range after {
				if _, existed := before[name]; !existed {
					t.Errorf("%+v: the update created %s", opts, name)
				}
			}
			if changed != 2 {
				t.Errorf("%+v: %d files changed under docs/, want the theme and the retired plugin", opts, changed)
			}
			for name, body := range team {
				if after[name] != body {
					t.Errorf("%+v: %s lost its bytes", opts, name)
				}
			}
		}
	})

	t.Run("a site the manifest does not record", func(t *testing.T) {
		own := maps.Clone(team)
		// An earlier generation of the portal, and a theme where Faber's would go.
		own["docs/assets/css/theme.css"] = "/* written by faber 0.2.0 and edited since */\n"
		own["docs/assets/js/sidebar.js"] = "// written by faber 0.2.0\n"
		own[portalTheme] = "/* the team's own theme */\n"
		for _, opts := range []updater.Options{{DryRun: true}, {}, {Force: true}} {
			dir := t.TempDir()
			if _, err := updater.Init(dir, updater.InitOptions{}); err != nil {
				t.Fatal(err)
			}
			for name, body := range own {
				retire(t, dir, name, body, false)
			}
			// The new release changes a skill, so the update has something to write.
			retire(t, dir, planSkill, content(t, dir, planSkill)+"\nAs an earlier release wrote it.\n", true)
			r, err := updater.Update(dir, opts)
			if err != nil || !r.OK || r.Portal || r.Updated != 1 {
				t.Fatalf("%+v: %+v %v", opts, r, err)
			}
			for path := range actions(r) {
				if strings.HasPrefix(path, "docs/") {
					t.Errorf("%+v: the update planned %s", opts, path)
				}
			}
			if !maps.Equal(underDocs(t, dir), own) {
				t.Errorf("%+v: the update changed the site", opts)
			}
			if !opts.DryRun && (r.Verification == nil || !r.Verification.Passed) {
				t.Errorf("%+v: the check fails beside an unrecorded site: %+v", opts, r.Verification)
			}
		}
	})
}

// linkedTree records every file of dir and, for a link, where it points.
func linkedTree(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if d.Type()&fs.ModeSymlink != 0 {
			files[name], err = os.Readlink(name)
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

// A portal file that became a link is never written through, with or without --force:
// the link could point anywhere.
func TestUpdateRefusesASymlinkedPortalFile(t *testing.T) {
	const kept = "the link's target\n"
	for name, link := range map[string]string{"the file": portalSidebar, "its directory": "docs/assets/faber"} {
		t.Run(name, func(t *testing.T) {
			dir := withPortal(t)
			// The new release changes the file behind the link and a skill.
			retire(t, dir, portalSidebar, "// the sidebar of an earlier release\n", true)
			retire(t, dir, planSkill, content(t, dir, planSkill)+"\nAs an earlier release wrote it.\n", true)

			outside := t.TempDir()
			target := filepath.Join(outside, "sidebar.js")
			if err := os.WriteFile(target, []byte(kept), 0o644); err != nil {
				t.Fatal(err)
			}
			at := filepath.Join(dir, filepath.FromSlash(link))
			if err := os.RemoveAll(at); err != nil {
				t.Fatal(err)
			}
			destination := target
			if link != portalSidebar {
				destination = outside
			}
			if err := os.Symlink(destination, at); err != nil {
				t.Fatal(err)
			}

			before := linkedTree(t, dir)
			for _, opts := range []updater.Options{{DryRun: true}, {}, {Force: true}} {
				r, err := updater.Update(dir, opts)
				if err == nil || !strings.Contains(err.Error(), "symlink") || len(r.Applied) != 0 {
					t.Fatalf("%+v: expected the link to be refused, got %+v %v", opts, r, err)
				}
				if !maps.Equal(before, linkedTree(t, dir)) {
					t.Fatalf("%+v: a refused update wrote a file", opts)
				}
				if raw, err := os.ReadFile(target); err != nil || string(raw) != kept {
					t.Fatalf("%+v: the link's target changed: %q %v", opts, raw, err)
				}
				if entries, err := os.ReadDir(outside); err != nil || len(entries) != 1 {
					t.Fatalf("%+v: the update wrote beside the link's target: %v %v", opts, entries, err)
				}
				if info, err := os.Lstat(at); err != nil || info.Mode()&os.ModeSymlink == 0 {
					t.Fatalf("%+v: the link was replaced: %v", opts, err)
				}
			}
		})
	}
}

// names rewrites the release the manifest names, as a release build would have left it.
func names(t *testing.T, dir, version string) []byte {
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
	raw, err := root.ReadFile(manifest.FileName)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// The two commands that change what the manifest records about the portal each follow a
// version rule. docs init adds files, so it runs only as the release the harness is on:
// a newer binary is sent to faber update first. docs eject removes entries, so it
// follows the rule of an update: a newer binary may eject, because a team that edited a
// portal file must be able to leave before the update that would stop on it. An older
// binary and a dev build never write over a harness that a release installed.
func TestPortalCommandsFollowTheVersionRule(t *testing.T) {
	const harness = "0.3.0"
	binaries := []struct {
		version       string
		record, eject error
	}{
		{"0.2.0", manifest.ErrDowngrade, manifest.ErrDowngrade},
		{harness, nil, nil},
		{"0.4.0", manifest.ErrOtherRelease, nil},
		{"dev", manifest.ErrDevelopmentBuild, manifest.ErrDevelopmentBuild},
	}
	open := func(t *testing.T, dir string) *os.Root {
		t.Helper()
		root, err := os.OpenRoot(dir)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = root.Close() })
		return root
	}
	portalFiles := func(t *testing.T, dir string) []string {
		t.Helper()
		var files []string
		for name := range recordedFiles(t, dir) {
			if manifest.PortalFile(name) {
				files = append(files, name)
			}
		}
		slices.Sort(files)
		return files
	}
	for _, binary := range binaries {
		t.Run("record as "+binary.version, func(t *testing.T) {
			dir := t.TempDir()
			if _, err := updater.Init(dir, updater.InitOptions{}); err != nil {
				t.Fatal(err)
			}
			released := names(t, dir, harness)
			before := snapshot(t, dir)
			root := open(t, dir)

			planned, err := updater.RecordPortalAs(root, binary.version, true)
			if !errors.Is(err, binary.record) || !maps.Equal(before, snapshot(t, dir)) {
				t.Fatalf("dry run: %+v %v", planned, err)
			}
			if _, err := updater.EjectPortalAs(root, binary.version, false); !errors.Is(err, updater.ErrPortalNotRecorded) {
				t.Fatalf("eject without a portal: %v", err)
			}
			recorded, err := updater.RecordPortalAs(root, binary.version, false)
			if !errors.Is(err, binary.record) {
				t.Fatalf("record: %+v %v", recorded, err)
			}
			if binary.record != nil {
				if len(planned.Created)+len(planned.Recorded)+len(recorded.Created)+len(recorded.Recorded) != 0 {
					t.Fatalf("a refused run reports files: %+v %+v", planned, recorded)
				}
				if !maps.Equal(before, snapshot(t, dir)) || content(t, dir, manifest.FileName) != string(released) {
					t.Fatal("a refused run wrote a file")
				}
				return
			}
			if len(recorded.Recorded) == 0 || !slices.Equal(planned.Recorded, recorded.Recorded) || !slices.Equal(portalFiles(t, dir), recorded.Recorded) {
				t.Fatalf("planned %v, recorded %v, manifest %v", planned.Recorded, recorded.Recorded, portalFiles(t, dir))
			}
		})
		t.Run("with a recorded portal, as "+binary.version, func(t *testing.T) {
			dir := withPortal(t)
			released := names(t, dir, harness)
			shipped := portalFiles(t, dir)
			before := snapshot(t, dir)
			root := open(t, dir)

			// docs init on a recorded portal has nothing to record, and still asks first.
			for _, preview := range []bool{true, false} {
				again, err := updater.RecordPortalAs(root, binary.version, preview)
				if !errors.Is(err, binary.record) || len(again.Created)+len(again.Recorded)+len(again.Conflicts) != 0 {
					t.Fatalf("preview=%v: record again: %+v %v", preview, again, err)
				}
			}
			planned, err := updater.EjectPortalAs(root, binary.version, true)
			if !errors.Is(err, binary.eject) || !maps.Equal(before, snapshot(t, dir)) {
				t.Fatalf("dry run: %v %v", planned, err)
			}
			ejected, err := updater.EjectPortalAs(root, binary.version, false)
			if !errors.Is(err, binary.eject) {
				t.Fatalf("eject: %v %v", ejected, err)
			}
			if binary.eject != nil {
				if len(planned)+len(ejected) != 0 || !maps.Equal(before, snapshot(t, dir)) || content(t, dir, manifest.FileName) != string(released) {
					t.Fatalf("a refused eject: %v %v", planned, ejected)
				}
				return
			}
			if !slices.Equal(planned, shipped) || !slices.Equal(ejected, shipped) || len(portalFiles(t, dir)) != 0 {
				t.Fatalf("planned %v, ejected %v, still recorded %v", planned, ejected, portalFiles(t, dir))
			}
			// The files stay, and the manifest still names the release that installed the rest.
			after := snapshot(t, dir)
			delete(before, filepath.Join(dir, manifest.FileName))
			delete(after, filepath.Join(dir, manifest.FileName))
			m, found, err := manifest.ReadFromRoot(root)
			if !maps.Equal(before, after) || err != nil || !found || m.FaberVersion != harness {
				t.Fatalf("after the eject: found=%v version=%q %v", found, m.FaberVersion, err)
			}
		})
	}
}

// Every write of a plan is checked before the first one starts, in a dry run as well.
// A manifest that cannot be written would otherwise leave portal files nobody records.
func TestPortalCommandsCheckEveryDestinationFirst(t *testing.T) {
	readOnly := func(t *testing.T, dir string) {
		t.Helper()
		if err := os.Chmod(dir, 0o555); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	}
	t.Run("record", func(t *testing.T) {
		dir := t.TempDir()
		if _, err := updater.Init(dir, updater.InitOptions{}); err != nil {
			t.Fatal(err)
		}
		// The portal directory can take the files. The directory of the manifest cannot.
		if err := os.MkdirAll(filepath.Join(dir, "docs", "assets", "faber"), 0o755); err != nil {
			t.Fatal(err)
		}
		before := snapshot(t, dir)
		readOnly(t, dir)
		root, err := os.OpenRoot(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = root.Close() }()
		for _, preview := range []bool{true, false} {
			recorded, err := updater.RecordPortal(root, preview)
			if err == nil || err.Error() != "cannot write .faber.json under ." || len(recorded.Created)+len(recorded.Recorded) != 0 {
				t.Fatalf("preview=%v: %+v %v", preview, recorded, err)
			}
			if !maps.Equal(before, snapshot(t, dir)) {
				t.Fatalf("preview=%v: portal files were written before the manifest was found read-only", preview)
			}
		}
	})
	t.Run("eject", func(t *testing.T) {
		dir := withPortal(t)
		before := snapshot(t, dir)
		readOnly(t, dir)
		root, err := os.OpenRoot(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = root.Close() }()
		for _, preview := range []bool{true, false} {
			if ejected, err := updater.EjectPortal(root, preview); err == nil || err.Error() != "cannot write .faber.json under ." || len(ejected) != 0 {
				t.Fatalf("preview=%v: %v %v", preview, ejected, err)
			}
			if !maps.Equal(before, snapshot(t, dir)) {
				t.Fatalf("preview=%v: the manifest changed", preview)
			}
		}
	})
}

// A manifest that an earlier release wrote is schema 3. The run that records the portal
// raises it, so that a release which knows only schema 3 refuses the file and never
// reads the portal paths as damage.
func TestRecordingThePortalRaisesTheSchema(t *testing.T) {
	dir := t.TempDir()
	if _, err := updater.Init(dir, updater.InitOptions{}); err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(dir, manifest.FileName)
	current := content(t, dir, manifest.FileName)
	earlier := strings.Replace(current, `"schema_version": 4`, `"schema_version": 3`, 1)
	if earlier == current {
		t.Fatalf("no schema 4 to lower in:\n%s", current)
	}
	if err := os.WriteFile(name, []byte(earlier), 0o644); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	if preview, err := updater.RecordPortal(root, true); err != nil || len(preview.Recorded) == 0 || content(t, dir, manifest.FileName) != earlier {
		t.Fatalf("dry run: %+v %v", preview, err)
	}
	if recorded, err := updater.RecordPortal(root, false); err != nil || len(recorded.Recorded) == 0 {
		t.Fatalf("record: %+v %v", recorded, err)
	}
	m, found, err := manifest.ReadFromRoot(root)
	if err != nil || !found || m.SchemaVersion != manifest.CurrentSchemaVersion || !m.RecordsPortal() {
		t.Fatalf("schema %d, portal %v: %v", m.SchemaVersion, m.RecordsPortal(), err)
	}
}
