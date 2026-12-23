package cli

import (
	"encoding/json"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/markdown"
)

// Research comes first when a fact is in dispute. It still joins a spec that exists, and
// the requirements draft waits untouched while the research is written.
func TestResearchBeforeRequirements(t *testing.T) {
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init", "--specs-lang", "pt-BR")
	const slug = "compare-expiry-clocks"
	const id = "2026-02/14-" + slug
	const base = "specs/" + id + "/"
	cliResult(t, 1, "research", "new", slug, "--dry-run", "--json")
	cliResult(t, 64, "spec", "new", slug, "--date", "2026-02-14", "--track", "architectural", "--compact")
	cliResult(t, 64, "spec", "new", slug, "--date", "2026-02-14", "--track", "fast")
	cliResult(t, 0, "spec", "new", slug, "--date", "2026-02-14", "--track", "architectural", "--dry-run", "--json")
	assertMissing(t, base)
	if got := cliResult(t, 0, "spec", "new", slug, "--date", "2026-02-14", "--track", "architectural"); got != id+"\n" {
		t.Fatal(got)
	}
	requirements := cliResult(t, 0, "requirements", "show", id)
	if !strings.HasPrefix(requirements, "<!-- faber:requirements v7 pt-BR -->\n# Requisitos — compare expiry clocks\n") ||
		!strings.Contains(requirements, "- **Track** architectural") || strings.Count(requirements, "\n## ") != 10 {
		t.Fatal(requirements)
	}
	if got := cliResult(t, 0, "research", "new", slug); got != id+"\n" {
		t.Fatal(got)
	}
	research := cliResult(t, 0, "research", "show", slug)
	if strings.Contains(requirements, "**Requirements**") || strings.Contains(research, "**Requirements**") {
		t.Fatal("only plans and reviews link to requirements in their header")
	}
	if !strings.Contains(research, "Fontes consultadas") {
		t.Fatal(research)
	}
	cliResult(t, 1, "research", "new", id)
	assertFile(t, base+"requirements.md", requirements)
	assertFile(t, base+"research.md", research)
	if err := os.Symlink("../../", base+"plan.md"); err != nil {
		t.Fatal(err)
	}
	cliResult(t, 1, "research", "show", id, "--json")
}

const (
	workflowSlug = "compare-expiry-clocks"
	workflowID   = "2026-01/05-" + workflowSlug
	workflowDir  = "specs/" + workflowID + "/"
)

func filled(s string) string {
	var b strings.Builder
	for line := range strings.SplitSeq(s, "\n") {
		b.WriteString(strings.ReplaceAll(line, "...", "Confirm timeouts"))
		b.WriteByte('\n')
		if takesProse(line) {
			b.WriteString("\nUse a fake clock.\n\n")
		}
	}
	return b.String()
}

// takesProse finds the lines that a paragraph can follow in a draft. The branch
// opens its section, and the open risks are a list.
func takesProse(line string) bool {
	listed := []string{"## 3. Strategy and Order", "## 3. Estratégia e sequência", "### Open risks", "### Riscos em aberto"}
	return strings.HasPrefix(line, "- **Branch** ") ||
		(strings.HasPrefix(line, "## ") || strings.HasPrefix(line, "### ")) &&
			!strings.HasPrefix(line, "## EVAL-") && !slices.Contains(listed, line)
}

func completeScope(draft string, compact bool) string {
	const fr = "- FR-01: Confirm timeouts\n"
	const nfr = "- NFR-01: Confirm timeouts\n"
	const ac = "- AC-01 (FR-01, NFR-01): Confirm timeouts\n  - Given a reservation\n  - When the deadline passes\n  - Then it expires\n"
	var b strings.Builder
	for line := range strings.SplitSeq(filled(draft), "\n") {
		switch {
		case compact && strings.HasPrefix(line, "## 3."):
			b.WriteString(fr + "\n" + nfr + "\n")
		case !compact && strings.HasPrefix(line, "## 6."):
			b.WriteString(fr + "\n")
		case !compact && strings.HasPrefix(line, "## 7."):
			b.WriteString(nfr + "\n")
		case compact && strings.HasPrefix(line, "## 4."), !compact && strings.HasPrefix(line, "## 8."):
			b.WriteString(ac + "\n")
			line += "\n\n- IMP-01: Update the checkout instructions."
		}
		b.WriteString(line + "\n")
	}
	return b.String()
}

