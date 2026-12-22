package spec_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/spec"
)

const (
	draftSteps = "  - Given Confirm timeouts\n  - When Confirm timeouts\n  - Then Confirm timeouts"
	outline    = `
  #### Scenario Outline: Enforce the deadline

  - Given the clock reads <time>
  - And cleanup has not started
  - But the reservation is still present
  - When I open checkout
  - And I submit the reservation
  - Then I see <result>
  - But the deadline never changes
  - When I refresh at <time>
  - Then I see <result> again

  ##### Examples:

  | time  | result |
  | :---  | ---:   |
  | 11:59 | accept |
  | 12:00 | reject |`
)

func TestCriterionTrace(t *testing.T) {
	line := func(s string, n int) string { return strings.Split(s, "\n")[n-1] }
	p := newProject(t)
	body := `  - Constraint: Read the clock only once.` + "\n" + outline + `

  #### Scenario: Expired reservation

  - When the row expires
  - Then checkout refuses it
  - Note of 2026-12-14, from review (REV-006): Compare both callers.

- AC-02 (NFR-01): Bound the response time
  - Constraint: Each call finishes within 50 ms.
  - Note: Measure locally.`
	source := strings.Replace(p.draft(spec.Requirements), draftSteps, body, 1)
	p.write(spec.Requirements, strings.ReplaceAll(source, "\n", "\r\n"))
	d := p.document(spec.Requirements)
	if !d.Valid() || !slices.Equal(d.Criteria, []string{"AC-01", "AC-02"}) || len(d.Declarations) != 2 {
		t.Fatalf("criteria %v, diagnostics %v", d.Criteria, issues(d))
	}
	c, limit := d.Declarations[0], d.Declarations[1]
	if len(c.Scenarios) != 2 || len(c.Constraints) != 1 || len(c.Notes) != 1 || !strings.Contains(c.Notes[0].Text, "REV-006") ||
		len(limit.Constraints) != 1 || len(limit.Scenarios) != 0 || len(limit.Notes) != 1 {
		t.Fatalf("wrong grouping: %+v, %+v", c, limit)
	}
	first, second := c.Scenarios[0], c.Scenarios[1]
	want := []string{"Given", "Given", "Given", "When", "When", "Then", "Then", "When", "Then"}
	if first.Title != "Enforce the deadline" || len(first.Steps) != len(want) || second.Examples != nil || second.Steps[0].Phase != "When" {
		t.Fatalf("wrong scenarios: %+v", c.Scenarios)
	}
	for i, step := range first.Steps {
		if step.Phase != want[i] || line(source, step.Line) != "  - "+step.Keyword+" "+step.Text {
			t.Errorf("step %d: %+v", i, step)
		}
	}
	e := first.Examples
	if e == nil || !slices.Equal(e.Columns, []string{"time", "result"}) || len(e.Rows) != 2 || !slices.Equal(e.Rows[1], []string{"12:00", "reject"}) ||
		!strings.Contains(line(source, e.Line), "Examples:") || !strings.Contains(line(source, e.HeaderLine), "time") {
		t.Fatalf("examples: %+v", e)
	}
	if plan := p.draft(spec.Plan); strings.Count(plan, "(AC-01)") != 1 || strings.Count(plan, "(AC-02)") != 1 {
		t.Fatal("plan must cover the criteria once each", plan)
	}
}

func TestCriterionBoundaries(t *testing.T) {
	p := newProject(t)
	base := p.draft(spec.Requirements)
	p.write(spec.Requirements, strings.Replace(base, "requirements v7", "requirements v6", 1))
	if d := p.document(spec.Requirements); d.State != markdown.Unrecognized || len(d.Criteria) != 0 {
		t.Fatal("read a retired marker")
	}
	short := "  - When time is up\n  - Then reject"
	for name, body := range map[string]string{
		"title alone":          "",
		"note alone":           "  - Note: An example.",
		"empty constraint":     "  - Constraint: ...",
		"missing outcome":      "  - When I open checkout",
		"empty action":         "  - When ...\n  - Then reject",
		"missing action":       "  - Given noon\n  - Then reject",
		"orphan but":           "  - But no row\n" + short,
		"orphan and":           "  - And a late row\n" + short,
		"double when":          "  - When I open checkout\n" + short,
		"double then":          short + "\n  - Then refund",
		"late context":         short + "\n  - Given another row\n" + short,
		"out of scope":         short + "\n- And a second result",
		"misplaced constraint": short + "\n  - Constraint: Limit calls.",
		"additional prose":     short + "\n  silently extended",
		"listed in a fence":    "\n  ~~~md\n" + short + "\n  ~~~",
		"empty title":          "  #### Scenario: ...\n\n" + short,
		"unnamed first":        short + "\n" + outline,
		"plain examples":       strings.Replace(outline, "Scenario Outline", "Scenario", 1),
		"missing examples":     strings.Split(outline, "  #####")[0],
		"missing row":          strings.Split(outline, "  | 11")[0],
		"escaped separator":    strings.Replace(outline, "11:59 |", "11:59 \\|", 1),
		"blank cell":           strings.Replace(outline, "accept", " ", 1),
		"blank separator":      strings.Replace(outline, ":---", "bad", 1),
		"short row":            strings.Replace(outline, "| 11:59 | accept |", "| 11:59 |", 1),
		"missing column":       strings.ReplaceAll(outline, "<time>", "<hour>"),
		"unused column":        strings.ReplaceAll(outline, "<time>", "noon"),
		"duplicate column":     strings.Replace(outline, "| result |", "| time |", 1),
		"broken table":         strings.Replace(outline, "  | 12:00", "\n  | 12:00", 1),
		"unknown keyword":      short + "\n  - Unless I refresh",
	} {
		t.Run(name, func(t *testing.T) {
			p.write(spec.Requirements, strings.Replace(base, draftSteps, body, 1))
			if d := p.document(spec.Requirements); d.Valid() || len(d.Issues) == 0 || d.Issues[0].Line < d.Declarations[0].Line {
				t.Fatalf("expected diagnostics at the criterion: %+v", d.Issues)
			}
		})
	}
}

