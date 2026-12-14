package versions

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"
)

var ripe = noon.Add(-Wait)

func versionsOf(a Answer) []string {
	out := make([]string, 0, len(a.Releases))
	for _, r := range a.Releases {
		out = append(out, r.Version)
	}
	return out
}

func expectAnswer(t *testing.T, a Answer, err error, latest string, releases ...string) {
	t.Helper()
	if err != nil {
		t.Fatalf("no answer: %v", err)
	}
	if a.Latest != latest || !slices.Equal(versionsOf(a), releases) {
		t.Errorf("answer: latest %s with %q, want %s with %q", a.Latest, versionsOf(a), latest, releases)
	}
}

func expectNoAnswer(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("got %v, want an error with %q", err, want)
	}
}

func TestNPMSource(t *testing.T) {
	ctx := context.Background()
	lib := Entry{Name: "Lib", Kind: NPM, Package: "lib"}

	t.Run("a stable version above the latest tag does not count", func(t *testing.T) {
		w := newWorld(t)
		w.npm("lib", "2.1.0", map[string]string{"2.0.0": "2026-09-01", "2.1.0": "2026-11-01", "3.0.0": "2026-11-20", "3.0.0-rc.1": "2026-11-10"})
		a, err := w.sources("").Releases(ctx, lib, ripe)
		expectAnswer(t, a, err, "2.1.0", "2.1.0", "2.0.0")
	})
	t.Run("a version that was withdrawn does not count", func(t *testing.T) {
		w := newWorld(t)
		w.json("/npm/lib", map[string]any{
			"dist-tags": map[string]string{"latest": "2.1.0"},
			"versions":  map[string]any{"2.0.0": map[string]any{}, "2.1.0": map[string]any{"name": "lib"}},
			"time":      map[string]any{"2.0.0": "2026-09-01T00:00:00.000Z", "2.0.5": "2026-10-01T00:00:00.000Z", "2.1.0": "2026-11-01T00:00:00.000Z", "unpublished": map[string]any{"time": "x"}},
		})
		a, err := w.sources("").Releases(ctx, lib, ripe)
		expectAnswer(t, a, err, "2.1.0", "2.1.0", "2.0.0")
	})
	t.Run("a package with a scope", func(t *testing.T) {
		w := newWorld(t)
		w.npm("@scope%2Flib", "1.0.0", map[string]string{"1.0.0": "2026-11-01"})
		a, err := w.sources("").Releases(ctx, Entry{Kind: NPM, Package: "@scope/lib"}, ripe)
		expectAnswer(t, a, err, "1.0.0", "1.0.0")
	})
	refused := []struct{ name, body, want string }{
		{"a latest tag on a prerelease", `{"dist-tags":{"latest":"3.0.0-rc.1"},"versions":{"3.0.0-rc.1":{}},"time":{"3.0.0-rc.1":"2026-11-10T00:00:00Z"}}`, "without a stable version under its latest tag"},
		{"a latest tag on a version it does not list", `{"dist-tags":{"latest":"2.1.0"},"versions":{"2.0.0":{}},"time":{"2.0.0":"2026-09-01T00:00:00Z"}}`, "without the date of 2.1.0, its latest stable version"},
		{"a version without a date", `{"dist-tags":{"latest":"2.1.0"},"versions":{"2.1.0":{}},"time":{}}`, "without the date of 2.1.0"},
		{"a date that is no date", `{"dist-tags":{"latest":"2.1.0"},"versions":{"2.1.0":{}},"time":{"2.1.0":"yesterday"}}`, "without the date of 2.1.0"},
	}
	for _, c := range refused {
		t.Run(c.name, func(t *testing.T) {
			w := newWorld(t)
			w.text("/npm/lib", c.body)
			_, err := w.sources("").Releases(ctx, lib, ripe)
			expectNoAnswer(t, err, c.want)
		})
	}
}

