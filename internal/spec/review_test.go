package spec_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/spec"
)

// reviewing is a project with n criteria, an execution without evidence and a
// review without an evaluation. The draft of the plan has a check for each criterion.
func reviewing(t *testing.T, n int) project {
	t.Helper()
	p := newProject(t)
	requirements := p.draft(spec.Requirements)
	const criterion = "- AC-01 (FR-01, NFR-01): Confirm timeouts\n" + draftSteps + "\n"
	criteria := criterion
	for i := 2; i <= n; i++ {
		criteria += "\n" + strings.Replace(criterion, "AC-01", fmt.Sprintf("AC-%02d", i), 1)
	}
	if !strings.Contains(requirements, criterion) {
		t.Fatal(requirements)
	}
	p.write(spec.Requirements, strings.Replace(requirements, criterion, criteria, 1))
	p.draft(spec.Plan)
	p.draft(spec.Execution)
	p.draft(spec.Review)
	return p
}

// check records that the first check of the plan passed.
func (p project) check() {
	p.t.Helper()
	p.record(append(entry("One timer wins", "done", "", "M01.TASK01"), op("pass", "Two clients.", "M01.VAL01"))...)
}

func raise(id, severity, title string) spec.ReviewEdit {
	return spec.ReviewEdit{Op: "finding", IDs: []string{id}, Severity: severity, Title: title, Where: "`expire.go:7`", Text: "Two timers both won.", Fix: "Compare and set."}
}

func say(op, text string, ids ...string) spec.ReviewEdit {
	return spec.ReviewEdit{Op: op, IDs: ids, Text: text}
}

func judge(op string, ids ...string) spec.ReviewEdit {
	return say(op, "Two clients, one timer.", ids...)
}

func broken(op, finding string, ids ...string) spec.ReviewEdit {
	edit := judge(op, ids...)
	edit.Findings = []string{finding}
	return edit
}

// content stands for what the project held during every evaluation.
var content = "sha256:" + strings.Repeat("a", 64)

// tryEvaluate records an evaluation with a title and checks, unless edits have their own.
func (p project) tryEvaluate(verdict string, edits ...spec.ReviewEdit) (spec.Edit, error) {
	p.t.Helper()
	r := p.inspect()
	now := spec.Snapshot{Revision: "abc1234", Content: content, After: r.LastEntry()}
	return p.evaluateAt(now, now, verdict, edits...)
}

func (p project) evaluateAt(read, now spec.Snapshot, verdict string, edits ...spec.ReviewEdit) (spec.Edit, error) {
	p.t.Helper()
	r := p.inspect()
	for op, text := range map[string]string{"title": "One timer wins", "checks": "I ran both timers."} {
		if !slices.ContainsFunc(edits, func(e spec.ReviewEdit) bool { return e.Op == op }) {
			edits = append(edits, say(op, text))
		}
	}
	return r.RecordEvaluation(p.root, spec.Change{Expected: r.Records[spec.Review].Digest}, read, now, append(edits, say("verdict", verdict)))
}

func (p project) evaluate(verdict string, edits ...spec.ReviewEdit) spec.Edit {
	p.t.Helper()
	edit, err := p.tryEvaluate(verdict, edits...)
	if err != nil {
		p.t.Fatal(err)
	}
	return edit
}