func prepareWorkflow(t *testing.T, compact bool) string {
	t.Helper()
	t.Chdir(t.TempDir())
	lang := "en"
	if compact {
		lang = "pt-BR"
	}
	cliResult(t, 0, "init", "--specs-lang", lang)
	args := []string{"spec", "new", workflowSlug, "--date", "2026-01-05"}
	if compact {
		args = append(args, "--compact")
	}
	cliResult(t, 0, args...)
	cliResult(t, 1, "requirements", "check", workflowID, "--json")
	cliResult(t, 1, "plan", "new", workflowID)
	scope := completeScope(cliResult(t, 0, "requirements", "show", workflowID), compact)
	scope = strings.Replace(scope, "AC-01 (FR-01, NFR-01): Confirm timeouts", "AC-01 (FR-01, NFR-01): Confirm timeouts\n  - Constraint: The timeout is checked.\n- AC-02 (FR-01): Reject expired reservations", 1)
	putFile(t, workflowDir+"requirements.md", scope)
	cliResult(t, 0, "requirements", "check", workflowID)
	approveFixture(t, "requirements")
	cliResult(t, 0, "plan", "new", workflowSlug, "--dry-run")
	assertMissing(t, workflowDir+"plan.md")
	cliResult(t, 0, "plan", "new", workflowSlug)
	cliResult(t, 1, "plan", "check", workflowSlug)
	body := filled(cliResult(t, 0, "plan", "show", workflowSlug))
	if !strings.Contains(body, "M01.VAL02 (AC-02)") {
		t.Fatal(body)
	}
	putFile(t, workflowDir+"plan.md", body)
	cliResult(t, 0, "plan", "check", workflowSlug)
	return body
}
func TestRequirementsDraft(t *testing.T) {
	for _, lang := range []string{"en", "pt-BR"} {
		for _, form := range []string{"compact", "architectural"} {
			t.Run(lang+"/"+form, func(t *testing.T) {
				t.Chdir(t.TempDir())
				cliResult(t, 0, "init", "--lang", lang)
				opts := []string{"--track", form}
				sections, track := 10, form
				if form == "compact" {
					opts, sections, track = []string{"--compact"}, 4, "standard (compact)"
				}
				cliResult(t, 0, append([]string{"spec", "new", workflowSlug, "--date", "2026-01-05"}, opts...)...)
				file := workflowDir + "requirements.md"
				first := cliResult(t, 0, "requirements", "show", workflowID)
				title := map[string]string{"en": "### Questions", "pt-BR": "### Questões"}[lang]
				if !strings.HasPrefix(first, "<!-- faber:requirements v7 "+lang+" -->\n") || !strings.Contains(first, title) ||
					!strings.Contains(first, "- **Track** "+track+"\n- **Status** pending\n") || strings.Count(first, "\n## ") != sections || strings.Count(first, "\n- ") != 2 {
					t.Fatal(first)
				}
				cliResult(t, 0, "research", "new", workflowID)
				research := cliResult(t, 0, "research", "show", workflowID)
				if err := os.Remove(file); err != nil {
					t.Fatal(err)
				}
				args := append([]string{"requirements", "new", workflowID}, opts...)
				cliResult(t, 0, args...)
				cliResult(t, 1, args...)
				assertFile(t, file, first)
				assertFile(t, workflowDir+"research.md", research)
				out := cliResult(t, 1, "requirements", "check", workflowID, "--json")
				var check struct {
					Record struct {
						State    string
						Criteria []string
						Coverage map[string][]string
					}
				}
				if err := json.Unmarshal([]byte(out), &check); err != nil || check.Record.State != "partial" || len(check.Record.Criteria) != 0 || len(check.Record.Coverage) != 0 {
					t.Fatal(out)
				}
				cliResult(t, 1, "plan", "new", workflowID)
				assertMissing(t, workflowDir+"plan.md")
			})
		}
	}
}

