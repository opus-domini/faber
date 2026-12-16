package versions

import (
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestNodeSource(t *testing.T) {
	ctx := context.Background()
	node := Entry{Name: "Node", Kind: Node}

	t.Run("the recorded index, with alphas of the next line at its top", func(t *testing.T) {
		recorded, err := os.ReadFile("testdata/node/index.json")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(recorded), `"v27.0.0-alpha.0.3.0"`) {
			t.Fatal("the recorded index lost v27.0.0-alpha.0.3.0, the version this test must not pick")
		}
		w := newWorld(t)
		w.text("/node/dist/index.json", string(recorded))
		a, err := w.sources("").Releases(ctx, node, ripe)
		expectAnswer(t, a, err, "26.15.0", "26.15.0", "26.14.0", "24.13.0", "22.22.0")
		urgent := map[string]bool{}
		for _, r := range a.Releases {
			urgent[r.Version] = r.Urgent
		}
		if !urgent["26.15.0"] || urgent["26.14.0"] {
			t.Errorf("security releases: %v, want 26.15.0 alone among the newest two", urgent)
		}
	})
	refused := []struct{ name, body, want string }{
		{"no stable release", `[{"version":"v27.0.0-alpha.0.3.0","date":"2026-12-09"}]`, "nodejs.org answered without a stable release"},
		{"a date that is no date", `[{"version":"v26.15.0","date":"December"}]`, "nodejs.org answered without the date of 26.15.0"},
		{"something that is not the index", `{"releases":[]}`, "nodejs.org answered with something that is not its index of releases"},
	}
	for _, c := range refused {
		t.Run(c.name, func(t *testing.T) {
			w := newWorld(t)
			w.text("/node/dist/index.json", c.body)
			_, err := w.sources("").Releases(ctx, node, ripe)
			expectNoAnswer(t, err, c.want)
		})
	}
}

func TestASecurityReleaseCountsAtOnce(t *testing.T) {
	node := Listed{Entry: Entry{Name: "Node", Kind: Node}, Written: []Written{{File: "Makefile", Line: 1, Version: "26.14.0"}}}
	release := func(urgent bool) Answer {
		return Answer{Latest: "26.15.0", Releases: []Release{
			{Version: "26.15.0", Published: noon.Add(-48 * time.Hour), Urgent: urgent},
			{Version: "26.14.0", Published: noon.Add(-9 * 24 * time.Hour)},
		}}
	}
	row := decide(node, release(true), nil, "", noon)
	if row.State != Behind || row.Counts != "26.15.0" || !slices.Contains(row.Notes, "26.15.0 counts at once: its source flags it as a security release") {
		t.Errorf("a security release two days old: %s, counts %s, notes %q", row.State, row.Counts, row.Notes)
	}
	row = decide(node, release(false), nil, "", noon)
	if row.State != Current || row.Counts != "26.14.0" {
		t.Errorf("another release two days old: %s, counts %s, want current on 26.14.0", row.State, row.Counts)
	}
}