// Three evaluations: a blocked one, one that repairs in part, and an approval
// that rests on both. Section 1 always says where everything stands.
func TestReviewSaysWhereEverythingStands(t *testing.T) {
	p := reviewing(t, 5)
	today := time.Now().Format(time.DateOnly)
	if d := p.document(spec.Review); d.State != markdown.Partial || d.NextFinding() != "REV-001" {
		t.Fatal(d.State, issues(d))
	}
	first := p.evaluate("BLOCKED",
		say("title", "Two timers release the same seat"),
		say("limit", "Nobody ran a slow network."),
		raise("REV-001", "BLOCKER", "Double release"), raise("REV-002", "MINOR", "Rename `held`"),
		judge("pass", "AC-03", "AC-01"), broken("fail", "REV-001", "AC-02"), broken("missing", "REV-001", "AC-04"),
		say("defer", "Phase 2, with a schedule.", "AC-05"),
	)
	body := p.read(spec.Review)
	if !strings.HasSuffix(body, first.Appended) || first.Before == first.After || len(first.Warnings) != 0 {
		t.Fatalf("%+v", first)
	}
	p.check()
	p.evaluate("CHANGES_REQUESTED",
		say("title", "One timer wins, but the lock leaks"),
		say("resolve", "The race no longer happens, see EV-001.", "REV-001"), say("partial", "Renamed in one file of two.", "REV-002"),
		raise("REV-003", "MAJOR", "The lock leaks"),
		judge("pass", "AC-02", "AC-04"), judge("carry", "AC-01", "AC-03"), say("defer", "Phase 2, with a schedule.", "AC-05"),
	)
	p.evaluate("APPROVED",
		say("title", "The lock is released"),
		say("limit", "Nobody measured the cost of the lock."),
		say("text", "Only the repair of REV-003 was read."),
		say("resolve", "Closed on every path.", "REV-003"),
		judge("carry", "AC-01", "AC-02", "AC-03"), judge("pass", "AC-04"), say("defer", "Phase 2, with a schedule.", "AC-05"),
	)
	body = p.read(spec.Review)
	want := strings.ReplaceAll(`## 1. Verdict

**The lock is released**

- **Verdict** APPROVED · [EVAL-003](#eval-003)
- **Reviewed** TODAY on abc1234
- **Limit** Nobody measured the cost of the lock. · [EVAL-003](#eval-003)
- **Limit** Nobody ran a slow network. · [EVAL-001](#eval-001)
- **Deferred** AC-05: Phase 2, with a schedule. · [EVAL-003](#eval-003)

### Findings

- [ ] [REV-002](#rev-002) [MINOR]: Rename `+"`held`"+` · resolved in part in [EVAL-002](#eval-002)
- [x] [REV-001](#rev-001) [BLOCKER]: Double release · resolved in [EVAL-002](#eval-002)
- [x] [REV-003](#rev-003) [MAJOR]: The lock leaks · resolved in [EVAL-003](#eval-003)

### Criteria

- **Deferred** AC-05 · [EVAL-003](#eval-003)
- **Passed** AC-01, AC-03 · [EVAL-001](#eval-001)
- **Passed** AC-02 · [EVAL-002](#eval-002)
- **Passed** AC-04 · [EVAL-003](#eval-003)

### History

| Evaluation | Reviewed | Verdict | Open |
| --- | --- | --- | ---: |
| [EVAL-003](#eval-003) The lock is released | TODAY on abc1234 | APPROVED | 1 |
| [EVAL-002](#eval-002) One timer wins, but the lock leaks | TODAY on abc1234 | CHANGES_REQUESTED | 2 |
| [EVAL-001](#eval-001) Two timers release the same seat | TODAY on abc1234 | BLOCKED | 2 |

## 2. Evaluations

### EVAL-001
`, "TODAY", today)
	if !strings.Contains(body, want) {
		t.Fatalf("section 1 is not:\n%s\nbut:\n%s", want, body)
	}
	// Earlier evaluations never change, and each claim keeps what it cites.
	if !strings.Contains(body, strings.TrimSpace(first.Appended)) {
		t.Fatal("the first evaluation changed")
	}
	d := p.document(spec.Review)
	second := d.Evaluations[1]
	if !d.Valid() || !slices.Equal(second.Decisions[0].Sources, []string{"EV-001"}) || second.After != "EV-001" || !slices.Equal(second.Open, []string{"REV-002", "REV-003"}) {
		t.Fatalf("%+v %v", second, issues(d))
	}
	carried := second.Results[slices.IndexFunc(second.Results, func(r spec.Result) bool { return r.Word == "Carried" })]
	if !slices.Equal(carried.IDs, []string{"AC-01", "AC-03"}) || carried.From != "EVAL-001" {
		t.Fatalf("%+v", carried)
	}
	// The last one carries from the evaluation that checked, never from a copy.
	if !strings.Contains(body, "- **Carried** AC-01, AC-03 from [EVAL-001](#eval-001): ") || !strings.Contains(body, "- **Carried** AC-02 from [EVAL-002](#eval-002): ") {
		t.Fatal(body)
	}
	if !strings.Contains(body, "Only the repair of [REV-003](#rev-003) was read.") {
		t.Fatal("a mention is not a link")
	}
	f := d.Findings[1]
	if f.Word != "Partial" || f.Evaluation != "EVAL-002" || f.Raised != "EVAL-001" || f.Where != "`expire.go:7`" || f.Text != "Two timers both won." || f.Fix != "Compare and set." || d.NextFinding() != "REV-004" {
		t.Fatalf("%+v", f)
	}
	// Any line that a person changes in section 1 is named with what it should be.
	from := strings.Index(body, "## 1. Verdict")
	head, rest := body[:from], body[from:strings.Index(body, "\n## 2.")]
	for i, line := range strings.Split(rest, "\n") {
		if line == "" || strings.HasPrefix(line, "## ") {
			continue
		}
		p.write(spec.Review, head+strings.Replace(rest, line, line+" Really.", 1)+body[from+len(rest):])
		d := p.document(spec.Review)
		at := strings.Count(head, "\n") + i + 1
		if d.Valid() || len(d.Issues) != 1 || d.Issues[0].Line != at || !strings.Contains(d.Issues[0].Message, "Section 1 disagrees with the evaluations. Expected ") {
			t.Fatalf("line %d %q: %+v", at, line, d.Issues)
		}
	}
}

// The verdict is the word of the reviewer, and Faber holds it to the findings.
func TestVerdictHasToMatchTheFindings(t *testing.T) {
	major, minor := raise("REV-001", "MAJOR", "Lock leaks"), raise("REV-001", "MINOR", "Rename")
	pass := judge("pass", "AC-01", "AC-02")
	for name, c := range map[string]struct {
		verdict string
		edits   []spec.ReviewEdit
		want    string
	}{
		"clean":                         {"APPROVED", []spec.ReviewEdit{pass}, ""},
		"a small finding":               {"APPROVED", []spec.ReviewEdit{minor, pass}, ""},
		"a suggestion asks for nothing": {"CHANGES_REQUESTED", []spec.ReviewEdit{raise("REV-001", "SUGGESTION", "Rename"), pass}, "needs an open MAJOR or two open MINOR findings"},
		"one small finding":             {"CHANGES_REQUESTED", []spec.ReviewEdit{minor, pass}, "needs an open MAJOR or two open MINOR findings"},
		"two small findings":            {"CHANGES_REQUESTED", []spec.ReviewEdit{minor, raise("REV-002", "MINOR", "Typo"), pass}, ""},
		"approved with a major":         {"APPROVED", []spec.ReviewEdit{major, pass}, "REV-001 is an open MAJOR, and that excludes APPROVED"},
		"blocked without a blocker":     {"BLOCKED", []spec.ReviewEdit{major, pass}, "BLOCKED needs an open BLOCKER"},
		"a blocker that does not block": {"CHANGES_REQUESTED", []spec.ReviewEdit{raise("REV-001", "BLOCKER", "Race"), pass}, "asks for the verdict BLOCKED"},
		"approved with a failure":       {"APPROVED", []spec.ReviewEdit{minor, broken("fail", "REV-001", "AC-01"), judge("pass", "AC-02")}, "AC-01 failed, and that excludes APPROVED"},
		"approved without proof":        {"APPROVED", []spec.ReviewEdit{minor, broken("missing", "REV-001", "AC-01"), judge("pass", "AC-02")}, "AC-01 has no proof, and that excludes APPROVED"},
		"a failure without a repair":    {"CHANGES_REQUESTED", []spec.ReviewEdit{minor, raise("REV-002", "MAJOR", "Leak"), broken("fail", "REV-001", "AC-01"), judge("pass", "AC-02")}, "Failed AC-01: name an open BLOCKER or MAJOR finding that says what to repair. REV-001 is a MINOR"},
		"deferred work":                 {"APPROVED", []spec.ReviewEdit{judge("pass", "AC-01"), judge("defer", "AC-02")}, ""},
		"a word of its own":             {"PENDING", []spec.ReviewEdit{pass}, "the verdict is APPROVED, CHANGES_REQUESTED, BLOCKED"},
		"no word":                       {"Unrecorded", []spec.ReviewEdit{pass}, "the verdict is APPROVED, CHANGES_REQUESTED, BLOCKED"},
	} {
		t.Run(name, func(t *testing.T) {
			p := reviewing(t, 2)
			before := p.read(spec.Review)
			_, err := p.tryEvaluate(c.verdict, c.edits...)
			if c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want) || p.read(spec.Review) != before) {
				t.Fatalf("want %q, got %v", c.want, err)
			}
		})
	}
}

