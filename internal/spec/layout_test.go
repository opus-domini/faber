package spec_test

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/spec"
)

// The five records open the same way, and the refusal says what to write.
func TestRecordsShareOneLayout(t *testing.T) {
	p := newProject(t)
	scope := p.draft(spec.Requirements)
	plan := p.draft(spec.Plan)
	for _, tc := range []struct{ kind, body, old, new, code, says string }{
		{spec.Requirements, scope, "# Requirements — expire", "# Expire", "title", "# Requirements — "},
		{spec.Plan, plan, "# Plan — expire", "# Implementation plan — expire", "title", "# Plan — "},
		{spec.Research, clocks, "# Research — compare", "# Research: compare", "title", "# Research — "},
		{spec.Requirements, scope, " en -->\n\n", " en -->\n", "heading", "Leave a blank line before and after this heading"},
		{spec.Plan, plan, "### Parts\n\n", "### Parts\n", "heading", "Leave a blank line before and after this heading"},
		{spec.Requirements, scope, "\n\n## 2.", "\n## 2.", "heading", "Leave a blank line before and after this heading"},
		{spec.Requirements, scope, "## 2. Requirements (FR / NFR)", "## 2. Rules", "section", "Expected ## 2. Requirements (FR / NFR)"},
		{spec.Plan, plan, "## 2. Decisions and Parts", "## 2. Decisions and Boundaries", "section", "Expected ## 2. Decisions and Parts"},
	} {
		if !strings.Contains(tc.body, tc.old) {
			t.Fatalf("the record has no %q:\n%s", tc.old, tc.body)
		}
		p.write(tc.kind, strings.Replace(tc.body, tc.old, tc.new, 1))
		d := p.document(tc.kind)
		if d.Valid() || !slices.ContainsFunc(d.Issues, func(i markdown.Issue) bool { return i.Code == tc.code && strings.Contains(i.Message, tc.says) }) {
			t.Errorf("%q: want %s %q, got %s %v", tc.new, tc.code, tc.says, d.State, d.Issues)
		}
		p.write(tc.kind, tc.body)
	}
	// A heading inside code is an example, so nothing about it is checked.
	p.write(spec.Requirements, strings.Replace(scope, "Use a fake clock.\n", "Use a fake clock.\n\n```markdown\ntext\n# Notes\ntext\n```\n", 1))
	if d := p.document(spec.Requirements); !d.Valid() {
		t.Error(d.Issues)
	}
}

