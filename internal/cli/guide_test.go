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
	exampleDate    = regexp.MustCompile(`(EVAL-[0-9]+  |Reviewed\*\* )[0-9]{4}-[0-9]{2}-[0-9]{2}(  | on )[0-9a-f]{7}`)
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
	t.Run("confirm an amended rule", testDocumentedAmendment)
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
	const executionRow = "  execution.md     recognized  sha256:7e1883e4…"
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

func testDocumentedAmendment(t *testing.T) {
	scope := guideRecord(t, "project/specs", "## 1. Summary and Problem")
	_, section, _ := strings.Cut(readFile(t, "../../docs/project/specs.md"), "### Amend a rule before execution")
	section, _, _ = strings.Cut(section, "\n## ")
	blocks := regexp.MustCompile("(?s)```json\n(.*?)\n```").FindAllStringSubmatch(section, -1)
	if len(blocks) != 4 {
		t.Fatalf("expected both grants and inputs for the two requests, got %d blocks", len(blocks))
	}
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init", "--lang", "en")
	cliResult(t, 0, "spec", "new", workflowSlug, "--date", "2026-01-05")
	header, _, _ := strings.Cut(readFile(t, scopeFile), "## 1.")
	putFile(t, scopeFile, header+scope)
	approveFixture(t, "requirements")
	cliResult(t, 0, "plan", "new", workflowID)
	putFile(t, planDraftFile, filled(readFile(t, planDraftFile)))
	approveFixture(t, "plan")
	for _, i := range []int{0, 2} {
		grants := strings.TrimSuffix(strings.TrimPrefix(blocks[i][1], "["), "]")
		publishDraftEdit(t, "requirements", blocks[i+1][1], grants, true)
	}
	if !strings.Contains(readFile(t, scopeFile), "- FR-01 (G-01, G-02): Reject reservations at or after expiry in checkout and the API.") {
		t.Fatal("the confirmed rule must keep both goal links and the approved wording")
	}
	cliResult(t, 1, "execution", "new", workflowID, "--dry-run")
}

func TestDocumentedChoices(t *testing.T) {
	const page = "project/specs"
	scope := guideRecord(t, page, "## 1. Summary and Problem")
	full := guideRecord(t, page, "### Questions")
	compact := guideRecord(t, page, "#### Q-01")
	design := guideRecord(t, page, "#### DEC-01")
	amendment := guideRecord(t, page, "#### AMD-01")
	for _, short := range []bool{false, true} {
		t.Run(map[bool]string{true: "compact", false: "full"}[short], func(t *testing.T) {
			plan := prepareWorkflow(t, short)
			installed, err := os.ReadFile("specs/README.md")
			if err != nil {
				t.Fatal(err)
			}
			for _, example := range []string{scope, full, compact, design, amendment} {
				if !strings.Contains(string(installed), example) {
					t.Fatalf("missing installed example %s", example)
				}
			}
			req := cliResult(t, 0, "requirements", "show", workflowID)
			if short {
				putFile(t, workflowDir+"requirements.md", req+"\n"+compact)
				if status := cliResult(t, 0, "requirements", "check", workflowID); !strings.Contains(status, "delegated") {
					t.Fatal(status)
				}
				putFile(t, workflowDir+"plan.md", strings.Replace(plan, "\n## 3.", "\n"+design+"\n## 3.", 1))
				cliResult(t, 0, "plan", "check", workflowID)
				if status := cliResult(t, 0, "status", workflowID); strings.Contains(status, "delegated") {
					t.Fatal(status)
				}
			} else {
				header, _, _ := strings.Cut(req, "## 1.")
				putFile(t, workflowDir+"requirements.md", header+scope)
				cliResult(t, 0, "requirements", "check", workflowID)
				status := cliResult(t, 0, "status", workflowID, "--json")
				if !strings.Contains(status, `"RISK-02"`) || !strings.Contains(status, `"Checks"`) {
					t.Fatal(status)
				}
				putFile(t, workflowDir+"requirements.md", req+"\n"+full+"\n"+amendment)
				if status := cliResult(t, 0, "requirements", "check", workflowID); !strings.Contains(status, "deferred") || !strings.Contains(status, "Both clients finish the pilot.") {
					t.Fatal(status)
				}
			}
		})
	}
}

// The example research stands in the guide, in the installed README and in the
// skill, and the check lists the point that the guide shows.
func TestDocumentedResearch(t *testing.T) {
	const (
		page = "docs/project/specs.md"
		id   = "2026-12/13-compare-expiry-clocks"
		dir  = "specs/" + id + "/"
	)
	repo, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	research := guideRecord(t, "project/specs", "## 1. Answer")
	shown := example{page: page, marker: "$ faber requirements check compare-expiry-clocks"}
	project := t.TempDir()
	t.Chdir(project)
	cliResult(t, 0, "init")
	cliResult(t, 0, "spec", "new", "compare-expiry-clocks", "--date", "2026-12-13")
	cliResult(t, 0, "research", "new", id)
	contains(t, readFile(t, "specs/README.md"), research)
	contains(t, readFile(t, ".agents/skills/faber-research/SKILL.md"), research)
	header, _, _ := strings.Cut(readFile(t, dir+"research.md"), "## 1.")
	putFile(t, dir+"research.md", header+research)
	cliResult(t, 0, "research", "check", id)
	putFile(t, dir+"requirements.md", strings.NewReplacer(
		"- NFR-01: Read one clock.", "- NFR-01: Read one clock, as in [REC-01](research.md) and [REC-02](research.md).",
	).Replace(holdScope))
	lab{repo, project}.shows(t, cliResult(t, 0, "requirements", "check", id), shown)
}

// The guide to specs publishes one edit with three commands. Run them as they
// stand there, with the values that the reader fills in.
func TestDocumentedEdit(t *testing.T) {
	_, section, _ := strings.Cut(readFile(t, "../../docs/project/specs.md"), "\n### Publish a reviewed edit\n")
	section, _, _ = strings.Cut(section, "\n### ")
	blocks := func(language string) (found []string) {
		for _, part := range strings.Split(section, "\n```"+language+"\n")[1:] {
			text, _, _ := strings.Cut(part, "\n```")
			found = append(found, strings.ReplaceAll(text, "<id>", workflowID))
		}
		return found
	}
	inputs, commands := blocks("json"), strings.Split(strings.Join(blocks("text"), "\n"), "\n")
	if len(inputs) != 2 || len(commands) != 3 {
		t.Fatal(section)
	}
	approveProject(t, holdScope)
	putFile(t, ".work/tmp/operations.json", inputs[1])
	run := func(command string, values ...string) string {
		t.Helper()
		code, out := inShell(t, strings.NewReplacer(values...).Replace(command))
		if code != 0 {
			t.Fatal(command, code, out)
		}
		return out
	}
	run(commands[0], "'<scope>'", shellQuote(inputs[0]))
	assertFile(t, scopeFile, holdScope)
	var preview struct{ Review string }
	if err := json.Unmarshal([]byte(readFile(t, ".work/tmp/preview.json")), &preview); err != nil || preview.Review == "" {
		t.Fatal(preview, err)
	}
	receipt := run(commands[1], "<reference>", preview.Review)
	assertFile(t, scopeFile, strings.Replace(holdScope, "- G-02: Tell the desk at once.\n", "- G-02: Tell the desk at once.\n- G-03: Keep the deadline visible.\n", 1))
	run(commands[2], "<reference>", preview.Review, "<exit>", "0", "'<receipt>'", shellQuote(receipt))
}
