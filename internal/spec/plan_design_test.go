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
		"### Parts\n\nUse a fake clock.\n", "### Parts\n\nTwo parts change.\n\n- **`internal/clock`** — Owns the time\n  and nothing else.\n- **Desk** — Reads it.\n",
		"\n- **Confirm timeouts** — Confirm timeouts\n", "",
		"### Open risks\n\n- Confirm timeouts\n", "### Open risks\n\n- A clock can drift\n  between hosts.\n- Nobody watches the queue.\n",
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
	if want := []spec.PlanPart{{"internal/clock", "Owns the time and nothing else.", line("- **`internal/clock`**")}, {"Desk", "Reads it.", line("- **Desk**")}}; !slices.Equal(d.Parts, want) {
		t.Error("parts", d.Parts)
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
		{"no risk known", "- A clock can drift\n  between hosts.\n- Nobody watches the queue.\n", "None known.\n", markdown.Recognized, ""},
		{"no word about risks", "### Open risks\n\n- A clock can drift\n  between hosts.\n- Nobody watches the queue.\n", "", markdown.Partial, "incomplete"},
		{"empty risks", "\n- A clock can drift\n  between hosts.\n- Nobody watches the queue.\n", "", markdown.Partial, "incomplete"},
		{"no parts", "### Parts\n\nTwo parts change.\n\n- **`internal/clock`** — Owns the time\n  and nothing else.\n- **Desk** — Reads it.\n", "", markdown.Partial, "incomplete"},
		{"placeholder branch", "`expiry`, from `main`", "...", markdown.Partial, "incomplete"},
		{"placeholder role", "— Reads it.", "— ...", markdown.Partial, "incomplete"},
		{"placeholder risk", "- Nobody watches the queue.", "- ...", markdown.Partial, "incomplete"},
		{"branch below prose", "- **Branch** `expiry`", "Start small.\n\n- **Branch** `expiry`", markdown.Invalid, "field"},
		{"branch without a list", "- **Branch** `expiry`", "**Branch:** `expiry`", markdown.Invalid, "field"},
		{"branch with a colon", "- **Branch** `expiry`", "- **Branch:** `expiry`", markdown.Invalid, "field"},
		{"two branches", "from `main`\n", "from `main`\n- **Branch** `other`\n", markdown.Invalid, "field"},
		{"delivery on two lines", "Late requests are refused.", "Late requests\n  are refused.", markdown.Invalid, "field"},
		{"part without a role", "**Desk** — Reads it.", "Desk reads it.", markdown.Invalid, "part"},
		{"part twice", "**Desk**", "**internal/clock**", markdown.Invalid, "part"},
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

func TestDecisionsNameTheAlternativeAndWhenToRevisit(t *testing.T) {
	p := newProject(t)
	base := p.draft(spec.Requirements)
	decided := strings.Replace(answer, "- **Answers** [Q-01](#q-01)\n", "", 1)
	p.write(spec.Requirements, base+decided+"\n**Alternative** A strict comparison needs no second clock.\n\n**Revisit when** A partner asks for seconds.\n")
	d := p.document(spec.Requirements)
	if !d.Valid() {
		t.Fatal(d.Issues)
	}
	c := d.Choices[0]
	if c.State != "recorded" || c.Condition != "" || c.Fields["Alternative"] != "A strict comparison needs no second clock." || c.Fields["Revisit when"] != "A partner asks for seconds." {
		t.Fatal("a condition turned a decision into a deferral", c)
	}
}

// A label in another form would leave the record without the text below it.
func TestChoiceLabelsInAnotherForm(t *testing.T) {
	p := newProject(t)
	base := p.draft(spec.Requirements)
	decided := strings.Replace(answer, "- **Answers** [Q-01](#q-01)\n", "", 1)
	for body, label := range map[string]string{
		decided + "\n**Alternative:** A strict comparison.\n":                              "Alternative",
		decided + "\n**Alternative**: A strict comparison.\n":                              "Alternative",
		decided + "\nRevisit when: A partner asks for seconds.\n":                          "Revisit when",
		strings.Replace(question, "**Suggested** ", "**suggested** ", 1):                   "Suggested",
		strings.Replace(question, "**Impact** Diagrams", "**Impact:** Diagrams", 1) + "\n": "Impact",
	} {
		p.write(spec.Requirements, base+body)
		if d := p.document(spec.Requirements); d.Valid() || !strings.Contains(strings.Join(issues(d), "\n"), "Open the paragraph with **"+label+"**, without a colon") {
			t.Errorf("%q: %v", body, d.Issues)
		}
	}
	p.write(spec.Requirements, base+decided+"\nWhy the clock? Alternatives were weak, and the impact is small.\n")
	if d := p.document(spec.Requirements); !d.Valid() {
		t.Error("a sentence is no label", d.Issues)
	}
}

func TestRecordWarnsAboutAnEarlierOpenClosure(t *testing.T) {
	p := newProject(t)
	p.draft(spec.Requirements)
	plan := p.draft(spec.Plan)
	start, end := strings.Index(plan, "### M01:"), strings.Index(plan, "## 5.")
	p.write(spec.Plan, plan[:end]+strings.ReplaceAll(plan[start:end], "M01", "M02")+plan[end:])
	p.draft(spec.Execution)
	mark := func(op string, ids ...string) []string {
		t.Helper()
		return p.record(entry("Checked", op, "Checked.", ids...)...).Warnings
	}
	if got := mark("done", "M01.TASK01"); got != nil {
		t.Fatal("a milestone warned about itself", got)
	}
	if got := mark("done", "M02.TASK01"); !slices.Equal(got, []string{"M01 is not closed yet. Open: M01.VAL01, M01.CLOSE01"}) {
		t.Fatal(got)
	}
	if got := mark("pass", "M01.VAL01", "M01.CLOSE01"); got != nil {
		t.Fatal(got)
	}
	if got := mark("pass", "FINAL01"); !slices.Equal(got, []string{"M02 is not closed yet. Open: M02.VAL01, M02.CLOSE01"}) {
		t.Fatal(got)
	}
}
