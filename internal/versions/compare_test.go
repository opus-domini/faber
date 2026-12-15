package versions

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

// shelf is a small repository with one entry for each kind of source.
func shelf() (map[string]string, []Entry) {
	files := map[string]string{
		"portal.js":    "import lib from 'https://cdn.example/npm/lib@2.1.0/lib.mjs';\n",
		"Makefile":     "TOOL_VERSION ?= v3.4.0\n",
		"go.mod":       "module example.org/shelf\n\ngo 1.27.5\n\nrequire example.org/mod v1.2.0\n",
		"flows/ci.yml": "steps:\n  - uses: example/action@" + sha1 + " # v7.0.1\n",
	}
	inventory := []Entry{
		{Name: "Lib", Kind: NPM, Package: "lib", Repository: "example/lib", Browser: true, Places: []Place{{File: "portal.js", Before: "/npm/lib@"}}},
		{Name: "Tool", Kind: GitHubRelease, Package: "example/tool", Module: "example.org/tool", Places: []Place{{File: "Makefile", Before: "TOOL_VERSION ?= "}}},
		{Name: "Go", Kind: GoToolchain, Places: []Place{{File: "go.mod", Before: "\ngo "}}},
		{Name: "Go modules", Kind: GoModule, Modules: "go.mod"},
		{Name: "GitHub Actions", Kind: GitHubRelease, Workflows: "flows"},
		{Name: "Fonts", Floats: "the address carries no version"},
	}
	return files, inventory
}

// settled makes every source answer that the shelf is current: each written
// version is the latest one and has been public for more than the wait.
func settled(w *world) {
	w.npm("lib", "2.1.0", map[string]string{"2.0.0": "2026-09-01", "2.1.0": "2026-11-01", "3.0.0-beta.1": "2026-12-10"})
	w.github("example/tool", "v3.4.0", released{tag: "v3.4.0", on: "2026-11-01"}, released{tag: "v3.3.0", on: "2026-10-01"})
	w.golang([]string{"1.27.5", "1.26.12"}, map[string]string{"1.27.5": "2026-12-04", "1.27.4": "2026-11-05", "1.26.12": "2026-12-04"})
	w.module("example.org/mod", map[string]string{"v1.1.0": "2026-08-01", "v1.2.0": "2026-11-01"}, "")
	w.github("example/action", "v7.0.1", released{tag: "v7.0.1", on: "2026-11-01"}, released{tag: "v7.0.0", on: "2026-10-01"})
	w.commit("example/action", "v7.0.1", sha1)
	unaffected(w, "2.1.0", "3.4.0", "1.27.5", "1.2.0", "7.0.1")
	for _, repo := range []string{"example/lib", "example/tool", "example/action"} {
		w.published(repo)
	}
}

// unaffected publishes that no advisory affects the given versions of the
// shelf's entries: the library, the tool, Go, the module and the action.
func unaffected(w *world, lib, tool, golang, mod, action string) {
	w.advisories("npm", "lib", lib)
	w.advisories("go", withMajor("example.org/tool", tool), tool)
	w.goAdvisories(golang)
	w.advisories("go", "example.org/mod", mod)
	w.advisories("actions", "example/action", action)
}

// threeDays is the moment a release of these tests is published: three days
// before noon.
const threeDays = "2026-12-11T12:00:00Z"

// newer publishes, three days before noon, one release above each written
// version of the shelf.
func newer(w *world) {
	w.npm("lib", "2.2.0", map[string]string{"2.1.0": "2026-11-01", "2.2.0": threeDays})
	w.github("example/tool", "v3.5.0", released{tag: "v3.5.0", on: threeDays}, released{tag: "v3.4.0", on: "2026-11-01"})
	w.golang([]string{"1.27.6", "1.26.13"}, map[string]string{"1.27.6": threeDays, "1.27.5": "2026-12-04", "1.26.13": threeDays})
	w.module("example.org/mod", map[string]string{"v1.2.0": "2026-11-01", "v1.3.0": threeDays}, "")
	w.github("example/action", "v7.0.2", released{tag: "v7.0.2", on: threeDays}, released{tag: "v7.0.1", on: "2026-11-01"})
	unaffected(w, "2.2.0", "3.5.0", "1.27.6", "1.3.0", "7.0.2")
}

func check(t *testing.T, what, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s:\n  got  %q\n  want %q", what, got, want)
	}
}

func TestComparisonOfASettledRepository(t *testing.T) {
	w := newWorld(t)
	settled(w)
	files, inventory := shelf()
	out, code := w.run(files, inventory, noon)
	want := `Versions check · latest stable on 2026-12-14
  Lib              portal.js:1     2.1.0   2.1.0   current
  Tool             Makefile:1      v3.4.0  v3.4.0  current
  Go               go.mod:3        1.27.5  1.27.5  current
  example.org/mod  go.mod:5        v1.2.0  v1.2.0  current
  example/action   flows/ci.yml:2  v7.0.1  v7.0.1  current
  Fonts                                            floating
    the address carries no version
5 current, 0 held, 1 floating, 0 behind, 0 without an answer, 0 advisories
`
	check(t, "report", out, want)
	if code != ExitCurrent {
		t.Errorf("exit: got %d, want %d", code, ExitCurrent)
	}
}

