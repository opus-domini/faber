package spec

import (
	"bytes"
	"slices"
	"strings"
	"testing"
)

const cellDraft = `<!-- faber:requirements v7 en -->
# Validate scope

- **Track** standard (compact)
- **Status** pending

## 1. Scope

- G-01: One rule.

## 2. Requirements

- FR-01: Clock source.
- FR-02: One editor.
- FR-03 (G-01): Run behavior checks.
- FR-04: Read the clock.
- FR-15: Keep the wording.
- NFR-01: Local only.

## 3. Criteria

- AC-10 (FR-01, FR-02, FR-04, FR-15, NFR-01): Reject an invalid reference

  #### Scenario Outline: Reject an invalid edit

  - Given an otherwise valid draft
  - When I introduce <edit>
  - Then the report identifies the file, offending line and <reason>
  - And the edit creates no usable reference

  ##### Examples:

  | edit | reason |
  | --- | --- |
  | a second G-01 | duplicate ID |
  | NG-1 |   malformed ID  |
  | a RISK-02 declaration in full section 3 | wrong section |
  | G-03 with only a comment as text | missing description |
  | a top-level Check in the risk section | missing parent |
  | an indented Mitigation with no description | missing response text |
  | a Check with no AC | missing check target |
  | a repeated FR-01 in one mitigation | duplicate target |

## 4. Risks

- IMP-01: Only the intended row changes.
`

func keyed() RequirementOperation {
	return RequirementOperation{Op: "replace-cell", ID: "AC-10", Outline: "Reject an invalid edit", Column: "reason", Where: &CellKey{"edit", "NG-1"}, Old: "malformed ID", New: "malformed identifier"}
}
func phrase(id, old, next string) RequirementOperation {
	return RequirementOperation{Op: "replace-text", ID: id, Old: old, New: next}
}

func TestProtectedIdentifierBoundaries(t *testing.T) {
	const sentence = "Run behavior checks."
	for _, tc := range []struct{ text, old, next string }{
		{"Follow FR-02.", ".", "x"},
		{"Follow REC-02.", ".", "x"},
		{"Follow REF-02.", ".", "x"},
		{"Follow FR-02.", ".", "ç"},
		{"Follow FR-02ç", "ç", "."},
		{"Named:AC-10", ":", "é"},
		{"NamedéAC-10", "é", ":"},
		{"Follow FR-02x", "x", "."},
		{"Named:AC-10", ":", "a"},
		{"NamedxAC-10", "x", ":"},
		{"See FR-02.MarkAC-10", ".Mark", "Mark."},
	} {
		src := strings.Replace(cellDraft, sentence, tc.text, 1)
		if err := rejected(t, src, phrase("FR-03", tc.old, tc.next)); err.Field != "new" {
			t.Fatal(tc, err)
		}
	}
	src := strings.Replace(cellDraft, sentence, "See FR-02, then AC-10.", 1)
	got := mustEdit(t, src, phrase("FR-03", ", then", ", and finally"))
	if string(got.data) != strings.Replace(src, ", then", ", and finally", 1) {
		t.Fatal("failed to preserve both identifiers")
	}
}

func TestOutlineErrorLocation(t *testing.T) {
	bad := addCriterion("#### Scenario Outline: Bad\n\n- When I pay at <time>\n- Then it works\n\n##### Examples:\n\n| amount |\n| --- |\n| 12 |", "FR-01")
	goal := RequirementOperation{Op: "add", Kind: "G", Text: "Keep the ledger."}
	for _, tc := range []struct {
		ops          []RequirementOperation
		index, shift int
	}{
		{[]RequirementOperation{keyed(), bad}, 1, 0},
		{[]RequirementOperation{bad, keyed(), goal}, 0, 1},
	} {
		p := rejected(t, cellDraft, tc.ops...)
		if p.Index == nil || *p.Index != tc.index || p.Field != "body" || p.ID != "AC-11" || p.Line != 53+tc.shift || !strings.Contains(p.Detail, "amount") {
			t.Fatalf("wrong target: %+v", p)
		}
	}
}

