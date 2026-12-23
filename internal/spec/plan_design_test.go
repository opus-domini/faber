package spec_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/spec"
)

// designedPlan states everything a plan can say outside its declarations.
func designedPlan(p project) string {
	p.t.Helper()
	p.draft(spec.Requirements)
	plan := strings.NewReplacer(
		"- **Branch** Confirm timeouts", "- **Branch** `expiry`, from `main`",
		"### Boundaries\n\nUse a fake clock.\n", "### Boundaries\n\nTwo parts change.\n\n- **`internal/clock`** — Owns the time\n  and nothing else.\n- **Desk** — Reads it.\n",
		"### Open risks\n", "### Open risks\n\n- A clock can drift\n  between hosts.\n- Nobody watches the queue.\n",
		"### M01: Confirm timeouts\n", "### M01: Confirm timeouts\n\n- **Delivers** Late requests are refused.\n",
	).Replace(p.draft(spec.Plan))
	p.write(spec.Plan, plan)
	return plan
}

func TestPlanStatesItsDesign(t *testing.T) {
	p := newProject(t)
	plan := designedPlan(p)
	line := func(text string) int {
		before, _, ok := strings.Cut(plan, text)
		if !ok {
			t.Fatal("no such text", text, plan)
		}
		return strings.Count(before, "\n") + 1
	}
	d := p.document(spec.Plan)
	if !d.Valid() {
		t.Fatal(d.Issues)
	}
	if d.Branch == nil || *d.Branch != (spec.Rule{Line: line("- **Branch**"), Text: "`expiry`, from `main`"}) {
		t.Error("branch", d.Branch)
	}
	if want := []spec.Boundary{{"internal/clock", "Owns the time and nothing else.", line("- **`internal/clock`**")}, {"Desk", "Reads it.", line("- **Desk**")}}; !slices.Equal(d.Boundaries, want) {
		t.Error("boundaries", d.Boundaries)
	}
	if want := []spec.Rule{{Line: line("- A clock"), Text: "A clock can drift between hosts."}, {Line: line("- Nobody"), Text: "Nobody watches the queue."}}; !slices.Equal(d.OpenRisks, want) {
		t.Error("open risks", d.OpenRisks)
	}
	if m := d.Milestones[0]; m.Delivers == nil || *m.Delivers != (spec.Rule{Line: line("- **Delivers**"), Text: "Late requests are refused."}) {
		t.Error("milestone", m)
	}
	if v := p.inspect().ViewApproval(spec.Plan, noVersion); !slices.Equal(v.OpenRisks, d.OpenRisks) {
		t.Error("the decision does not show what the plan accepts", v.OpenRisks)
	}
	for _, tc := range []struct{ name, old, new, state, code string }{
		{"without a branch", "- **Branch** `expiry`, from `main`\n", "", markdown.Recognized, ""},
		{"without a delivery", "- **Delivers** Late requests are refused.\n", "", markdown.Recognized, ""},
		{"without risks", "\n- A clock can drift\n  between hosts.\n- Nobody watches the queue.\n", "", markdown.Recognized, ""},
		{"placeholder branch", "`expiry`, from `main`", "...", markdown.Partial, "incomplete"},
		{"placeholder role", "— Reads it.", "— ...", markdown.Partial, "incomplete"},
		{"placeholder risk", "- Nobody watches the queue.", "- ...", markdown.Partial, "incomplete"},
		{"branch below prose", "- **Branch** `expiry`", "Start small.\n\n- **Branch** `expiry`", markdown.Invalid, "field"},
		{"two branches", "from `main`\n", "from `main`\n- **Branch** `other`\n", markdown.Invalid, "field"},
		{"delivery on two lines", "Late requests are refused.", "Late requests\n  are refused.", markdown.Invalid, "field"},
		{"boundary without a role", "**Desk** — Reads it.", "Desk reads it.", markdown.Invalid, "boundary"},
		{"boundary twice", "**Desk**", "**internal/clock**", markdown.Invalid, "boundary"},
		{"risk as prose", "- Nobody watches the queue.", "\nNobody watches the queue.", markdown.Invalid, "risk"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if !strings.Contains(plan, tc.old) {
				t.Fatal("nothing to replace", tc.old)
			}
			p.write(spec.Plan, strings.Replace(plan, tc.old, tc.new, 1))
			d := p.document(spec.Plan)
			if d.State != tc.state || tc.code != "" && (len(d.Issues) != 1 || d.Issues[0].Code != tc.code) {
				t.Fatal(d.State, d.Issues)
			}
		})
	}
}

func noVersion(string, func([]byte) bool) ([]byte, error) { return nil, nil }

