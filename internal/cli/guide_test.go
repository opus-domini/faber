package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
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
	exampleDate    = regexp.MustCompile(`(EVAL-[0-9]+  )[0-9]{4}-[0-9]{2}-[0-9]{2}`)
	exampleDigest  = regexp.MustCompile(`sha256:[0-9a-f]+…?`)
	exampleProject = regexp.MustCompile(`/home/you/[a-z-]+`)
	exampleVersion = regexp.MustCompile(`\(faber [^,]+,`)
	exampleHarness = regexp.MustCompile(`(?m)^Harness( and portal)? \S+`)
)

// comparable removes what differs between a page and a run for reasons other than format:
// the digest, the project path and the version.
func comparable(text, project string) []string {
	text = strings.ReplaceAll(text, project, "<project>")
	text = exampleProject.ReplaceAllString(text, "<project>")
	text = exampleDate.ReplaceAllString(text, "${1}<date>")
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
	blocked := guideRecord(t, "workflow/review", "> Phase:")
	approved := guideRecord(t, "workflow/review", "> Verdict: APPROVED")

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

	approveFixture(t, id, "requirements")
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
	approveFixture(t, id, "plan")
	cliResult(t, 0, "execution", "new", id)
	execution := cliResult(t, 0, "execution", "show", id)
	const executionRow = "  execution.md     recognized  sha256:7e1883e4…"
	pages.shows(t, cliResult(t, 0, "status", id), example{page: record, marker: executionRow, excerpt: true})
	pages.shows(t, cliResult(t, 0, "execution", "record", id, "--done", "M01.TASK01,M01.VAL01", "--expect", digest(execution),
		"--phase", "local", "--revision", "lab script", "--evidence", "Example isolated check"),
		example{page: record, marker: "Faber execution record · " + id})
	status := cliResult(t, 0, "status", id)
	if strings.Contains(status, "M01.VAL01") {
		t.Fatal(status)
	}
	pages.shows(t, status,
		example{page: readme, marker: "$ faber status " + slug},
		example{page: record, marker: "Faber status · " + id},
		example{page: "docs/README.md", marker: "$ faber status " + slug, excerpt: true})

	// The guide switches to an illustrative service review after the lab.
	cliResult(t, 0, "review", "new", id)
	header, _, _ = strings.Cut(cliResult(t, 0, "review", "show", id), "> Phase:")
	first := header + blocked
	putFile(t, dir+"review.md", first)
	first = indexReview(t, id)
	pages.shows(t, cliResult(t, 0, "review", "check", id),
		example{page: review, marker: "Faber review check · " + id})
	cliResult(t, 0, "review", "reassess", id, "--expect", digest(first), "--phase", "local", "--revision", "service diff B")
	pending := cliResult(t, 0, "review", "show", id)
	if !strings.HasPrefix(evaluationBodies(pending), evaluationBodies(first)) || !strings.Contains(pending, "> Verdict: PENDING") {
		t.Fatal(pending)
	}
	cliResult(t, 1, "review", "check", id)
	header, _, _ = strings.Cut(pending, "> Verdict: PENDING")
	putFile(t, dir+"review.md", header+approved)
	indexReview(t, id)
	pages.shows(t, cliResult(t, 0, "review", "check", id),
		example{page: review, marker: "Faber review check · " + id, nth: 2})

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
	const date = "2026-12-13"
	publishDraftEdit(t, "requirements", approvalOn("requirements", header+scope, "", date), approveReqGrant, true)
	cliResult(t, 0, "plan", "new", workflowID)
	plan := filled(readFile(t, planDraftFile))
	putFile(t, planDraftFile, plan)
	publishDraftEdit(t, "plan", approvalOn("plan", plan, readFile(t, scopeFile), date), approvePlanGrant, true)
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