func TestPlanTrace(t *testing.T) {
	t.Run("complete with last criterion", func(t *testing.T) {
		t.Chdir(t.TempDir())
		cliResult(t, 0, "init", "--lang", "en")
		cliResult(t, 0, "spec", "new", workflowSlug, "--date", "2026-01-05")
		full := completeScope(cliResult(t, 0, "requirements", "show", workflowID), false)
		above, rest, _ := strings.Cut(full, "- AC-01")
		_, below, _ := strings.Cut(rest, "## 8.")
		for _, bad := range []string{strings.Replace(full, "- NFR-01: Confirm timeouts", "", 1), strings.Replace(full, "  - Then it expires", "", 1), above + "## 8." + below} {
			putFile(t, workflowDir+"requirements.md", bad)
			cliResult(t, 1, "requirements", "check", workflowID)
			cliResult(t, 1, "plan", "new", workflowID)
		}
		putFile(t, workflowDir+"requirements.md", full)
		cliResult(t, 0, "requirements", "check", workflowID)
		approveFixture(t, "requirements")
		cliResult(t, 0, "plan", "new", workflowID)
		if got := cliResult(t, 0, "plan", "show", workflowID); strings.Count(got, "M01.VAL") != 1 || !strings.Contains(got, "M01.VAL01 (AC-01)") {
			t.Fatal(got)
		}
	})
	body := prepareWorkflow(t, true)
	example := "\n~~~md\n- [x] M01.TASK01: Example\n~~~\n\n> - [x] M01.TASK01: Quote\n\n<!--\n- [x] M01.TASK01: hidden\n-->\n\n    - [x] M01.TASK01: code\n"
	putFile(t, workflowDir+"plan.md", exampleWith(body, example))
	out := cliResult(t, 0, "status", workflowSlug, "--json")
	if strings.Count(out, "M01.TASK01") != 1 || !strings.Contains(out, `"line":`) || !strings.Contains(out, `"final_checks":`) {
		t.Fatal(out)
	}
	cliResult(t, 0, "plan", "check", workflowID)
	for _, tc := range []struct{ a, b, diagnostic string }{
		{"M01.VAL01", "M01.VAL02", "duplicate"}, {"M01.TASK01", "M02.TASK01", "task"}, {"AC-02", "AC-03", "unknown_ac"}, {"AC-02", "AC-01", "uncovered_ac"}, {"- M01.TASK", "- [!] M01.TASK", "checkbox"}, {"M01.VAL01 (AC-01)", "M01.VAL01", "trace"}, {"### M01:", "### M1:", "milestone"},
	} {
		broken := strings.Replace(body, tc.a, tc.b, 1)
		putFile(t, workflowDir+"plan.md", broken)
		check := cliResult(t, 1, "plan", "check", workflowID, "--json")
		status := cliResult(t, 0, "status", workflowID)
		if !strings.Contains(check, tc.diagnostic) || !strings.Contains(status, tc.diagnostic) {
			t.Fatal(check, status)
		}
		assertFile(t, workflowDir+"plan.md", broken)
	}
	scope := cliResult(t, 0, "requirements", "show", workflowID)
	putFile(t, workflowDir+"requirements.md", strings.Replace(scope, "AC-02", "AC-01", 1))
	cliResult(t, 1, "requirements", "check", workflowID)
	cliResult(t, 0, "check")
}

func exampleWith(body, example string) string {
	return strings.Replace(body, "### M01:", example+"\n### M01:", 1)
}

func TestUnrecognizedSpec(t *testing.T) {
	t.Chdir(t.TempDir())
	// Nothing to list and nothing adopted: point at init instead of an empty list.
	for _, list := range [][]string{{"status", "--json"}, {"requirements", "list", "--json"}, {"plan", "list", "--json"}} {
		if out := cliResult(t, 1, list...); !strings.Contains(out, "faber init") {
			t.Fatal(list, out)
		}
	}
	putFile(t, workflowDir+"plan.md", "- [ ] M1: Existing item")
	if !strings.Contains(cliResult(t, 0, "status"), workflowID) {
		t.Fatal("lost a plan without requirements")
	}
	if got := cliResult(t, 0, "status", workflowSlug, "--json"); !strings.Contains(got, "unrecognized") || strings.Contains(got, `"items":`) {
		t.Fatal(got)
	}
	cliResult(t, 1, "plan", "check", workflowSlug)
	cliResult(t, 1, "requirements", "check", workflowSlug)
	cliResult(t, 64, "status", "a", "b")
	putFile(t, "specs/2026-01/06-"+workflowSlug+"/research.md", "Notes")
	cliResult(t, 1, "status", workflowSlug)
	cliResult(t, 0, "status", workflowID)
}

func digest(s string) string { return manifest.HashContent([]byte(s)) }

func indexReview(t *testing.T, id string) string {
	t.Helper()
	src := cliResult(t, 0, "review", "show", id)
	cliResult(t, 0, "review", "index", id, "--expect", digest(src))
	return cliResult(t, 0, "review", "show", id)
}

func evaluationBodies(s string) string {
	_, body, _ := strings.Cut(s, "<!-- /faber:index -->")
	return body
}

func fillLatestEvaluation(s string) string {
	pos := strings.LastIndex(s, "## EVAL-")
	body := filled(strings.ReplaceAll(s[pos:], "\r\n", "\n"))
	if strings.Contains(s, "\r\n") {
		body = strings.ReplaceAll(body, "\n", "\r\n")
	}
	return s[:pos] + body
}