func TestReviewRefusesWhatIsNotAnEvaluation(t *testing.T) {
	p := reviewing(t, 3)
	p.evaluate("CHANGES_REQUESTED", raise("REV-001", "MAJOR", "Lock leaks"), raise("REV-002", "MINOR", "Rename"),
		judge("pass", "AC-01"), judge("defer", "AC-02"), broken("fail", "REV-001", "AC-03"))
	p.evaluate("APPROVED", judge("resolve", "REV-001"), judge("carry", "AC-01"), judge("pass", "AC-02", "AC-03"))
	before := p.read(spec.Review)
	all := judge("pass", "AC-01", "AC-02", "AC-03")
	long := strings.Repeat("a", 101)
	with := func(change func(*spec.ReviewEdit)) spec.ReviewEdit {
		f := raise("REV-003", "MINOR", "Typo")
		change(&f)
		return f
	}
	for name, c := range map[string]struct {
		edits []spec.ReviewEdit
		want  string
	}{
		"an unknown operation":         {[]spec.ReviewEdit{all, say("note", "x")}, "choose title, verdict"},
		"a field too few":              {[]spec.ReviewEdit{say("pass", "", "AC-01")}, "pass needs ids, text"},
		"a field too many":             {[]spec.ReviewEdit{all, broken("defer", "REV-002", "AC-01")}, "defer takes only ids, text, not findings"},
		"two titles":                   {[]spec.ReviewEdit{all, say("title", "One"), say("title", "Two")}, "supply one title"},
		"a long title":                 {[]spec.ReviewEdit{all, say("title", long)}, "the title has 101 characters"},
		"a title in bold":              {[]spec.ReviewEdit{all, say("title", "All **good**")}, "without bold"},
		"a heading in the checks":      {[]spec.ReviewEdit{all, say("checks", "Read.\n\n### EVAL-009\n")}, "code only: it has a heading"},
		"HTML in the opening":          {[]spec.ReviewEdit{all, say("text", "Read.\n\n<b>x</b>")}, "code only: it has HTML"},
		"a comment that looks written": {[]spec.ReviewEdit{all, say("text", "<!-- faber:reviewed after EV-001 -->\n\nRead.")}, "code only: it opens with HTML"},
		"an open fence":                {[]spec.ReviewEdit{all, say("checks", "Read.\n\n```\nx")}, "it leaves code open"},
		"two lines in a result":        {[]spec.ReviewEdit{say("pass", "One.\n\nTwo.", "AC-01")}, "write text on one line of visible text: it has more than one line"},
		"a criterion without a result": {[]spec.ReviewEdit{judge("pass", "AC-01", "AC-03")}, "EVAL-003 has no result for AC-02. Each criterion needs one: Failed, Missing, Deferred, Passed, Carried"},
		"a criterion twice":            {[]spec.ReviewEdit{all, judge("defer", "AC-02")}, "AC-02 has two results"},
		"an unknown criterion":         {[]spec.ReviewEdit{all, judge("pass", "AC-09")}, "the requirements have no AC-09"},
		"carrying an unknown one":      {[]spec.ReviewEdit{all, judge("carry", "AC-09")}, "the requirements have no AC-09"},
		"an unknown finding":           {[]spec.ReviewEdit{all, judge("resolve", "REV-009")}, "no earlier evaluation raised REV-009"},
		"a finding already resolved":   {[]spec.ReviewEdit{all, judge("open", "REV-001")}, "REV-001 was resolved in EVAL-002 and takes no other word. If the problem is back, raise a new finding"},
		"two words about a finding":    {[]spec.ReviewEdit{all, judge("open", "REV-002"), judge("partial", "REV-002")}, "say one thing about REV-002"},
		"a new finding resolved":       {[]spec.ReviewEdit{all, raise("REV-003", "MINOR", "Typo"), judge("resolve", "REV-003")}, "no earlier evaluation raised REV-003"},
		"a failure of nothing":         {[]spec.ReviewEdit{judge("pass", "AC-01", "AC-02"), broken("fail", "REV-009", "AC-03")}, "there is no REV-009"},
		"a number that skips":          {[]spec.ReviewEdit{all, raise("REV-004", "MINOR", "Typo")}, "the next finding is REV-003"},
		"a severity of its own":        {[]spec.ReviewEdit{all, raise("REV-003", "HIGH", "Typo")}, "the severity is BLOCKER, MAJOR, MINOR, SUGGESTION"},
		"a finding without a place":    {[]spec.ReviewEdit{all, with(func(f *spec.ReviewEdit) { f.Where = "" })}, "finding needs ids, severity, title, where, text, fix"},
		"a long finding title":         {[]spec.ReviewEdit{all, with(func(f *spec.ReviewEdit) { f.Title = long })}, "the title has 101 characters"},
		"a fix on two lines":           {[]spec.ReviewEdit{all, with(func(f *spec.ReviewEdit) { f.Fix = "One.\nTwo." })}, "write fix on one line"},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := p.tryEvaluate("APPROVED", c.edits...); err == nil || !strings.Contains(err.Error(), c.want) || p.read(spec.Review) != before {
				t.Fatalf("want %q, got %v", c.want, err)
			}
		})
	}
	r := p.inspect()
	now := spec.Snapshot{}
	for name, c := range map[string]struct {
		expected string
		edits    []spec.ReviewEdit
		want     string
	}{
		"nothing":        {r.Records[spec.Review].Digest, nil, "an evaluation needs checks, title, verdict"},
		"no digest":      {"", []spec.ReviewEdit{all}, "supply --expect"},
		"an old digest":  {"sha256:41d0", []spec.ReviewEdit{all}, "stale digest"},
		"an unknown one": {r.Records[spec.Review].Digest, []spec.ReviewEdit{all}, "an evaluation needs checks, title, verdict"},
	} {
		if _, err := r.RecordEvaluation(p.root, spec.Change{Expected: c.expected}, now, now, c.edits); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%s: %v", name, err)
		}
	}
	closed := []spec.ReviewEdit{raise("REV-003", "MAJOR", "Leak"), judge("pass", "AC-01", "AC-02"), broken("fail", "REV-001", "AC-03")}
	if _, err := p.tryEvaluate("CHANGES_REQUESTED", closed...); err == nil || !strings.Contains(err.Error(), "that says what to repair. REV-001 is resolved") {
		t.Fatal(err)
	}
	if _, err := p.evaluateAt(spec.Snapshot{After: "EV-009"}, now, "APPROVED", all); err == nil || !strings.Contains(err.Error(), "execution.md has no EV-009") {
		t.Fatal(err)
	}
}