func TestRequirementsLiteralMarkdown(t *testing.T) {
	for _, body := range []string{
		"- When I enter `<!-- comment -->`\n- Then show the literal value.",
		"- When I use ``a ` <!-- -->``\n- Then show it.",
	} {
		edit := mustEdit(t, cellDraft, addCriterion(body, "FR-01"))
		if !strings.Contains(string(edit.data), strings.ReplaceAll(body, "\n", "\n  ")) {
			t.Fatal(string(edit.data))
		}
	}
	for _, body := range []string{
		"- When I enter `<!-- -->` <!-- hidden -->\n- Then show it.",
		"- When I enter `<!-- hidden -->\n- Then show it.",
	} {
		rejected(t, cellDraft, addCriterion(body, "FR-01"))
	}
	// The same spelling may be a reference only in the containing file.
	source := cellDraft + "\n[guide]: README.md\n"
	for _, field := range []string{"old", "new", "where"} {
		op := keyed()
		src := source
		switch field {
		case "old":
			src = strings.Replace(src, op.Old, "[guide]", 1)
			op.Old = "[guide]"
		case "new":
			op.New = "[guide]"
		case "where":
			src = strings.Replace(src, op.Where.Value, "[guide]", 1)
			op.Where.Value = "[guide]"
		}
		if p := rejected(t, src, op); p.Field != field || p.Reason != "invalid_input" {
			t.Fatal(p)
		}
		row := RequirementOperation{
			Op: editExample, ID: op.ID, Outline: op.Outline, Where: op.Where,
			Prior:  map[string]string{"edit": op.Where.Value, "reason": op.Old},
			Values: map[string]string{"edit": op.Where.Value, "reason": op.New},
		}
		if p := rejected(t, src, row); p.Reason != invalidInput || !strings.Contains(p.Detail, "plain example cells") {
			t.Fatal(field, p)
		}
		literal := strings.TrimSuffix(src, "\n[guide]: README.md\n")
		if got := mustEdit(t, literal, row).Result(); got != strings.Replace(literal, op.Old, op.New, 1) {
			t.Fatal(field, got)
		}
	}
	for _, value := range []string{"2 < 3", "2 * 3", "a__b", "[guide]"} {
		op := keyed()
		op.New = value
		b := mustEdit(t, cellDraft, op)
		op.Old, op.New = value, "1 + 2"
		got := mustEdit(t, string(b.data), op)
		if string(got.data) != strings.Replace(cellDraft, "malformed ID", "1 + 2", 1) {
			t.Fatal(value)
		}
	}
}

func TestRequirementsProse(t *testing.T) {
	g := RequirementOperation{Op: "add", Kind: "G", Text: "Protect the reader."}
	fix := phrase("FR-03", "behavior checks", "behavioral checks")
	want := strings.NewReplacer("One rule.", "One rule.\n- G-02: Protect the reader.", "behavior checks", "behavioral checks").Replace(cellDraft)
	e := mustEdit(t, cellDraft, fix, g)
	if string(e.data) != want || e.Changes[0].Links[0].ID != "G-01" || e.Changes[0].Line != 16 {
		t.Fatal(string(e.data), e.Changes)
	}
	for _, v := range []struct{ id, old string }{
		{"FR-03", "absent"}, {"FR-03", "FR-03"}, {"FR-03", "G-01"}, {"AC-10", "NFR-01"}, {"AC-10", "malformed ID"}, {"AC-10", "---"}, {"AC-10", "<reason>"}, {"AC-10", "Examples"}, {"AC-10", "reason"},
	} {
		rejected(t, cellDraft, phrase(v.id, v.old, "changed"))
	}
	sentence := "Run behavior checks."
	for _, tc := range []struct{ text, old, next string }{
		{"banana", "ana", "piece"}, {"say it and say it", "say it", "leave"}, {"Read `code`.", "code", "value"},
		{"Read <!-- secret --> text.", "secret", "value"}, {"See [guide](README.md).", "guide", "source"},
		{"See [guide].", "guide", "source"}, {"Read this\n  at noon", "this at", "now"},
		{"Check here.\n  - Note: Nested review.", "Nested", "Updated"},
		{"Implement FR-01.", "01", "99"}, {"See AC-10 and DEC-01.", "DEC-01", "DEC-02"},
		{"Implement FR-01.", "FR-01", "FR-02"}, {"Implement FR-xx.", "xx", "01"},
		{"Keep x_foo_", "x", "!"}, {"Keep !_foo_", "!", "x"},
		{"Read one.", "one", "one\n- When a new step"}, {"Read one.", "one", "*two*"},
		{"Read one.", "one", "`two`"}, {"Read one.", "one", "<time>"},
		{"Read one.", "one", "[two](url)"}, {"Read **one**.", "one", "two"},
	} {
		source := strings.Replace(cellDraft, sentence, tc.text, 1) + "\n[source]: plan.md\n"
		rejected(t, source, phrase("FR-03", tc.old, tc.next))
	}
	table := strings.Replace(cellDraft, sentence, "Check the deadline | Time\n  --- | ---\n  Deadline | Noon", 1)
	for _, s := range []string{"Time", "Check the deadline", "---", "Noon", "Deadline"} {
		rejected(t, table, phrase("FR-03", s, "replace"))
	}
	notes := strings.Replace(cellDraft, "## 4. Risks", "  - Note: Ordinary note.\n  - Note of editor: Original provenance.\n\n## 4. Risks", 1)
	rejected(t, notes, phrase("AC-10", "Original", "New"))
	for _, old := range []string{"Ordinary", "otherwise", "invalid reference"} {
		got := mustEdit(t, notes, phrase("AC-10", old, "other"))
		if string(got.data) != strings.Replace(notes, old, "other", 1) {
			t.Fatal(old)
		}
	}
	protected := cellDraft + `
#### DEC-01

**Protect the wording**

- Affects FR-15
- **Decided by** Owner
- **Date** 2026-12-18

The author chose this phrasing.

#### AMD-01

**Change the examples**

- Changes AC-10
- **Changed** 2026-12-18
- **Confirmation** Pending

**Before** None.

**After** Eight rows.

**Why** Check every case.

**Impact** Keep eight rows.
`
	for _, tc := range []struct {
		op     RequirementOperation
		choice string
	}{{phrase("FR-15", "Keep", "Lose"), "DEC-01"}, {keyed(), "AMD-01"}} {
		if p := rejected(t, protected, tc.op); p.Reason != "draft_locked" || !strings.Contains(p.Detail, tc.choice) {
			t.Fatal(p)
		}
	}
}