func TestIndependentReview(t *testing.T) {
	prepareWorkflow(t, false)
	cliResult(t, 0, "review", "new", workflowID)
	cliResult(t, 1, "review", "check", workflowID)
	body := cliResult(t, 0, "review", "show", workflowID)
	body = strings.NewReplacer("**Phase** ...", "**Phase** local", "**Revision** ...", "**Revision** diff A", "**Verdict** PENDING", "**Verdict** BLOCKED", "PENDING — ...", "PASS — real test").Replace(body)
	body = filled(body)
	body = strings.Replace(body, "### 5.", "#### REV-001: Mutex released early [BLOCKER]\n\nEvidence here.\n\n### 5.", 1)
	body = strings.ReplaceAll(body, "\n", "\r\n")
	const path = workflowDir + "review.md"
	putFile(t, path, strings.Replace(body, "BLOCKED", "APPROVED", 1))
	if out := cliResult(t, 1, "review", "check", workflowID, "--json"); !strings.Contains(out, "open findings") {
		t.Fatal(out)
	}
	putFile(t, path, body)
	body = indexReview(t, workflowID)
	cliResult(t, 0, "review", "check", workflowID)
	cliResult(t, 64, "review", "reassess", workflowSlug)
	reassess := func(version, rev string) []string {
		return []string{"review", "reassess", workflowSlug, "--phase", "local", "--revision", rev, "--expect", digest(version)}
	}
	cliResult(t, 1, reassess(body, "diff A")...)
	cliResult(t, 64, reassess(body, "diff B\n- **Verdict** APPROVED")...)
	args := reassess(body, "diff B")
	cliResult(t, 0, append(args, "--dry-run", "--json")...)
	assertFile(t, path, body)
	cliResult(t, 0, args...)
	cliResult(t, 1, args...)
	after := cliResult(t, 0, "review", "show", workflowID)
	if !strings.HasPrefix(evaluationBodies(after), evaluationBodies(body)) || !strings.Contains(after, "\r\n- REV-001: OPEN — ...") || !strings.Contains(after, "**Verdict** PENDING") {
		t.Fatal(after)
	}
	cliResult(t, 1, "review", "check", workflowSlug)
	decision := strings.NewReplacer("**Verdict** PENDING", "**Verdict** APPROVED", "PENDING — ...", "PASS — tested again").Replace(after)
	putFile(t, path, fillLatestEvaluation(strings.Replace(decision, "OPEN — ...", "PARTIAL — part fixed", 1)))
	if out := cliResult(t, 1, "review", "check", workflowSlug); !strings.Contains(out, "Verdict conflicts with open findings") {
		t.Fatal(out)
	}
	decision = strings.Replace(decision, "OPEN — ...", "RESOLVED — race test passed", 1)
	putFile(t, path, fillLatestEvaluation(decision))
	decision = indexReview(t, workflowID)
	cliResult(t, 0, "review", "check", workflowSlug)
	cliResult(t, 0, reassess(decision, "diff C")...)
	if got := cliResult(t, 0, "review", "show", workflowSlug); !strings.HasPrefix(evaluationBodies(got), evaluationBodies(decision)) || strings.Count(got, "## EVAL-") != 3 {
		t.Fatal(got)
	}
}

func TestRecordGuardedBatch(t *testing.T) {
	plan := prepareWorkflow(t, false)
	const file = workflowDir + "execution.md"
	const example = "\n~~~md\n- [ ] M01.TASK01: untouched\n~~~\n"
	plan = exampleWith(plan, example)
	putFile(t, workflowDir+"plan.md", plan)
	plan = approveFixture(t, "plan")
	cliResult(t, 0, "execution", "new", workflowID)
	body := strings.ReplaceAll(cliResult(t, 0, "execution", "show", workflowID), "\n", "\r\n")
	putFile(t, file, body)
	const both = "M01.TASK01,M01.VAL01"
	record := func(body, evidence string, args ...string) []string {
		return append([]string{"execution", "record", workflowSlug, "--expect", digest(body), "--phase", "local", "--revision", "diff 1", "--evidence", evidence, "--json"}, args...)
	}
	batch := func(body string, args ...string) []string {
		return record(body, "make test passed <x>", args...)
	}
	for _, ids := range []string{"M01.TASK01,M01.TASK01", "M01.VAL01,M01.TASK99", "M01.CLOSE01"} {
		cliResult(t, 1, batch(body, "--done", ids)...)
		assertFile(t, file, body)
	}
	cliResult(t, 64, batch(body, "--done", both, "--reopen", "M01.VAL02")...)
	cliResult(t, 64, batch(body, "--done", both, "--evidence", "second claim")...)
	cliResult(t, 0, record(body, "yes\n- [x]", "--done", both, "--dry-run")...)
	cliResult(t, 0, batch(body, "--done", both, "--dry-run")...)
	assertFile(t, file, body)
	cliResult(t, 0, batch(body, "--done", both)...)
	after := cliResult(t, 0, "execution", "show", workflowID)
	before, tail, _ := strings.Cut(body, "## FINAL:")
	want := strings.Replace(before, "[ ]", "[x]", 2)
	if !strings.HasPrefix(after, want+"### Evidence\r\n\r\n#### EV-001\r\n\r\n**Completed** `M01.TASK01`, `M01.VAL01`") || !strings.HasSuffix(after, "## FINAL:"+tail) || !strings.Contains(after, "make test passed &lt;x&gt;\r\n\r\n") {
		t.Fatal(after)
	}
	cliResult(t, 1, batch(body, "--done", "M01.VAL02")...)
	cliResult(t, 1, batch(after, "--done", both)...)
	assertFile(t, file, after)
	cliResult(t, 0, batch(after, "--reopen", both)...)
	reopened := cliResult(t, 0, "execution", "show", workflowSlug)
	if !strings.HasPrefix(reopened, before) || !strings.Contains(reopened, "**Reopened** `M01.TASK01`, `M01.VAL01`") ||
		strings.Count(reopened, "### Evidence") != 1 || strings.Count(reopened, "make test passed &lt;x&gt;\r\n\r\n") != 2 {
		t.Fatal(reopened)
	}
	assertFile(t, workflowDir+"plan.md", plan)
	for _, broken := range []string{body + "\n~~~\n", "unrecognized plan", strings.Replace(body, "M01.VAL02", "M01.VAL01", 1)} {
		putFile(t, file, broken)
		cliResult(t, 1, batch(broken, "--done", both)...)
		assertFile(t, file, broken)
	}
}