func TestPlanFieldsAreEditedAlone(t *testing.T) {
	field := func(op, name, old, text string) spec.DraftEdit {
		return spec.DraftEdit{Op: op, Field: name, Old: old, New: text}
	}
	delivers := func(op, old, text string) spec.DraftEdit {
		e := field(op, "delivers", old, text)
		e.Parent = "M01"
		return e
	}
	boundary := func(op, name, old, text string) spec.DraftEdit {
		e := field(op, "boundary", old, text)
		e.Name = name
		return e
	}
	for _, ending := range []string{"\n", "\r\n"} {
		p := newProject(t)
		p.draft(spec.Requirements)
		start := strings.Replace(p.draft(spec.Plan), "### Boundaries\n\nUse a fake clock.\n", "### Boundaries\n", 1)
		p.write(spec.Plan, strings.ReplaceAll(start, "\n", ending))
		for _, step := range []struct {
			edit              spec.DraftEdit
			id, gone, written string
		}{
			{field("set-field", "branch", "Confirm timeouts", "`expiry`"), "branch", "- **Branch** Confirm timeouts", "Order\n\n- **Branch** `expiry`\n\nUse a fake clock.\n"},
			{field("set-section", "strategy", "Use a fake clock.", "Test first."), "strategy", "", "- **Branch** `expiry`\n\nTest first.\n"},
			{field("clear-field", "branch", "`expiry`", ""), "branch", "**Branch**", "Order\n\nTest first.\n"},
			{field("set-field", "branch", "", "`cutoff`"), "branch", "", "Order\n\n- **Branch** `cutoff`\n\nTest first.\n"},
			{boundary("set-field", "internal/clock", "", "Owns the time."), "boundary:internal/clock", "", "### Boundaries\n\n- **internal/clock** — Owns the time.\n\n### Decisions\n"},
			{boundary("set-field", "Desk", "", "Reads it."), "boundary:Desk", "", "Owns the time.\n- **Desk** — Reads it.\n\n### Decisions\n"},
			{boundary("set-field", "internal/clock", "Owns the time.", "Owns every clock."), "boundary:internal/clock", "Owns the time.", "- **internal/clock** — Owns every clock.\n- **Desk**"},
			{boundary("clear-field", "internal/clock", "Owns every clock.", ""), "boundary:internal/clock", "internal/clock", "### Boundaries\n\n- **Desk** — Reads it.\n"},
			{field("set-section", "risks", "", "- A clock can drift."), "risks", "", "### Open risks\n\n- A clock can drift.\n\n## 4."},
			{delivers("set-field", "", "Late requests are refused."), "M01.delivers", "", "### M01: Confirm timeouts\n\n- **Delivers** Late requests are refused.\n\nUse a fake clock.\n"},
			{delivers("clear-field", "Late requests are refused.", ""), "M01.delivers", "**Delivers**", "### M01: Confirm timeouts\n\nUse a fake clock.\n"},
		} {
			got, err := p.inspect().PrepareDraft(spec.Plan, step.edit)
			if err != nil {
				t.Fatalf("%+v: %v", step.edit, err)
			}
			text := strings.ReplaceAll(got.Source, "\r\n", "\n")
			if got.ID != step.id || got.Target != step.edit.Field || !strings.Contains(text, step.written) || step.gone != "" && strings.Contains(text, step.gone) {
				t.Fatalf("%+v: %s %s\n%s", step.edit, got.ID, got.Target, text)
			}
			if strings.Count(got.Source, "\r\n") != strings.Count(got.Source, "\n")*strings.Count(ending, "\r") {
				t.Fatalf("%+v mixed the line endings", step.edit)
			}
			p.write(spec.Plan, got.Source)
		}
		before := p.read(spec.Plan)
		for name, edit := range map[string]spec.DraftEdit{
			"stale value":           field("set-field", "branch", "`expiry`", "`other`"),
			"nothing to clear":      delivers("clear-field", "", ""),
			"unknown milestone":     {Op: "set-field", Field: "delivers", Parent: "M09", New: "Nothing."},
			"unknown field":         field("set-field", "status", "", "approved"),
			"two lines":             field("set-field", "branch", "`cutoff`", "`a`\n- **Branch** `b`"),
			"markup in a name":      boundary("set-field", "**Desk**", "", "Reads."),
			"no name":               boundary("set-field", "", "", "Reads."),
			"empty value":           boundary("set-field", "API", "", "..."),
			"prose instead of list": field("set-section", "risks", "- A clock can drift.", "A clock can drift."),
			"branch in the prose":   field("set-section", "strategy", "Test first.", "Test first.\n\n- **Branch** `b`"),
		} {
			if got, err := p.inspect().PrepareDraft(spec.Plan, edit); err == nil || got.Source != "" || p.read(spec.Plan) != before {
				t.Errorf("%s was accepted: %+v", name, got)
			}
		}
		// A part that is not there and a value that changed need different answers.
		for want, edit := range map[string]spec.DraftEdit{
			"the plan has no boundary:Warehouse": boundary("clear-field", "Warehouse", "Counts the seats.", ""),
			"stale text for branch":              field("clear-field", "branch", "`expiry`", ""),
			"stale text for risks":               field("clear-section", "risks", "- The network can fail.", ""),
			`plan has no field "docs"`:           field("set-section", "docs", "", "Update the guide."),
		} {
			if _, err := p.inspect().PrepareDraft(spec.Plan, edit); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("want %q, got %v", want, err)
			}
		}
	}
}

