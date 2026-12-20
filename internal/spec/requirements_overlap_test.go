package spec

import (
	"strings"
	"testing"
)

func TestRequirementsBatchOverlap(t *testing.T) {
	goal := RequirementOperation{Op: "add", Kind: "G", As: "aim", Text: "Fresh target."}
	risk := RequirementOperation{Op: "add", Kind: "RISK", As: "drift", Text: "The clocks can drift."}
	rule := RequirementOperation{Op: "add", Kind: "FR", As: "clock", Text: "Check the clock."}
	area := RequirementOperation{Op: "set-area", ID: "IMP-01", New: "CLI"}
	response := RequirementOperation{Op: "add-response", ID: "@drift", Kind: "Mitigation", Text: "Retry.", Targets: []string{"FR-01"}}
	const withRisk = cellDraft + "\n- RISK-01: Clock drift.\n  - Mitigation: Retry.\n"
	for _, tc := range []struct {
		name   string
		source string
		ops    []RequirementOperation
	}{
		{"retire new goal", cellDraft, []RequirementOperation{goal, {Op: "remove", ID: "G-02", Old: goal.Text}}},
		{"correct an earlier addition", cellDraft, []RequirementOperation{goal, area, phrase("G-02", "Fresh", "Second")}},
		{"reuse an earlier alias after another addition", cellDraft, []RequirementOperation{goal, area, rule, goal}},
		{"same correction in separate groups", cellDraft, []RequirementOperation{
			phrase("G-01", "One", "Second"), area, phrase("G-01", "Second", "Third"),
		}},
		{"clear newly assigned area", cellDraft, []RequirementOperation{
			{Op: "add", Kind: "IMP", Text: "One change.", Area: "CLI"}, {Op: "clear-area", ID: "IMP-02", Old: "CLI"},
		}},
		{"link alias and unlink ID", cellDraft, []RequirementOperation{
			goal, {Op: "link", ID: "FR-01", Target: "@aim"}, {Op: "unlink", ID: "FR-01", Target: "G-02"},
		}},
		{"response link ID and unlink alias", withRisk, []RequirementOperation{
			rule, {Op: "link-response", ID: "RISK-01", Kind: "Mitigation", Old: "Retry.", Target: "FR-16"},
			{Op: "unlink-response", ID: "RISK-01", Kind: "Mitigation", Old: "Retry.", Target: "@clock"},
		}},
		{"remove response through resolved risk", cellDraft, []RequirementOperation{
			risk, response, {Op: "remove-response", ID: "RISK-01", Kind: "Mitigation", Old: "Retry."},
		}},
		{"replace response through resolved risk", cellDraft, []RequirementOperation{
			risk, response, {Op: "replace-response", ID: "RISK-01", Kind: "Mitigation", Old: "Retry.", New: "Refuse."},
		}},
		{"retract new response link", withRisk, []RequirementOperation{
			{Op: "add-response", ID: "RISK-01", Kind: "Mitigation", Text: "Refuse.", Targets: []string{"FR-01"}},
			{Op: "unlink-response", ID: "RISK-01", Kind: "Mitigation", Old: "Refuse.", Target: "FR-01"},
		}},
		{"remove response after unlink", withRisk + "  - Mitigation (FR-01): Refuse.\n", []RequirementOperation{
			{Op: "unlink-response", ID: "RISK-01", Kind: "Mitigation", Old: "Refuse.", Target: "FR-01"},
			{Op: "remove-response", ID: "RISK-01", Kind: "Mitigation", Old: "Refuse."},
		}},
		{"remove linked response", withRisk, []RequirementOperation{
			{Op: "link-response", ID: "RISK-01", Kind: "Mitigation", Old: "Retry.", Target: "FR-02"},
			{Op: "remove-response", ID: "RISK-01", Kind: "Mitigation", Old: "Retry."},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) { rejectOverlap(t, tc.source, tc.ops...) })
	}
	t.Run("retract an added source", func(t *testing.T) {
		problem := rejectOverlap(t, cellDraft,
			RequirementOperation{Op: "add", Kind: "IMP", Text: "One change.", Sources: []string{"FR-01"}},
			RequirementOperation{Op: "unlink", ID: "IMP-02", Target: "FR-01"},
		)
		if !strings.Contains(problem.Detail, "links") {
			t.Fatalf("missing guidance for adding links: %v", problem)
		}
	})
}