func TestAnEntryThatFollowsVitePlus(t *testing.T) {
	ctx := context.Background()
	vitest := Listed{
		Entry:   followsVitePlus(webPackage("vitest", "vitest-dev/vitest", false), "vitest"),
		Written: []Written{{File: webManifest, Line: 20, Version: "5.1.2"}},
	}
	core := Listed{
		Entry: followsVitePlus(Entry{Name: "Vite of Vite+", Kind: NPM, Package: "@voidzero-dev/vite-plus-core", Repository: "voidzero-dev/vite-plus",
			Places: []Place{{File: webManifest, Before: `"vite": "npm:@voidzero-dev/vite-plus-core@`}}}, "vite"),
		Written: []Written{{File: webManifest, Line: 21, Version: "8.4.2000"}},
	}
	declares := func(w *world, vitest string) {
		w.json("/npm/vite-plus/1.10.0", map[string]any{"dependencies": map[string]string{
			"vite": "npm:@voidzero-dev/vite-plus-core@8.4.2000", "vitest": vitest, "oxlint": "=1.97.0",
		}})
		w.advisories("npm", "vitest", "5.1.2")
		w.published("vitest-dev/vitest")
		w.advisories("npm", "@voidzero-dev/vite-plus-core", "8.4.2000")
		w.published("voidzero-dev/vite-plus")
	}

	w := newWorld(t)
	declares(w, "5.1.2")
	row := w.sources("").following(ctx, vitest, "1.10.0", noon)
	if row.State != Current || row.Counts != "5.1.2" || !slices.Contains(row.Notes, "follows vite-plus 1.10.0, which declares vitest 5.1.2") {
		t.Errorf("the version Vite+ declares: %s, counts %s, notes %q", row.State, row.Counts, row.Notes)
	}
	row = w.sources("").following(ctx, core, "1.10.0", noon)
	if row.State != Current || row.Counts != "8.4.2000" {
		t.Errorf("the Vite of Vite+, declared under another name: %s, counts %s", row.State, row.Counts)
	}

	w = newWorld(t)
	declares(w, "5.1.3")
	if row := w.sources("").following(ctx, vitest, "1.10.0", noon); row.State != Behind || row.Counts != "5.1.3" {
		t.Errorf("Vite+ moved to 5.1.3: %s, counts %s, want behind", row.State, row.Counts)
	}

	w = newWorld(t)
	declares(w, "^5.1.0")
	if row := w.sources("").following(ctx, vitest, "1.10.0", noon); row.State != NoAnswer || !strings.Contains(strings.Join(row.Notes, " "), "declares no exact version of vitest") {
		t.Errorf("a range in place of a version: %s, notes %q", row.State, row.Notes)
	}
}

func TestAnAdvisoryOfAPackageTheBundleCarriesFails(t *testing.T) {
	ctx := context.Background()
	scheduler := Listed{
		Entry:   Entry{Name: "scheduler", Kind: NPM, Package: "scheduler", Browser: true, Carried: true},
		Written: []Written{{File: webLockfile, Line: 300, Version: "0.27.0"}},
	}
	w := newWorld(t)
	w.advisories("npm", "scheduler", "0.27.0")
	row := w.sources("").carried(ctx, scheduler, noon)
	if row.State != Current || row.Fails() {
		t.Errorf("no advisory: %s, fails %v", row.State, row.Fails())
	}
	for _, asked := range w.requests() {
		if strings.Contains(asked, "security-advisories") {
			t.Errorf("asked a repository for a package with none of its own: %s", asked)
		}
	}
	w = newWorld(t)
	w.advisories("npm", "scheduler", "0.27.0", "GHSA-ssss-ssss-ssss")
	row = w.sources("").carried(ctx, scheduler, noon)
	if !row.Fails() || Exit([]Row{row}) != ExitBehind || len(row.Advisories) != 1 {
		t.Errorf("an advisory: fails %v, exit %d, advisories %v", row.Fails(), Exit([]Row{row}), row.Advisories)
	}
	if row := newWorld(t).sources("").carried(ctx, scheduler, noon); row.State != NoAnswer || row.Fails() != true {
		t.Errorf("a database that does not answer: %s, want no answer", row.State)
	}
}