// AC-02: an entry one release back reads behind, and a lookup that fails
// does not turn it into a pass.
func TestAnEntryOneReleaseBackReadsBehind(t *testing.T) {
	w := newWorld(t)
	settled(w)
	w.npm("lib", "2.2.0", map[string]string{"2.1.0": "2026-11-01", "2.2.0": "2026-12-01", "3.0.0-beta.1": "2026-12-10"})
	files, inventory := shelf()

	out, code := w.run(files, inventory, noon)
	check(t, "row", rowOf(out, "Lib"), "Lib portal.js:1 2.1.0 2.2.0 behind")
	if code != ExitBehind {
		t.Errorf("exit: got %d, want %d\n%s", code, ExitBehind, out)
	}
	if !strings.Contains(out, "4 current, 0 held, 1 floating, 1 behind, 0 without an answer, 0 advisories\nHint: move each entry") {
		t.Errorf("the result and the hint are missing:\n%s", out)
	}

	w.say("/npm/lib", reply{status: http.StatusInternalServerError, body: "boom"})
	out, code = w.run(files, inventory, noon)
	if row := rowOf(out, "Lib"); !strings.HasPrefix(row, "Lib portal.js:1 2.1.0 no answer\n") || !strings.Contains(row, "/npm/lib answered 500") {
		t.Errorf("row of a lookup that failed: %q", row)
	}
	if code != ExitIncomplete {
		t.Errorf("exit of a lookup that failed: got %d, want %d", code, ExitIncomplete)
	}
}

// AC-03: a source that gives no usable answer is a failure of its own kind,
// for every kind of source and every way of not answering.
func TestASourceThatGivesNoAnswerIsNeverCurrent(t *testing.T) {
	refused := httptest.NewServer(http.NotFoundHandler())
	refused.Close()

	kinds := []struct {
		name, uri string
		refuse    func(*Sources)
	}{
		{"Lib", "/npm/lib", func(s *Sources) { s.NPM = refused.URL }},
		{"Tool", "/github/repos/example/tool/releases/latest", func(s *Sources) { s.GitHub = refused.URL }},
		{"Go", "/godev/dl/?mode=json", func(s *Sources) { s.GoDev = refused.URL }},
		{"example.org/mod", "/proxy/example.org/mod/@v/list", func(s *Sources) { s.GoProxy = refused.URL }},
	}
	failures := []struct {
		name  string
		reply *reply
	}{
		{"refuses the connection", nil},
		{"answers an error", &reply{status: http.StatusInternalServerError, body: "boom"}},
		{"answers an empty body", &reply{status: http.StatusOK}},
		{"answers without a version", &reply{status: http.StatusOK, body: "{}"}},
		{"answers a page instead of data", &reply{status: http.StatusOK, body: "<html>maintenance</html>"}},
		{"says it does not have it", &reply{status: http.StatusNotFound, body: "not found"}},
	}
	for _, kind := range kinds {
		for _, failure := range failures {
			t.Run(kind.name+" "+failure.name, func(t *testing.T) {
				w := newWorld(t)
				settled(w)
				sources := w.sources("")
				if failure.reply == nil {
					kind.refuse(&sources)
				} else {
					w.say(kind.uri, *failure.reply)
				}
				files, inventory := shelf()
				var out bytes.Buffer
				code := Run(context.Background(), &out, tree(files), inventory, sources, noon)
				first, _, _ := strings.Cut(rowOf(out.String(), kind.name), "\n")
				if !strings.HasSuffix(first, " no answer") {
					t.Errorf("row: got %q, want it to end in \"no answer\"\n%s", first, out.String())
				}
				// One source feeds the Go toolchain and the modules, and
				// another the releases, the commits and the advisories.
				if code == ExitCurrent {
					t.Errorf("exit: got %d for a comparison with a missing answer", code)
				}
				if code != ExitIncomplete {
					t.Errorf("exit: got %d, want %d: nothing is behind here\n%s", code, ExitIncomplete, out.String())
				}
				if !strings.Contains(out.String(), "Hint: a source gave no answer") {
					t.Errorf("the hint does not say that an answer is missing:\n%s", out.String())
				}
			})
		}
	}
}