func TestGitHubSource(t *testing.T) {
	ctx := context.Background()
	tool := Entry{Name: "Tool", Kind: GitHubRelease, Package: "example/tool"}
	const latest, list = "/github/repos/example/tool/releases/latest", "/github/repos/example/tool/releases?per_page=100"

	t.Run("a latest release that already counts needs one request", func(t *testing.T) {
		w := newWorld(t)
		w.github("example/tool", "v3.4.0", released{tag: "v3.4.0", on: "2026-11-01"}, released{tag: "v3.3.0", on: "2026-10-01"})
		a, err := w.sources("").Releases(ctx, tool, ripe)
		expectAnswer(t, a, err, "3.4.0", "3.4.0")
		if asked := w.requests(); !slices.Equal(asked, []string{latest}) {
			t.Errorf("asked %q", asked)
		}
	})
	t.Run("drafts, prereleases, nightlies and what is above the latest do not count", func(t *testing.T) {
		w := newWorld(t)
		w.github("example/tool", "v3.5.0",
			released{tag: "v3.6.0-abc123-nightly", on: "2026-12-13", pre: true},
			released{tag: "v4.0.0", on: "2026-12-12"},
			released{tag: "v3.5.1", on: "2026-12-12", draft: true},
			released{tag: "v3.5.0", on: threeDays},
			released{tag: "v3.5.0-rc.1", on: "2026-12-05"},
			released{tag: "nightly", on: "2026-12-05"},
			released{tag: "v2.9.9", on: "2026-12-10"},
			released{tag: "v3.4.0", on: "2026-11-01"},
			released{tag: "v3.3.0", on: "2026-10-01"},
		)
		a, err := w.sources("").Releases(ctx, tool, ripe)
		expectAnswer(t, a, err, "3.5.0", "3.5.0", "3.4.0", "3.3.0", "2.9.9")
	})
	t.Run("the list is read page by page until a release counts", func(t *testing.T) {
		w := newWorld(t)
		w.github("example/tool", "v3.5.0", released{tag: "v3.5.0", on: threeDays})
		w.say(list, reply{status: http.StatusOK, body: `[{"tag_name":"v3.5.0","published_at":"` + threeDays + `"}]`,
			header: map[string]string{"Link": `<{github}/repos/example/tool/releases?per_page=100&page=2>; rel="next", <{github}/x>; rel="last"`}})
		w.say("/github/repos/example/tool/releases?per_page=100&page=2", reply{status: http.StatusOK, body: `[{"tag_name":"v3.4.0","published_at":"2026-11-01T00:00:00Z"}]`,
			header: map[string]string{"Link": `<{github}/repos/example/tool/releases?per_page=100&page=3>; rel="next"`}})
		a, err := w.sources("").Releases(ctx, tool, ripe)
		expectAnswer(t, a, err, "3.5.0", "3.5.0", "3.4.0")
		if asked := w.requests(); len(asked) != 3 {
			t.Errorf("asked %q, want the latest release and two pages", asked)
		}
	})
	t.Run("a link to another host is not followed", func(t *testing.T) {
		s := Sources{GitHub: "https://api.github.test"}
		for link, want := range map[string]string{
			`<https://api.github.test/advisories?after=abc>; rel="next"`:               "https://api.github.test/advisories?after=abc",
			`<https://api.github.test.attacker.test/advisories?after=abc>; rel="next"`: "",
			`<https://attacker.test/advisories>; rel="next"`:                           "",
			`<https://api.github.test/advisories?before=abc>; rel="prev"`:              "",
			``: "",
		} {
			if got := s.sameHost(link); got != want {
				t.Errorf("sameHost(%q): got %q, want %q", link, got, want)
			}
		}
	})
	refused := []struct {
		name  string
		reply reply
		want  string
		asked int
	}{
		{"a token the API rejects", reply{status: http.StatusUnauthorized, body: `{"message":"Bad credentials"}`}, "answered 401: it rejected the token of GH_TOKEN or GITHUB_TOKEN", 1},
		{"a rate limit that is used up", reply{status: http.StatusForbidden, header: map[string]string{"X-RateLimit-Remaining": "0"}}, "answered 403: the rate limit of the API is used up", 1},
		{"a repository without a release", reply{status: http.StatusNotFound}, "answered 404", 1},
		{"a server that fails twice", reply{status: http.StatusBadGateway}, "answered 502", 2},
		{"a latest release that is a prerelease", reply{status: http.StatusOK, body: `{"tag_name":"v3.5.0-rc.1"}`}, "without a stable version as its latest release", 1},
	}
	for _, c := range refused {
		t.Run(c.name, func(t *testing.T) {
			w := newWorld(t)
			w.say(latest, c.reply)
			_, err := w.sources("s3cret").Releases(ctx, tool, ripe)
			expectNoAnswer(t, err, c.want)
			if strings.Contains(err.Error(), "s3cret") {
				t.Errorf("the error shows the token: %v", err)
			}
			if asked := w.requests(); len(asked) != c.asked {
				t.Errorf("asked %q, want %d request(s)", asked, c.asked)
			}
		})
	}
	t.Run("a server that fails once is asked again", func(t *testing.T) {
		w := newWorld(t)
		w.github("example/tool", "v3.4.0", released{tag: "v3.4.0", on: "2026-11-01"})
		w.say(latest, reply{status: http.StatusBadGateway}, reply{status: http.StatusOK, body: `{"tag_name":"v3.4.0","published_at":"2026-11-01T00:00:00Z"}`})
		a, err := w.sources("").Releases(ctx, tool, ripe)
		expectAnswer(t, a, err, "3.4.0", "3.4.0")
	})
}

