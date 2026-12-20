package spec_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/spec"
)

func scopeDraft(p project) string {
	const scope = `
- G-03: Preserve context.
- NG-01: No export.
- G-01: Let the reader resume.

`
	const risks = `
- RISK-01: The connection can drop
  while reading.
  - Mitigation (FR-01, NFR-01): Keep the last reading.
  - Mitigation: Explain the limit.
  - Check (AC-01): Disconnect
    while reading.
  - Mitigation (FR-01): Keep the selection.
- RISK-02: The server may be slow.
  - Mitigation (FR-01): Use the same view.
- RISK-05: Export is lost.
`
	return strings.NewReplacer("\n## 2.", scope+"## 2.", "- FR-01:", "- FR-01 (G-01, G-03):",
		"- NFR-01:", "- NFR-01 (G-03):").Replace(p.draft(spec.Requirements)) + risks
}

func TestScope(t *testing.T) {
	p := newProject(t)
	source := scopeDraft(p)
	p.write(spec.Requirements, source)
	d := p.document(spec.Requirements)
	if !d.Valid() || len(d.Scope) != 6 || len(d.Scope[3].Responses) != 4 || len(d.Scope[5].Responses) != 0 {
		t.Fatal(d.Issues, d.Scope)
	}
	risk := d.Scope[3]
	check := risk.Responses[2]
	if risk.Text != "The connection can drop while reading." || check.Kind != "Check" ||
		check.Text != "Disconnect while reading." || !slices.Equal(check.Targets, []string{"AC-01"}) ||
		risk.Responses[1].Kind != "Mitigation" || len(risk.Responses[1].Targets) != 0 ||
		!slices.Equal(risk.Responses[0].Targets, []string{"FR-01", "NFR-01"}) ||
		!strings.Contains(strings.Split(source, "\n")[check.Line-1], "Check (AC-01)") {
		t.Fatal(risk)
	}
	for id, want := range map[string][]string{
		"FR-01": {"Supports G-01", "Supports G-03", "Mitigates RISK-01", "Mitigates RISK-01", "Mitigates RISK-02"},
		"G-03":  {"Supported by FR-01", "Supported by NFR-01"}, "AC-01": {"Checks RISK-01"},
	} {
		var got []string
		for _, link := range d.ScopeLinks[id] {
			got = append(got, link.Relation+" "+link.ID)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: %v", id, got)
		}
	}
	p.draft(spec.Plan)
	p.draft(spec.Execution)
	if exec := p.document(spec.Execution); !exec.Valid() {
		t.Fatal(exec.Issues)
	}
	reordered := strings.Replace(source, "- G-03: Preserve context.\n", "", 1)
	p.write(spec.Requirements, strings.Replace(reordered, "reader resume.", "reader resume.\n- G-03: Read in context.", 1))
	report := p.inspect().Records
	if req := report[spec.Requirements]; !req.Valid() || req.Scope[2].ID != "G-03" ||
		len(req.ScopeLinks["G-03"]) != 2 || report[spec.Execution].Valid() {
		t.Fatal(req.Issues, req.ScopeLinks, report[spec.Execution].State)
	}
}

func TestScopeAuthority(t *testing.T) {
	p := newProject(t)
	history := strings.NewReplacer("Affects FR-01", "Affects RISK-05", "Changes AC-01", "Changes NG-01").Replace(question + answer + amendment)
	p.write(spec.Requirements, scopeDraft(p)+history)
	p.approve(spec.Requirements)
	before := p.document(spec.Requirements)
	if !before.Valid() || len(before.ScopeLinks["RISK-05"]) != 2 ||
		len(before.ScopeLinks["NG-01"]) != 1 || before.ScopeLinks["NG-01"][0].Relation != "Changed by" ||
		before.Choices[2].State != "pending" || before.Choices[1].Fields["Decided by"] != "Owner" {
		t.Fatal(before.Issues, before.ScopeLinks)
	}
	plan := p.draft(spec.Plan)
	decision := strings.NewReplacer("DEC-01", "DEC-02", "Affects FR-01", "Affects G-01", "- Answers [Q-01](#q-01)\n", "").Replace(answer)
	plan = strings.Replace(plan, "\n## 3.", decision+"\n## 3.", 1)
	p.write(spec.Plan, plan)
	now := p.inspect().Records
	if d := now[spec.Requirements]; !now[spec.Plan].Valid() || before.Digest != d.Digest ||
		len(d.ScopeLinks["G-01"]) != 2 || d.ScopeLinks["G-01"][1].ID != "DEC-02" {
		t.Fatal(now[spec.Plan].Issues, d.ScopeLinks)
	}
	p.write(spec.Plan, strings.Replace(plan, "Affects G-01", "Affects G-01\n- Affects RISK-99", 1))
	if r := p.inspect().Records; r[spec.Plan].Valid() || len(r[spec.Requirements].ScopeLinks["G-01"]) != 1 {
		t.Fatal("partial plan leaked into requirements")
	}
}