func TestExitSaysBehindBeforeIncomplete(t *testing.T) {
	cases := []struct {
		name string
		rows []Row
		want int
	}{
		{"nothing to compare", nil, ExitCurrent},
		{"current, held and floating", []Row{{State: Current}, {State: Held}, {State: Floating}}, ExitCurrent},
		{"one behind", []Row{{State: Current}, {State: Behind}}, ExitBehind},
		{"one without an answer", []Row{{State: NoAnswer}, {State: Current}}, ExitIncomplete},
		{"one without an answer and one behind", []Row{{State: NoAnswer}, {State: Behind}}, ExitBehind},
		{"current with an advisory", []Row{{State: Current, Wrong: true}}, ExitBehind},
		{"without an answer and wrong", []Row{{State: NoAnswer, Wrong: true}}, ExitBehind},
	}
	for _, c := range cases {
		if got := Exit(c.rows); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}

// AC-06 and AC-07: a hold passes until its date, fails from it on, keeps one
// version alone and never covers an advisory.
func TestAHoldKeepsAnEntryBehindUntilItsDate(t *testing.T) {
	hold := Hold{Version: "2.1.0", Reason: "the theme is not ported", Until: "2027-01-31"}
	cases := []struct {
		name       string
		hold       Hold
		now        time.Time
		advisories []string
		row        string
		exit       int
	}{
		{"before the date", hold, noon, nil,
			"Lib portal.js:1 2.1.0 2.2.0 held\nheld until 2027-01-31: the theme is not ported", ExitCurrent},
		{"the last second before the date", hold, day("2027-01-31").Add(-time.Second), nil,
			"Lib portal.js:1 2.1.0 2.2.0 held\nheld until 2027-01-31: the theme is not ported", ExitCurrent},
		{"on the date", hold, day("2027-01-31"), nil,
			"Lib portal.js:1 2.1.0 2.2.0 behind\nthe hold ended on 2027-01-31: the theme is not ported", ExitBehind},
		{"a hold of another version", Hold{Version: "2.0.0", Reason: "stale", Until: "2027-01-31"}, noon, nil,
			"Lib portal.js:1 2.1.0 2.2.0 behind", ExitBehind},
		{"a date that is no day", Hold{Version: "2.1.0", Reason: "later", Until: "next month"}, noon, nil,
			"Lib portal.js:1 2.1.0 2.2.0 behind\nthe hold has no review date that reads as a day (\"next month\"): later", ExitBehind},
		{"an advisory on the held version", hold, noon, []string{"GHSA-aaaa-bbbb-cccc"},
			"Lib portal.js:1 2.1.0 2.2.0 behind\nGHSA-aaaa-bbbb-cccc medium summary of GHSA-aaaa-bbbb-cccc\nthe hold until 2027-01-31 does not cover an advisory: the theme is not ported", ExitBehind},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := newWorld(t)
			settled(w)
			w.npm("lib", "2.2.0", map[string]string{"2.0.0": "2026-09-01", "2.1.0": "2026-11-01", "2.2.0": "2026-12-01"})
			w.advisories("npm", "lib", "2.1.0", c.advisories...)
			files, inventory := shelf()
			inventory[0].Holds = []Hold{c.hold}
			out, code := w.run(files, inventory, c.now)
			check(t, "row", rowOf(out, "Lib"), c.row)
			if code != c.exit {
				t.Errorf("exit: got %d, want %d\n%s", code, c.exit, out)
			}
		})
	}

	// An advisory fails only what the browser loads, so it leaves the hold of
	// any other entry to its date and is named on the row.
	t.Run("an advisory on a held tool", func(t *testing.T) {
		w := newWorld(t)
		settled(w)
		w.github("example/tool", "v3.5.0", released{tag: "v3.5.0", on: "2026-12-01"}, released{tag: "v3.4.0", on: "2026-11-01"})
		w.advisories("go", "example.org/tool/v3", "3.4.0", "GHSA-aaaa-bbbb-cccc")
		files, inventory := shelf()
		inventory[1].Holds = []Hold{{Version: "v3.4.0", Reason: "the release script is not ported", Until: "2027-01-31"}}
		out, code := w.run(files, inventory, noon)
		check(t, "row", rowOf(out, "Tool"), "Tool Makefile:1 v3.4.0 v3.5.0 held\nGHSA-aaaa-bbbb-cccc medium summary of GHSA-aaaa-bbbb-cccc\nheld until 2027-01-31: the release script is not ported")
		if code != ExitCurrent {
			t.Errorf("exit: got %d, want %d\n%s", code, ExitCurrent, out)
		}
	})
}