func TestAmbiguousAcrossKinds(t *testing.T) {
	prepareWorkflow(t, false)
	const researchID = "2026-01/06-" + workflowSlug
	putFile(t, "specs/"+researchID+"/research.md", "Research")
	for _, kind := range []string{"requirements", "research", "plan"} {
		if out := cliResult(t, 1, kind, "show", workflowSlug, "--json"); !strings.Contains(out, "ambiguous") {
			t.Fatal(out)
		}
	}
	cliResult(t, 0, "research", "show", researchID)
	cliResult(t, 0, "requirements", "show", workflowID)
}

func TestTopLevelSyntax(t *testing.T) {
	body := prepareWorkflow(t, false)
	const file = workflowDir + "plan.md"
	linked := strings.Replace(body, "Use a fake clock.", "- [Design context](https://example.org)\n- [X](./X)", 1)
	putFile(t, file, linked)
	cliResult(t, 0, "plan", "check", workflowID)
	for _, bad := range []string{
		strings.Replace(body, "AC-01)", "AC-01, AC-01)", 1),
		strings.Replace(body, "FINAL01: Verify all", "M01.UNKNOWN01: Verify all", 1),
	} {
		putFile(t, file, bad)
		cliResult(t, 1, "plan", "check", workflowID)
	}
	scope := cliResult(t, 0, "requirements", "show", workflowID)
	for _, malformed := range []string{" - AC-01: hidden", "* AC-01: hidden", "-  AC-01: hidden"} {
		putFile(t, workflowDir+"requirements.md", strings.Replace(scope, "## 8.", malformed+"\n\n## 8.", 1))
		cliResult(t, 1, "requirements", "check", workflowSlug)
	}
}

func TestReviewCannotHideFindings(t *testing.T) {
	prepareWorkflow(t, false)
	cliResult(t, 0, "review", "new", workflowID)
	const path = workflowDir + "review.md"
	putFile(t, path, completedReview(t))
	report := indexReview(t, workflowID)
	cliResult(t, 0, "review", "check", workflowID)
	add := func(line string) string { return strings.Replace(report, "### 5.", line+"\n\n### 5.", 1) }
	for _, bad := range []string{" #### REV-001: Hidden [BLOCKER]", "####  REV-001: Hidden [BLOCKER]", "##### REV-001: Hidden [MAJOR]", " - **Verdict** BLOCKED"} {
		putFile(t, path, add(bad))
		out := cliResult(t, 1, "review", "check", workflowID)
		want := "Use #### REV-001"
		if strings.Contains(bad, "Verdict") {
			want = "Place evaluation metadata"
		}
		if !strings.Contains(out, want) {
			t.Fatalf("%s: %s", bad, out)
		}
	}
	putFile(t, path, add("#### REV-001: Naming [MINOR]"))
	if out := cliResult(t, 1, "review", "check", workflowID); !strings.Contains(out, "evidence for REV-001") {
		t.Fatal(out)
	}
	putFile(t, path, add("#### REV-001: Naming [MINOR]\n\nThe label calls a reservation a payment."))
	before := indexReview(t, workflowID)
	cliResult(t, 0, "review", "reassess", workflowID, "--expect", digest(before), "--revision", "diff B", "--phase", "local")
	current := strings.NewReplacer("**Verdict** PENDING", "**Verdict** APPROVED", "PENDING — ...", "PASS — repeated tests", "- REV-001: OPEN — ...", "- REV-001: OPEN — rename deferred").Replace(cliResult(t, 0, "review", "show", workflowID))
	putFile(t, path, fillLatestEvaluation(current))
	current = indexReview(t, workflowID)
	cliResult(t, 0, "review", "check", workflowID)
	putFile(t, path, strings.Replace(current, "- REV-001: OPEN — rename deferred", "", 1))
	if out := cliResult(t, 1, "review", "check", workflowID); !strings.Contains(out, "status and evidence for REV-001") {
		t.Fatal(out)
	}
}