// A result can be carried only from the evaluation that checked it, and only
// while no check of the plan said the opposite.
func TestCarriedResultNeedsALivingCheck(t *testing.T) {
	p := reviewing(t, 2)
	p.check()
	if _, err := p.tryEvaluate("APPROVED", judge("carry", "AC-01"), judge("pass", "AC-02")); err == nil || !strings.Contains(err.Error(), "AC-01 has no earlier result to carry") {
		t.Fatal(err)
	}
	p.evaluate("APPROVED", judge("pass", "AC-01"), judge("defer", "AC-02"))
	if _, err := p.tryEvaluate("APPROVED", judge("carry", "AC-01", "AC-02")); err == nil || !strings.Contains(err.Error(), "AC-02 did not pass in EVAL-001") {
		t.Fatal(err)
	}
	p.record(entry("Two clients still race", "reopen", "Both won.", "M01.VAL01")...)
	if _, err := p.tryEvaluate("APPROVED", judge("carry", "AC-01"), judge("pass", "AC-02")); err == nil || !strings.Contains(err.Error(), "M01.VAL01 is a check of it. EV-002 says that it failed or was reopened, and EVAL-001 had read no further than EV-001") {
		t.Fatal(err)
	}
	// The same is true for an evaluation from before the first entry.
	early := reviewing(t, 2)
	early.evaluate("APPROVED", judge("pass", "AC-01", "AC-02"))
	early.record(append(entry("Two clients race", "done", "", "M01.TASK01"), op("fail", "Both won.", "M01.VAL01"))...)
	if _, err := early.tryEvaluate("APPROVED", judge("carry", "AC-01"), judge("pass", "AC-02")); err == nil || !strings.Contains(err.Error(), "EV-001 says that it failed") {
		t.Fatal(err)
	}
	// Checked again, it carries from there, although the plan still has to pass.
	p.evaluate("APPROVED", judge("pass", "AC-01", "AC-02"))
	if body := p.read(spec.Review); !strings.Contains(body, "- **Limit** none stated · [EVAL-002](#eval-002)\n") {
		t.Fatal(body)
	}
	p.evaluate("APPROVED", judge("carry", "AC-01", "AC-02"))
	if last := p.document(spec.Review).Evaluations[2]; len(last.Results) != 1 || last.Results[0].From != "EVAL-002" {
		t.Fatalf("%+v", last.Results)
	}
	p.write(spec.Review, strings.Replace(p.read(spec.Review), "from [EVAL-002](#eval-002)", "from [EVAL-001](#eval-001)", 1))
	if d := p.document(spec.Review); d.Valid() || !strings.Contains(strings.Join(issues(d), "\n"), "AC-01 was checked in EVAL-002, not in EVAL-001") {
		t.Fatal(issues(d))
	}
}

// Without what an evaluation read, only its date tells which entries came later,
// and a day has no order. No date tells nothing.
func TestCarriedResultWithoutWhatWasRead(t *testing.T) {
	today := time.Now().Format(time.DateOnly)
	for name, c := range map[string]struct {
		reviewed, recorded, op string
		carried                bool
	}{
		"a failure of the same day":    {today, today, "fail", false},
		"a reopening of a later day":   {"2026-12-01", "2026-12-02", "reopen", false},
		"a failure of an earlier day":  {"2026-12-02", "2026-12-01", "fail", true},
		"a review that kept no date":   {"Unrecorded", "2026-12-01", "reopen", false},
		"a check that passed that day": {today, today, "", true},
	} {
		t.Run(name, func(t *testing.T) {
			p := reviewing(t, 1)
			p.evaluate("APPROVED", judge("pass", "AC-01"))
			p.write(spec.Review, strings.NewReplacer("\n<!-- faber:reviewed content "+content+" -->\n", "", today, c.reviewed).Replace(p.read(spec.Review)))
			if c.op != "fail" {
				p.check()
			}
			if c.op != "" {
				p.record(entry("Two clients race", c.op, "Both won.", "M01.VAL01")...)
			}
			p.write(spec.Execution, strings.ReplaceAll(p.read(spec.Execution), today, c.recorded))
			_, err := p.tryEvaluate("APPROVED", judge("carry", "AC-01"))
			if c.carried && err != nil || !c.carried && (err == nil || !strings.Contains(err.Error(), "says that it failed or was reopened")) {
				t.Fatal(err)
			}
		})
	}
}

// A broken execution cannot say what happened to a check. It stops a carried
// result and nothing else, because the review may be about to report it.
func TestReviewBesideABrokenExecution(t *testing.T) {
	p := reviewing(t, 1)
	p.check()
	p.evaluate("APPROVED", judge("pass", "AC-01"))
	p.write(spec.Execution, strings.Replace(p.read(spec.Execution), "## 1. Progress\n", "## 1. Progress\n\nAll done.\n", 1))
	now := spec.Snapshot{Revision: "abc1234", Content: content}
	read := now
	read.After = "EV-001"
	if _, err := p.evaluateAt(read, now, "APPROVED", judge("carry", "AC-01")); err == nil || !strings.Contains(err.Error(), "execution.md is invalid, so nothing shows whether a check of it failed since") {
		t.Fatal(err)
	}
	edit, err := p.evaluateAt(read, now, "APPROVED", judge("pass", "AC-01"))
	if err != nil || !slices.Equal(edit.Warnings, []string{"execution.md is invalid, so Faber cannot tell what was recorded since you read it"}) {
		t.Fatal(err, edit.Warnings)
	}
}