// AC-20: a release counts seven days after its publication, to the second,
// and the comparison reads that from the source and not from the clock alone.
func TestAReleaseCountsSevenDaysAfterItsPublication(t *testing.T) {
	entries := []struct{ name, current, waiting, behind string }{
		{"Lib", "Lib portal.js:1 2.1.0 2.1.0 current", "2.2.0 was published on 2026-12-11 and counts from 2026-12-18", "Lib portal.js:1 2.1.0 2.2.0 behind"},
		{"Tool", "Tool Makefile:1 v3.4.0 v3.4.0 current", "v3.5.0 was published on 2026-12-11 and counts from 2026-12-18", "Tool Makefile:1 v3.4.0 v3.5.0 behind"},
		{"Go", "Go go.mod:3 1.27.5 1.27.5 current", "1.27.6 was published on 2026-12-11 and counts from 2026-12-18", "Go go.mod:3 1.27.5 1.27.6 behind"},
		{"example.org/mod", "example.org/mod go.mod:5 v1.2.0 v1.2.0 current", "v1.3.0 was published on 2026-12-11 and counts from 2026-12-18", "example.org/mod go.mod:5 v1.2.0 v1.3.0 behind"},
		{"example/action", "example/action flows/ci.yml:2 v7.0.1 v7.0.1 current", "v7.0.2 was published on 2026-12-11 and counts from 2026-12-18", "example/action flows/ci.yml:2 v7.0.1 v7.0.2 behind"},
	}
	w := newWorld(t)
	settled(w)
	newer(w)
	files, inventory := shelf()
	published, err := time.Parse(time.RFC3339, threeDays)
	if err != nil {
		t.Fatal(err)
	}

	for _, at := range []struct {
		name string
		now  time.Time
	}{{"three days after", noon}, {"one second before seven days", published.Add(Wait - time.Second)}} {
		out, code := w.run(files, inventory, at.now)
		for _, e := range entries {
			check(t, at.name+": row of "+e.name, rowOf(out, e.name), e.current+"\n"+e.waiting)
		}
		if code != ExitCurrent {
			t.Errorf("%s: exit %d, want %d\n%s", at.name, code, ExitCurrent, out)
		}
	}

	out, code := w.run(files, inventory, published.Add(Wait))
	for _, e := range entries {
		check(t, "seven days after: row of "+e.name, rowOf(out, e.name), e.behind)
	}
	if code != ExitBehind {
		t.Errorf("seven days after: exit %d, want %d\n%s", code, ExitBehind, out)
	}
}