// lock writes a lockfile of version 3 from its packages.
func lock(t *testing.T, packages map[string]map[string]any) string {
	t.Helper()
	data, err := json.MarshalIndent(map[string]any{"name": "ui", "lockfileVersion": 3, "packages": packages}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return string(data) + "\n"
}

func fetched(version string, extra map[string]any) map[string]any {
	p := map[string]any{"version": version, "resolved": registry + "x/-/x-" + version + ".tgz", "integrity": "sha512-" + version}
	for k, v := range extra {
		p[k] = v
	}
	return p
}

func TestReadGivesThePackagesTheBundleCarries(t *testing.T) {
	fsys := tree(map[string]string{webLockfile: lock(t, map[string]map[string]any{
		"":                                    {"dependencies": map[string]string{"react": "19.3.1"}, "devDependencies": map[string]string{"vite-plus": "1.10.0"}},
		"node_modules/react":                  fetched("19.3.1", nil),
		"node_modules/scheduler":              fetched("0.27.0", nil),
		"node_modules/vite-plus":              fetched("1.10.0", map[string]any{"dev": true}),
		"node_modules/fsevents":               fetched("2.3.3", map[string]any{"devOptional": true}),
		"node_modules/old/node_modules/react": fetched("18.3.1", nil),
		"node_modules/local":                  {"resolved": "packages/local", "link": true},
	})})
	listed := mustRead(t, fsys, []Entry{{Name: "Packages of the bundle", Lockfile: webLockfile}})
	var got []string
	for _, l := range listed {
		w := l.Written[0]
		got = append(got, l.Entry.Name+"@"+w.Version)
		if !l.Entry.Carried || !l.Entry.Browser || l.Entry.Kind != NPM || w.File != webLockfile || w.Line == 0 {
			t.Errorf("%s: %+v", l.Entry.Name, l)
		}
	}
	// The project names react itself, so its row is elsewhere. Another copy
	// of it, installed for another package, is carried.
	if want := []string{"react@18.3.1", "scheduler@0.27.0"}; !slices.Equal(got, want) {
		t.Errorf("carried %v, want %v", got, want)
	}
}

func TestTheLockfileComesFromTheRegistry(t *testing.T) {
	t.Run("in this repository", func(t *testing.T) {
		problems, err := Lockfile(repository(), mustRead(t, repository(), Inventory()), Repository())
		if err != nil {
			t.Fatal(err)
		}
		expect(t, problems)
	})

	manifest := "{\n  \"devDependencies\": {\n    \"vite-plus\": \"1.10.0\",\n    \"vitest\": \"5.1.2\"\n  }\n}\n"
	inventory := []Entry{
		webPackage("vite-plus", "voidzero-dev/vite-plus", false),
		followsVitePlus(webPackage("vitest", "vitest-dev/vitest", false), "vitest"),
	}
	packages := func() map[string]map[string]any {
		return map[string]map[string]any{
			"":                       {"devDependencies": map[string]string{"vite-plus": "1.10.0"}},
			"node_modules/vite-plus": fetched("1.10.0", map[string]any{"dev": true, "dependencies": map[string]string{"vitest": "5.1.2"}}),
			"node_modules/vitest":    fetched("5.1.2", map[string]any{"dev": true}),
			// It comes inside the archive of the package that bundles it.
			"node_modules/oxide/node_modules/tslib": {"version": "2.8.1", "inBundle": true, "dev": true},
		}
	}
	cases := []struct {
		name   string
		change func(p map[string]map[string]any)
		want   []string
	}{
		{name: "a lockfile from the registry"},
		{
			name: "a package from another host",
			change: func(p map[string]map[string]any) {
				p["node_modules/vitest"]["resolved"] = "https://mirror.example/vitest/-/vitest-5.1.2.tgz"
			},
			want: []string{`web/package-lock.json:24: vitest@5.1.2: fetched from "https://mirror.example/vitest/-/vitest-5.1.2.tgz", and every package comes from https://registry.npmjs.org/`},
		},
		{
			name:   "a package without a sha512 digest",
			change: func(p map[string]map[string]any) { p["node_modules/vitest"]["integrity"] = "sha1-abc" },
			want:   []string{"web/package-lock.json:24: vitest@5.1.2: no sha512 digest, so what npm installs is not pinned"},
		},
		{
			name: "a package linked from a path",
			change: func(p map[string]map[string]any) {
				p["node_modules/local"] = map[string]any{"resolved": "packages/local", "link": true}
			},
			want: []string{"web/package-lock.json:10: local@: a package linked from a path, which the registry of npm does not serve"},
		},
		{
			name: "a version that Vite+ does not declare",
			change: func(p map[string]map[string]any) {
				p["node_modules/vite-plus"]["dependencies"] = map[string]string{"vitest": "5.1.3"}
			},
			want: []string{"web/package.json:4: 5.1.2: vitest follows vite-plus, and vite-plus 1.10.0 declares vitest 5.1.3 in web/package-lock.json"},
		},
		{
			name:   "Vite+ missing from the lockfile",
			change: func(p map[string]map[string]any) { delete(p, "node_modules/vite-plus") },
			want:   []string{"web/package.json:4: 5.1.2: vitest follows vite-plus, which web/package-lock.json does not install"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := packages()
			if c.change != nil {
				c.change(p)
			}
			fsys := tree(map[string]string{webManifest: manifest, webLockfile: lock(t, p)})
			problems, err := Lockfile(fsys, mustRead(t, fsys, inventory), Scope{Lockfile: webLockfile})
			if err != nil {
				t.Fatal(err)
			}
			expect(t, problems, c.want...)
		})
	}
	if problems, err := Lockfile(tree(nil), nil, Scope{}); err != nil || problems != nil {
		t.Errorf("a scope without a lockfile: %v %v", problems, err)
	}
	if _, err := Lockfile(tree(map[string]string{webLockfile: `{"lockfileVersion":1,"dependencies":{}}`}), nil, Scope{Lockfile: webLockfile}); err == nil || !strings.Contains(err.Error(), "as a lockfile of version 3 writes them") {
		t.Errorf("a lockfile of version 1: %v", err)
	}
}

// imported finds the packages a file of the interface imports.
var imported = regexp.MustCompile(`(?m)(?:^\s*(?:import\s+(?:[^"';]*?\sfrom\s+)?|export\s+[^"';]*?\sfrom\s+)["']([^"']+)["']|\bimport\(\s*["']([^"']+)["']\s*\))`)

// strangers are the packages the source of the interface in dir imports and
// the manifest does not name under dependencies. Tests and the files that
// support them, named test-*.ts or test-*.tsx, are not in the bundle.
func strangers(fsys fs.FS, dir string, dependencies map[string]string) ([]string, error) {
	var found []string
	err := fs.WalkDir(fsys, dir, func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		ext, base := path.Ext(name), path.Base(name)
		if (ext != ".ts" && ext != ".tsx") || strings.Contains(base, ".test.") || strings.HasPrefix(base, "test-") {
			return nil
		}
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			return err
		}
		for _, m := range imported.FindAllStringSubmatch(string(data), -1) {
			spec := m[1] + m[2]
			if strings.HasPrefix(spec, ".") || strings.HasPrefix(spec, "/") {
				continue
			}
			parts := strings.Split(spec, "/")
			pkg := parts[0]
			if strings.HasPrefix(pkg, "@") && len(parts) > 1 {
				pkg += "/" + parts[1]
			}
			if _, ok := dependencies[pkg]; !ok {
				found = append(found, name+": "+spec)
			}
		}
		return nil
	})
	return found, err
}