func rejectOverlap(t *testing.T, source string, ops ...RequirementOperation) *RequirementError {
	t.Helper()
	r := requirementsGraph(source)
	problem := rejectedDraft(t, r, ops...)
	if problem.Reason != duplicateTarget || problem.Index == nil || *problem.Index != len(ops)-1 {
		t.Fatalf("expected overlap on final operation: %v", problem)
	}
	if r.Records[Requirements].Source() != source {
		t.Fatal("rejected batch changed the inspected source")
	}
	return problem
}

func TestRequirementsChoiceOverlap(t *testing.T) {
	choice := func(c ChoiceEdit) RequirementOperation {
		c.Actor, c.Date, c.Source = "Owner", "2026-12-19", "Minutes"
		return RequirementOperation{Op: c.Op, ID: c.ID, Choice: &c}
	}
	decide := choice(ChoiceEdit{Op: "decide", Title: "Choose UTC", Why: "One timezone.", Scope: "Clock"})
	amend := choice(ChoiceEdit{Op: "amend", Title: "Use noon", Changes: []string{"FR-01"}, Before: "Ten.", After: "Noon.", Impact: "Read later.", Why: "Avoid drift."})
	t.Run("confirm a new amendment", func(t *testing.T) {
		rejectOverlap(t, cellDraft, amend, choice(ChoiceEdit{Op: "confirm", ID: "AMD-01"}))
	})
	t.Run("supersede a new decision", func(t *testing.T) {
		rejectOverlap(t, cellDraft, decide, choice(ChoiceEdit{Op: "supersede", ID: "DEC-01", Scope: "Clock", Title: "Local time", Why: "Follow the user."}))
	})
}

func TestRequirementsIndependentSelectors(t *testing.T) {
	base := cellDraft + "\n- RISK-01: Early expiry.\n  - Mitigation (FR-01): Retry.\n  - Mitigation: Log.\n"
	got := applySubjects(t, base,
		RequirementOperation{Op: "add", Kind: "G", Text: "Fresh target.", As: "aim"},
		RequirementOperation{Op: "link", ID: "FR-01", Target: "@aim"},
		RequirementOperation{Op: "add", Kind: "FR", Text: "Check the clock.", As: "clock", Goals: []string{"@aim"}},
		RequirementOperation{Op: "add", Kind: "RISK", Text: "Drift.", As: "drift"},
		RequirementOperation{Op: "add-response", ID: "@drift", Kind: "Mitigation", Text: "Retry.", Targets: []string{"@clock"}},
		RequirementOperation{Op: "unlink-response", ID: "RISK-01", Kind: "Mitigation", Old: "Retry.", Target: "FR-01"},
		RequirementOperation{Op: "replace-response", ID: "RISK-01", Kind: "Mitigation", Old: "Retry.", New: "Try twice."},
		RequirementOperation{Op: "link-response", ID: "RISK-01", Kind: "Mitigation", Old: "Retry.", Target: "@clock"},
		RequirementOperation{Op: "link-response", ID: "RISK-01", Kind: "Mitigation", Old: "Log.", Target: "@clock"},
	)
	want := strings.NewReplacer(
		"One rule.", "One rule.\n- G-02: Fresh target.",
		"FR-01: Clock", "FR-01 (G-02): Clock",
		"Keep the wording.", "Keep the wording.\n- FR-16 (G-02): Check the clock.",
		"Mitigation (FR-01): Retry.", "Mitigation (FR-16): Try twice.",
		"Mitigation: Log.", "Mitigation (FR-16): Log.\n- RISK-02: Drift.\n  - Mitigation (FR-16): Retry.",
	).Replace(base)
	if got != want {
		t.Fatalf("independent effects or surrounding bytes changed: %s", got)
	}
}