func TestPlanKeepsAMilestoneThatDelivers(t *testing.T) {
	p := newProject(t)
	p.draft(spec.Requirements)
	p.draft(spec.Plan)
	apply := func(op spec.DraftEdit) error {
		got, err := p.inspect().PrepareDraft(spec.Plan, op)
		if err == nil {
			p.write(spec.Plan, got.Source)
		}
		return err
	}
	for _, op := range []spec.DraftEdit{
		{Op: "add", Kind: "M", Text: "Tell the desk"},
		{Op: "set-field", Field: "delivers", Parent: "M02", New: "The desk knows."},
	} {
		if err := apply(op); err != nil {
			t.Fatal(err)
		}
	}
	remove := spec.DraftEdit{Op: "remove", ID: "M02", Old: "Tell the desk"}
	if err := apply(remove); err == nil || !strings.Contains(err.Error(), "M02.delivers") {
		t.Fatal("removed a milestone with its delivery", err)
	}
	if err := apply(spec.DraftEdit{Op: "clear-field", Field: "delivers", Parent: "M02", Old: "The desk knows."}); err != nil {
		t.Fatal(err)
	}
	if err := apply(remove); err != nil {
		t.Fatal(err)
	}
}

func TestDecisionsNameTheAlternativeAndWhenToRevisit(t *testing.T) {
	p := newProject(t)
	p.draft(spec.Requirements)
	op := ownerDecision()
	op.Alternative, op.RevisitWhen = "A strict comparison needs no second clock.", "A partner asks for seconds."
	got, err := p.inspect().PrepareChoice(spec.Requirements, op)
	const written = "\n\n**Why** Both clients agree at noon.\n\n**Alternative** A strict comparison needs no second clock.\n\n**Revisit when** A partner asks for seconds.\n"
	if err != nil || !strings.Contains(got.Source, written) {
		t.Fatal(err, got.Source)
	}
	p.write(spec.Requirements, got.Source)
	c := p.document(spec.Requirements).Choices[0]
	if c.State != "recorded" || c.Condition != "" || c.Fields["Alternative"] != op.Alternative || c.Fields["Revisit when"] != op.RevisitWhen {
		t.Fatal("a condition turned a decision into a deferral", c)
	}
	amendment := proposeAmendment()
	amendment.Alternative = "Keep the rule."
	rejectChoice(p, spec.Requirements, amendment)
}

func TestRecordWarnsAboutAnEarlierOpenClosure(t *testing.T) {
	p := newProject(t)
	p.draft(spec.Requirements)
	plan := p.draft(spec.Plan)
	start, end := strings.Index(plan, "### M01:"), strings.Index(plan, "## 5.")
	p.write(spec.Plan, plan[:end]+strings.ReplaceAll(plan[start:end], "M01", "M02")+plan[end:])
	p.draft(spec.Execution)
	done := func(ids ...string) []string {
		t.Helper()
		r := p.inspect()
		edit, err := r.Record(p.root, spec.Change{Expected: r.Records[spec.Execution].Digest, Phase: "local", Revision: "working-diff"},
			spec.Batch{Done: ids, Evidence: "Checked."})
		if err != nil {
			t.Fatal(err)
		}
		return edit.Warnings
	}
	if got := done("M01.TASK01"); got != nil {
		t.Fatal("a milestone warned about itself", got)
	}
	if got := done("M02.TASK01"); !slices.Equal(got, []string{"M01 is not closed yet. Open: M01.CLOSE01"}) {
		t.Fatal(got)
	}
	if got := done("M01.VAL01", "M01.CLOSE01"); got != nil {
		t.Fatal(got)
	}
	if got := done("FINAL01"); !slices.Equal(got, []string{"M02 is not closed yet. Open: M02.CLOSE01"}) {
		t.Fatal(got)
	}
}