func TestTheTokenGoesToGitHubAlone(t *testing.T) {
	w := newWorld(t)
	settled(w)
	files, inventory := shelf()
	listed := mustRead(t, tree(files), inventory)
	rows := w.sources("s3cret").Compare(context.Background(), listed, noon)
	if code := Exit(rows); code != ExitCurrent {
		t.Fatalf("exit %d", code)
	}
	asked := w.requests()
	github := 0
	for _, uri := range asked {
		to := strings.HasPrefix(uri, "/github/")
		has := strings.HasSuffix(uri, " [Bearer s3cret]")
		if to != has {
			t.Errorf("%s: sent to GitHub %v, carries the token %v", uri, to, has)
		}
		if to {
			github++
		}
	}
	if github == 0 || github == len(asked) {
		t.Errorf("the comparison must ask GitHub and the other sources: %q", asked)
	}
}

func TestGoModuleSource(t *testing.T) {
	ctx := context.Background()
	mod := Entry{Name: "example.org/mod", Kind: GoModule, Package: "example.org/mod"}
	old := map[string]string{"v1.0.0": "2026-06-01", "v1.1.0": "2026-08-01", "v1.2.0": "2026-11-01"}

	t.Run("dates are asked down to the first release that counts", func(t *testing.T) {
		w := newWorld(t)
		w.module("example.org/mod", old, "")
		a, err := w.sources("").Releases(ctx, mod, ripe)
		expectAnswer(t, a, err, "1.2.0", "1.2.0")
		want := []string{"/proxy/example.org/mod/@v/list", "/proxy/example.org/mod/@v/v1.2.0.mod", "/proxy/example.org/mod/v2/@v/list", "/proxy/example.org/mod/@v/v1.2.0.info"}
		if asked := w.requests(); !slices.Equal(asked, want) {
			t.Errorf("asked %q\nwant  %q", asked, want)
		}
	})
	t.Run("prereleases and retracted versions do not count", func(t *testing.T) {
		w := newWorld(t)
		w.module("example.org/mod", map[string]string{
			"v1.1.0": "2026-08-01", "v1.2.0": "2026-11-01", "v1.3.0": "2026-11-10", "v1.3.1": "2026-11-12", "v1.4.0": "2026-11-20", "v1.5.0-rc.1": "2026-12-01",
		}, "module example.org/mod\n\nretract (\n\tv1.4.0 // published by mistake\n\t[v1.3.0, v1.3.1]\n)\n")
		a, err := w.sources("").Releases(ctx, mod, ripe)
		expectAnswer(t, a, err, "1.2.0", "1.2.0")
	})
	t.Run("a newer major version lives on another path", func(t *testing.T) {
		w := newWorld(t)
		w.module("example.org/mod", old, "")
		w.module("example.org/mod/v2", map[string]string{"v2.0.0": "2026-11-20", "v2.0.1": threeDays, "v2.1.0-beta.1": "2026-12-12"}, "")
		w.module("example.org/mod/v3", map[string]string{"v3.0.0-rc.1": "2026-12-12"}, "")
		a, err := w.sources("").Releases(ctx, mod, ripe)
		expectAnswer(t, a, err, "2.0.1", "2.0.1", "2.0.0")
	})
	t.Run("a module already on a major path is asked for the next one", func(t *testing.T) {
		w := newWorld(t)
		w.module("example.org/mod/v2", map[string]string{"v2.0.0": "2026-11-20"}, "")
		w.module("example.org/mod/v3", map[string]string{"v3.0.0": "2026-11-25"}, "")
		a, err := w.sources("").Releases(ctx, Entry{Kind: GoModule, Package: "example.org/mod/v2"}, ripe)
		expectAnswer(t, a, err, "3.0.0", "3.0.0")
	})
	refused := []struct {
		name  string
		setup func(w *world)
		want  string
	}{
		{"a module the proxy does not have", func(*world) {}, "/proxy/example.org/mod/@v/list answered 404"},
		{"a module with prereleases alone", func(w *world) { w.module("example.org/mod", map[string]string{"v0.1.0-alpha.1": "2026-11-01"}, "") }, "without a stable version"},
		{"a release without a date", func(w *world) {
			w.module("example.org/mod", old, "")
			w.text("/proxy/example.org/mod/@v/v1.2.0.info", `{"Version":"v1.2.0"}`)
		}, "without the date of 1.2.0"},
		{"a go.mod that does not parse", func(w *world) { w.module("example.org/mod", old, "module (\n") }, "a go.mod that does not parse"},
		{"the next major path fails instead of being absent", func(w *world) {
			w.module("example.org/mod", old, "")
			w.say("/proxy/example.org/mod/v2/@v/list", reply{status: http.StatusBadGateway})
		}, "/proxy/example.org/mod/v2/@v/list answered 502"},
	}
	for _, c := range refused {
		t.Run(c.name, func(t *testing.T) {
			w := newWorld(t)
			c.setup(w)
			_, err := w.sources("").Releases(ctx, mod, ripe)
			expectNoAnswer(t, err, c.want)
		})
	}
	t.Run("the path of the next major version", func(t *testing.T) {
		for path, want := range map[string]string{
			"example.org/mod":                       "example.org/mod/v2",
			"example.org/mod/v2":                    "example.org/mod/v3",
			"example.org/mod/v9":                    "example.org/mod/v10",
			"example.org/mod/vendor":                "example.org/mod/vendor/v2",
			"gopkg.in/yaml.v3":                      "",
			"golang.org/x/vuln":                     "golang.org/x/vuln/v2",
			"example.org/mod/v99999999999999999999": "",
		} {
			if got := nextMajor(path); got != want {
				t.Errorf("nextMajor(%q): got %q, want %q", path, got, want)
			}
		}
	})
}