func TestMalformedCheckboxCannotHideOpenWork(t *testing.T) {
	plan := prepareWorkflow(t, false)
	const path = workflowDir + "plan.md"
	approveFixture(t, "plan")
	cliResult(t, 0, "execution", "new", workflowID)
	body := cliResult(t, 0, "execution", "show", workflowID)
	args := []string{"execution", "record", workflowID, "--done", "M01.TASK01,M01.VAL01,M01.VAL02,M01.CLOSE01", "--phase", "local", "--revision", "working diff", "--expect", digest(body), "--evidence", "test passed"}
	cliResult(t, 0, append(args, "--dry-run")...)
	for _, bad := range []string{"- [ ]M01.TASK02: Missing space", "- [x]M01.TASK01: Hidden duplicate", "- [ ] M01.TASK01: Duplicate", "- []M01.TASK02: Broken", "- [ ]M01.VAL01 (AC-01): Lost check"} {
		broken := strings.Replace(plan, "- M01.CLOSE01:", bad+"\n- M01.CLOSE01:", 1)
		putFile(t, path, broken)
		if out := cliResult(t, 1, "plan", "check", workflowID); !strings.Contains(out, "checkbox") {
			t.Fatal(out)
		}
		if out := cliResult(t, 1, "execution", "check", workflowID, "--json"); !strings.Contains(out, "Check the plan and requirements before checking execution") {
			t.Fatal(out)
		}
		if out := cliError(t, args...); !strings.Contains(out, "execution.md (invalid)") {
			t.Fatal(out)
		}
		assertFile(t, workflowDir+"execution.md", body)
		assertFile(t, path, broken)
	}
}

func TestReviewReferencesRequirements(t *testing.T) {
	prepareWorkflow(t, false)
	cliResult(t, 0, "review", "new", workflowID)
	report := completedReview(t)
	const path = workflowDir + "review.md"
	report = strings.Replace(report, "### 3.", "- FR-01: Inspect timeouts.\n- NFR-01: The change stays local.\n\n### 3.", 1)
	putFile(t, path, report)
	report = indexReview(t, workflowID)
	cliResult(t, 0, "review", "check", workflowID)
	putFile(t, path, strings.Replace(report, "- AC-01: PASS", "- FR-01: PASS", 1))
	if out := cliResult(t, 1, "review", "check", workflowID); !strings.Contains(out, "Complete AC-01") {
		t.Fatal(out)
	}
}

func completedReview(t *testing.T) string {
	t.Helper()
	return filled(strings.NewReplacer("**Phase** ...", "**Phase** local", "**Revision** ...", "**Revision** diff A", "**Verdict** PENDING", "**Verdict** APPROVED", "PENDING — ...", "PASS — native tests").Replace(cliResult(t, 0, "review", "show", workflowID)))
}

func TestExecutionRejectsTruncatedFlags(t *testing.T) {
	prepareWorkflow(t, false)
	approveFixture(t, "plan")
	cliResult(t, 0, "execution", "new", workflowID)
	before := cliResult(t, 0, "execution", "show", workflowID)
	args := []string{"execution", "record", workflowID, "--expect", digest(before), "--phase", "local", "--revision", "diff A", "--evidence", "Tests passed"}
	out := cliResult(t, 0, append(args, "--done", "M01.TASK01,M01.VAL01", "--done", "M01.VAL02", "--dry-run")...)
	if !strings.Contains(out, "**Completed** `M01.TASK01`, `M01.VAL01`, `M01.VAL02`") {
		t.Fatal(out)
	}
	if out := cliError(t, append(args, "--observe", "M01", "--observe", "M01")...); !strings.Contains(out, "distinct") {
		t.Fatal(out)
	}
	for _, bad := range [][]string{
		{"--correct", "EV-001", "--correct", "EV-002"}, {"--correct", "", "--done", "M01.TASK01"}, {"--observe", "M01\nM02"},
		{"--done", "M01.TASK01\nM01.VAL01"}, {"--reopen", "M01.TASK01\rM01.VAL01"},
		{"--done", "M01.TASK01", "--finding", "REV-001\nREV-999"}, {"--done", "M01.TASK01,"}, {"--observe", "M01", "--finding", ""},
	} {
		cliResult(t, 64, append(args, bad...)...)
		assertFile(t, workflowDir+"execution.md", before)
	}
}

