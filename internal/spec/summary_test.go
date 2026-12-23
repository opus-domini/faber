package spec_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/spec"
)

// The purpose of a spec is the first paragraph of the summary of its requirements,
// and only that paragraph: never a quote, a list, a fence or a later section.
func TestPurposeIsTheFirstParagraphOfTheSummary(t *testing.T) {
	p := newProject(t)
	draft := p.draft(spec.Requirements)
	const opening = "## 1. Problem and Scope (Including Out of Scope)\n\nUse a fake clock.\n"
	if !strings.Contains(draft, opening) {
		t.Fatalf("fixture has no %q", opening)
	}
	for name, c := range map[string]struct {
		section string
		want    []string
	}{
		"a paragraph of two lines":          {"\nExpire holds after\nfifteen minutes.\n\nLater words.\n", []string{"Expire holds after", "fifteen minutes."}},
		"after a quote, a list and a fence": {"\n> Quoted.\n\n- Listed.\n\n```\nplain code\n```\n\nThe purpose.\n", []string{"The purpose."}},
		"after a heading of its own":        {"\n### Context\n\nThe purpose.\n", []string{"The purpose."}},
		"a list that interrupts it":         {"\nThe purpose.\n- a list item\n", []string{"The purpose."}},
		"no paragraph in the first section": {"\n- Only a list.\n", nil},
	} {
		t.Run(name, func(t *testing.T) {
			body := strings.Replace(draft, opening, "## 1. Problem and Scope (Including Out of Scope)\n"+c.section, 1)
			p.write(spec.Requirements, body)
			d := p.document(spec.Requirements)
			if !d.Valid() {
				t.Fatal(issues(d))
			}
			lines := strings.Split(body, "\n")
			var got []string
			if d.Purpose.Start > 0 {
				got = lines[d.Purpose.Start-1 : d.Purpose.End-1]
			}
			if !slices.Equal(got, c.want) {
				t.Fatalf("purpose %+v is %q, want %q", d.Purpose, got, c.want)
			}
		})
	}
	// The status contract does not carry it.
	public, err := json.Marshal(p.document(spec.Requirements))
	if err != nil || strings.Contains(strings.ToLower(string(public)), "purpose") {
		t.Fatalf("status JSON changed: %s %v", public, err)
	}
}

// The passage of a finding is the text under its heading. It stops at the next
// heading of its level or above, and at a result or a decision of the evaluation.
func TestFindingEndsBeforeTheNextHeading(t *testing.T) {
	p := newProject(t)
	p.draft(spec.Requirements)
	p.draft(spec.Plan)
	first := strings.NewReplacer("**Revision** Confirm timeouts", "**Revision** first", "**Verdict** PENDING", "**Verdict** CHANGES_REQUESTED", "PENDING — Confirm timeouts", "PASS — native tests",
		"### 5.", "#### REV-001: Mutex released early [MAJOR]\n\nEvidence here.\n\n##### Details\n\nStill this finding.\n\n#### REV-002: Rename `held` [MINOR]\n\nSmall.\n\n### 5.").Replace(p.draft(spec.Review))
	second := `
## EVAL-002

- **Verdict** APPROVED
- **Date** 2026-12-15
- **Phase** local
- **Revision** second

### 1. Summary

Clock changes.

### 2. Verification

Tested locally.

### 3. Criteria

- AC-01: PASS — repeated

### 4. Findings

- REV-001: RESOLVED — released after the write
- REV-002: RESOLVED — renamed

#### REV-003: A late finding [MINOR]

Its body.

### 5. Follow-up

Recheck the open findings.

`
	third := `
## EVAL-003

- **Verdict** APPROVED
- **Date** 2026-12-16
- **Phase** local
- **Revision** third

### 1. Summary

Clock changes.

### 2. Verification

Tested locally.

### 3. Criteria

- AC-01: PASS — once more

### 4. Findings

- REV-003: RESOLVED — fixed


#### REV-004: The last words [MINOR]

The last finding.

### 5. Last steps

Recheck the open findings.

`
	review := first + second + third
	p.write(spec.Review, review)
	review = p.indexReview()
	d := p.document(spec.Review)
	if d.State != markdown.Recognized && d.State != markdown.Partial {
		t.Fatal(issues(d))
	}
	lines := strings.Split(review, "\n")
	at := func(prefix string) int {
		return 1 + slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, prefix) })
	}
	want := map[string]int{
		"REV-001": at("#### REV-002"),
		"REV-002": at("### 5."),
		"REV-003": at("### 5. Follow-up"),
		"REV-004": at("### 5. Last steps"),
	}
	if len(d.Findings) != len(want) {
		t.Fatalf("findings %+v", d.Findings)
	}
	for _, f := range d.Findings {
		if f.End != want[f.ID] {
			t.Errorf("%s ends at %d, want %d", f.ID, f.End, want[f.ID])
		}
		if lines[f.Line-1] != "#### "+f.ID+": "+f.Text+" ["+f.Severity+"]" {
			t.Errorf("%s starts at %q", f.ID, lines[f.Line-1])
		}
	}
	// The heading of a lower level stays inside REV-001.
	if details := at("##### Details"); details >= want["REV-001"] || details <= d.Findings[0].Line {
		t.Fatalf("details at %d outside %d..%d", details, d.Findings[0].Line, want["REV-001"])
	}
}