func TestGoToolchainSource(t *testing.T) {
	ctx := context.Background()
	golang := Entry{Name: "Go", Kind: GoToolchain}

	t.Run("the newest of the current releases, dated by the proxy", func(t *testing.T) {
		w := newWorld(t)
		w.golang([]string{"1.28rc1", "1.27.6", "1.26.13"}, map[string]string{"1.28rc1": "2026-12-12", "1.27.6": threeDays, "1.27.5": "2026-12-04", "1.27.4": "2026-11-05", "1.26.13": threeDays})
		a, err := w.sources("").Releases(ctx, golang, ripe)
		expectAnswer(t, a, err, "1.27.6", "1.27.6", "1.27.5")
		for _, uri := range w.requests() {
			if strings.Contains(uri, "darwin") || strings.Contains(uri, "1.27.4") {
				t.Errorf("asked %s: one platform dates a release, and nothing older than the first one that counts is needed", uri)
			}
		}
	})
	refused := []struct {
		name  string
		setup func(w *world)
		want  string
	}{
		{"go.dev lists no stable release", func(w *world) { w.golang([]string{"1.28rc1"}, map[string]string{"1.28rc1": "2026-12-12"}) }, "go.dev answered without a stable release"},
		{"the proxy does not have the newest release yet", func(w *world) {
			w.golang([]string{"1.28.0", "1.27.6"}, map[string]string{"1.27.6": "2026-12-04"})
		}, "without the date of 1.28.0, its latest stable version"},
		{"the proxy does not answer", func(w *world) {
			w.golang([]string{"1.27.5"}, map[string]string{"1.27.5": "2026-12-04"})
			w.say("/proxy/golang.org/toolchain/@v/list", reply{status: http.StatusServiceUnavailable})
		}, "/proxy/golang.org/toolchain/@v/list answered 503"},
	}
	for _, c := range refused {
		t.Run(c.name, func(t *testing.T) {
			w := newWorld(t)
			c.setup(w)
			_, err := w.sources("").Releases(ctx, golang, ripe)
			expectNoAnswer(t, err, c.want)
		})
	}
}

