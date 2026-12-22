package spec

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/markdown"
)

func TestRequirementsHeader(t *testing.T) {
	const header = "- **Track** standard (compact)\n- **Status** pending"
	goal := RequirementOperation{Op: "add", Kind: "G", Text: "Keep one deadline."}
	for name, tc := range map[string]struct{ header, message string }{
		"repeated":        {header + "\n- **Status** approved", "L6: Repeated field Status"},
		"unknown":         {header + "\n- **Vocabulary** updated", "L6: Unknown field Vocabulary. Expected Track, Status, Amendment, Decided by, Date, Source"},
		"other order":     {"- **Status** pending\n- **Track** standard (compact)", "L5: Keep the fields in this order: Track, Status, Amendment, Decided by, Date, Source"},
		"another track":   {"- **Track** large\n- **Status** pending", "L4: Choose standard, standard (compact) or architectural"},
		"decision":        {"- **Track** standard (compact)\n- **Status** yes", "L5: Expected - **Status** pending. Only `faber approve` records a decision"},
		"no status":       {"- **Track** standard (compact)", "L1: Add - **Status** pending to the list under the title"},
		"no track":        {"- **Status** pending", "L1: Add - **Track** standard to the list under the title"},
		"emptied":         {"- **Track**\n- **Status** pending", "L4: Choose standard, standard (compact) or architectural"},
		"second line":     {header + "\n  approved by a guest", "L5: Write one field a line, such as - **Track** value"},
		"lazy line":       {header + "\napproved by a guest", "L5: Write one field a line, such as - **Track** value"},
		"nested list":     {header + "\n  - approved", "L5: Write one field a line, such as - **Track** value"},
		"plain item":      {header + "\n- approved", "L6: Write one field a line, such as - **Track** value"},
		"colon":           {"- **Track:** standard (compact)\n- **Status** pending", "L4: Unknown field Track:. Expected Track, Status, Amendment, Decided by, Date, Source"},
		"further down":    {header + "\n\nWords.\n\n- **Status** approved", "L9: Keep Status at the top, with the other fields"},
		"after a gap":     {header + "\n\n* __Decided by:__ Ana", "L7: Keep Decided by at the top, with the other fields"},
		"hidden":          {"<div hidden>\n\n" + header + "\n\n</div>", "L1: Add - **Track** standard to the list under the title"},
		"below the words": {"Words first.\n\n" + header, "L1: Add - **Track** standard to the list under the title"},
		"a quotation":     {"> **Track** standard (compact)\n> **Status** pending", "L1: Add - **Track** standard to the list under the title"},
	} {
		t.Run(name, func(t *testing.T) {
			source := strings.Replace(cellDraft, header, tc.header, 1)
			d := readDraft(source).Records[Requirements]
			var found []string
			for _, issue := range d.Issues {
				found = append(found, fmt.Sprintf("L%d: %s", issue.Line, issue.Message))
			}
			if d.Valid() || !slices.Contains(found, tc.message) {
				t.Fatalf("want %q in %q", tc.message, found)
			}
			if p := rejectedDraft(t, readDraft(source), goal); p.Reason != lockedDraft {
				t.Fatal(p)
			}
		})
	}
	hidden := readDraft(strings.Replace(cellDraft, "# Validate scope", "# Validate scope <span hidden>", 1)).Records[Requirements]
	if !slices.ContainsFunc(hidden.Issues, func(i markdown.Issue) bool { return i.Line == 4 && i.Message == "Keep the field Track visible" }) {
		t.Fatal(hidden.Issues)
	}
	// Anything but a field is prose, which the header keeps as written.
	for _, extra := range []string{
		"\n\nThe owner decided on **Status** approved.", "\n\n> - **Status** approved", "\n\n~~~\n- **Status** approved\n~~~", "\n\n<!--\n- **Status** approved\n-->", "\n\n- Retired: G-09",
	} {
		source := strings.Replace(cellDraft, header, header+extra, 1)
		if result := mustEdit(t, source, goal); !strings.Contains(string(result.data), header+extra) {
			t.Fatalf("changed the header with %q", extra)
		}
	}
	// The first line names the language with its canonical spelling.
	for _, tag := range []string{"", " EN", " pt-br", " x", " en extra"} {
		source := strings.Replace(cellDraft, " en -->", tag+" -->", 1)
		if d := readDraft(source).Records[Requirements]; d.State != "unrecognized" {
			t.Fatalf("accepted the language %q: %s", tag, d.State)
		}
	}
}

