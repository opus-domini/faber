package spec_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/spec"
	"github.com/opus-domini/faber/pkg/faber"
)

func ids(items []spec.Part) (out []string) {
	for _, p := range items {
		out = append(out, p.ID)
	}
	return out
}

func edges(list []spec.Edge) (out []string) {
	for _, e := range list {
		out = append(out, e.Relation+" "+e.ID)
	}
	return out
}

// focusOn reads one item and proves that its lines hold its source.
func (p project) focusOn(kind, item string) spec.PartDetail {
	p.t.Helper()
	f, err := p.inspect().Focus(kind, item)
	if err != nil {
		p.t.Fatal(item, err)
	}
	if f.Item.Line > 0 {
		lines := strings.Split(p.read(kind), "\n")
		if got := strings.TrimRight(strings.Join(lines[f.Item.Line-1:f.Item.EndLine], "\n"), "\r\n"); got != f.Item.Source || !strings.Contains(got, item) {
			p.t.Fatalf("%s is not at L%d–L%d:\n%s", item, f.Item.Line, f.Item.EndLine, f.Item.Source)
		}
	}
	return *f.Item
}

func TestFocusFollowsLinksBothWays(t *testing.T) {
	p := newProject(t)
	p.draft(spec.Research)
	p.write(spec.Research, clocks)
	p.write(spec.Requirements, p.draft(spec.Requirements)+question+strings.Replace(answer, "Choose ELK", "Choose ELK [REC-02](research.md)", 1))
	p.write(spec.Plan, strings.Replace(p.draft(spec.Plan), "M01.TASK01:", "M01.TASK01 (IMP-01):", 1))
	f, err := p.inspect().Focus(spec.Requirements, "")
	if err != nil || !slices.Equal(ids(f.Items), []string{"FR-01", "NFR-01", "AC-01", "IMP-01", "Q-01", "DEC-01"}) || f.Approval == nil {
		t.Fatalf("%+v %v", f, err)
	}
	for _, tc := range []struct {
		kind, id        string
		links, incoming []string
	}{
		{spec.Requirements, "FR-01", nil, []string{"Covers AC-01", "Affects Q-01", "Affects DEC-01"}},
		{spec.Requirements, "AC-01", []string{"Covers FR-01", "Covers NFR-01"}, []string{"Validates M01.VAL01"}},
		{spec.Requirements, "IMP-01", nil, []string{"Addresses M01.TASK01"}},
		{spec.Requirements, "DEC-01", []string{"Cites REC-02", "Affects FR-01", "Answers Q-01"}, nil},
		{spec.Research, "REC-02", []string{"Rests on REF-01", "Rests on REF-02"}, []string{"Cites DEC-01"}},
		{spec.Plan, "M01.VAL01", []string{"Validates AC-01"}, nil},
	} {
		item := p.focusOn(tc.kind, tc.id)
		if !slices.Equal(edges(item.Links), tc.links) || !slices.Equal(edges(item.Incoming), tc.incoming) {
			t.Errorf("%s: %v and %v", tc.id, edges(item.Links), edges(item.Incoming))
		}
	}
	if _, err := p.inspect().Focus(spec.Requirements, "FR-09"); !errors.Is(err, faber.ErrUsage) || !strings.Contains(err.Error(), "has no FR-09") {
		t.Fatal(err)
	}
	if _, err := p.inspect().Focus(spec.Execution, ""); err == nil {
		t.Fatal("listed a record that is not there")
	}
	// A reader who has to repair a record still sees what it holds.
	p.write(spec.Requirements, strings.Replace(p.read(spec.Requirements), "AC-01 (FR-01, NFR-01)", "AC-01 (FR-01, NFR-07)", 1))
	if f, err := p.inspect().Focus(spec.Requirements, "FR-01"); err != nil || len(f.Issues) == 0 || !strings.HasPrefix(f.Item.Source, "- FR-01") || len(f.Item.Links) != 0 {
		t.Fatalf("%+v %v", f, err)
	}
}

func TestFocusExecution(t *testing.T) {
	p := newProject(t)
	p.draft(spec.Requirements)
	p.draft(spec.Plan)
	p.draft(spec.Execution)
	p.record(entry("The clock is read once", "done", "One call remains.", "M01.TASK01")...)
	f, err := p.inspect().Focus(spec.Execution, "")
	if err != nil || !slices.Equal(ids(f.Items), []string{"M01.TASK01", "M01.VAL01", "M01.CLOSE01", "FINAL01", "FINAL02", "EV-001"}) ||
		f.Items[0].State != "Done" || f.Items[0].In != "EV-001" || f.Items[1].State != "Open" || f.Items[5].Text != "The clock is read once" {
		t.Fatalf("%+v %v", f, err)
	}
	if item := p.focusOn(spec.Execution, "M01.TASK01"); len(item.Statements) != 1 || item.Statements[0].In != "EV-001" || item.Statements[0].Word != "Done" || item.Statements[0].Text != "One call remains." {
		t.Fatalf("%+v", item)
	}
	if item := p.focusOn(spec.Execution, "EV-001"); !strings.HasSuffix(item.Source, "- **Done** M01.TASK01: One call remains.") {
		t.Fatalf("%+v", item)
	}
}

func TestFocusReview(t *testing.T) {
	p := reviewing(t, 2)
	if f, err := p.inspect().Focus(spec.Review, ""); err != nil || len(f.Items) != 0 {
		t.Fatalf("%+v %v", f, err)
	}
	p.evaluate("blocked", raise("REV-001", "blocker", "Race"), broken("fail", "REV-001", "AC-01"), judge("pass", "AC-02"))
	p.evaluate("approved", judge("resolve", "REV-001"), judge("pass", "AC-01"), judge("carry", "AC-02"))
	f, err := p.inspect().Focus(spec.Review, "")
	if err != nil || !slices.Equal(ids(f.Items), []string{"EVAL-001", "EVAL-002", "REV-001", "AC-01", "AC-02"}) || f.Items[1].State != "approved" ||
		f.Items[2].In != "EVAL-002" || f.Items[2].Severity != "blocker" || f.Items[4].In != "EVAL-001" {
		t.Fatalf("%+v %v", f, err)
	}
	for id, want := range map[string][]string{
		"EVAL-001": nil,
		"REV-001":  {"EVAL-001 Failed", "EVAL-002 Resolved"},
		"AC-02":    {"EVAL-001 Passed", "EVAL-002 Carried"},
	} {
		var said []string
		for _, s := range p.focusOn(spec.Review, id).Statements {
			said = append(said, s.In+" "+s.Word)
		}
		if !slices.Equal(said, want) {
			t.Errorf("%s: %v", id, said)
		}
	}
	p.write(spec.Review, strings.Replace(p.read(spec.Review), "### EVAL-002", "### EVAL-003", 1))
	if f, err := p.inspect().Focus(spec.Review, ""); err != nil || len(f.Issues) == 0 || len(f.Items) != 0 {
		t.Fatalf("%+v %v", f, err)
	}
	if _, err := p.inspect().Focus(spec.Review, "REV-001"); err == nil {
		t.Fatal("read an item of a broken review")
	}
}