// A line that looks like an item and declares nothing would drop out of every
// count in silence, so it is refused where it stands.
func TestNothingThatLooksLikeAnItemIsSkipped(t *testing.T) {
	p := newProject(t)
	scope := p.draft(spec.Requirements)
	plan := p.draft(spec.Plan)
	const rule, risk = "- FR-01: Confirm timeouts\n", "- IMP-01: Keep the existing timeout message.\n"
	for name, tc := range map[string]struct{ kind, after, line, says string }{
		"a rule in bold":              {spec.Requirements, rule, "- **FR-02**: Reject late clocks.", "FR-02 opens this line and declares nothing"},
		"a rule without its colon":    {spec.Requirements, rule, "- FR-02 Reject late clocks.", "Use - FR-01: followed by a description"},
		"a rule with a dash":          {spec.Requirements, rule, "- FR-02 — Reject late clocks.", "Use - FR-01: followed by a description"},
		"a rule with another bullet":  {spec.Requirements, rule, "* FR-02: Reject late clocks.", "Use - FR-01: followed by a description"},
		"a rule in a numbered list":   {spec.Requirements, rule, "1. FR-02: Reject late clocks.", "Use - FR-01: followed by a description"},
		"a rule as a paragraph":       {spec.Requirements, rule, "\nFR-02: Reject late clocks.", "FR-02 opens this line and declares nothing"},
		"a rule as a heading":         {spec.Requirements, rule, "\n### FR-02: Reject late clocks\n", "FR-02 opens this line and declares nothing"},
		"a rule without its number":   {spec.Requirements, rule, "- FR-X: Reject late clocks.", "Use - FR-01: followed by a description"},
		"a rule without an ID":        {spec.Requirements, rule, "- Reject late clocks.", "Give each item of this section an ID, as - FR-01"},
		"a rule among the criteria":   {spec.Requirements, draftSteps + "\n", "\n- FR-02: Reject late clocks.", "section 2, Requirements (FR / NFR)"},
		"a question without heading":  {spec.Requirements, risk, "\n**Q-01** Which clock?", "Q-01 opens this line and declares nothing"},
		"a risk with a link in front": {spec.Requirements, risk, "- [RISK-01](#risk-01): The clock drifts.", "RISK-01 opens this line and declares nothing"},
		"a rule in a table":           {spec.Requirements, rule, "\n| FR-02 | Reject late clocks. |", "FR-02 opens this line and declares nothing"},
		"a task without its colon":    {spec.Plan, "- M01.TASK01: Confirm timeouts\n", "- M01.TASK02 Read the clock", "Write the item as - M01.TASK01: title"},
		"a task under another item":   {spec.Plan, "- M01.TASK01: Confirm timeouts\n", "  - M01.TASK02: Read the clock", "Start the item at the beginning of the line"},
		"a task of another milestone": {spec.Plan, "- M01.TASK01: Confirm timeouts\n", "- M02.TASK02: Read the clock", "Move M02.TASK02 under the heading of M02"},
		"a task in bold":              {spec.Plan, "- M01.TASK01: Confirm timeouts\n", "- **M01.TASK02**: Read the clock", "M01.TASK02 opens this line and declares nothing"},
		"a task of no milestone":      {spec.Plan, "- M01.TASK01: Confirm timeouts\n", "- TASK02: Read the clock", "Give each item of this section an ID, as - M01.TASK01"},
		"a final check without an ID": {spec.Plan, "- FINAL01: Verify all criteria against the final revision\n", "- Read the notes", "Give each item of this section an ID, as - FINAL01"},
	} {
		t.Run(name, func(t *testing.T) {
			body := map[string]string{spec.Requirements: scope, spec.Plan: plan}[tc.kind]
			before, _, ok := strings.Cut(body, tc.after)
			if !ok {
				t.Fatalf("the record has no %q", tc.after)
			}
			p.write(tc.kind, strings.Replace(body, tc.after, tc.after+tc.line+"\n", 1))
			defer p.write(tc.kind, body)
			line := strings.Count(before+tc.after, "\n") + 1 + strings.Count(tc.line, "\n") - strings.Count(strings.TrimLeft(tc.line, "\n"), "\n")
			d := p.document(tc.kind)
			if d.State != markdown.Invalid || !slices.ContainsFunc(d.Issues, func(i markdown.Issue) bool { return i.Line == line && strings.Contains(i.Message, tc.says) }) {
				t.Fatalf("want %q on line %d, got %s %v", tc.says, line, d.State, d.Issues)
			}
		})
	}
	// A sentence may open with an ID, and a quote or code is somebody else's text.
	for _, prose := range []string{"FR-01 keeps the clock honest.", "> - FR-02: Quoted.", "```\n- FR-02: Code.\n```", "- FR-02: Real.\n\n  FR-01 comes first.", "| FR-01 | The clock. |"} {
		p.write(spec.Requirements, strings.Replace(scope, rule, rule+"\n"+prose+"\n", 1))
		if d := p.document(spec.Requirements); slices.ContainsFunc(d.Issues, func(i markdown.Issue) bool { return i.Code == "declaration" }) {
			t.Errorf("%q: %v", prose, d.Issues)
		}
	}
}