// AC-21, FR-17 and FR-19: a release that fixes an advisory counts at once
// for every entry, and an advisory fails an entry the browser loads.
func TestAnAdvisoryFailsAtOnce(t *testing.T) {
	const advisory = "GHSA-aaaa-bbbb-cccc"
	const line = advisory + " medium summary of " + advisory
	cases := []struct {
		name  string
		setup func(w *world)
		row   string
		exit  int
	}{
		{"a release of three days fixes it", func(w *world) { w.advisories("npm", "lib", "2.2.0") },
			"Lib portal.js:1 2.1.0 2.2.0 behind\n" + line + "\n2.2.0 counts at once: it fixes an advisory that affects 2.1.0", ExitBehind},
		{"a release of three days fixes one of two", func(w *world) {
			w.advisories("npm", "lib", "2.1.0", advisory, "GHSA-dddd-eeee-ffff")
			w.advisories("npm", "lib", "2.2.0", "GHSA-dddd-eeee-ffff")
		}, "Lib portal.js:1 2.1.0 2.2.0 behind\n" + line + "\nGHSA-dddd-eeee-ffff medium summary of GHSA-dddd-eeee-ffff\n2.2.0 counts at once: it fixes an advisory that affects 2.1.0", ExitBehind},
		{"the release of three days is affected too", func(w *world) { w.advisories("npm", "lib", "2.2.0", advisory) },
			"Lib portal.js:1 2.1.0 2.1.0 current\n" + line + "\n2.2.0 was published on 2026-12-11 and counts from 2026-12-18", ExitBehind},
		{"no release fixes it", func(w *world) {
			w.npm("lib", "2.1.0", map[string]string{"2.0.0": "2026-09-01", "2.1.0": "2026-11-01"})
		}, "Lib portal.js:1 2.1.0 2.1.0 current\n" + line, ExitBehind},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := newWorld(t)
			settled(w)
			w.npm("lib", "2.2.0", map[string]string{"2.1.0": "2026-11-01", "2.2.0": threeDays})
			w.advisories("npm", "lib", "2.1.0", advisory)
			c.setup(w)
			files, inventory := shelf()
			out, code := w.run(files, inventory, noon)
			check(t, "row", rowOf(out, "Lib"), c.row)
			if code != c.exit {
				t.Errorf("exit: got %d, want %d\n%s", code, c.exit, out)
			}
		})
	}

	t.Run("a report of malware", func(t *testing.T) {
		w := newWorld(t)
		settled(w)
		w.malware("npm", "lib", "2.1.0", "GHSA-mmmm-mmmm-mmmm")
		files, inventory := shelf()
		out, code := w.run(files, inventory, noon)
		check(t, "row", rowOf(out, "Lib"), "Lib portal.js:1 2.1.0 2.1.0 current\nGHSA-mmmm-mmmm-mmmm medium summary of GHSA-mmmm-mmmm-mmmm")
		if code != ExitBehind {
			t.Errorf("exit: got %d, want %d\n%s", code, ExitBehind, out)
		}
	})

	// The browser does not load the other entries: an advisory is named and
	// fails nothing until a release fixes it, and that release counts at once.
	others := []struct {
		name, entry string
		setup       func(w *world)
		row         string
		exit        int
	}{
		{"a tool, fixed by a release of three days", "Tool", func(w *world) {
			w.advisories("go", "example.org/tool/v3", "3.4.0", advisory)
			w.advisories("go", "example.org/tool/v3", "3.5.0")
		}, "Tool Makefile:1 v3.4.0 v3.5.0 behind\n" + line + "\nv3.5.0 counts at once: it fixes an advisory that affects v3.4.0", ExitBehind},
		{"Go, fixed by a release of three days", "Go", func(w *world) {
			w.goAdvisories("1.27.5", "GO-2026-0001")
			w.goAdvisories("1.27.6")
		}, "Go go.mod:3 1.27.5 1.27.6 behind\nGO-2026-0001 summary of GO-2026-0001\n1.27.6 counts at once: it fixes an advisory that affects 1.27.5", ExitBehind},
		{"a module, fixed by a release of three days", "example.org/mod", func(w *world) {
			w.advisories("go", "example.org/mod", "1.2.0", advisory)
			w.advisories("go", "example.org/mod", "1.3.0")
		}, "example.org/mod go.mod:5 v1.2.0 v1.3.0 behind\n" + line + "\nv1.3.0 counts at once: it fixes an advisory that affects v1.2.0", ExitBehind},
		{"an action, fixed by a release of three days", "example/action", func(w *world) {
			w.advisories("actions", "example/action", "7.0.1", advisory)
			w.advisories("actions", "example/action", "7.0.2")
		}, "example/action flows/ci.yml:2 v7.0.1 v7.0.2 behind\n" + line + "\nv7.0.2 counts at once: it fixes an advisory that affects v7.0.1", ExitBehind},
		{"an advisory a repository published and GitHub has not reviewed", "Tool", func(w *world) {
			w.published("example/tool", repositoryAdvisory("go", ">= 3.0.0, <= 3.4.0"))
		}, "Tool Makefile:1 v3.4.0 v3.5.0 behind\nGHSA-rrrr-rrrr-rrrr medium summary of GHSA-rrrr-rrrr-rrrr\nv3.5.0 counts at once: it fixes an advisory that affects v3.4.0", ExitBehind},
		{"an advisory a repository published and GitHub reviewed under the package asked for", "Tool", func(w *world) {
			w.published("example/tool", repositoryAdvisory("go", "3+"))
			w.text("/github/advisories/GHSA-rrrr-rrrr-rrrr", reviewedAs("example.org/tool/v3", ">= 3.0.0, < 3.4.0"))
		}, "Tool Makefile:1 v3.4.0 v3.4.0 current\nv3.5.0 was published on 2026-12-11 and counts from 2026-12-18", ExitCurrent},
		{"an advisory GitHub reviewed under the module without its major version", "Tool", func(w *world) {
			w.published("example/tool", repositoryAdvisory("go", "3+"))
			w.text("/github/advisories/GHSA-rrrr-rrrr-rrrr", reviewedAs("example.org/tool", "<= 3.4.0"))
		}, "Tool Makefile:1 v3.4.0 v3.5.0 behind\nGHSA-rrrr-rrrr-rrrr medium summary of GHSA-rrrr-rrrr-rrrr\nv3.5.0 counts at once: it fixes an advisory that affects v3.4.0", ExitBehind},
		{"an advisory GitHub reviewed under another name for older versions", "Tool", func(w *world) {
			w.published("example/tool", repositoryAdvisory("go", "3+"))
			w.text("/github/advisories/GHSA-rrrr-rrrr-rrrr", reviewedAs("example.org/tool", "< 3.0.0"))
		}, "Tool Makefile:1 v3.4.0 v3.4.0 current\nv3.5.0 was published on 2026-12-11 and counts from 2026-12-18", ExitCurrent},
		{"a range a repository writes that cannot be read counts as every version", "Tool", func(w *world) {
			w.published("example/tool", repositoryAdvisory("go", "97db97df8763931bbe0760d28b54dbfc539927c1"))
		}, "Tool Makefile:1 v3.4.0 v3.4.0 current\nGHSA-rrrr-rrrr-rrrr medium summary of GHSA-rrrr-rrrr-rrrr\nv3.5.0 was published on 2026-12-11 and counts from 2026-12-18", ExitCurrent},
		{"an advisory a repository published about another ecosystem", "Tool", func(w *world) {
			w.published("example/tool", repositoryAdvisory("shell", "<= 3.4.0"))
		}, "Tool Makefile:1 v3.4.0 v3.4.0 current\nv3.5.0 was published on 2026-12-11 and counts from 2026-12-18", ExitCurrent},
		{"an advisory the repository of a library the browser loads published", "Lib", func(w *world) {
			w.published("example/lib", repositoryAdvisory("npm", "<= 2.1.0"))
		}, "Lib portal.js:1 2.1.0 2.2.0 behind\nGHSA-rrrr-rrrr-rrrr medium summary of GHSA-rrrr-rrrr-rrrr\n2.2.0 counts at once: it fixes an advisory that affects 2.1.0", ExitBehind},
		{"a tool that no release fixes yet", "Tool", func(w *world) {
			w.advisories("go", "example.org/tool/v3", "3.4.0", advisory)
			w.advisories("go", "example.org/tool/v3", "3.5.0", advisory)
		}, "Tool Makefile:1 v3.4.0 v3.4.0 current\n" + line + "\nv3.5.0 was published on 2026-12-11 and counts from 2026-12-18", ExitCurrent},
	}
	for _, c := range others {
		t.Run(c.name, func(t *testing.T) {
			w := newWorld(t)
			settled(w)
			newer(w)
			c.setup(w)
			files, inventory := shelf()
			out, code := w.run(files, inventory, noon)
			check(t, "row", rowOf(out, c.entry), c.row)
			if code != c.exit {
				t.Errorf("exit: got %d, want %d\n%s", code, c.exit, out)
			}
		})
	}

	t.Run("the advisories cannot be read", func(t *testing.T) {
		for _, c := range []struct{ entry, uri string }{
			{"Lib", advisoriesURI("npm", "reviewed", "lib", "2.1.0")},
			{"Tool", advisoriesURI("go", "malware", "example.org/tool/v3", "3.4.0")},
			{"Go", osvQuery("toolchain", "1.27.5")},
			{"example/action", repositoryURI("example/action")},
		} {
			w := newWorld(t)
			settled(w)
			w.say(c.uri, reply{status: http.StatusBadGateway})
			files, inventory := shelf()
			out, code := w.run(files, inventory, noon)
			first, notes, _ := strings.Cut(rowOf(out, c.entry), "\n")
			if !strings.HasSuffix(first, " no answer") || !strings.HasPrefix(notes, "the advisories of this version are not known: ") {
				t.Errorf("%s: row %q, notes %q", c.entry, first, notes)
			}
			if code != ExitIncomplete {
				t.Errorf("%s: exit %d, want %d", c.entry, code, ExitIncomplete)
			}
		}
	})

	t.Run("a repository and each of its advisories are asked once", func(t *testing.T) {
		w := newWorld(t)
		settled(w)
		newer(w)
		// The advisory affects the written version and the waiting one, so both ask.
		w.published("example/tool", repositoryAdvisory("go", ">= 3.0.0"))
		w.requests()
		files, inventory := shelf()
		w.run(files, inventory, noon)
		counted := map[string]int{}
		for _, uri := range w.requests() {
			counted[uri]++
		}
		if n := counted[repositoryURI("example/tool")]; n != 1 {
			t.Errorf("the repository was asked %d times", n)
		}
		if n := counted["/github/advisories/GHSA-rrrr-rrrr-rrrr"]; n != 1 {
			t.Errorf("the review of the advisory was asked %d times", n)
		}
	})

	t.Run("GitHub does not say whether it reviewed an advisory of a repository", func(t *testing.T) {
		w := newWorld(t)
		settled(w)
		w.published("example/tool", repositoryAdvisory("go", "<= 3.4.0"))
		w.say("/github/advisories/GHSA-rrrr-rrrr-rrrr", reply{status: http.StatusBadGateway})
		files, inventory := shelf()
		out, code := w.run(files, inventory, noon)
		if row := rowOf(out, "Tool"); !strings.HasPrefix(row, "Tool Makefile:1 v3.4.0 v3.4.0 no answer\nthe advisories of this version are not known: ") {
			t.Errorf("row: %q", row)
		}
		if code != ExitIncomplete {
			t.Errorf("exit: got %d, want %d", code, ExitIncomplete)
		}
	})

	t.Run("every entry is looked up where its advisories are published", func(t *testing.T) {
		w := newWorld(t)
		settled(w)
		files, inventory := shelf()
		w.run(files, inventory, noon)
		var asked []string
		for _, uri := range w.requests() {
			if strings.Contains(uri, "advisories") || strings.HasPrefix(uri, "/osv/") {
				asked = append(asked, uri)
			}
		}
		want := []string{
			advisoriesURI("npm", "reviewed", "lib", "2.1.0"), advisoriesURI("npm", "malware", "lib", "2.1.0"), repositoryURI("example/lib"),
			advisoriesURI("go", "reviewed", "example.org/tool/v3", "3.4.0"), advisoriesURI("go", "malware", "example.org/tool/v3", "3.4.0"), repositoryURI("example/tool"),
			osvQuery("stdlib", "1.27.5"), osvQuery("toolchain", "1.27.5"),
			advisoriesURI("go", "reviewed", "example.org/mod", "1.2.0"), advisoriesURI("go", "malware", "example.org/mod", "1.2.0"),
			advisoriesURI("actions", "reviewed", "example/action", "7.0.1"), advisoriesURI("actions", "malware", "example/action", "7.0.1"), repositoryURI("example/action"),
		}
		if !slices.Equal(asked, want) {
			t.Errorf("advisories asked:\n  got  %q\n  want %q", asked, want)
		}
	})
}