// What a broken review concludes was never computed, so nobody gets to read it.
func TestBrokenReviewConcludesNothing(t *testing.T) {
	p := reviewing(t, 1)
	p.evaluate("CHANGES_REQUESTED", raise("REV-001", "MAJOR", "Race"), judge("pass", "AC-01"))
	repair := entry("One timer wins", "observe", "The timers take a lock.", "M01.VAL01")
	repair[1].Findings = []string{"REV-001"}
	p.record(repair...)
	body := p.read(spec.Review)
	p.write(spec.Review, strings.Replace(body, "### EVAL-001", "### EVAL-007", 1))
	if d := p.document(spec.Review); d.State != markdown.Invalid || len(d.Evaluations)+len(d.Findings)+len(d.Judgements()) != 0 {
		t.Fatalf("%s %+v %+v", d.State, d.Evaluations, d.Findings)
	}
	// Execution still finds the finding that it names.
	p.readable()
	repair[1].Findings = []string{"REV-002"}
	if _, err := p.tryRecord(repair...); err == nil || !strings.Contains(err.Error(), "name distinct findings that review.md declares, not REV-002") {
		t.Fatal(err)
	}
	// An older format is a problem of the review alone, and it says which one it takes.
	p.write(spec.Review, strings.Replace(body, "faber:review v8", "faber:review v7", 1))
	p.readable()
	repair[1].Findings = []string{"REV-001"}
	if _, err := p.tryRecord(repair...); err == nil || !strings.Contains(err.Error(), "cannot read the findings of review.md. Unsupported format. Expected <!-- faber:review v8 en -->.") {
		t.Fatal(err)
	}
	if _, err := p.tryEvaluate("APPROVED", judge("pass", "AC-01")); err == nil || !strings.Contains(err.Error(), "(unrecognized). L1: Unsupported format. Expected <!-- faber:review v8 en -->.") {
		t.Fatal(err)
	}
	if err := p.root.Remove(p.path(spec.Review)); err != nil {
		t.Fatal(err)
	}
	r := p.inspect()
	if _, err := r.RecordEvaluation(p.root, spec.Change{Expected: content}, spec.Snapshot{}, spec.Snapshot{}, nil); err == nil || !strings.Contains(err.Error(), "review.md does not exist. Create it with `faber review new`") {
		t.Fatal(err)
	}
}

// Faber links a plain mention, and follows every link to a record of the spec.
func TestReviewLinksToItsRecords(t *testing.T) {
	p := reviewing(t, 1)
	p.check()
	edit := p.evaluate("CHANGES_REQUESTED", raise("REV-001", "MAJOR", "Race"), judge("pass", "AC-01"),
		say("text", "REV-001, and (EV-001). See https://ci.example/runs/REV-001/log, docs/EV-001.md and pre-EV-001."))
	if want := "[REV-001](#rev-001), and ([EV-001](execution.md#ev-001)). See https://ci.example/runs/REV-001/log, docs/EV-001.md and pre-EV-001.\n"; !strings.Contains(edit.Appended, want) {
		t.Fatal(edit.Appended)
	}
	for text, want := range map[string]string{
		"As [REV-009](#rev-009) says.": "refusing invalid result: Expected a finding that this evaluation or an earlier one raises, got REV-009 at #rev-009",
		"As [REV-001](#rev-002) says.": "got REV-001 at #rev-002",
		"As [EV-001](#ev-001) says.":   "Expected an earlier evaluation or recorded evidence, got EV-001",
	} {
		if _, err := p.tryEvaluate("CHANGES_REQUESTED", judge("open", "REV-001"), judge("pass", "AC-01"), say("text", text)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", text, err)
		}
	}
	p.evaluate("CHANGES_REQUESTED", judge("open", "REV-001"), judge("pass", "AC-01"), say("text", "As [REV-009](../18-another/review.md#rev-009) says."))

	// An entry that the reviewer read is proof, whatever day another clock gave it.
	body := p.read(spec.Execution)
	p.write(spec.Execution, strings.ReplaceAll(body, time.Now().Format(time.DateOnly), "2999-01-01"))
	if d := p.document(spec.Review); !d.Valid() {
		t.Fatal(issues(d))
	}
	if edit := p.evaluate("CHANGES_REQUESTED", judge("open", "REV-001"), say("pass", "Seen in EV-001.", "AC-01")); len(edit.Warnings) != 0 {
		t.Fatal(edit.Warnings)
	}
	read := spec.Snapshot{Revision: "abc1234", Content: content}
	if edit, err := p.evaluateAt(read, read, "CHANGES_REQUESTED", judge("open", "REV-001"), say("pass", "Seen in EV-001.", "AC-01")); err != nil || !strings.Contains(strings.Join(edit.Warnings, "\n"), "EV-001 is not in this spec") {
		t.Fatal(err, edit.Warnings)
	}
	// Once the entry breaks its record, no claim can rest on it.
	p.write(spec.Execution, strings.Replace(p.read(spec.Execution), "- **Done** M01.TASK01", "- **Done** M01.TASK01 (REV-009)", 1))
	if d := p.document(spec.Review); d.State != markdown.Invalid || !strings.Contains(strings.Join(issues(d), "\n"), "Expected an earlier evaluation or recorded evidence, got EV-001") {
		t.Fatal(d.State, issues(d))
	}
}

