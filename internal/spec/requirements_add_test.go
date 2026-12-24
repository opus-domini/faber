package spec

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/markdown"
)

const draftID = "2026-12/18-test-edited-draft"
const compactDraft = `<!-- faber:requirements v7 en -->
# Deadline

- **Track** standard (compact)
- **Status** pending

## 1. Scope

One clock.

## 2. Rules

## 3. Criteria

## 4. Risks

Clock drift.
`

func readDraft(source string) Report {
	d := &Document{Report: markdown.Report{Path: Record{draftID, Requirements}.Path(), Digest: manifest.HashContent([]byte(source))}, source: []byte(source)}
	r := Report{ID: draftID, Records: map[string]*Document{Requirements: d, Research: {Report: markdown.Report{State: markdown.Recognized}, References: []Source{{ID: "REF-01"}}}}}
	r.analyze(Requirements, d)
	return r
}

func inspectDraft(t *testing.T, source string) Report {
	t.Helper()
	r := readDraft(source)
	d := r.Records[Requirements]
	if d.State != "recognized" && d.State != "partial" {
		t.Fatal(d.Issues, source)
	}
	return r
}

func prepareDraft(r Report, ops ...RequirementOperation) (RequirementsEdit, error) {
	return r.PrepareRequirements(ops)
}

func mustEdit(t *testing.T, source string, ops ...RequirementOperation) RequirementsEdit {
	t.Helper()
	edit, err := prepareDraft(inspectDraft(t, source), ops...)
	if err != nil {
		t.Fatal(err)
	}
	if edit.After != manifest.HashContent(edit.data) || edit.Before != manifest.HashContent([]byte(source)) {
		t.Fatal(edit)
	}
	return edit
}

func rejected(t *testing.T, source string, ops ...RequirementOperation) *RequirementError {
	t.Helper()
	return rejectedDraft(t, inspectDraft(t, source), ops...)
}

func rejectedDraft(t *testing.T, r Report, ops ...RequirementOperation) *RequirementError {
	t.Helper()
	result, err := prepareDraft(r, ops...)
	var problem *RequirementError
	if !errors.As(err, &problem) || result.data != nil || result.After != "" || result.Changes != nil {
		t.Fatal(result, err)
	}
	return problem
}

func addRule(text string) RequirementOperation {
	return RequirementOperation{Op: "add", Kind: "FR", Text: text}
}
func addCriterion(body string, refs ...string) RequirementOperation {
	return RequirementOperation{Op: "add", Kind: "AC", Title: "Reject at the deadline", Covers: refs, Body: body}
}

var fullDraft = strings.NewReplacer("standard (compact)", "architectural", "## 2. Rules", "## 2. Context\n\n## 3. Goals\n\n## 4. Boundaries\n\n## 5. Rules\n\n## 6. Quality", "## 3. Criteria", "## 7. Criteria", "## 4. Risks", "## 8. Effects\n\n## 9. Risks\n\n## 10. Choices").Replace(compactDraft)