// Each entry names where its maintainers publish advisories, and under which
// ecosystem the databases file it.
func TestTheRepositoryThatPublishesTheAdvisoriesOfAnEntry(t *testing.T) {
	cases := []struct {
		entry           Entry
		repo, ecosystem string
	}{
		{Entry{Kind: NPM, Package: "mermaid", Repository: "mermaid-js/mermaid"}, "mermaid-js/mermaid", "npm"},
		{Entry{Kind: GitHubRelease, Package: "goreleaser/goreleaser", Module: "github.com/goreleaser/goreleaser"}, "goreleaser/goreleaser", "go"},
		{Entry{Kind: GitHubRelease, Package: "actions/checkout"}, "actions/checkout", "actions"},
		{Entry{Kind: GoModule, Package: "github.com/yuin/goldmark/v2"}, "yuin/goldmark", "go"},
		{Entry{Kind: GoModule, Package: "golang.org/x/mod"}, "", "go"},
		{Entry{Kind: GoToolchain}, "", "Go"},
	}
	for _, c := range cases {
		if repo, ecosystem := repositoryOf(c.entry); repo != c.repo || ecosystem != c.ecosystem {
			t.Errorf("%+v: got %q %q, want %q %q", c.entry, repo, ecosystem, c.repo, c.ecosystem)
		}
	}
}