func TestAdvisorySource(t *testing.T) {
	ctx := context.Background()
	uri := advisoriesURI("lib", "2.1.0")

	t.Run("every page, without the withdrawn ones, in a stable order", func(t *testing.T) {
		w := newWorld(t)
		w.say(uri, reply{status: http.StatusOK,
			body:   `[{"ghsa_id":"GHSA-cccc","severity":"low","summary":"c","withdrawn_at":null},{"ghsa_id":"GHSA-wwww","severity":"high","summary":"w","withdrawn_at":"2026-11-01T00:00:00Z"}]`,
			header: map[string]string{"Link": `<{github}/advisories?after=abc>; rel="next"`}})
		w.text("/github/advisories?after=abc", `[{"ghsa_id":"GHSA-aaaa","severity":"medium","summary":"a"}]`)
		got, err := w.sources("").Advisories(ctx, "lib", "2.1.0")
		if err != nil {
			t.Fatal(err)
		}
		want := []Advisory{{ID: "GHSA-aaaa", Severity: "medium", Summary: "a"}, {ID: "GHSA-cccc", Severity: "low", Summary: "c"}}
		if !slices.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})
	t.Run("the name of a package with a scope is escaped", func(t *testing.T) {
		w := newWorld(t)
		w.advisories("@scope/lib", "1.0.0")
		if _, err := w.sources("").Advisories(ctx, "@scope/lib", "1.0.0"); err != nil {
			t.Fatal(err)
		}
		if asked := w.requests(); !slices.Equal(asked, []string{"/github/advisories?ecosystem=npm&per_page=100&affects=%40scope%2Flib%401.0.0"}) {
			t.Errorf("asked %q", asked)
		}
	})
	refused := map[string]string{
		`{"message":"nope"}`:      "something that is not a list",
		`[{"severity":"medium"}]`: "one that has no identifier",
	}
	for body, want := range refused {
		w := newWorld(t)
		w.text(uri, body)
		_, err := w.sources("").Advisories(ctx, "lib", "2.1.0")
		expectNoAnswer(t, err, want)
	}
}

func TestAnEntryWithoutASourceHasNoAnswer(t *testing.T) {
	w := newWorld(t)
	_, err := w.sources("").Releases(context.Background(), Entry{Name: "Thing"}, ripe)
	expectNoAnswer(t, err, "the inventory names no source for Thing")
	if asked := w.requests(); len(asked) != 0 {
		t.Errorf("asked %q", asked)
	}
}

func TestEveryPinnedEntryOfThisRepositoryNamesItsSource(t *testing.T) {
	for _, l := range mustRead(t, repository(), Inventory()) {
		e := l.Entry
		if e.Floats != "" {
			continue
		}
		if e.Kind == 0 || (e.Kind != GoToolchain && e.Package == "") {
			t.Errorf("%s: the inventory does not say which source publishes it", e.Name)
		}
		if e.Browser != (e.Kind == NPM) {
			t.Errorf("%s: advisories are looked up for npm packages, which are what the portal loads", e.Name)
		}
	}
}
