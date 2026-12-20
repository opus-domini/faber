package spec

import (
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/markdown"
)

func requirementsGraph(src string) Report {
	return InspectSnapshot(draftID, map[string]string{Record{draftID, Requirements}.Path(): src})
}

func applySubjects(t *testing.T, source string, ops ...RequirementOperation) string {
	t.Helper()
	r := requirementsGraph(source)
	edit, err := r.PrepareRequirements(ops)
	if err != nil {
		t.Fatalf("request %+v on %s: %v", ops, source, err)
	}
	if string(r.Records[Requirements].source) != source || len(edit.Changes) != len(ops) {
		t.Fatalf("original or count changed: %+v", edit)
	}
	result := requirementsGraph(edit.Result())
	if !inspectable(result.Records[Requirements]) || result.Records[Requirements].Digest != edit.After {
		t.Fatal(edit.Result())
	}
	return edit.Result()
}

func blockedSubject(t *testing.T, r Report, op RequirementOperation, terms ...string) {
	t.Helper()
	before := r.Records[Requirements].Source()
	result, err := r.PrepareRequirements([]RequirementOperation{op})
	if err == nil || result.Result() != "" || r.Records[Requirements].Source() != before {
		t.Fatal(op, err, result)
	}
	for _, term := range terms {
		if !strings.Contains(err.Error(), term) {
			t.Fatalf("expected %q in %v", term, err)
		}
	}
}

func TestAuthorDependencies(t *testing.T) {
	t.Run("protect both ends of every link", testProtectedLinks)
	t.Run("explain every inbound relation and uncertain plans", func(t *testing.T) {
		source := cellDraft + `
#### DEC-01

**Use one clock**

- Affects FR-01
- **Decided by** Owner
- **Date** 2026-12-18

Read the authoritative source.
`
		op := RequirementOperation{Op: "remove", ID: "FR-01", Old: "Clock source."}
		g := requirementsGraph(source)
		blockedSubject(t, g, op, "Covers", "AC-10", "Affects", "DEC-01")
		g.Records[Plan].State = Unreadable
		blockedSubject(t, g, op, "unreadable", "Unknown dependencies", "DEC-01", "AC-10")
		prior := ChoiceEdit{Op: "supersede", ID: "DEC-01", Actor: "Owner", Date: "2026-12-19", Source: "Minutes", Title: "Read both", Why: "A second clock detects drift.", Affects: []string{"FR-02"}}
		next := applySubjects(t, source, RequirementOperation{Op: prior.Op, ID: prior.ID, Choice: &prior})
		if !strings.Contains(next, "#### DEC-02") || !strings.Contains(next, "Supersedes [DEC-01]") || !strings.Contains(next, "Read the authoritative source.") {
			t.Fatal(next)
		}
		blockedSubject(t, requirementsGraph(next), op, "Affects", "DEC-01")
	})
	t.Run("explicit unlink and remove only the selected rule", func(t *testing.T) {
		source := strings.NewReplacer("- FR-03 (G-01):", "- FR-03:", "IMP-01:", "IMP-01 (FR-03): **CLI** —").Replace(cellDraft)
		unlink := RequirementOperation{Op: "unlink", ID: "IMP-01", Target: "FR-03"}
		remove := RequirementOperation{Op: "remove", ID: "FR-03", Old: "Run behavior checks."}
		blockedSubject(t, requirementsGraph(source), remove, "Sourced from", "IMP-01")
		result := applySubjects(t, source, unlink, remove)
		want := strings.NewReplacer("## 1.", "- Retired: FR-03\n\n## 1.", "- FR-03: Run behavior checks.\n", "", "IMP-01 (FR-03):", "IMP-01:").Replace(source)
		if result != want {
			t.Fatalf("unexpected neighboring text: %s", result)
		}
		for _, id := range []string{"FR-03", "IMP-01"} {
			protected := source + "\n#### Q-01\n\n**Keep it?**\n\n- **For** Owner\n- Affects " + id + "\n\n**Impact** The terms change.\n"
			if edit, err := requirementsGraph(protected).PrepareRequirements([]RequirementOperation{unlink, remove}); err == nil || edit.Result() != "" {
				t.Fatal("escaped open question", id, err)
			}
		}
	})
	t.Run("similar responses and distinct links", func(t *testing.T) {
		base := cellDraft + "\n- RISK-01: Late payment.\n  - Mitigation (FR-01): Compare the clock.\n  - Mitigation (FR-02): Compare the clock twice.\n  - Check (AC-10): Reproduce the error.\n"
		unlink := RequirementOperation{Op: "unlink-response", ID: "RISK-01", Kind: "Mitigation", Old: "Compare the clock.", Target: "FR-01"}
		replace := RequirementOperation{Op: "replace-response", ID: "RISK-01", Kind: "Mitigation", Old: "Compare the clock.", New: "Sample a monotonic clock."}
		got := applySubjects(t, base, unlink, replace)
		if reverse := applySubjects(t, base, replace, unlink); reverse != got {
			t.Fatal(reverse, got)
		}
		if want := strings.Replace(base, "(FR-01): Compare the clock.", ": Sample a monotonic clock.", 1); got != strings.Replace(want, "Mitigation :", "Mitigation:", 1) {
			t.Fatal(got)
		}
		blockedSubject(t, requirementsGraph(strings.Replace(base, "clock twice.", "clock.", 1)), replace, "ambiguous")
		blockedSubject(t, requirementsGraph(base), RequirementOperation{Op: "add-response", Kind: "Check", ID: "RISK-01", Text: "Use a goal.", Targets: []string{"G-01"}})
		lone := applySubjects(t, cellDraft, RequirementOperation{Op: "add", Kind: "RISK", As: "clock", Text: "Wrong clock."}, RequirementOperation{Op: "add-response", ID: "@clock", Kind: "Mitigation", Text: "Retry."})
		lone = applySubjects(t, lone, RequirementOperation{Op: "remove-response", ID: "RISK-01", Kind: "Mitigation", Old: "Retry."})
		if !strings.Contains(lone, "RISK-01: Wrong clock.") || strings.Contains(lone, "Retry.") {
			t.Fatal(lone)
		}
	})
	t.Run("remove only the selected response and its line ending", func(t *testing.T) {
		const middle = "  - Mitigation (FR-02): Update the clock."
		const last = "  - Check (AC-10): Reproduce the error."
		const next = "\n- RISK-02: Check the timezone.\n  - Mitigation: Show both zones.\n"
		base := cellDraft + "\n- RISK-01: Late payment.\n  - Mitigation (FR-01): Compare the clock.\n" + middle + "\n" + last + "\n"
		for _, newline := range []string{"\n", "\r\n"} {
			for _, source := range []string{base, base + next, strings.TrimSuffix(base, "\n")} {
				text := strings.ReplaceAll(source, "\n", newline)
				for _, response := range []struct{ line, kind, value string }{
					{middle, "Mitigation", "Update the clock."},
					{last, "Check", "Reproduce the error."},
				} {
					got := applySubjects(t, text, RequirementOperation{Op: "remove-response", ID: "RISK-01", Kind: response.kind, Old: response.value})
					removed := response.line + newline
					if strings.HasSuffix(text, response.line) {
						removed = response.line
					}
					if want := strings.Replace(text, removed, "", 1); got != want {
						t.Fatalf("changed neighboring whitespace after removing %s: %q", response.kind, got)
					}
				}
			}
		}
	})
	t.Run("last impact remains retired across fresh inspection", testRetiredImpacts)
	t.Run("select an outline, step and example independently", testCriterionChanges)
}