func TestSummarizeCountsAndTheLatestEvaluation(t *testing.T) {
	item := func(id string, checked bool) spec.Item { return spec.Item{ID: id, Checked: checked} }
	plan := &spec.Document{
		Report:     markdown.Report{State: markdown.Recognized},
		Milestones: []spec.Milestone{{Passage: spec.Passage{ID: "M01"}}, {Passage: spec.Passage{ID: "M02"}}},
		Items: []spec.Item{
			item("M01.TASK01", true), item("M01.VAL01", true), item("M01.CLOSE01", true),
			item("M02.TASK01", true), item("M02.VAL01", false), item("M02.VAL02", false), item("M02.CLOSE01", false),
		},
		Final: []spec.Item{{Text: "CI passes", Checked: true}, {Text: "Docs agree"}},
	}
	execution := &spec.Document{Report: markdown.Report{State: markdown.Recognized}, Evidence: []spec.Event{
		{Outcomes: []spec.Outcome{{Word: "Done", IDs: []string{"M01.TASK01"}}, {Word: "Passed", IDs: []string{"M01.VAL01", "M02.CLOSE01"}}}},
		{Outcomes: []spec.Outcome{{Word: "Reopened", IDs: []string{"M02.VAL01"}}, {Word: "Reopened", IDs: []string{"M02.VAL02"}}, {Word: "Also reopened", IDs: []string{"M02.CLOSE01"}}}},
		{Outcomes: []spec.Outcome{{Word: "Failed", IDs: []string{"M02.VAL02"}}, {Word: "Reopened", IDs: []string{"M02.VAL01"}}}},
		{Outcomes: []spec.Outcome{{Word: "Done", IDs: []string{"M02.TASK01"}}}},
	}}
	evaluation := func(complete bool) spec.Evaluation { return spec.Evaluation{Complete: complete} }
	review := &spec.Document{
		Report:      markdown.Report{State: markdown.Partial},
		Evaluations: []spec.Evaluation{evaluation(true), evaluation(true), evaluation(false)},
	}
	s := spec.Summarize(spec.Report{Records: map[string]*spec.Document{spec.Plan: plan, spec.Execution: execution, spec.Review: review}})
	if !s.Plan || s.Items != (spec.Progress{Marked: 4, Total: 7, Reopenings: 2}) || s.Final != (spec.Progress{Marked: 1, Total: 2}) {
		t.Fatalf("counts: %+v", s)
	}
	if want := []spec.Progress{{ID: "M01", Marked: 3, Total: 3}, {ID: "M02", Marked: 1, Total: 4, Reopenings: 2}}; !slices.Equal(s.Milestones, want) {
		t.Fatalf("milestones: %+v", s.Milestones)
	}
	if s.Reopenings["M02.VAL01"] != 2 || s.Reopenings["M02.VAL02"] != 1 || s.Reopenings["M02.CLOSE01"] != 1 || len(s.Reopenings) != 3 {
		t.Fatalf("reopenings: %v", s.Reopenings)
	}
	// The draft at the end is pending, and the latest completed evaluation is the one before it.
	if s.Latest != 1 || !s.Pending {
		t.Fatalf("latest %d, pending %v", s.Latest, s.Pending)
	}
	// A completed one after an incomplete one is the latest, and nothing is pending.
	review.Evaluations = []spec.Evaluation{evaluation(true), evaluation(false), evaluation(true)}
	if s := spec.Summarize(spec.Report{Records: map[string]*spec.Document{spec.Review: review}}); s.Latest != 2 || s.Pending || s.Plan {
		t.Fatalf("latest %d, pending %v, plan %v", s.Latest, s.Pending, s.Plan)
	}
	// A plan or a review the inspection cannot read counts nothing.
	for _, state := range []string{markdown.Invalid, markdown.Unrecognized, markdown.Absent} {
		plan.State, review.State = state, state
		s := spec.Summarize(spec.Report{Records: map[string]*spec.Document{spec.Plan: plan, spec.Execution: execution, spec.Review: review}})
		if s.Plan || s.Items != (spec.Progress{}) || len(s.Milestones) != 0 || s.Latest != -1 || s.Pending {
			t.Fatalf("%s: %+v", state, s)
		}
	}
	// A partial plan is not recognized either: its items may still change.
	plan.State = markdown.Partial
	if s := spec.Summarize(spec.Report{Records: map[string]*spec.Document{spec.Plan: plan}}); s.Plan {
		t.Fatalf("partial plan counted: %+v", s)
	}
}
