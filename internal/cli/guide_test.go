package cli

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/spec"
)

// Read example Markdown as data. Never execute commands taken from a guide.
func guideRecord(t *testing.T, page, start string) string {
	t.Helper()
	data, err := os.ReadFile("../../docs/" + page + ".md")
	if err != nil {
		t.Fatal(err)
	}
	_, block, ok := strings.Cut(string(data), "```markdown\n"+start)
	if !ok {
		t.Fatalf("missing %q example in %s", start, page)
	}
	body, _, ok := strings.Cut(block, "\n```")
	if !ok {
		t.Fatalf("unterminated example in %s", page)
	}
	return start + body + "\n"
}

var (
	exampleDate    = regexp.MustCompile(`(EVAL-[0-9]+  |(?:Reviewed|Recorded)\*\* )[0-9]{4}-[0-9]{2}-[0-9]{2}(  | on )[0-9a-f]{7}`)
	exampleDay     = regexp.MustCompile(`(approved (?:by|it) .*?on )[0-9]{4}-[0-9]{2}-[0-9]{2}`)
	exampleCommit  = regexp.MustCompile(`(  Project  )[0-9a-f]{7}`)
	exampleDigest  = regexp.MustCompile(`sha256:[0-9a-f]+…?`)
	exampleProject = regexp.MustCompile(`/home/you/[a-z-]+`)
	exampleVersion = regexp.MustCompile(`\(faber [^,]+,`)
	exampleHarness = regexp.MustCompile(`(?m)^Harness( and portal)? \S+`)
)

// comparable removes what differs between a page and a run for reasons other than format:
// the digest, the date and commit of a review, the project path and the version.
func comparable(text, project string) []string {
	text = strings.ReplaceAll(text, project, "<project>")
	text = exampleProject.ReplaceAllString(text, "<project>")
	text = exampleDate.ReplaceAllString(text, "${1}<date>${2}<commit>")
	text = exampleDay.ReplaceAllString(text, "${1}<date>")
	text = exampleCommit.ReplaceAllString(text, "${1}<commit>")
	text = exampleDigest.ReplaceAllString(text, "sha256:<digest>")
	text = exampleVersion.ReplaceAllString(text, "(faber <version>,")
	text = exampleHarness.ReplaceAllString(text, "Harness$1 <version>")
	return strings.Split(strings.TrimRight(text, "\n"), "\n")
}

// documented returns the output a page shows inside a code block. A marker that starts with
// "$ " is the command line, and the output is what follows it. Any other marker is the first
// line of the output. The output ends at a blank line, at the next command or with the block.
func documented(t *testing.T, repo, page, marker string, nth int) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repo, page))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(data), "\n")
	fenced := false
	for i, line := range lines {
		if strings.HasPrefix(line, "```") {
			fenced = !fenced
			continue
		}
		if !fenced || line != marker {
			continue
		}
		if nth--; nth > 0 {
			continue
		}
		if strings.HasPrefix(marker, "$ ") {
			i++
		}
		var output []string
		for _, next := range lines[i:] {
			if next == "" || strings.HasPrefix(next, "```") || strings.HasPrefix(next, "$ ") {
				break
			}
			output = append(output, next)
		}
		return strings.Join(output, "\n")
	}
	t.Fatalf("%s shows no output for %q", page, marker)
	return ""
}

// example names one output shown on a page. An excerpt shows only some lines of the output.
type example struct {
	page, marker string
	nth          int
	excerpt      bool
}

// lab is the directory a documented session runs in, and the repository whose pages show it.
type lab struct{ repo, project string }

// shows fails when a page shows output that the command does not print. Every documented
// line must appear in the output, in order. A page that shows the whole output must show
// all of it.
// input returns the JSON that a page gives a command on stdin.
func input(t *testing.T, repo, page, command string) string {
	t.Helper()
	_, call, found := strings.Cut(readFile(t, filepath.Join(repo, page)), "\n"+command)
	_, body, start := strings.Cut(call, "<<'JSON'\n")
	body, _, end := strings.Cut(body, "\nJSON\n")
	if !found || !start || !end {
		t.Fatalf("%s gives no JSON to %s", page, command)
	}
	return body
}