func TestScopeInvalid(t *testing.T) {
	p := newProject(t)
	base := scopeDraft(p) + question + amendment
	for _, edit := range [][2]string{
		{"- NFR-01 (G-03): Confirm timeouts", "- NFR-01 (G-03): Confirm timeouts\n  ===="},
		{"- NFR-01 (G-03):", "- FR-03 (G-01): A rule without an AC.\n  ----\n- NFR-01 (G-03):"},
		{"G-01: Let", "G-03: Let"}, {"NG-01:", "NG-1:"}, {"NG-01:", "ng-01:"}, {"NG-01:", "NG-abc:"},
		{"NG-01:", "NG-O1:"}, {"NG-01:", "NG-1O:"}, {"NG-01:", "NG_01:"}, {"G-01: Let", "G-O1: Let"},
		{"NG-01:", "NG 01:"}, {"NG-01:", "NG -01:"}, {"G-01: Let", "G 01: Let"}, {"RISK-05:", "RISK 05:"},
		{"RISK-05:", "RISK-XX5:"}, {"RISK-05:", "RISK-0S:"}, {"- RISK-05: Export is lost.", "- RISK-05: Export is lost.\n  ----"},
		{"Keep the last reading.", "Keep the last reading.\n    ===="}, {"Disconnect\n    while reading.", "Disconnect.\n    ----"},
		{"NG-01:", "RISK-03:"}, {"No export.", "<!-- later -->"}, {"  - Mitigation: Explain the limit.", "  - Mitigation: "},
		{"  - Check (AC-01):", "- Check (AC-01)"}, {"  - Check (AC-01):", "- Check (AC-01:"},
		{"  - Mitigation (FR-01):", "- Mitigation (FR-01)"}, {"  - Check (AC-01):", "- Check ():"},
		{"  - Check (AC-01)", "- Check (AC-01)"}, {"  - Check (AC-01)", "   - Check (AC-01)"},
		{"Check (AC-01)", "Check"}, {"Check (AC-01)", "Check (FR-01)"}, {"Check (AC-01)", "Check (AC-99)"},
		{"Check (AC-01)", "Check (AC-01, AC-01)"}, {"Mitigation (FR-01, NFR-01)", "Mitigation (AC-01)"},
		{"Mitigation (FR-01, NFR-01)", "Mitigation (FR-01, FR-01)"}, {"Mitigation (FR-01)", "Mitigation (FR-99)"},
		{"FR-01 (G-01, G-03)", "FR-01 (G-01, G-01)"}, {"NFR-01 (G-03)", "NFR-01 (NG-01)"},
		{"NFR-01 (G-03)", "NFR-01 (G-09)"}, {"AC-01 (FR-01, NFR-01)", "AC-01 (G-01)"},
		{"Affects FR-01", "Affects RISK-99"}, {"Changes AC-01", "Changes G-99"},
	} {
		offset := strings.Index(base, edit[0])
		if offset < 0 {
			t.Fatal(edit[0])
		}
		line := strings.Count(base[:offset], "\n") + 1
		p.write(spec.Requirements, strings.Replace(base, edit[0], edit[1], 1))
		d := p.document(spec.Requirements)
		if d.Valid() || len(d.Scope) != 0 || len(d.ScopeLinks) != 0 ||
			!slices.ContainsFunc(d.Issues, func(i markdown.Issue) bool { return i.Line == line }) {
			t.Errorf("%q at %d: %v", edit[1], line, d.Issues)
		}
	}
}

func TestScopeExamples(t *testing.T) {
	p := newProject(t)
	p.write(spec.Requirements, p.draft(spec.Requirements)+`
### Challenge

- A reader mentions RISK-03.
- Risk-based review stays independent.

> - G-01: Not a goal.

~~~
- RISK-01: Example
  - Check (AC-99): Example.
~~~

<!--
- NG-02: Example.
-->
`)
	if d := p.document(spec.Requirements); !d.Valid() || len(d.Scope) != 0 || len(d.ScopeLinks) != 0 {
		t.Fatal(d.Issues, d.Scope)
	}
}