// A tool is known in the advisory database by the module it is built from,
// whose path ends in its major version from 2 on.
func TestTheModuleOfAToolFollowsItsMajorVersion(t *testing.T) {
	for version, want := range map[string]string{
		"0.9.1":  "example.org/tool",
		"1.57.2": "example.org/tool",
		"2.15.0": "example.org/tool/v2",
		"12.0.0": "example.org/tool/v12",
	} {
		if got := withMajor("example.org/tool", version); got != want {
			t.Errorf("%s: got %s, want %s", version, got, want)
		}
	}
}

func TestAWrittenVersionTheSourceDoesNotKnow(t *testing.T) {
	cases := []struct {
		name  string
		setup func(w *world, files map[string]string)
		entry string
		row   string
		exit  int
	}{
		{"a version that was never released", func(w *world, files map[string]string) {
			files["Makefile"] = "TOOL_VERSION ?= v3.9.0\n"
			w.advisories("go", "example.org/tool/v3", "3.9.0")
		},
			"Tool", "Tool Makefile:1 v3.9.0 v3.4.0 no answer\nthe source does not list v3.9.0 among its stable releases up to v3.4.0", ExitIncomplete},
		{"a prerelease", func(w *world, files map[string]string) {
			files["portal.js"] = "import lib from 'https://cdn.example/npm/lib@3.0.0-beta.1/lib.mjs';\n"
			w.advisories("npm", "lib", "3.0.0-beta.1")
		}, "Lib", "Lib portal.js:1 3.0.0-beta.1 2.1.0 behind\n3.0.0-beta.1 is not a stable version", ExitBehind},
		{"a commit of a module instead of a release", func(w *world, files map[string]string) {
			files["go.mod"] = "module example.org/shelf\n\ngo 1.27.5\n\nrequire example.org/mod v1.2.1-0.20261201000000-0123456789ab\n"
			w.advisories("go", "example.org/mod", "1.2.1-0.20261201000000-0123456789ab")
		}, "example.org/mod", "example.org/mod go.mod:5 v1.2.1-0.20261201000000-0123456789ab v1.2.0 behind\nv1.2.1-0.20261201000000-0123456789ab is not a stable version", ExitBehind},
		{"a release that is still waiting", func(w *world, files map[string]string) {
			newer(w)
			files["Makefile"] = "TOOL_VERSION ?= v3.5.0\n"
			files["portal.js"] = "import lib from 'https://cdn.example/npm/lib@2.2.0/lib.mjs';\n"
			files["go.mod"] = "module example.org/shelf\n\ngo 1.27.6\n\nrequire example.org/mod v1.3.0\n"
			files["flows/ci.yml"] = "steps:\n  - uses: example/action@" + sha2 + " # v7.0.2\n"
			w.commit("example/action", "v7.0.2", sha2)
		}, "Tool", "Tool Makefile:1 v3.5.0 v3.5.0 current", ExitCurrent},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := newWorld(t)
			settled(w)
			files, inventory := shelf()
			c.setup(w, files)
			out, code := w.run(files, inventory, noon)
			check(t, "row", rowOf(out, c.entry), c.row)
			if code != c.exit {
				t.Errorf("exit: got %d, want %d\n%s", code, c.exit, out)
			}
		})
	}
}