func (l lab) shows(t *testing.T, got string, examples ...example) {
	t.Helper()
	printed := comparable(got, l.project)
	for _, e := range examples {
		shown := comparable(documented(t, l.repo, e.page, e.marker, max(e.nth, 1)), l.project)
		rest := printed
		for _, line := range shown {
			at := -1
			for i := range rest {
				if rest[i] == line {
					at = i
					break
				}
			}
			if at < 0 {
				t.Fatalf("%s shows %q under %q, which the command does not print:\n%s", e.page, line, e.marker, got)
			}
			rest = rest[at+1:]
		}
		if !e.excerpt && len(shown) != len(printed) {
			t.Fatalf("%s shows %d of %d lines under %q:\n%s", e.page, len(shown), len(printed), e.marker, got)
		}
	}
}

func TestDocumentedWorkflow(t *testing.T) {
	requirements := guideRecord(t, "guides/first-feature", "## 1.")
	plan := guideRecord(t, "guides/plan-a-feature", "## 1.")
	shown := guideRecord(t, "guides/record-evidence", "### EV-001")
	blocked := guideRecord(t, "workflow/review", "### EVAL-001")

	repo, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	project, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(project)
	pages := lab{repo: repo, project: project}
	const (
		slug   = "expire-stale-reservations"
		readme = "README.md"
		start  = "docs/getting-started/quickstart.md"
		record = "docs/guides/record-evidence.md"
		review = "docs/workflow/review.md"
	)
	pages.shows(t, cliResult(t, 0, "init", "--lang", "en"),
		example{page: readme, marker: "$ faber init"},
		example{page: start, marker: "Faber init · /home/you/faber-lab"},
		example{page: "docs/getting-started/adoption.md", marker: "Faber init · /home/you/service"})
	pages.shows(t, cliResult(t, 0, "check"),
		example{page: "docs/reference/checks.md", marker: "$ faber check"})
	putFile(t, "coverage.out", "local")
	pages.shows(t, cliResult(t, 1, "check"),
		example{page: "docs/reference/cli.md", marker: "Faber check · /home/you/faber-lab"})
	if err := os.Remove("coverage.out"); err != nil {
		t.Fatal(err)
	}
	// The pages date the example. Every other command takes the ID from here.
	created := cliResult(t, 0, "spec", "new", slug, "--compact", "--date", "2026-12-13")
	pages.shows(t, created,
		example{page: readme, marker: "$ faber spec new " + slug + " --compact"},
		example{page: start, marker: "2026-12/13-" + slug})
	id := strings.TrimSpace(created)
	dir := "specs/" + id + "/"
	pages.shows(t, cliResult(t, 1, "requirements", "check", slug),
		example{page: readme, marker: "$ faber requirements check " + slug},
		example{page: start, marker: "Faber requirements check · " + id})
	header, _, _ := strings.Cut(cliResult(t, 0, "requirements", "show", id), "## 1.")
	requirements = header + requirements
	putFile(t, dir+"requirements.md", strings.Replace(requirements, "AC-02 (", "AC-01 (", 1))
	if got := cliResult(t, 1, "requirements", "check", id); !strings.Contains(got, "duplicate") {
		t.Fatal(got)
	}
	cliResult(t, 0, "check")
	putFile(t, dir+"requirements.md", requirements)
	pages.shows(t, cliResult(t, 0, "requirements", "check", id),
		example{page: "docs/guides/first-feature.md", marker: "Faber requirements check · " + id})

	approveAsShown(t, pages, "docs/guides/first-feature.md", id, "requirements")
	cliResult(t, 0, "plan", "new", id)
	header, tasks, _ := strings.Cut(cliResult(t, 0, "plan", "show", id), "## 1.")
	if !strings.Contains(tasks, "M01.VAL02 (AC-02)") {
		t.Fatal(tasks)
	}
	plan = header + plan
	putFile(t, dir+"plan.md", strings.Replace(plan, "(AC-02)", "(AC-03)", 1))
	if got := cliResult(t, 1, "plan", "check", id); !strings.Contains(got, "unknown_ac") {
		t.Fatal(got)
	}
	putFile(t, dir+"plan.md", plan)
	pages.shows(t, cliResult(t, 0, "plan", "check", id),
		example{page: "docs/guides/plan-a-feature.md", marker: "Faber plan check · " + id})
	approveAsShown(t, pages, "docs/guides/plan-a-feature.md", id, "plan")
	cliResult(t, 0, "execution", "new", id)
	execution := cliResult(t, 0, "execution", "show", id)
	const executionRow = "  execution.md     recognized  sha256:8b79d8f9…  0 of 7"
	pages.shows(t, cliResult(t, 0, "status", id), example{page: record, marker: executionRow, excerpt: true})
	pages.shows(t, callEdit(t, 0, input(t, pages.repo, record, "faber execution record "+slug), "execution", "record", id, "--expect", digest(execution), "--input", "-"),
		example{page: record, marker: "Faber execution record · " + id})
	recorded := cliResult(t, 0, "execution", "show", id)
	entry := regexp.MustCompile(`(Recorded\*\*) \S+`).ReplaceAllString(recorded, "$1 2026-12-13")
	if !strings.HasSuffix(entry, shown) {
		t.Fatal(entry)
	}
	_, reopening, _ := strings.Cut(readFile(t, filepath.Join(pages.repo, record)), "```json\n")
	reopening, _, _ = strings.Cut(reopening, "\n```")
	callEdit(t, 0, reopening, "execution", "record", id, "--expect", digest(recorded), "--input", "-", "--dry-run")
	status := cliResult(t, 0, "status", id)
	if strings.Contains(status, "M01.VAL01") {
		t.Fatal(status)
	}
	pages.shows(t, status,
		example{page: readme, marker: "$ faber status " + slug},
		example{page: record, marker: "Faber status · " + id},
		example{page: "docs/README.md", marker: "$ faber status " + slug, excerpt: true})

	// The guide switches to an illustrative service review after the lab.
	gitRun(t, "init", "-q")
	commitAll(t)
	cliResult(t, 0, "review", "new", id)
	evaluation := func(input string) string {
		t.Helper()
		var state sessionReport
		if err := json.Unmarshal([]byte(cliResult(t, 0, "status", id, "--summary", "--json")), &state); err != nil {
			t.Fatal(err)
		}
		return callEdit(t, 0, input, "review", "record", id, "--expect", state.Records[spec.Review].Digest, "--read", state.Project, "--input", "-")
	}
	pages.shows(t, evaluation(input(t, pages.repo, review, "faber review record "+slug)), example{page: review, marker: "Faber review record · " + id})
	if got := comparable(cliResult(t, 0, "review", "show", id), project); !strings.HasSuffix(strings.Join(got, "\n"), strings.Join(comparable(blocked, project), "\n")) {
		t.Fatal(strings.Join(got, "\n"))
	}
	pages.shows(t, cliResult(t, 0, "review", "check", id), example{page: review, marker: "Faber review check · " + id})
	_, repaired, _ := strings.Cut(readFile(t, filepath.Join(pages.repo, review)), "The second evaluation says")
	_, repaired, _ = strings.Cut(repaired, "```json\n")
	repaired, _, _ = strings.Cut(repaired, "\n```")
	evaluation(repaired)
	pages.shows(t, cliResult(t, 0, "review", "check", id), example{page: review, marker: "Faber review check · " + id, nth: 2})

	// The documentation guide follows the same lab into the optional portal. A site of an
	// earlier release is refused first, the way the upgrade guide shows.
	const (
		portal   = "docs/project/documentation.md"
		upgrades = "docs/guides/upgrades.md"
		theme    = "docs/assets/faber/theme.css"
	)
	putFile(t, "docs/index.html", "<title>A page of an earlier release</title>\n")
	pages.shows(t, cliError(t, "docs", "init"), example{page: upgrades, marker: "$ faber docs init"})
	if err := os.Rename("docs/index.html", "docs/index.old.html"); err != nil {
		t.Fatal(err)
	}
	pages.shows(t, cliResult(t, 0, "docs", "init"), example{page: portal, marker: "$ faber docs init"})
	if err := os.Remove("docs/index.old.html"); err != nil {
		t.Fatal(err)
	}
	pages.shows(t, cliResult(t, 0, "docs", "check"), example{page: portal, marker: "$ faber docs check"})
	// One edited portal file stops an update, and the guide shows the report.
	shipped := readFile(t, theme)
	putFile(t, theme, shipped+"\n")
	pages.shows(t, cliResult(t, 1, "update"), example{page: upgrades, marker: "$ faber update", nth: 2})
	putFile(t, theme, shipped)
	pages.shows(t, cliResult(t, 0, "adr", "new", "expiry-boundary", "--title", "Enforce expiry on read"),
		example{page: portal, marker: `$ faber adr new expiry-boundary --title "Enforce expiry on read"`})
	pages.shows(t, cliResult(t, 0, "adr", "list"), example{page: portal, marker: "$ faber adr list"})
	pages.shows(t, cliResult(t, 1, "adr", "check", "expiry-boundary"),
		example{page: portal, marker: "$ faber adr check expiry-boundary"})
	pages.shows(t, cliResult(t, 0, "docs", "eject"), example{page: portal, marker: "$ faber docs eject"})

	// The reference shows the settings of the same lab, and what changing one prints.
	const reference = "docs/reference/cli.md"
	pages.shows(t, cliResult(t, 0, "config", "show"), example{page: reference, marker: "$ faber config show"})
	pages.shows(t, cliResult(t, 0, "config", "set", "--specs-lang", "pt-BR"),
		example{page: reference, marker: "$ faber config set --specs-lang pt-BR"})

	// A new clone has no .work/. The workspace page shows the one command that prepares it.
	if err := os.RemoveAll(".work"); err != nil {
		t.Fatal(err)
	}
	pages.shows(t, cliResult(t, 0, "work", "prepare"),
		example{page: "docs/project/workspace.md", marker: "$ faber work prepare"})
}