// A transcription repeats old marks, so a claim cannot rest on it.
func TestArchivedEntryProvesNothing(t *testing.T) {
	p := reviewing(t, 1)
	p.record(entry("One timer wins", "done", "Moved from the plan.", "M01.TASK01")...)
	p.evaluate("APPROVED", say("pass", "Seen in EV-001.", "AC-01"))
	p.write(spec.Execution, strings.Replace(p.read(spec.Execution), "- **Done** M01.TASK01", "- **Archived** M01.TASK01", 1))
	p.readable()
	if d := p.document(spec.Review); !strings.Contains(strings.Join(issues(d), "\n"), "Expected an earlier evaluation or recorded evidence, got EV-001") {
		t.Fatal(issues(d))
	}
}

func TestReviewReportsWhatTheReviewerDidNotSay(t *testing.T) {
	p := reviewing(t, 1)
	p.evaluate("CHANGES_REQUESTED", raise("REV-001", "MAJOR", "Lock leaks"), raise("REV-002", "MINOR", "Rename"), judge("pass", "AC-01"))
	p.record(entry("The lock is closed", "done", "", "M01.TASK01")...)
	repair := entry("The lock is closed on every path", "pass", "One lock.", "M01.VAL01")
	repair[1].Findings = []string{"REV-001"}
	p.record(repair...)
	edit, err := p.evaluateAt(spec.Snapshot{Revision: "abc1234", Content: content, After: "EV-001"}, spec.Snapshot{Revision: "def5678", Content: strings.Replace(content, "a", "b", 1), After: "EV-002"},
		"CHANGES_REQUESTED", judge("pass", "AC-01"), say("checks", "I read EV-001, EV-009 and `EV-002`."))
	want := []string{
		"REV-001 stays open, and this evaluation does not mention it. A repair is recorded in EV-002",
		"REV-002 stays open, and this evaluation does not mention it",
		"The project changed after you started to read, and is now at def5678. This evaluation covers abc1234 and not what changed since",
		"EV-002 is newer than what you read. This evaluation does not cover it",
		"EV-009 is not in this spec, or cannot prove anything here, so it stays plain text",
	}
	if err != nil || !slices.Equal(edit.Warnings, want) {
		t.Fatalf("%v\n%s", err, strings.Join(edit.Warnings, "\n"))
	}
	if !strings.Contains(edit.Appended, "<!-- faber:reviewed content "+content+" after EV-001 -->") || !strings.Contains(edit.Appended, "I read [EV-001](execution.md#ev-001), EV-009 and `EV-002`.") {
		t.Fatal(edit.Appended)
	}
	if e := p.document(spec.Review).Evaluations[1]; e.Content != content || e.After != "EV-001" || e.Text != "" {
		t.Fatalf("%+v", e)
	}

	// A limit or a failure that names a finding is a word about it, and a repair
	// that an evaluation already judged is no news.
	edit = p.evaluate("CHANGES_REQUESTED", judge("partial", "REV-001"), broken("fail", "REV-001", "AC-01"), say("limit", "I did not look at REV-002."))
	if len(edit.Warnings) != 0 {
		t.Fatal(edit.Warnings)
	}
	edit = p.evaluate("CHANGES_REQUESTED", judge("pass", "AC-01"), say("limit", "I did not look at REV-002."))
	if !slices.Equal(edit.Warnings, []string{"REV-001 stays open, and this evaluation does not mention it"}) {
		t.Fatal(edit.Warnings)
	}
	if summary := strings.Split(p.read(spec.Review), "## 2. Evaluations")[0]; strings.Count(summary, "I did not look at") != 1 {
		t.Fatal(summary)
	}

	// Git could not read the project, before or now. No commit at all is an answer.
	read := spec.Snapshot{Revision: "abc1234", Content: content, After: "EV-002"}
	for _, unread := range []bool{true, false} {
		before, now := read, read
		if now.Content = ""; unread {
			before, now = now, before
		}
		edit, err := p.evaluateAt(before, now, "CHANGES_REQUESTED", judge("open", "REV-001", "REV-002"), judge("pass", "AC-01"))
		if err != nil || !slices.Equal(edit.Warnings, []string{"Faber cannot tell whether the project changed after you started to read. This evaluation covers abc1234"}) {
			t.Fatal(err, edit.Warnings)
		}
	}
	none := spec.Snapshot{After: "EV-002"}
	if edit, err := p.evaluateAt(none, none, "CHANGES_REQUESTED", judge("open", "REV-001", "REV-002"), judge("pass", "AC-01")); err != nil || len(edit.Warnings) != 0 {
		t.Fatal(err, edit.Warnings)
	}
	if edit, err := p.evaluateAt(none, read, "CHANGES_REQUESTED", judge("open", "REV-001", "REV-002"), judge("pass", "AC-01")); err != nil || len(edit.Warnings) != 1 || !strings.Contains(edit.Warnings[0], "The project changed after you started to read, and is now at abc1234. This evaluation covers no commit and not") {
		t.Fatal(err, edit.Warnings)
	}
}

func TestSnapshotComesBackAsItWent(t *testing.T) {
	content := "sha256:" + strings.Repeat("0a", 32)
	for text, want := range map[string]spec.Snapshot{
		"no commit":                            {},
		"37a1ee3 " + content + " after EV-046": {Revision: "37a1ee3", Content: content, After: "EV-046"},
		"37a1ee3, uncommitted " + content:      {Revision: "37a1ee3, uncommitted", Content: content},
		"no commit after EV-001":               {After: "EV-001"},
	} {
		got, err := spec.ParseSnapshot(text)
		if err != nil || got != want || got.String() != text {
			t.Errorf("%q: %+v %v", text, got, err)
		}
	}
	for _, text := range []string{"", "main", "37a1ee3 sha256:41d0", "37a1ee3 after EVAL-001", "37a1ee3 " + content + " ", "<b>"} {
		if _, err := spec.ParseSnapshot(text); err == nil || !strings.Contains(err.Error(), "--read") {
			t.Errorf("%q: %v", text, err)
		}
	}
}