// The first line of an item is what every list of the interface and of section 1
// shows, so it stays short and on one line. A rule is a sentence of its own.
func TestFirstLineOfAnItemIsATitle(t *testing.T) {
	p := newProject(t)
	scope := p.draft(spec.Requirements)
	plan := p.draft(spec.Plan)
	long := strings.Repeat("a", 101)
	for _, tc := range []struct{ kind, old, new, id string }{
		{spec.Requirements, "- AC-01 (FR-01, NFR-01): Confirm timeouts", "- AC-01 (FR-01, NFR-01): ", "AC-01"},
		{spec.Plan, "- M01.TASK01: Confirm timeouts", "- M01.TASK01: ", "M01.TASK01"},
		{spec.Plan, "- M01.VAL01 (AC-01): Confirm timeouts", "- M01.VAL01 (AC-01): ", "M01.VAL01"},
		{spec.Plan, "- FINAL02: Verify that the documentation and the open risks match the result", "- FINAL02: ", "FINAL02"},
	} {
		body := map[string]string{spec.Requirements: scope, spec.Plan: plan}[tc.kind]
		if !strings.Contains(body, tc.old) {
			t.Fatalf("the record has no %q:\n%s", tc.old, body)
		}
		for text, says := range map[string]string{
			long:                     "The title of " + tc.id + " has 101 characters. Use up to 100",
			"Read the clock\n  once": "Write the title of " + tc.id + " on one line",
			long[1:]:                 "",
		} {
			p.write(tc.kind, strings.Replace(body, tc.old, tc.new+text, 1))
			d := p.document(tc.kind)
			if says == "" && !d.Valid() || says != "" && !strings.Contains(strings.Join(issues(d), "\n"), says) {
				t.Errorf("%s with %q: want %q, got %v", tc.id, text, says, d.Issues)
			}
		}
		p.write(tc.kind, body)
	}
	p.write(spec.Requirements, strings.Replace(scope, "- FR-01: Confirm timeouts", "- FR-01: "+long+"\n  "+long, 1))
	if d := p.document(spec.Requirements); !d.Valid() {
		t.Error("a rule is no title", d.Issues)
	}
}

// Faber did not record who decided on a plan from before it had approvals. The
// same plan never answered what a new one has to answer.
func TestPlanWithoutARecordedDecisionKeepsItsShape(t *testing.T) {
	p := newProject(t)
	p.draft(spec.Requirements)
	plan := p.draft(spec.Plan)
	old := regexp.MustCompile(`(?s)### (Parts|Open risks)\n.*?(## \d)`).ReplaceAllString(plan, "$2")
	p.write(spec.Plan, old)
	if d := p.document(spec.Plan); d.State != markdown.Partial || len(d.Issues) != 2 ||
		!strings.Contains(d.Issues[0].Message, "### Parts") || !strings.Contains(d.Issues[1].Message, "None known.") {
		t.Fatal(d.State, d.Issues)
	}
	p.write(spec.Plan, strings.Replace(old, "- **Status** pending", "- **Status** unrecorded", 1))
	if d := p.document(spec.Plan); !d.Valid() {
		t.Fatal(d.Issues)
	}
	r := p.inspect()
	g := spec.Approval{Actor: "Ana", Date: "2026-12-19", Source: "PR 12", Digest: r.Records[spec.Plan].Digest, Requirements: r.Records[spec.Requirements].Digest}
	if _, err := r.PrepareApproval(spec.Plan, g); err == nil || !strings.Contains(err.Error(), "plan.md is not ready for a decision") || !strings.Contains(err.Error(), "### Parts") {
		t.Fatal(err)
	}
}

// An agent decides what nobody asked a person about, and nothing else.
func TestAgentDecidesWithoutADate(t *testing.T) {
	p := newProject(t)
	scope := p.draft(spec.Requirements)
	const alone = "\n#### DEC-01\n\n**Read the clock of the database**\n\n- **Affects** FR-01\n- **Decided by** Agent\n\nOne clock is enough.\n"
	p.write(spec.Requirements, scope+alone)
	if d := p.document(spec.Requirements); !d.Valid() || len(d.Choices) != 1 {
		t.Fatal(d.Issues)
	}
	for name, edit := range map[string][2]string{
		"answers a question":  {"- **Affects** FR-01\n", "- **Answers** [Q-01](#q-01)\n- **Affects** FR-01\n"},
		"a person needs both": {"**Decided by** Agent", "**Decided by** Ana"},
		"a date of its own":   {"**Decided by** Agent\n", "**Decided by** Agent\n- **Date** 2026-12-19\n"},
	} {
		p.write(spec.Requirements, scope+question+strings.Replace(alone, edit[0], edit[1], 1))
		if d := p.document(spec.Requirements); d.Valid() {
			t.Error(name)
		}
	}
	p.write(spec.Requirements, scope+strings.Replace(alone, "by** Agent", "by** agent", 1))
	if d := p.document(spec.Requirements); len(d.Issues) != 1 || !strings.Contains(d.Issues[0].Message, "Write only - **Decided by** Agent") {
		t.Error(d.Issues)
	}
}