// approveAsShown compares the screen that a guide shows and then runs the
// complete call that the same guide prints.
func approveAsShown(t *testing.T, pages lab, page, id, kind string) {
	t.Helper()
	pages.shows(t, strings.TrimSuffix(cliResult(t, 0, "approve", id, "--dry-run"), dryRunResult+"\n"), example{page: page, marker: "Faber approve · " + id})
	printed := regexp.MustCompile("(?m)^faber (approve <id> --expect .+)$").FindStringSubmatch(readFile(t, filepath.Join(pages.repo, page)))
	if printed == nil {
		t.Fatalf("%s shows no complete call", page)
	}
	draft := digest(readFile(t, "specs/"+id+"/"+kind+".md"))
	var call []string
	for _, word := range regexp.MustCompile(`"[^"]+"|\S+`).FindAllString(printed[1], -1) {
		switch word {
		case "<id>":
			word = id
		case "<digest>", "<plan-digest>":
			word = draft
		case "<requirements-digest>":
			word = digest(readFile(t, "specs/"+id+"/requirements.md"))
		}
		call = append(call, strings.Trim(word, `"`))
	}
	cliResult(t, 0, call...)
	contains(t, cliResult(t, 0, kind, "show", id), "- **Status** approved\n- **Decided by** Lab owner\n")
}