// Old reviews were converted. They can lack what the command asks for, and a
// round that nobody finished has no verdict.
func TestReviewReadsConvertedEvaluations(t *testing.T) {
	p := reviewing(t, 2)
	review := func(verdict, more string) string {
		return `### EVAL-001

**Two timers race**

- **Verdict** ` + verdict + `
- **Reviewed** Unrecorded on Guide diff A` + more
	}
	const finding = `

#### Findings

##### REV-004

**` + "Double release of a seat that two timers hold at the same time, while a third one is still waiting for its turn" + `**

- **Severity** MAJOR

> Both timers won.

**Steps** Start two.

- **Fix** Lock.
`
	const results = `
#### Criteria

- **Passed** AC-01: seen.
- **Failed** AC-02: both won.

#### Checks

Two clients.
`
	compute := func(body string) *spec.Document {
		p.t.Helper()
		// The draft says that there is no evaluation. Take the lines that Faber asks for.
		p.write(spec.Review, strings.Replace(p.read(spec.Review), "## 2. Evaluations\n", "## 2. Evaluations\n\n"+body, 1))
		return p.document(spec.Review)
	}
	draft := p.read(spec.Review)
	for name, body := range map[string]string{
		"a finding without a place and a gap without a link": review("CHANGES_REQUESTED", strings.Replace(finding, "> Both", "Both", 1)+results),
		"a round without a verdict":                          review("Unrecorded", "\n- **Limit** Nobody finished it.\n"),
	} {
		t.Run(name, func(t *testing.T) {
			p.write(spec.Review, draft)
			d := compute(body)
			// Only section 1 is behind.
			if len(d.Issues) != 1 || d.Issues[0].Code != "verdict" {
				t.Fatal(issues(d))
			}
		})
	}
	p.write(spec.Review, draft)
	if d := compute(review("CHANGES_REQUESTED", finding+results)); len(d.Issues) != 1 || !strings.Contains(d.Issues[0].Message, "Open the text of REV-004 with a sentence") {
		t.Fatal("a quote opened a finding", issues(d))
	}
}

func TestReviewRefusesHandEdits(t *testing.T) {
	p := reviewing(t, 2)
	p.check()
	p.evaluate("BLOCKED", say("limit", "One client."), raise("REV-001", "BLOCKER", "Race"), broken("fail", "REV-001", "AC-01"), say("pass", "Seen in EV-001.", "AC-02"))
	p.evaluate("APPROVED", judge("resolve", "REV-001"), judge("pass", "AC-01"), judge("carry", "AC-02"))
	body := p.read(spec.Review)
	at := strings.Index(body, "## 2. Evaluations")
	for name, c := range map[string]struct{ old, new, want string }{
		"a missing section":            {"## 2. Evaluations", "## 2. Rounds", "Expected the sections ## 1. Verdict and ## 2. Evaluations"},
		"text before the first":        {"## 2. Evaluations\n", "## 2. Evaluations\n\nNotes.\n", "Expected the evaluations under ## 2. Evaluations"},
		"a number that skips":          {"### EVAL-002", "### EVAL-003", "Expected ### EVAL-002 here"},
		"no title":                     {"**One timer wins**\n", "One timer wins\n", "Give EVAL-001 a visible title in bold"},
		"a verdict in small letters":   {"- **Verdict** BLOCKED", "- **Verdict** Blocked", "Expected - **Verdict** APPROVED"},
		"a phase":                      {"- **Limit** One client.", "- **Phase** local", "Open EVAL-001 with - **Verdict**"},
		"an impossible day":            {"- **Reviewed** 20", "- **Reviewed** 2026-02-31 on 20", "Expected - **Reviewed** YYYY-MM-DD on the revision, with a valid date"},
		"a comment by hand":            {"<!-- faber:reviewed content " + content + " after EV-001 -->", "<!-- faber:reviewed by Ana -->", "Only `faber review record` writes the comment"},
		"a word in the results":        {"- **Failed** AC-01", "- **PASS** AC-01", "with one of Failed, Missing, Deferred, Passed, Carried"},
		"a carried one without source": {"- **Carried** AC-02 from [EVAL-001](#eval-001)", "- **Carried** AC-02", "Write - **Carried** AC-01 from [EVAL-001](#eval-001)"},
		"a carried one from itself":    {"from [EVAL-001](#eval-001)", "from [EVAL-002](#eval-002)", "Expected an earlier evaluation"},
		"a decision with two places":   {"- **Resolved** [REV-001](#rev-001)", "- **Resolved** [REV-001](#rev-002)", "Link each ID once, to its own heading"},
		"a finding on a passed one":    {"- **Passed** AC-02:", "- **Passed** AC-02 ([REV-001](#rev-001)):", "Write - **Passed** AC-01: what was seen"},
		"a severity of its own":        {"- **Severity** BLOCKER", "- **Severity** HIGH", "Open REV-001 with - **Severity**"},
		"a finding without its text":   {"Two timers both won.\n\n", "", "Say what is wrong in REV-001 under its fields"},
		"a fix in the middle":          {"- **Fix** Compare and set.\n", "- **Fix** Compare and set.\n\nMore.\n", "Close REV-001 with - **Fix**"},
		"no checks":                    {"#### Checks\n", "", "EVAL-001 needs #### Checks"},
		"another part":                 {"#### Checks", "#### Next steps\n\nMerge.\n\n#### Checks", "EVAL-001 needs #### Checks"},
		"evidence nobody recorded":     {"Seen in [EV-001](execution.md#ev-001).", "Seen in [EV-009](execution.md#ev-009).", "Expected an earlier evaluation or recorded evidence, got EV-009"},
		"a citation and nothing else":  {"Seen in [EV-001](execution.md#ev-001).", "[EV-001](execution.md#ev-001).", "Say what was seen"},
		"a finding twice":              {"#### Findings\n\n- **Resolved**", "#### Findings\n\n- **Open** [REV-001](#rev-001): still there.\n- **Resolved**", "say one thing about REV-001"},
	} {
		t.Run(name, func(t *testing.T) {
			if !strings.Contains(body[at:], c.old) {
				t.Fatalf("the record has no %q:\n%s", c.old, body)
			}
			p.write(spec.Review, body[:at]+strings.Replace(body[at:], c.old, c.new, 1))
			d := p.document(spec.Review)
			if d.State != markdown.Invalid || !strings.Contains(strings.Join(issues(d), "\n"), c.want) {
				t.Fatalf("want %q, got %s %v", c.want, d.State, issues(d))
			}
			if _, err := p.tryEvaluate("APPROVED", judge("pass", "AC-01", "AC-02")); err == nil {
				t.Fatal("recorded over a broken review")
			}
		})
	}
	// Execution names findings of the review, and an evaluation names entries of
	// the execution: each one still finds the other when section 1 is behind.
	p.write(spec.Review, strings.Replace(body, "· resolved in", "· closed in", 1))
	if d := p.document(spec.Execution); !d.Valid() {
		t.Fatal(issues(d))
	}
}