func TestCriterionOwnership(t *testing.T) {
	p := newProject(t)
	base := p.draft(spec.Requirements)
	short := "  - When I pay\n  - Then reject"
	for _, tt := range []struct {
		name, body, at string
	}{
		{"underlined declaration", short + "\n\n- AC-02 (FR-01): Existing key\n  ---\n  - When A\n  - Then B", "- AC-02"},
		{"detached step", short + "\n-  And log it", "-  And"},
		{"different marker", short + "\n* But keep the seat", "* But"},
		{"nested marker", short + "\n\n1. - And log it", "1. - And"},
		{"nested row", outline + "\n\n- | 12:01 | reject |", "- | 12:01"},
		{"detached note", short + "\n- Note: Other operations", "- Note:"},
		{"unowned constraint", short + "\n- Context\n  - Constraint: No writes", "  - Constraint:"},
		{"detached row", outline + "\n\n| 12:01 | reject |", "| 12:01"},
		{"detached row with space", outline + "\n\n | 12:01 | reject |", " | 12:01"},
		{"invalid parameter", strings.Replace(outline, "I see <result>", "I see <decisão>", 1), "  - Then I see <decisão>"},
		{"invalid extra parameter", strings.Replace(outline, "I submit", "I submit <1id>", 1), "  - And I submit"},
		{"blank parameter", strings.Replace(outline, "I submit", "I submit <>", 1), "  - And I submit"},
		{"nested parameter", strings.Replace(outline, "I submit", "I submit <decision <result>>", 1), "  - And I submit"},
		{"commented parameter", strings.ReplaceAll(outline, "<result>", "<!-- <result> -->"), "  | time "},
		{"interrupted parameter", strings.Replace(outline, "<result>", "<re<!-- TODO -->sult>", 1), "  - Then I see"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			source := strings.Replace(base, draftSteps, tt.body, 1)
			p.write(spec.Requirements, source)
			d := p.document(spec.Requirements)
			prefix, _, ok := strings.Cut(source, tt.at)
			line := strings.Count(prefix, "\n") + 1
			if !ok || d.State != markdown.Invalid || !slices.ContainsFunc(d.Issues, func(issue markdown.Issue) bool { return issue.Line == line }) {
				t.Fatalf("expected a diagnostic at line %d, got %s: %v", line, d.State, d.Issues)
			}
		})
	}
}

func TestCriterionDraftValues(t *testing.T) {
	p := newProject(t)
	base := p.draft(spec.Requirements)
	for _, body := range []string{
		"  - Constraint: <!-- TODO -->",
		"  - Constraint: &#x3164;",
		"  - When I pay\n  - Then **…**",
		"  - When []()\n  - Then reject",
		strings.Replace(outline, "accept", "&#8203;", 1),
		"  - When I pay\n  - Then <!-- fill --> <!-- later -->",
		"  - When <!-- action -->\n  - Then reject",
		"  - When I pay\n  - Then <!-->",
		"  - Constraint: No writes\n  - Note: <!-- TODO -->",
		strings.Replace(outline, "accept", "<!-- value -->", 1),
		strings.Replace(outline, "accept", "<!--->", 1),
		strings.Replace(outline, "cleanup has not started", "<!-- TODO -->", 1),
		strings.Replace(outline, "Enforce the deadline", "<!-- title -->", 1),
	} {
		p.write(spec.Requirements, strings.Replace(base, draftSteps, body, 1))
		if d := p.document(spec.Requirements); d.State != markdown.Partial {
			t.Errorf("expected an incomplete draft for %q, got %s: %v", body, d.State, d.Issues)
		}
	}
	source := strings.Replace(base, draftSteps, strings.Replace(outline, "Examples:", "Examples: \t ", 1), 1)
	source = strings.Replace(source, "I open checkout", "I open checkout <!-- omit <method> -->", 1)
	example := "~~~markdown\n- AC-03 (NFR-01): Example\n  - Then incomplete\n~~~\n\n"
	source = strings.Replace(source, "- AC-01 ", example+"- AC-01 ", 1)
	p.write(spec.Requirements, source)
	d := p.document(spec.Requirements)
	if !d.Valid() || len(d.Declarations) != 1 || len(d.Declarations[0].Scenarios[0].Examples.Rows) != 2 {
		t.Fatalf("trailing whitespace changed the outline: %v", d.Issues)
	}
}