func testRetiredImpacts(t *testing.T) {
	source := strings.Replace(cellDraft, "- IMP-01:", "- IMP-02: Keep the old text.\n- IMP-07:", 1)
	first := applySubjects(t, source, RequirementOperation{Op: "set-area", ID: "IMP-07", New: "CLI"}, RequirementOperation{Op: "link", ID: "IMP-07", Target: "FR-02"}, RequirementOperation{Op: "move", ID: "IMP-07", Before: "IMP-02"})
	if !strings.Contains(first, "- IMP-07 (FR-02): **CLI** — Only the intended row changes.\n- IMP-02: Keep the old text.") {
		t.Fatal(first)
	}
	second := applySubjects(t, first, RequirementOperation{Op: "remove", ID: "IMP-07", Old: "Only the intended row changes."})
	if !strings.Contains(second, "- Retired: IMP-07") || strings.Contains(second, "IMP-07 (FR-02)") {
		t.Fatal(second)
	}
	third := applySubjects(t, second, RequirementOperation{Op: "remove", ID: "IMP-02", Old: "Keep the old text."})
	r := requirementsGraph(third)
	if d := r.Records[Requirements]; len(d.Retired) != 2 || d.State != markdown.Partial || d.NoImpacts != nil {
		t.Fatal(third)
	}
	fourth := applySubjects(t, third, RequirementOperation{Op: "set-no-impacts", Old: "", New: "Same behavior."})
	add := RequirementOperation{Op: "add", Kind: "IMP", Text: "One public field."}
	if got := applySubjects(t, fourth, RequirementOperation{Op: "clear-no-impacts", Old: "Same behavior."}); got != third {
		t.Fatal("no-impacts round trip changed adjacent whitespace")
	}
	blockedSubject(t, requirementsGraph(fourth), add)
	fifth := applySubjects(t, fourth, RequirementOperation{Op: "clear-no-impacts", Old: "Same behavior."}, add)
	d := requirementsGraph(fifth).Records[Requirements]
	if !d.Valid() || len(d.Impacts) != 1 || d.Impacts[0].ID != "IMP-08" || d.NoImpacts != nil {
		t.Fatal(fifth, d.Issues)
	}
	if requirementsGraph(strings.Replace(fifth, "IMP-08:", "IMP-007:", 1)).Records[Requirements].Valid() {
		t.Fatal("resurrected a reservation")
	}
}