func TestRequirementsCell(t *testing.T) {
	op := keyed()
	got := mustEdit(t, cellDraft, op)
	c := got.Changes[0]
	if string(got.data) != strings.Replace(cellDraft, op.Old, op.New, 1) || len(c.Links) != 5 || !slices.Equal(c.Cell.Row, []string{"NG-1", "malformed ID"}) || !slices.Equal(c.Cell.Columns, []string{"edit", "reason"}) || c.Cell.Where["edit"] != "NG-1" {
		t.Fatal(c)
	}
	b := draftBatch{index: &draftIndex{doc: &Document{source: []byte(cellDraft)}}, ops: []RequirementOperation{op}, changes: got.Changes}
	if err := b.preserved(got.data); err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{"", "  | NG-1 | malformed ID |\n", "  | a second G-01 | duplicate ID |\n  | a second G-01 | duplicate ID |\n"} {
		if b.preserved(bytes.Replace(got.data, []byte("  | a second G-01 | duplicate ID |\n"), []byte(v), 1)) == nil {
			t.Fatal("accepted changed row")
		}
	}
	if b.preserved(bytes.Replace(got.data, []byte("(FR-01, FR-02"), []byte("(FR-03, FR-02"), 1)) == nil {
		t.Fatal("lost link")
	}
	guide := strings.Replace(exampleBody, "| an unknown reference |", "|  an unknown reference  |\n| an unknown reference suffix |", 1)
	source := string(mustEdit(t, linkedDraft, addCriterion(guide, "FR-02"), addCriterion(guide, "FR-02")).data)
	source = strings.ReplaceAll(source, "\n", "\r\n")
	value := RequirementOperation{Op: "replace-cell", ID: "AC-01", Outline: "Check the example before and after an error", Column: "error", Old: "an unknown reference", New: "an unknown criterion reference"}
	if got := mustEdit(t, source, value); string(got.data) != strings.Replace(source, value.Old, value.New, 1) || got.Changes[0].Cell.Where != nil {
		t.Fatal(got)
	}
	outline := `#### Scenario Outline: Inspect a reopened validation

- When I use <viewport>
- Then I see <navigation>

##### Examples:

| viewport | navigation |
| --- | --- |
| 1117 × 1279 | Open |`
	other := strings.NewReplacer("Inspect a reopened validation", "Arrange the plan", "navigation", "plan").Replace(outline)
	source = string(mustEdit(t, linkedDraft, addCriterion(outline+"\n\n"+other, "FR-02")).data)
	value.Outline, value.Column, value.Old, value.New = "Inspect a reopened validation", "viewport", "1117 × 1279", "1117 × 1280"
	if string(mustEdit(t, source, value).data) != strings.Replace(source, value.Old, value.New, 1) {
		t.Fatal("wrong outline")
	}
	value.Column, value.Old, value.New = "navigation", "Open", "Inspect"
	if p := rejected(t, strings.Replace(source, "Arrange the plan", "  Inspect a reopened validation", 1), value); p.Reason != "ambiguous_passage" || p.Field != "outline" {
		t.Fatal(p)
	}
	same := strings.Replace(cellDraft, "a second G-01 | duplicate ID", "NG-10a | malformed ID", 1)
	for _, key := range []string{"NG-1", "NG-10a"} {
		op.Where.Value = key
		result := mustEdit(t, same, op)
		if result.Changes[0].Cell.Row[0] != key || strings.Count(string(result.data), op.Old) != 1 {
			t.Fatal(key)
		}
	}
}