// A person approves with one command. A page that teaches the JSON operation
// would send the reader to a refusal.
func TestNoPageApprovesInJSON(t *testing.T) {
	inJSON := regexp.MustCompile(`"op"\s*:\s*"approve"`)
	pages := 0
	for _, dir := range []string{"docs", "specs/README.md", "README.md", ".agents/skills", "internal/templates/assets"} {
		err := filepath.WalkDir(filepath.Join("../..", dir), func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || filepath.Ext(path) != ".md" {
				return err
			}
			body := readFile(t, path)
			if inJSON.MatchString(body) {
				t.Errorf("%s shows an approval in JSON", path)
			}
			// Prose can teach it too, without a block of JSON. A decision
			// record keeps the reason why the operation left.
			if strings.Contains(path, "/internals/adr/") {
				pages++
				return nil
			}
			for _, line := range strings.Split(body, "\n") {
				if strings.Contains(line, "`approve`") && !strings.Contains(line, "`capabilities`") {
					t.Errorf("%s still names the approve operation: %s", path, line)
				}
			}
			pages++
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if pages < 40 {
		t.Fatalf("only %d pages read", pages)
	}
}

// The guide of the records tells one story in examples. Follow it with the
// binary, and compare each example with what the records hold at that point.
func TestDocumentedRecords(t *testing.T) {
	const (
		id   = "2026-12/13-expire-stale-reservations"
		slug = "expire-stale-reservations"
		dir  = "specs/" + id + "/"
	)
	guide := readFile(t, "../../specs/README.md")
	pages := map[string]string{}
	for _, page := range []string{"docs/project/specs.md", "docs/reference/cli.md"} {
		pages[page] = readFile(t, "../../"+page)
	}
	draftProject(t)
	project, err := filepath.EvalSymlinks(".")
	if err != nil {
		t.Fatal(err)
	}
	example := func(start string) string {
		t.Helper()
		_, block, found := strings.Cut(guide, "```markdown\n"+start)
		body, _, closed := strings.Cut(block, "\n```\n")
		if !found || !closed {
			t.Fatalf("the guide has no example that starts with %q", start)
		}
		return start + body + "\n"
	}
	// The record, or the page, has to hold the whole text of the other.
	holds := func(where, whole, part string) {
		t.Helper()
		if !strings.Contains(strings.Join(comparable(whole, project), "\n")+"\n", strings.Join(comparable(part, project), "\n")+"\n") {
			t.Fatalf("%s does not show\n%s", where, part)
		}
	}
	shows := func(page, command string) {
		t.Helper()
		holds(page, pages[page], "$ faber "+command+"\n"+cliResult(t, 0, strings.Fields(command)...))
	}
	approve := func(kind, source string, more ...string) {
		t.Helper()
		cliResult(t, 0, append([]string{"approve", id, "--expect", digest(readFile(t, dir+kind+".md")), "--by", "Ana Lima", "--source", source}, more...)...)
		commitAll(t)
	}

	gitRun(t, "init", "-q")
	cliResult(t, 0, "spec", "new", slug, "--date", "2026-12-13")
	cliResult(t, 0, "research", "new", id)
	research, scope, plan := example("<!-- faber:research"), example("<!-- faber:requirements"), example("<!-- faber:plan")
	putFile(t, dir+"research.md", research)
	cliResult(t, 0, "research", "check", id)

	putFile(t, dir+"requirements.md", scope)
	replaceOnce(t, dir+"requirements.md", "This is [REC-03](research.md).\n\n", "")
	shows("docs/project/specs.md", "requirements check "+slug)
	// The page on criteria brings its own rules.
	replaceOnce(t, dir+"requirements.md",
		"- NFR-01 (G-01): A late cleanup never extends a reservation.\n", "- NFR-01 (G-01): A late cleanup never extends a reservation.\n- NFR-02: Answer in time.\n",
		scope[strings.Index(scope, "- AC-01 ("):strings.Index(scope, "\n## 8.")], example("- AC-01 (FR-01): Reject"),
		"  - Mitigation (FR-01, NFR-01):", "  - Mitigation (FR-01):")
	cliResult(t, 0, "requirements", "check", id)
	putFile(t, dir+"requirements.md", scope+"\n"+example("#### DEC-03"))
	contains(t, cliResult(t, 0, "requirements", "check", id), "deferred", "One month of payments is measured.")
	putFile(t, dir+"requirements.md", scope)
	approve(spec.Requirements, "Comment on the draft")
	approved := readFile(t, dir+"requirements.md")

	cliResult(t, 0, "plan", "new", id)
	putFile(t, dir+"plan.md", plan)
	replaceOnce(t, dir+"requirements.md", "refuse a reservation at or after its expiry", "refuse a reservation from its expiry on")
	shows("docs/project/specs.md", "requirements check "+slug)
	putFile(t, dir+"requirements.md", approved)
	approve(spec.Plan, "Comment on the plan", "--requirements", digest(approved))

	record := func(input string) {
		t.Helper()
		callEdit(t, 0, input, "execution", "record", id, "--expect", digest(readFile(t, dir+"execution.md")), "--input", "-")
		commitAll(t)
	}
	review := func(input string) {
		t.Helper()
		var state sessionReport
		if err := json.Unmarshal([]byte(cliResult(t, 0, "status", id, "--summary", "--json")), &state); err != nil {
			t.Fatal(err)
		}
		callEdit(t, 0, input, "review", "record", id, "--expect", state.Records[spec.Review].Digest, "--read", state.Project, "--input", "-")
		commitAll(t)
	}
	cliResult(t, 0, "execution", "new", id)
	record(`[{"op":"title","text":"Checkout and the API refuse a reservation at noon"},
		{"op":"done","ids":["M01.TASK01","M01.TASK02","M01.TASK03"]},
		{"op":"pass","ids":["M01.VAL01"],"text":"` + "`make test-expiry`" + `: 6 passed. With ` + "`<=`" + ` in the rule, noon was accepted and the run exited 1."},
		{"op":"limit","ids":["M01.VAL01"],"text":"one time zone."}]`)
	cliResult(t, 0, "review", "new", id)
	review(`[{"op":"title","text":"The API still accepts a retry at noon"},{"op":"verdict","text":"changes requested"},
		{"op":"limit","text":"Nobody ran a slow network."},
		{"op":"finding","ids":["REV-001"],"severity":"major","title":"The API retries with the old answer","where":"` + "`api.go:88`" + `",
			"text":"The retry reuses the answer from 11:59:59. A second request at noon books the seat.","fix":"Ask the rule again before each retry."},
		{"op":"fail","ids":["AC-01"],"findings":["REV-001"],"text":"the retry at noon was accepted."},
		{"op":"checks","text":"I ran ` + "`make test-expiry`" + ` and then two requests against the API with the clock at noon."}]`)
	record(`[{"op":"title","text":"A retry in the API still accepts noon"},
		{"op":"reopen","ids":["M01.VAL01"],"findings":["REV-001"],"text":"the test never retried a request."}]`)
	record(`[{"op":"title","text":"The API asks the rule again before a retry"},
		{"op":"pass","ids":["M01.VAL01"],"findings":["REV-001"],"text":"` + "`make test-expiry`" + `: 8 passed, with a retry."},
		{"op":"pass","ids":["M01.CLOSE01"],"text":"` + "`make check`" + ` exited 0."}]`)
	review(`[{"op":"title","text":"Both callers refuse noon, retries included"},{"op":"verdict","text":"approved"},
		{"op":"limit","text":"Nobody ran a slow network."},
		{"op":"resolve","ids":["REV-001"],"text":"the retry at noon is refused, see EV-003."},
		{"op":"pass","ids":["AC-01"],"text":"8 requests around noon gave the expected answer."},
		{"op":"checks","text":"I ran ` + "`make test-expiry`" + ` with and without the repair."}]`)
	holds("execution.md", readFile(t, dir+"execution.md"), example("## 1. Progress"))
	holds("execution.md", readFile(t, dir+"execution.md"), example("### EV-002"))
	holds("review.md", readFile(t, dir+"review.md"), example("## 1. Verdict"))
	holds("review.md", readFile(t, dir+"review.md"), example("### EVAL-001"))
	shows("docs/reference/cli.md", "status "+slug)
	shows("docs/reference/cli.md", "requirements show "+slug+" --item FR-01")

	// The other pages repeat the examples of the guide and add none.
	_, answer, _ := strings.Cut(research, "\n## 1. Answer\n")
	contains(t, pages["docs/project/specs.md"], answer)
	for _, block := range strings.Split(pages["docs/project/specs.md"], "```markdown\n")[1:] {
		block, _, _ = strings.Cut(block, "\n```\n")
		contains(t, guide, block)
	}
}

// The reference publishes one reviewed edit with three commands. Run them as
// they stand there, with the values that the reader fills in.
func TestDocumentedEdit(t *testing.T) {
	const sidebar = "docs/_sidebar.md"
	_, section, _ := strings.Cut(readFile(t, "../../docs/reference/cli.md"), "\n### Reviewed edits\n")
	section, _, _ = strings.Cut(section, "\n| Report | Meaning |\n")
	blocks := func(language string) (found []string) {
		for _, part := range strings.Split(section, "\n```"+language+"\n")[1:] {
			text, _, _ := strings.Cut(part, "\n```")
			found = append(found, text)
		}
		return found
	}
	inputs, commands := blocks("json"), blocks("text")
	if len(inputs) != 2 || len(commands) != 3 {
		t.Fatal(section)
	}
	draftProject(t)
	cliResult(t, 0, "docs", "init")
	putFile(t, "docs/booking.md", "# Booking\n")
	before := readFile(t, sidebar)
	run := func(input, command string, values ...string) string {
		t.Helper()
		code, out := inShell(t, "printf %s "+shellQuote(input)+" | "+strings.NewReplacer(values...).Replace(command))
		if code != 0 {
			t.Fatal(command, code, out)
		}
		return out
	}
	proposal := run(inputs[1], commands[0], "'<scope>'", shellQuote(inputs[0]))
	assertFile(t, sidebar, before)
	var preview struct{ Review string }
	if err := json.Unmarshal([]byte(proposal), &preview); err != nil || preview.Review == "" {
		t.Fatal(preview, err)
	}
	receipt := run(proposal, commands[1], "<reference>", preview.Review)
	contains(t, readFile(t, sidebar), "[Expiry](/booking.md)")
	run(proposal, commands[2], "<reference>", preview.Review, "<exit>", "0", "'<receipt>'", shellQuote(receipt))
}