func TestTheCommitOfAnActionIsTheOneOfItsVersion(t *testing.T) {
	files, inventory := shelf()
	t.Run("the comment names another version than the hash", func(t *testing.T) {
		w := newWorld(t)
		settled(w)
		w.commit("example/action", "v7.0.1", sha2)
		out, code := w.run(files, inventory, noon)
		check(t, "row", rowOf(out, "example/action"),
			"example/action flows/ci.yml:2 v7.0.1 v7.0.1 current\nflows/ci.yml:2 names the commit 3d3c42e5aac5, and v7.0.1 is the commit d8cbb8045d7f")
		if code != ExitBehind {
			t.Errorf("exit: got %d, want %d", code, ExitBehind)
		}
	})
	t.Run("the tag does not exist", func(t *testing.T) {
		w := newWorld(t)
		settled(w)
		w.say("/github/repos/example/action/commits/v7.0.1", reply{status: http.StatusUnprocessableEntity, body: `{"message":"No commit found for SHA: v7.0.1"}`})
		out, code := w.run(files, inventory, noon)
		if row := rowOf(out, "example/action"); !strings.HasPrefix(row, "example/action flows/ci.yml:2 v7.0.1 v7.0.1 no answer\nthe commit of v7.0.1 is not known: ") {
			t.Errorf("row: %q", row)
		}
		if code != ExitIncomplete {
			t.Errorf("exit: got %d, want %d", code, ExitIncomplete)
		}
	})
	t.Run("the answer is no commit", func(t *testing.T) {
		w := newWorld(t)
		settled(w)
		w.text("/github/repos/example/action/commits/v7.0.1", `{"sha":"`+sha1+`"}`)
		_, code := w.run(files, inventory, noon)
		if code != ExitIncomplete {
			t.Errorf("exit: got %d, want %d", code, ExitIncomplete)
		}
	})
}

func TestRunRefusesAnInventoryItCannotRead(t *testing.T) {
	w := newWorld(t)
	settled(w)
	files, inventory := shelf()
	delete(files, "Makefile")
	out, code := w.run(files, inventory, noon)
	if code != ExitIncomplete || !strings.Contains(out, "the inventory could not be read\n  Makefile: the version of Tool is written here") {
		t.Errorf("exit %d\n%s", code, out)
	}
	if asked := w.requests(); len(asked) != 0 {
		t.Errorf("a source was asked before the inventory was read: %q", asked)
	}
}

// AC-04: the answers of npm, as recorded on 2026-12-14, name the version
// under the latest tag and not the highest number they list.
func TestRecordedAnswersNameTheLatestStableVersion(t *testing.T) {
	cases := []struct{ pkg, want, trap string }{
		{"mermaid", "12.4.1", `"13.0.0-beta.6"`},
		{"prismjs", "1.30.0", `"2.0.0-alpha.1"`},
		{"docsify", "5.1.0", `"5.0.0-rc.4"`},
		{"docsify", "5.1.0", `"next": "4.9.4"`},
	}
	for _, c := range cases {
		recorded, err := os.ReadFile("testdata/npm/" + c.pkg + ".json")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(recorded), c.trap) {
			t.Fatalf("%s: the recorded answer lost %s, the version this test must not pick", c.pkg, c.trap)
		}
		w := newWorld(t)
		w.text("/npm/"+c.pkg, string(recorded))
		answer, err := w.sources("").Releases(context.Background(), Entry{Name: c.pkg, Kind: NPM, Package: c.pkg}, noon.Add(-Wait))
		if err != nil {
			t.Fatalf("%s: %v", c.pkg, err)
		}
		if answer.Latest != c.want || answer.Releases[0].Version != c.want {
			t.Errorf("%s: latest %s, newest release %s, want %s", c.pkg, answer.Latest, answer.Releases[0].Version, c.want)
		}
		for _, r := range answer.Releases {
			if !isStable(r.Version) || compare(r.Version, c.want) > 0 {
				t.Errorf("%s: %s is listed as a stable release up to %s", c.pkg, r.Version, c.want)
			}
		}
		row := decide(Listed{Entry: Entry{Name: c.pkg}, Written: []Written{{Version: "0.0.1"}}}, answer, nil, "", noon)
		if row.Counts != c.want || row.State != Behind {
			t.Errorf("%s: counts %s and reads %s, want %s and behind", c.pkg, row.Counts, row.State, c.want)
		}
	}
}