func TestRequirementsCellBatch(t *testing.T) {
	g := RequirementOperation{Op: "add", Kind: "G", Text: "Protect the reader."}
	op := keyed()
	result := mustEdit(t, cellDraft, g, op)
	expected := strings.NewReplacer("One rule.", "One rule.\n- G-02: Protect the reader.", op.Old, op.New).Replace(cellDraft)
	before, _, _ := strings.Cut(expected, op.New)
	if string(result.data) != expected || result.Changes[1].EditLine != strings.Count(before, "\n")+1 || result.Changes[1].Cell.Row[0] != "NG-1" {
		t.Fatal(result)
	}
	if p := rejected(t, cellDraft, op, phrase("AC-10", "reference", "item")); p.Reason != "duplicate_target" || *p.Index != 1 {
		t.Fatal(p)
	}
	tests := []struct{ field, reason, old, next string }{
		{"outline", "no_match", "Reject an invalid edit", "Other"},
		{"column", "no_match", "| reason |", "| another |"},
		{"where", "no_match", "NG-1", "NG-10a"},
		{"where", "ambiguous_passage", "a second G-01", "NG-1"},
		{"old", "old_mismatch", "NG-1 |   malformed ID", "NG-1 |   wrong"},
		{"old", "ambiguous_passage", "duplicate ID", "malformed ID"},
		{"old", "no_match", "malformed ID", "malformed ID suffix"},
		{"old", "no_match", "malformed ID", "Malformed ID"},
	}
	for i, tc := range tests {
		current := keyed()
		source := strings.Replace(cellDraft, tc.old, tc.next, 1)
		if i == 1 {
			source = cellDraft
			current.Column = "another"
		}
		if i >= 5 {
			current.Where = nil
		}
		p := rejected(t, source, g, current)
		if p.Field != tc.field || p.Reason != tc.reason || *p.Index != 1 {
			t.Fatal(tc, p)
		}
	}
	for _, value := range []string{"_emphasis_", "_0_", "A-_0_-", "AT&amp;T", "&#124;"} {
		for _, field := range []string{"old", "new", "where"} {
			bad := keyed()
			switch field {
			case "old":
				bad.Old = value
			case "new":
				bad.New = value
			case "where":
				bad.Where.Value = value
			}
			if p := rejected(t, cellDraft, bad); p.Field != field || p.Reason != "invalid_input" {
				t.Fatal(p)
			}
		}
	}
	op.New = "user_id with AT&T"
	if got := mustEdit(t, cellDraft, op); string(got.data) != strings.Replace(cellDraft, op.Old, op.New, 1) {
		t.Fatal("changed literal underscores or ampersands")
	}
	op.Where.Column = "missing"
	if p := rejected(t, cellDraft, g, op); p.Field != "where" || p.Reason != "no_match" {
		t.Fatal(p)
	}
}

func FuzzRequirementsCell(f *testing.F) {
	f.Add("term", "neighbor")
	f.Add("time", "reason")
	f.Add("_0_", "A")
	f.Fuzz(func(t *testing.T, next, other string) {
		if len(next) > 80 || len(other) > 80 || !parameterName.MatchString(next) || !parameterName.MatchString(other) || strings.Contains(next, "__") {
			return
		}
		source := strings.Replace(cellDraft, "wrong section", other, 1)
		// Generate one word, without internal punctuation that can open emphasis.
		// The same value between delimiters must be rejected as emphasis.
		op := keyed()
		op.New = "a" + strings.ReplaceAll(next, "-", "x") + "z"
		got := mustEdit(t, source, op)
		if string(got.data) != strings.Replace(source, "NG-1 |   malformed ID", "NG-1 |   "+op.New, 1) {
			t.Fatal("changed unrelated bytes")
		}
		op.New = "_" + op.New + "_"
		if err := rejected(t, source, op); err.Reason != "invalid_input" || err.Field != "new" {
			t.Fatal(err)
		}
	})
}