func TestRequirementsAdd(t *testing.T) {
	g := RequirementOperation{Op: "add", Kind: "G", As: "fair", Text: "Give customers the same cutoff in both channels."}
	fr := addRule("Reject payment at or after expiry.")
	fr.As, fr.Goals = "expiry", []string{"@fair"}
	nfr := RequirementOperation{Op: "add", Kind: "NFR", As: "clock", Text: "Read the clock once per request."}
	ac := addCriterion("- Given a reservation expires at noon\n- When I pay at noon\n- Then payment is refused\n- And the clock was read once", "@expiry", "@clock")
	for _, group := range []struct {
		heading, declaration string
		op                   RequirementOperation
	}{
		{"## 1. Scope", "### Goals\n\n- G-01: Be fair.", RequirementOperation{Op: "add", Kind: "NG", Text: "Do not change the clock."}},
		{"## 2. Rules", "### Rules\n\n- FR-01: Use one clock.", nfr},
	} {
		source := strings.Replace(compactDraft, group.heading, group.heading+"\n\n"+group.declaration, 1)
		if p := rejected(t, source, group.op); p.Reason != "draft_locked" {
			t.Fatal(p)
		}
	}
	full := fullDraft
	want := strings.NewReplacer("## 3. Goals", "## 3. Goals\n\n- G-01: Give customers the same cutoff in both channels.", "## 5. Rules", "## 5. Rules\n\n- FR-01 (G-01): Reject payment at or after expiry.", "## 6. Quality", "## 6. Quality\n\n- NFR-01: Read the clock once per request.", "## 7. Criteria", `## 7. Criteria

- AC-01 (FR-01, NFR-01): Reject at the deadline
  - Given a reservation expires at noon
  - When I pay at noon
  - Then payment is refused
  - And the clock was read once`).Replace(full)
	got := mustEdit(t, full, g, fr, nfr, ac)
	if string(got.data) != want || got.Aliases["expiry"] != "FR-01" || got.State != "partial" || len(got.Changes[3].Links) != 2 || got.Changes[3].Line != got.Changes[3].EditLine {
		t.Fatal(string(got.data), got.Changes)
	}
	if string(mustEdit(t, full, ac, nfr, fr, g).data) != want {
		t.Fatal("forward links")
	}
	base := strings.Replace(compactDraft, "## 2. Rules", "## 2. Rules\n\n- FR-11: First.\n- FR-13: Last.\n\n~~~md\n- FR-28: Example\n~~~\n\n> - FR-37: Another example\n\n<!-- - FR-42: Example -->", 1)
	later := addRule("New.")
	later.As = "later"
	other := mustEdit(t, base, addCriterion("- Constraint: Keep it.", "@later"), addRule("First new."), later)
	if !strings.Contains(string(other.data), "FR-13: Last.\n- FR-14: First new.\n- FR-15: New.\n\n~~~md\n- FR-28: Example\n~~~") || !strings.Contains(string(other.data), "- AC-01 (FR-15):") {
		t.Fatal(string(other.data))
	}
	high := strings.Replace(base, "FR-13", "FR-99", 1)
	if c := mustEdit(t, high, later).Changes[0]; c.ID != "FR-100" {
		t.Fatal(c)
	}
	collision := strings.Replace(base, "FR-13", "FR-011", 1)
	if d := readDraft(collision).Records[Requirements]; d.State != markdown.Invalid || rejectedDraft(t, readDraft(collision), later).ID != "FR-011" {
		t.Fatalf("numeric collision was not rejected by both reader and editor: %v", d.Issues)
	}
	for _, n := range []string{"18446744073709551615", "18446744073709551616"} {
		rejected(t, strings.Replace(base, "FR-13", "FR-"+n, 1), later)
	}
	pt := strings.NewReplacer("One clock.", "Um relógio.\n\n- NG-01: Sem ajustes.", "## 2. Rules", "## 2. Requisitos\n\n- NFR-01: Somente local.").Replace(strings.TrimSuffix(compactDraft, "\n"))
	pt = strings.ReplaceAll(pt, "\n", "\r\n")
	g.Text = "Manter $5 em `pagamento`."
	byLanguage := mustEdit(t, pt, fr, g)
	expected := strings.NewReplacer("- NG-01", "- G-01: "+g.Text+"\r\n\r\n- NG-01", "- NFR-01", "- FR-01 (G-01): "+fr.Text+"\r\n\r\n- NFR-01").Replace(pt)
	if string(byLanguage.data) != expected {
		t.Fatal(string(byLanguage.data))
	}
	both := mustEdit(t, compactDraft, RequirementOperation{Op: "add", Kind: "NG", Text: "No network."}, g)
	if !strings.Contains(string(both.data), "One clock.\n\n- G-01: "+g.Text+"\n\n- NG-01: No network.") {
		t.Fatal(string(both.data))
	}
}

const exampleBody = `#### Scenario Outline: Check the example before and after an error

- Given a new laboratory
- When I follow the published example
- Then it creates valid records
- When I introduce <error>
- Then the checks fail
- But the harness stays intact

##### Examples:

| error |
| --- |
| a duplicate criterion |
| an unknown reference |`

const linkedDraft = `<!-- faber:requirements v7 en -->
# Reservations

- **Track** standard (compact)
- **Status** pending

## 1. Scope

- G-01: Keep [source] and [REF-01](research.md).

## 2. Rules

- FR-02 (G-01): Enforce expiry.
- NFR-01: Use one clock.

## 3. Acceptance

## 4. Risk

- IMP-01: Keep the checkout deadline.

- RISK-01: Clock drift.
  - Mitigation (NFR-01): Compare the clock.

#### DEC-01

**Use the server clock**

- Affects G-01
- **Decided by** Owner
- **Date** 2026-12-18

Enforce one deadline.
`

