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
	review := &spec.Document{Report: markdown.Report{State: markdown.Recognized}, Evaluations: make([]spec.Evaluation, 3)}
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
	if s.Latest != 2 {
		t.Fatalf("latest %d", s.Latest)
	}
	// A plan or a review the inspection cannot read counts nothing.
	for _, state := range []string{markdown.Invalid, markdown.Unrecognized, markdown.Absent} {
		plan.State, review.State = state, state
		s := spec.Summarize(spec.Report{Records: map[string]*spec.Document{spec.Plan: plan, spec.Execution: execution, spec.Review: review}})
		if s.Plan || s.Items != (spec.Progress{}) || len(s.Milestones) != 0 || s.Latest != -1 {
			t.Fatalf("%s: %+v", state, s)
		}
	}
	// A partial record is not recognized either: a plan may still change, and a review has no evaluation.
	plan.State, review.State, review.Evaluations = markdown.Partial, markdown.Partial, nil
	if s := spec.Summarize(spec.Report{Records: map[string]*spec.Document{spec.Plan: plan, spec.Review: review}}); s.Plan || s.Latest != -1 {
		t.Fatalf("partial record counted: %+v", s)
	}
}