// A line that still waits for its text keeps a record from an approval, wherever
// it stands. Text that quotes or codes the same dots says something else.
func TestLeftoversOfADraft(t *testing.T) {
	p := newProject(t)
	scope, plan := p.draft(spec.Requirements), p.draft(spec.Plan)
	for _, tc := range []struct{ kind, after, line string }{
		{spec.Requirements, "Use a fake clock.\n", "\n..."},
		{spec.Requirements, "Use a fake clock.\n", "\n- …"},
		{spec.Requirements, "Use a fake clock.\n", "\n1. ..."},
		{spec.Plan, "- M01.TASK01: Confirm timeouts\n", "\n  ..."},
		{spec.Plan, "- M01.TASK01: Confirm timeouts\n", "  - ..."},
	} {
		body := map[string]string{spec.Requirements: scope, spec.Plan: plan}[tc.kind]
		before, _, ok := strings.Cut(body, tc.after)
		if !ok {
			t.Fatal("nothing to follow", tc.after)
		}
		p.write(tc.kind, strings.Replace(body, tc.after, tc.after+tc.line+"\n", 1))
		line := strings.Count(before+tc.after+tc.line, "\n") + 1
		if d := p.document(tc.kind); d.State != markdown.Partial || len(d.Issues) != 1 || d.Issues[0].Line != line {
			t.Errorf("%q: %s %v", tc.line, d.State, d.Issues)
		}
		p.write(tc.kind, body)
	}
	p.write(spec.Requirements, strings.Replace(scope, "Use a fake clock.\n", "Use a fake clock... and wait.\n\n> first\n> ...\n> last\n\n```\n...\n```\n", 1))
	if d := p.document(spec.Requirements); !d.Valid() {
		t.Error(d.Issues)
	}
}

// Below a fence or a comment that never closes nothing can be read, so the
// check names that line alone.
func TestUnclosedBlocks(t *testing.T) {
	p := newProject(t)
	scope := p.draft(spec.Requirements)
	for _, open := range []string{"```go", "~~~~", "<!-- note"} {
		at := "Use a fake clock.\n"
		before, _, _ := strings.Cut(scope, at)
		p.write(spec.Requirements, strings.Replace(scope, at, at+"\n"+open+"\n", 1))
		d := p.document(spec.Requirements)
		if line := strings.Count(before+at, "\n") + 2; d.State != markdown.Invalid || len(d.Issues) != 1 || d.Issues[0].Line != line || d.Issues[0].Code != "fence" {
			t.Errorf("%q: %s %v", open, d.State, d.Issues)
		}
	}
	// The mark at the margin ends the item, so it opens another fence.
	at := "Use a fake clock.\n"
	before, _, _ := strings.Cut(scope, at)
	p.write(spec.Requirements, strings.Replace(scope, at, at+"\n- one\n\n  ```text\n  x\n```\n", 1))
	if d := p.document(spec.Requirements); len(d.Issues) != 1 || d.Issues[0].Line != strings.Count(before+at, "\n")+4 || d.Issues[0].Code != "fence" {
		t.Error(d.State, d.Issues)
	}
	p.write(spec.Requirements, strings.Replace(scope, at, at+"\n- one\n\n  ```text\n  x\n  ```\n", 1))
	if d := p.document(spec.Requirements); !d.Valid() {
		t.Error(d.State, d.Issues)
	}
}