func TestRequirementsCandidate(t *testing.T) {
	base := inspectDraft(t, linkedDraft)
	op := addCriterion(exampleBody, "FR-02", "NFR-01")
	e, err := prepareDraft(base, op)
	if err != nil || e.State != "recognized" || base.Records[Requirements].Scope != nil || base.Records[Requirements].Choices != nil || base.Records[Requirements].Source() != linkedDraft {
		t.Fatal(e, err)
	}
	got := inspectDraft(t, string(e.data)).Records[Requirements]
	s := got.Declarations[0].Scenarios[0]
	if len(s.Steps) != 6 || s.Steps[5].Keyword != "But" || s.Steps[3].Keyword != "When" || s.Examples.Rows[0][0] != "a duplicate criterion" || s.Examples.Rows[1][0] != "an unknown reference" || len(got.ScopeLinks["G-01"]) != 2 || got.ScopeLinks["NFR-01"][0].ID != "RISK-01" {
		t.Fatal(got)
	}
	many := `- Constraint: Keep one result.

#### Scenario: Browse three specs

- Given one has a verdict
- And a second has requirements
- And a third has no record
- When I open the list
- Then all three appear
- And one shows its title
- And another has no plan
- And another is unrecognized
- But it shows no zero
- When I type
- Then the matching row remains
- When I select it
- Then it opens
- When I go back
- Then the filter remains

#### Scenario: An empty project

- Given an empty project
- When I open the list
- Then it says so
- And it names the command
- Note: Keep the filter.`
	e = mustEdit(t, strings.Replace(fullDraft, "## 5. Rules", "## 5. Rules\n\n- FR-02: List specs.", 1), addCriterion(many, "FR-02"))
	c := inspectDraft(t, string(e.data)).Records[Requirements].Declarations[0]
	if len(c.Constraints) != 1 || len(c.Notes) != 1 || len(c.Scenarios) != 2 || len(c.Scenarios[0].Steps) != 15 || len(c.Scenarios[1].Steps) != 4 {
		t.Fatal(c)
	}
	for _, bad := range []string{exampleBody + "\n\n[source]: research.md", exampleBody + "\n\nUnexpected", exampleBody + "\n- AC-02 (FR-02): Lost", strings.Replace(exampleBody, "| error |", "| who |", 1), "- When I try\n- Then it fails\n\n<!-- hidden -->", "- When I try\n- Then ..."} {
		p := rejected(t, linkedDraft, addCriterion(bad, "FR-02"))
		if p.Field != "body" {
			t.Fatal(p)
		}
	}
}

func TestRequirementsLinks(t *testing.T) {
	op := addRule("Reject the edit.")
	op.As = "expiry"
	for _, tc := range []struct {
		refs   []string
		reason string
	}{
		{[]string{"@missing"}, "unknown_alias"}, {[]string{"@expiry", "@expiry"}, "duplicate_target"},
		{[]string{"G-01"}, "wrong_family"}, {[]string{"FR-03"}, "unknown_id"}, {[]string{"FR-02", "FR-02"}, "duplicate_target"},
	} {
		p := rejected(t, linkedDraft, op, addCriterion("- Constraint: Refuse.", tc.refs...))
		if p.Reason != tc.reason || p.Index == nil || *p.Index != 1 || p.Field != "covers" {
			t.Fatal(p)
		}
	}
	rejected(t, linkedDraft, op, op)
	op.Kind = "G"
	rejected(t, linkedDraft, addCriterion("- Constraint: Refuse.", "@expiry"), op)
	placeholder := strings.Replace(linkedDraft, "Enforce expiry.", "...", 1)
	for _, op := range []RequirementOperation{addRule("New."), addCriterion("- Constraint: Refuse.", "FR-02")} {
		p := rejected(t, placeholder, op)
		if p.Reason != "draft_locked" || p.ID != "FR-02" || p.Line != 13 {
			t.Fatal(p)
		}
	}
	if got := mustEdit(t, placeholder, addCriterion("- Constraint: Keep the clock.", "NFR-01")); !slices.Equal(got.Changes[0].targets, []string{"NFR-01"}) || got.State != "partial" {
		t.Fatal(got)
	}
}