func TestStatusChoices(t *testing.T) {
	for _, compact := range []bool{false, true} {
		t.Run(map[bool]string{true: "pt-BR", false: "en"}[compact], func(t *testing.T) {
			prepareWorkflow(t, compact)
			scope := cliResult(t, 0, "requirements", "show", workflowID) + `
#### Q-01

**Quando publicar?**

- **For** Owner

**Impact** Delivery is on hold.

#### DEC-01

**Wait for feedback**

- **Decided by** Owner
- **Date** 2026-12-14
- Affects AC-01
- Defers [Q-01](#q-01)

The pilot is still running.

**Revisit when** The pilot ends
and both clients sign off.

- **Status** approved by a guest
- **Track** architectural
`
			putFile(t, workflowDir+"requirements.md", scope)
			status := cliResult(t, 0, "status", workflowID)
			if !strings.Contains(status, "deferred") || !strings.Contains(status, "The pilot ends and both clients sign off.") {
				t.Fatal(status)
			}
			data := cliResult(t, 0, "status", workflowID, "--json")
			if !strings.Contains(data, "DEC-01") || !strings.Contains(data, "deferred") ||
				!strings.Contains(data, "The pilot ends and both clients sign off.") ||
				strings.Contains(data, "approved by a guest") {
				t.Fatal(data)
			}
			cliResult(t, 0, "requirements", "check", workflowID)
			assertFile(t, workflowDir+"requirements.md", scope)
		})
	}
}

func TestChoiceDiagnostics(t *testing.T) {
	for _, compact := range []bool{false, true} {
		t.Run(map[bool]string{true: "compact", false: "full"}[compact], func(t *testing.T) {
			prepareWorkflow(t, compact)
			const file = workflowDir + "requirements.md"
			base := cliResult(t, 0, "requirements", "show", workflowID)
			const pending = `
#### AMD-01

**Change the cutoff**

- Changes AC-01
- **Changed** 2026-12-15
- **Confirmation** Pending

**Before** Tomorrow.

**After** Today.

**Why** A shorter deadline.

**Impact** Recheck the plan.
`
			putFile(t, file, base+pending+"\n#### Q1 results\n\nOrdinary prose.\n\n#### Q1\n\n**Budget**\n\n- **Risk** Too large.\n\n> #### amd-01\n\n~~~md\n"+pending+"\n~~~\n")
			cliResult(t, 0, "requirements", "check", workflowID)
			for _, heading := range []string{"#### amd-01", "#### AMD01", "#### AMD–01", "####AMD-01", "#### [AMD-01](#amd-01)",
				"#### ADM-01", "#### AMD.01", "#### [AMD-01]", "#### AMD\u200b-01", "#### AMD_01", "#### AMD–01.",
			} {
				putFile(t, file, base+strings.Replace(pending, "#### AMD-01", heading, 1))
				data := cliResult(t, 1, "requirements", "check", workflowID, "--json")
				var result struct {
					Record markdown.Report
				}
				if err := json.Unmarshal([]byte(data), &result); err != nil || len(result.Record.Issues) == 0 ||
					result.Record.Issues[0].Code != "choice" || result.Record.Issues[0].Line != strings.Count(base, "\n")+2 {
					t.Fatal(heading, data, err)
				}
			}
			for _, fields := range []string{
				"- **Confirmation** Pending\n- Changes AC-01\n- **Changed** 2026-12-15",
				"- Changes AC-01\n- **Origin** Historical\n- **Recorded** 2026-12-15\n- **Confirmation** Unrecorded",
			} {
				reordered := strings.Replace(pending, "- Changes AC-01\n- **Changed** 2026-12-15\n- **Confirmation** Pending", fields, 1)
				putFile(t, file, base+reordered)
				cliResult(t, 0, "requirements", "check", workflowID)
				putFile(t, file, base+strings.Replace(reordered, "AMD-01", "ADM-01", 1))
				cliResult(t, 1, "requirements", "check", workflowID)
			}
			// Only the list under the title says where the record stands.
			header, rest, _ := strings.Cut(base, "\n## 1.")
			for _, tc := range []struct {
				extra string
				want  int
			}{{"\nAn earlier suggestion follows.\n\n> - **Status** approved by a guest\n", 0}, {"\nAn earlier suggestion follows.\n\n- **Status** approved by a guest\n", 1}} {
				putFile(t, file, header+tc.extra+"\n## 1."+rest+pending)
				cliResult(t, tc.want, "requirements", "check", workflowID)
			}
		})
	}
}