func TestRequirementsDeferredTargets(t *testing.T) {
	const question = `
#### Q-01

**Which behavior should the rule and example demonstrate?**

- **For** Owner
- Affects FR-03, AC-10

**Impact** Both need the same cutoff.
`
	const deferral = `
#### DEC-01

**Wait for the pilot**

- Defers [Q-01](#q-01)
- **Scope** Checkout
- **Decided by** Owner
- **Date** 2026-12-18

Collect examples first.

**Revisit when** The pilot ends.
`
	const answer = `
#### DEC-02

**Keep the pilot settings**

- Supersedes [DEC-01](#dec-01)
- Answers [Q-01](#q-01)
- **Scope** Checkout
- **Decided by** Owner
- **Date** 2026-12-19

The pilot confirmed those settings.
`
	text := phrase("FR-03", "behavior checks", "behavioral checks")
	for _, repeat := range []bool{false, true} {
		source := cellDraft + question + deferral
		want := []string{"Q-01"}
		if repeat {
			source = strings.Replace(source, "- **Scope** Checkout", "- Affects FR-03, AC-10", 1)
			want = append(want, "DEC-01")
		}
		r := inspectDraft(t, source)
		if d := r.Records[Requirements]; !d.Valid() || d.Choices[0].State != "deferred" {
			t.Fatal(d.Issues, d.Choices)
		}
		for _, op := range []RequirementOperation{text, keyed()} {
			f, err := r.FocusRequirements(op.ID)
			if err != nil || !f.Eligible || !slices.Equal(f.Item.ProtectedBy, want) {
				t.Fatalf("deferred %s: %+v %v", op.ID, f.Item, err)
			}
			if p := rejected(t, source, op); p.Reason != lockedDraft || p.ID != op.ID || !strings.Contains(p.Detail, "Q-01") {
				t.Fatal(p)
			}
		}
		resolved := source + answer
		wantBytes := strings.NewReplacer(text.Old, text.New, keyed().Old, keyed().New).Replace(resolved)
		if result := mustEdit(t, resolved, text, keyed()); string(result.data) != wantBytes {
			t.Fatal("a superseded deferral affected edits after the answer")
		}
	}
}

func TestRequirementsDraftNumbers(t *testing.T) {
	goal := RequirementOperation{Op: "add", Kind: "G", Text: "Keep one deadline."}
	for _, id := range []string{"FR-003", "FR-18446744073709551616"} {
		source := strings.ReplaceAll(cellDraft, "FR-15", id)
		before, _, _ := strings.Cut(source, "- "+id+":")
		line := 1 + strings.Count(before, "\n")
		r := readDraft(source)
		if d := r.Records[Requirements]; (d.State == "invalid") != (id == "FR-003") {
			t.Fatalf("the reader detects numeric collisions without limiting existing IDs to uint64: %v", d.Issues)
		}
		for _, item := range []string{"", "G-01"} {
			f, err := r.FocusRequirements(item)
			if err != nil || f.Eligible || !strings.Contains(strings.Join(f.Reasons, " "), fmt.Sprintf("%s L%d", id, line)) {
				t.Fatalf("expected %s at L%d: %+v %v", id, line, f, err)
			}
		}
		if p := rejectedDraft(t, r, goal); p.Reason != lockedDraft || p.ID != id || p.Line != line {
			t.Fatal(p)
		}
	}
	if f, err := inspectDraft(t, cellDraft).FocusRequirements(""); err != nil || !f.Eligible {
		t.Fatal(f, err)
	}
	if e := mustEdit(t, cellDraft, addRule("One cutoff.")); e.Changes[0].ID != "FR-16" {
		t.Fatal(e.Changes)
	}
	maximum := strings.ReplaceAll(cellDraft, "FR-15", "FR-18446744073709551615")
	if f, err := inspectDraft(t, maximum).FocusRequirements(""); err != nil || !f.Eligible {
		t.Fatal(f, err)
	}
	if e := mustEdit(t, maximum, goal); e.Changes[0].ID != "G-02" {
		t.Fatal(e.Changes)
	}
}