// The bundle carries what web/package.json names under dependencies, and
// nothing a reader's browser loads escapes the inventory as a development tool.
func TestTheBundleImportsItsDependenciesAlone(t *testing.T) {
	data, err := fs.ReadFile(repository(), webManifest)
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Dependencies map[string]string `json:"dependencies"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	found, err := strangers(repository(), "web/src", manifest.Dependencies)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) > 0 {
		t.Errorf("the interface imports packages that web/package.json does not name under dependencies:\n%s", strings.Join(found, "\n"))
	}

	page := tree(map[string]string{
		"src/app.tsx":       "import { QueryClient } from \"@tanstack/react-query\";\nimport { useState } from 'react';\nimport \"./styles.css\";\n",
		"src/late.tsx":      "const view = import(\"@tanstack/react-router-devtools\");\n",
		"src/debug.ts":      "export { expect } from \"vite-plus/test\";\nimport type { Plugin } from \"vite\";\nexport const words = { brand: \"Faber\" };\n",
		"src/app.test.tsx":  "import { render } from \"@testing-library/react\";\n",
		"src/test-setup.ts": "import \"jsdom\";\n",
		"src/test-serve.ts": "import { vi } from \"vite-plus/test\";\n",
		"src/test-view.tsx": "import { render } from \"@testing-library/react\";\n",
		"src/tested.ts":     "import { vi } from \"vite-plus/test\";\n",
	})
	found, err = strangers(page, "src", map[string]string{"react": "19.3.1", "@tanstack/react-query": "5.108.7"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"src/debug.ts: vite-plus/test", "src/debug.ts: vite", "src/late.tsx: @tanstack/react-router-devtools", "src/tested.ts: vite-plus/test"}
	if !slices.Equal(found, want) {
		t.Errorf("found %q, want %q", found, want)
	}
}
