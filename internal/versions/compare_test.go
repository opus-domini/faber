package versions

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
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
		{Name: "Lib", Kind: NPM, Package: "lib", Browser: true, Places: []Place{{File: "portal.js", Before: "/npm/lib@"}}},
		{Name: "Tool", Kind: GitHubRelease, Package: "example/tool", Places: []Place{{File: "Makefile", Before: "TOOL_VERSION ?= "}}},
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
	w.advisories("lib", "2.1.0")
	w.github("example/tool", "v3.4.0", released{tag: "v3.4.0", on: "2026-11-01"}, released{tag: "v3.3.0", on: "2026-10-01"})
	w.golang([]string{"1.27.5", "1.26.12"}, map[string]string{"1.27.5": "2026-12-04", "1.27.4": "2026-11-05", "1.26.12": "2026-12-04"})
	w.module("example.org/mod", map[string]string{"v1.1.0": "2026-08-01", "v1.2.0": "2026-11-01"}, "")
	w.github("example/action", "v7.0.1", released{tag: "v7.0.1", on: "2026-11-01"}, released{tag: "v7.0.0", on: "2026-10-01"})
	w.commit("example/action", "v7.0.1", sha1)
}

// threeDays is the moment a release of these tests is published: three days
// before noon.
const threeDays = "2026-12-11T12:00:00Z"

// newer publishes, three days before noon, one release above each written
// version of the shelf.
func newer(w *world) {
	w.npm("lib", "2.2.0", map[string]string{"2.1.0": "2026-11-01", "2.2.0": threeDays})
	w.advisories("lib", "2.1.0")
	w.github("example/tool", "v3.5.0", released{tag: "v3.5.0", on: threeDays}, released{tag: "v3.4.0", on: "2026-11-01"})
	w.golang([]string{"1.27.6", "1.26.13"}, map[string]string{"1.27.6": threeDays, "1.27.5": "2026-12-04", "1.26.13": threeDays})
	w.module("example.org/mod", map[string]string{"v1.2.0": "2026-11-01", "v1.3.0": threeDays}, "")
	w.github("example/action", "v7.0.2", released{tag: "v7.0.2", on: threeDays}, released{tag: "v7.0.1", on: "2026-11-01"})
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
			w.advisories("lib", "2.1.0", c.advisories...)
			files, inventory := shelf()
			inventory[0].Holds = []Hold{c.hold}
			out, code := w.run(files, inventory, c.now)
			check(t, "row", rowOf(out, "Lib"), c.row)
			if code != c.exit {
				t.Errorf("exit: got %d, want %d\n%s", code, c.exit, out)
			}
		})
	}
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

// AC-21 and FR-17: an advisory fails the entry it affects, and a release
// that fixes it counts at once.
func TestAnAdvisoryFailsAtOnce(t *testing.T) {
	const advisory = "GHSA-aaaa-bbbb-cccc"
	const line = advisory + " medium summary of " + advisory
	cases := []struct {
		name  string
		setup func(w *world)
		row   string
		exit  int
	}{
		{"a release of three days fixes it", func(w *world) { w.advisories("lib", "2.2.0") },
			"Lib portal.js:1 2.1.0 2.2.0 behind\n" + line + "\n2.2.0 counts at once: it fixes an advisory that affects 2.1.0", ExitBehind},
		{"a release of three days fixes one of two", func(w *world) {
			w.advisories("lib", "2.1.0", advisory, "GHSA-dddd-eeee-ffff")
			w.advisories("lib", "2.2.0", "GHSA-dddd-eeee-ffff")
		}, "Lib portal.js:1 2.1.0 2.2.0 behind\n" + line + "\nGHSA-dddd-eeee-ffff medium summary of GHSA-dddd-eeee-ffff\n2.2.0 counts at once: it fixes an advisory that affects 2.1.0", ExitBehind},
		{"the release of three days is affected too", func(w *world) { w.advisories("lib", "2.2.0", advisory) },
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
			w.advisories("lib", "2.1.0", advisory)
			c.setup(w)
			files, inventory := shelf()
			out, code := w.run(files, inventory, noon)
			check(t, "row", rowOf(out, "Lib"), c.row)
			if code != c.exit {
				t.Errorf("exit: got %d, want %d\n%s", code, c.exit, out)
			}
		})
	}

	t.Run("the advisories cannot be read", func(t *testing.T) {
		w := newWorld(t)
		settled(w)
		w.say(advisoriesURI("lib", "2.1.0"), reply{status: http.StatusBadGateway})
		files, inventory := shelf()
		out, code := w.run(files, inventory, noon)
		row := rowOf(out, "Lib")
		if !strings.HasPrefix(row, "Lib portal.js:1 2.1.0 2.1.0 no answer\nthe advisories of this version are not known: ") {
			t.Errorf("row: %q", row)
		}
		if code != ExitIncomplete {
			t.Errorf("exit: got %d, want %d", code, ExitIncomplete)
		}
	})

	t.Run("only what a browser loads is looked up", func(t *testing.T) {
		w := newWorld(t)
		settled(w)
		files, inventory := shelf()
		w.run(files, inventory, noon)
		var asked []string
		for _, uri := range w.requests() {
			if strings.Contains(uri, "/advisories") {
				asked = append(asked, uri)
			}
		}
		if len(asked) != 1 || asked[0] != advisoriesURI("lib", "2.1.0") {
			t.Errorf("advisories asked: %q", asked)
		}
	})
}

func TestAWrittenVersionTheSourceDoesNotKnow(t *testing.T) {
	cases := []struct {
		name  string
		setup func(w *world, files map[string]string)
		entry string
		row   string
		exit  int
	}{
		{"a version that was never released", func(_ *world, files map[string]string) { files["Makefile"] = "TOOL_VERSION ?= v3.9.0\n" },
			"Tool", "Tool Makefile:1 v3.9.0 v3.4.0 no answer\nthe source does not list v3.9.0 among its stable releases up to v3.4.0", ExitIncomplete},
		{"a prerelease", func(w *world, files map[string]string) {
			files["portal.js"] = "import lib from 'https://cdn.example/npm/lib@3.0.0-beta.1/lib.mjs';\n"
			w.advisories("lib", "3.0.0-beta.1")
		}, "Lib", "Lib portal.js:1 3.0.0-beta.1 2.1.0 behind\n3.0.0-beta.1 is not a stable version", ExitBehind},
		{"a commit of a module instead of a release", func(_ *world, files map[string]string) {
			files["go.mod"] = "module example.org/shelf\n\ngo 1.27.5\n\nrequire example.org/mod v1.2.1-0.20261201000000-0123456789ab\n"
		}, "example.org/mod", "example.org/mod go.mod:5 v1.2.1-0.20261201000000-0123456789ab v1.2.0 behind\nv1.2.1-0.20261201000000-0123456789ab is not a stable version", ExitBehind},
		{"a release that is still waiting", func(w *world, files map[string]string) {
			newer(w)
			files["Makefile"] = "TOOL_VERSION ?= v3.5.0\n"
			files["portal.js"] = "import lib from 'https://cdn.example/npm/lib@2.2.0/lib.mjs';\n"
			files["go.mod"] = "module example.org/shelf\n\ngo 1.27.6\n\nrequire example.org/mod v1.3.0\n"
			files["flows/ci.yml"] = "steps:\n  - uses: example/action@" + sha2 + " # v7.0.2\n"
			w.advisories("lib", "2.2.0")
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