func TestScopeOptionalFamilies(t *testing.T) {
	p := newProject(t)
	base := p.draft(spec.Requirements)
	p.write(spec.Requirements, strings.Replace(base, "\n## 2.", "\n- NG-99: Export.\n\n## 2.", 1))
	if d := p.document(spec.Requirements); !d.Valid() || len(d.Scope) != 1 || d.Scope[0].ID != "NG-99" {
		t.Fatal(d.Issues, d.Scope)
	}
	source := strings.Replace(base, "\n## 4.", "\n- AC-02 (FR-01): Retry\n  - Constraint: Keep the same seat.\n\n## 4.", 1)
	source += "\n- RISK-03: Lost reservation.\n  - Check (AC-02, AC-01): Check both paths.\n"
	p.write(spec.Requirements, source)
	d := p.document(spec.Requirements)
	if !d.Valid() || len(d.Scope) != 1 || len(d.Scope[0].Responses) != 1 ||
		!slices.Equal(d.Scope[0].Responses[0].Targets, []string{"AC-02", "AC-01"}) {
		t.Fatal(d.Issues, d.Scope)
	}
	for _, prefix := range []string{"- Just prose.", "- NG-01: Export.", "- G-01: Resume."} {
		p.write(spec.Requirements, strings.Replace(base, "\n## 2.", "\n"+prefix+"\n  - Check (AC-01): Not a risk.\n\n## 2.", 1))
		if d := p.document(spec.Requirements); d.Valid() || !slices.ContainsFunc(d.Issues, func(i markdown.Issue) bool { return i.Code == "response" }) {
			t.Fatal(prefix, d.Issues)
		}
	}
	p.write(spec.Requirements, base+question+"\n- RISK-04: Still part of the question.\n")
	if d := p.document(spec.Requirements); d.Valid() || len(d.Scope) != 0 {
		t.Fatal(d.Issues, d.Scope)
	}
}

func TestScopeParagraphs(t *testing.T) {
	p := newProject(t)
	draft := scopeDraft(p)
	draft = strings.NewReplacer("FR-01 (G-01, G-03): Confirm timeouts", "FR-01 (G-01, G-03): Read the row.",
		"NFR-01 (G-03): Confirm timeouts", "NFR-01 (G-03): Use one request.").Replace(draft)
	for _, ending := range []string{"\n", "\r\n"} {
		for _, field := range []string{"Read the row.", "Use one request.", "Preserve context.", "No export.", "Export is lost.", "Keep the last reading.", "Disconnect\n    while reading."} {
			start := strings.Index(draft, field)
			if start == -1 {
				t.Fatal(field)
			}
			line := strings.Count(draft[:start], "\n") + 1
			indent := "  "
			if strings.HasPrefix(draft[strings.LastIndex(draft[:start], "\n")+1:], "  -") {
				indent = "    "
			}
			for _, value := range []string{"<!-- hidden\n" + indent + "only -->", "<!-- first --> <!-- second -->"} {
				source := strings.Replace(draft, field, value, 1)
				p.write(spec.Requirements, strings.ReplaceAll(source, "\n", ending))
				d := p.document(spec.Requirements)
				if d.State != markdown.Partial || len(d.Scope) != 0 || len(d.ScopeLinks) != 0 ||
					!slices.ContainsFunc(d.Issues, func(i markdown.Issue) bool { return i.Line == line && i.Code == "incomplete" }) {
					t.Fatalf("comment in %q: %s %v", field, d.State, d.Issues)
				}
			}
		}
		visible := strings.NewReplacer("Preserve context.", "<!-- hidden\n  note --> Keep reading.",
			"No export.", "<https://example.com>",
			"Export is lost.", "`[`",
			"Keep the last reading.", "`<!-- a literal -->`",
			"Explain the limit.", "<!-- why -->\n    [Read the limit](plan.md).").Replace(draft)
		p.write(spec.Requirements, strings.ReplaceAll(visible, "\n", ending))
		d := p.document(spec.Requirements)
		if !d.Valid() || len(d.Scope) != 6 || d.Scope[3].Responses[0].Text != "`<!-- a literal -->`" ||
			!strings.Contains(d.Scope[3].Responses[1].Text, "Read the limit") {
			t.Fatal(d.Issues, d.Scope)
		}
	}
}

func TestScopeDiscussion(t *testing.T) {
	p := newProject(t)
	draft := scopeDraft(p) + `
### Challenge

- Risk-based: test refunds more often.
- Check (before launch) whether the users have access.
- Check (before launch): users should have access.
- Mitigation (short-term): send a reminder.
- Check (risk-based) if a refund is overdue.
- Check (AC-powered) devices before release.
- Check (UTF-8) input in the parser.
- Check (SHA-256) hashes.
- Mitigation (risk-averse) remains under discussion.
- G20 leaders seek refunds.
- Risk - 20% chance of a delay.
- Mitigation (Q1 2027): send a reminder.
- Mitigation (if needed) depends on the policy.
- Risk-aware: revisit the default.

- RISK-08: A second charge.
  - Check (AC-01): Repeat the request.
`
	p.write(spec.Requirements, draft)
	d := p.document(spec.Requirements)
	before, _, _ := strings.Cut(draft, "- RISK-08:")
	if !d.Valid() || len(d.Scope) != 7 || d.Scope[6].ID != "RISK-08" ||
		d.Scope[6].Line != strings.Count(before, "\n")+1 {
		t.Fatal(d.Issues, d.Scope)
	}
}