func TestScopeStatus(t *testing.T) {
	for _, form := range []struct{ next, afterRisk string }{{"2", ""}, {"4", "10"}} {
		t.Run(form.next, func(t *testing.T) {
			prepareWorkflow(t, form.next == "2")
			source := cliResult(t, 0, "requirements", "show", workflowID)
			add := func(section, rows string) {
				if section == "" {
					source += "\n" + rows + "\n"
					return
				}
				marker := "\n## " + section + "."
				source = strings.Replace(source, marker, "\n"+rows+"\n"+marker, 1)
			}
			add(form.next, "- G-01: Allow retries.")
			add(form.afterRisk, "- RISK-01: A retry can time out.\n  - Check (AC-02): Retry after expiry.")
			source = strings.Replace(source, "- FR-01:", "- FR-01 (G-01):", 1)
			file := workflowDir + "requirements.md"
			putFile(t, file, source)
			cliResult(t, 0, "requirements", "check", workflowID)
			got := cliResult(t, 0, "status", workflowID, "--json")
			if cliResult(t, 0, "requirements", "show", workflowID) != source ||
				!strings.Contains(got, `"scope_links"`) || !strings.Contains(got, `"Supported by"`) ||
				!strings.Contains(got, `"Retry after expiry."`) || strings.Count(got, "M01.TASK01") != 1 {
				t.Fatal(got)
			}
			putFile(t, file, strings.Replace(source, "G-01: Allow retries.", "RISK-02: Misplaced.", 1))
			cliResult(t, 1, "requirements", "check", workflowID)
			invalid := cliResult(t, 0, "status", workflowID, "--json")
			if strings.Contains(invalid, `"scope_links"`) || !strings.Contains(invalid, `"location"`) {
				t.Fatal(invalid)
			}
		})
	}
}

// An empty draft behind a closed gate cannot be completed with its editor.
// Even a pending review freezes research. Missing baselines must be recovered
// from the approved revision rather than regenerated from an empty template.
func TestDraftCreationBoundaries(t *testing.T) {
	for _, gate := range []string{"plan", "execution", "review"} {
		t.Run(gate, func(t *testing.T) {
			draftProject(t, completeDraft)
			if gate == "review" {
				cliResult(t, 0, "review", "new", workflowID)
				assertCreationRefused(t, "research", "review.md")
			} else {
				approveFixture(t, "requirements")
				cliResult(t, 0, "plan", "new", workflowID)
				if gate == "execution" {
					putFile(t, planDraftFile, filled(readFile(t, planDraftFile)))
					approveFixture(t, "plan")
					cliResult(t, 0, "execution", "new", workflowID)
				}
				cliResult(t, 0, "research", "new", workflowID)
				publishDraftEdit(t, "research", fillResearch, fillResearchGrant, true)
			}
			if err := os.Remove(scopeFile); err != nil {
				t.Fatal(err)
			}
			const restore = "Restore the original requirements"
			assertCreationRefused(t, "requirements", restore)
			if gate != "review" {
				assertCreationRefused(t, "review", restore)
			}
			if gate == "execution" {
				if err := os.Remove(planDraftFile); err != nil {
					t.Fatal(err)
				}
			}
			if gate != "plan" {
				assertCreationRefused(t, "plan", restore)
			}
		})
	}
}

func assertCreationRefused(t *testing.T, kind, reason string) {
	t.Helper()
	before := projectTree(t)
	for _, flags := range [][]string{{"--dry-run"}, nil} {
		out := cliResult(t, 1, append([]string{kind, "new", workflowID, "--json"}, flags...)...)
		if !strings.Contains(out, reason) || !maps.Equal(before, projectTree(t)) {
			t.Fatal(kind, flags, out)
		}
	}
}

func TestPlanCreationWithResearch(t *testing.T) {
	draftProject(t, completeDraft)
	approveFixture(t, "requirements")
	cliResult(t, 0, "research", "new", workflowID)
	partial := readFile(t, researchDraftFile)
	putFile(t, researchDraftFile, "Notes without a known structure.\n")
	assertCreationRefused(t, "plan", "research.md")
	putFile(t, researchDraftFile, partial)
	cliResult(t, 0, "plan", "new", workflowID)
	if !readDraftFocus(t, "plan", "--index").Eligible {
		t.Fatal("a partial source register should not block a plan without citations")
	}
}