func TestRequirementsIncompleteChoiceLinks(t *testing.T) {
	base := strings.Replace(cellDraft, "FR-02, FR-04", "FR-02, FR-03, FR-04", 1)
	for _, c := range []struct{ id, relation string }{
		{"DEC-01", "Affects"}, {"Q-01", "Affects"}, {"AMD-01", "Changes"},
	} {
		source := base + "\n#### " + c.id + "\n\n- " + c.relation + " FR-03\n\n> - " + c.relation + " AC-10\n"
		r := inspectDraft(t, source)
		if d := r.Records[Requirements]; d.State != "partial" || d.Choices != nil || len(d.Issues) != 1 {
			t.Fatal(d.State, d.Issues, d.Choices)
		}
		f, err := r.FocusRequirements("FR-03")
		if err != nil || f.Eligible || f.Item.ProtectedBy != nil || !strings.Contains(strings.Join(f.Reasons, " "), "incomplete") {
			t.Fatalf("uncertain protection: %+v %+v %v", f, f.Item, err)
		}
		line := strings.Count(source, "\n") - 2
		if len(f.Item.Links) != 1 || f.Item.Links[0].ID != "G-01" || len(f.Item.Incoming) != 2 || f.Item.Incoming[0].ID != "AC-10" || f.Item.Incoming[1] != (ChoiceLink{c.relation, c.id, line}) {
			t.Fatalf("lost known links: %+v", f.Item)
		}
		if other, err := r.FocusRequirements("AC-10"); err != nil || other.Item.Incoming != nil || other.Item.ProtectedBy != nil {
			t.Fatalf("unexpected certainty: %+v %v", other.Item, err)
		}
	}
	source := cellDraft + `
#### DEC-01

**Keep the clock**

- Affects FR-02
- **Decided by** Owner
- **Date** 2026-12-18

Use one clock for all parties.
`
	f, err := inspectDraft(t, source).FocusRequirements("AC-10")
	if err != nil || !f.Eligible || f.Item.Incoming == nil || len(f.Item.Incoming) != 0 || f.Item.ProtectedBy == nil || len(f.Item.ProtectedBy) != 0 {
		t.Fatalf("expected known empty lists: %+v %v", f.Item, err)
	}
}

func TestRequirementsBinaryDraft(t *testing.T) {
	for _, text := range []string{"One\x00rule.", strings.Repeat("a", 8192) + "\x00"} {
		source := strings.Replace(cellDraft, "One rule.", text, 1)
		r := inspectDraft(t, source)
		for _, item := range []string{"", "FR-01"} {
			var problem *RequirementError
			if _, err := r.FocusRequirements(item); !errors.As(err, &problem) || problem.Reason != lockedDraft {
				t.Fatalf("binary file projected as text: %v", err)
			}
		}
		var problem *RequirementError
		if edit, err := prepareDraft(r, addRule("One cutoff.")); !errors.As(err, &problem) || problem.Reason != lockedDraft || edit.data != nil || r.Records[Requirements].Source() != source {
			t.Fatalf("binary draft produced a candidate or changed source: %v", err)
		}
	}
	text := strings.ReplaceAll(strings.Replace(cellDraft, "One rule.", "One\trule.", 1), "\n", "\r\n")
	if result := mustEdit(t, text, addRule("One cutoff.")); !strings.Contains(string(result.data), "One\trule.\r\n") {
		t.Fatal("lost tabs or CRLF")
	}
}