func testCriterionChanges(t *testing.T) {
	scenario := RequirementOperation{Op: "replace-scenario", ID: "AC-10", Old: "Reject an invalid edit", New: "Refuse an invalid edit"}
	got := applySubjects(t, cellDraft, scenario)
	step := RequirementOperation{Op: "replace-step", ID: "AC-10", Scenario: scenario.New, Keyword: "Given", Old: "an otherwise valid draft", New: "a ready draft"}
	got = applySubjects(t, got, step)
	op := RequirementOperation{Op: "replace-example", ID: "AC-10", Outline: scenario.New, Where: &CellKey{"edit", "NG-1"}, Prior: map[string]string{"edit": "NG-1", "reason": "malformed ID"}, Values: map[string]string{"edit": "NG-1", "reason": "invalid identifier"}}
	fixed := applySubjects(t, got, op)
	if fixed != strings.Replace(got, "malformed ID", "invalid identifier", 1) {
		t.Fatal(fixed)
	}
	restored := requirementsGraph(fixed)
	blockedSubject(t, restored, op, "original row")
	op.Prior, op.Values = op.Values, op.Prior
	op.Values["edit"] = "NG-10a"
	blockedSubject(t, restored, op, "preserving the key")
	if f, err := restored.FocusRequirements("AC-10"); err != nil || f.Item.Criterion == nil || !slices.Contains(f.Item.Criterion.Requirements, "FR-01") {
		t.Fatal(f, err)
	}
}

func testProtectedLinks(t *testing.T) {
	base := strings.Replace(cellDraft, "- IMP-01:", "- IMP-01 (FR-01):", 1)
	source := base + `
#### Q-01

**Keep both?**

- **For** Owner
- Affects FR-01, G-01

**Impact** The terms change.
`
	g := requirementsGraph(source)
	if !g.Records[Requirements].Valid() {
		t.Fatal(g.Records[Requirements].Issues)
	}
	criterion, err := g.FocusRequirements("AC-10")
	if err != nil || criterion.Item == nil {
		t.Fatal(criterion, err)
	}
	for _, tc := range []struct {
		target string
		op     RequirementOperation
	}{
		{"FR-01", RequirementOperation{Op: "remove", ID: "IMP-01", Old: "Only the intended row changes."}},
		{"G-01", RequirementOperation{Op: "remove", ID: "FR-03", Old: "Run behavior checks."}},
		{"FR-01", RequirementOperation{Op: "remove", ID: "AC-10", Old: criterion.Item.Block}},
		{"FR-01", RequirementOperation{Op: "add", Kind: "IMP", Sources: []string{"FR-01"}, Text: "New behavior."}},
		{"G-01", RequirementOperation{Op: "add", Kind: "FR", Goals: []string{"G-01"}, Text: "New requirement."}},
		{"FR-01", addCriterion("- Constraint: Recheck the clock.", "FR-01")},
	} {
		t.Run(tc.op.Op+tc.op.ID+tc.op.Kind, func(t *testing.T) {
			applySubjects(t, base, tc.op)
			blockedSubject(t, g, tc.op, tc.target, "Q-01")
		})
	}

	t.Run("original protection survives a supersession in the same request", func(t *testing.T) {
		s := base + `
#### DEC-01

**Use one clock**

- Affects FR-01
- **Decided by** Owner
- **Date** 2026-12-18

Read the authoritative source.
`
		prior := ChoiceEdit{Op: "supersede", ID: "DEC-01", Actor: "Owner", Date: "2026-12-19", Source: "Minutes", Title: "Read both", Why: "A second clock detects drift.", Affects: []string{"FR-02"}}
		replace := RequirementOperation{Op: prior.Op, ID: prior.ID, Choice: &prior}
		successor := applySubjects(t, s, replace)
		for _, op := range []RequirementOperation{
			{Op: "unlink", ID: "IMP-01", Target: "FR-01"},
			{Op: "remove", ID: "IMP-01", Old: "Only the intended row changes."},
			{Op: "add", Kind: "IMP", Sources: []string{"FR-01"}, Text: "Display a second clock."},
		} {
			applySubjects(t, successor, op)
			edit, err := requirementsGraph(s).PrepareRequirements([]RequirementOperation{replace, op})
			if err == nil || edit.Result() != "" || !strings.Contains(err.Error(), "DEC-01") {
				t.Errorf("lost initial protection for %s: %v", op.Op, err)
			}
		}
	})
}