func TestReviewKeepsTheLanguageAndTheLineEndings(t *testing.T) {
	p := reviewing(t, 1)
	if err := p.root.Remove(p.path(spec.Review)); err != nil {
		t.Fatal(err)
	}
	if err := (spec.Record{ID: id, Kind: spec.Review}).Create(p.root, spec.Options{Language: "pt-BR"}, false); err != nil {
		t.Fatal(err)
	}
	p.write(spec.Review, strings.ReplaceAll(p.read(spec.Review), "\n", "\r\n"))
	p.evaluate("APPROVED", raise("REV-001", "MINOR", "Nome antigo"), judge("pass", "AC-01"))
	p.evaluate("APPROVED", judge("resolve", "REV-001"), judge("carry", "AC-01"))
	body := p.read(spec.Review)
	if !strings.Contains(body, "- **Limit** nenhum declarado · [EVAL-002](#eval-002)\r\n") {
		t.Fatal(body)
	}
	if strings.Count(body, "\n") != strings.Count(body, "\r\n") {
		t.Fatal("mixed line endings")
	}
	for _, want := range []string{"## 1. Veredito", "### Achados", "resolvido em [EVAL-002]", "### Critérios", "### Histórico", "| Avaliação | Revisado | Veredito | Em aberto |", "## 2. Avaliações", "#### Verificação"} {
		if !strings.Contains(body, want) {
			t.Errorf("no %q in %s", want, body)
		}
	}
	if d := p.document(spec.Review); !d.Valid() {
		t.Fatal(issues(d))
	}
}

func TestReviewRefusesAConcurrentEdit(t *testing.T) {
	p := reviewing(t, 1)
	r := p.inspect()
	edits := []spec.ReviewEdit{say("title", "One timer wins"), say("verdict", "APPROVED"), judge("pass", "AC-01"), say("checks", "Two clients.")}
	change := spec.Change{Expected: r.Records[spec.Review].Digest}
	draft := p.read(spec.Review)
	for _, kind := range []string{spec.Requirements, spec.Plan, spec.Execution, spec.Review} {
		before := p.read(kind)
		p.write(kind, before+"\nA note by hand.\n")
		if _, err := r.RecordEvaluation(p.root, change, spec.Snapshot{}, spec.Snapshot{}, edits); err == nil || !strings.Contains(err.Error(), "concurrent edit") {
			t.Fatalf("%s: %v", kind, err)
		}
		p.write(kind, before)
	}
	change.Preview = true
	edit, err := r.RecordEvaluation(p.root, change, spec.Snapshot{}, spec.Snapshot{}, edits)
	if err != nil || !strings.Contains(edit.Appended, "### EVAL-001") || p.read(spec.Review) != draft {
		t.Fatal(edit, err)
	}
}

func TestFocusReview(t *testing.T) {
	p := reviewing(t, 2)
	if f, err := p.inspect().FocusReview(""); err != nil || f.NextFinding != "REV-001" || len(f.Evaluations) != 0 {
		t.Fatalf("%+v %v", f, err)
	}
	p.evaluate("BLOCKED", raise("REV-001", "BLOCKER", "Race"), broken("fail", "REV-001", "AC-01"), judge("pass", "AC-02"))
	p.evaluate("APPROVED", judge("resolve", "REV-001"), judge("pass", "AC-01"), judge("carry", "AC-02"))
	r := p.inspect()
	f, err := r.FocusReview("")
	if err != nil || len(f.Evaluations) != 2 || f.Evaluations[1].Verdict != "APPROVED" || len(f.Findings) != 1 || f.Findings[0].Evaluation != "EVAL-002" ||
		len(f.Criteria) != 2 || f.Criteria[1].Evaluation != "EVAL-001" || f.Criteria[1].Text != "" || f.NextFinding != "REV-002" {
		t.Fatalf("%+v %v", f, err)
	}
	lines := strings.Split(p.read(spec.Review), "\n")
	for id, want := range map[string]struct {
		opens      string
		statements []string
	}{
		"EVAL-001": {"### EVAL-001", nil},
		"EVAL-002": {"### EVAL-002", nil},
		"REV-001":  {"##### REV-001", []string{"EVAL-001 Failed", "EVAL-002 Resolved"}},
		"AC-02":    {"", []string{"EVAL-001 Passed", "EVAL-002 Carried"}},
	} {
		f, err := r.FocusReview(id)
		if err != nil {
			t.Fatal(id, err)
		}
		var said []string
		for _, s := range f.Item.Statements {
			said = append(said, s.Evaluation+" "+s.Word)
		}
		if !strings.HasPrefix(f.Item.Source, want.opens) || !slices.Equal(said, want.statements) {
			t.Fatalf("%s: %+v", id, f.Item)
		}
		if want.opens != "" && strings.Join(lines[f.Item.Line-1:f.Item.EndLine], "\n") != f.Item.Source {
			t.Fatalf("%s is not at L%d–L%d", id, f.Item.Line, f.Item.EndLine)
		}
	}
	if _, err := r.FocusReview("AC-09"); err == nil || !strings.Contains(err.Error(), "has no AC-09") {
		t.Fatal(err)
	}
	p.write(spec.Review, strings.Replace(p.read(spec.Review), "### EVAL-002", "### EVAL-003", 1))
	if f, err := p.inspect().FocusReview(""); err != nil || len(f.Issues) == 0 || len(f.Evaluations) != 0 {
		t.Fatalf("%+v %v", f, err)
	}
	if _, err := p.inspect().FocusReview("REV-001"); err == nil {
		t.Fatal("read an item of a broken review")
	}
}
