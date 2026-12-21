package spec

import (
	"fmt"
	"strings"
)

// RequirementField preserves the exact text of a selected field. Empty
// fields have a position but do not establish that the section is complete.
type RequirementField struct {
	Name    string       `json:"name"`
	Value   string       `json:"value"`
	Line    int          `json:"line"`
	EndLine int          `json:"end_line"`
	Links   []ChoiceLink `json:"links"`
}

func (idx *draftIndex) planRelations(plan *Document) {
	if plan == nil || !plan.Valid() || !inspectable(idx.doc) {
		return
	}
	work, _, _ := plan.PlanDeclarations()
	for _, task := range work {
		for _, id := range task.Impacts {
			idx.edge(task.ID, "Addresses", id, task.Line)
		}
		for _, id := range task.Criteria {
			idx.edge(task.ID, "Validates", id, task.Line)
		}
	}
	for _, c := range plan.Choices {
		for _, link := range c.Links {
			idx.edge(c.ID, link.Relation, link.ID, link.Line)
			if item := idx.byID[link.ID]; item != nil && c.protectsTarget() {
				item.ProtectedBy = append(item.ProtectedBy, c.ID)
			}
		}
	}
}

func (f *draftFacts) track() (string, int) {
	for _, line := range f.lines {
		if !line.Quote {
			break
		}
		if v, ok := strings.CutPrefix(line.Raw, "> Track: "); ok {
			return v, line.Number
		}
	}
	return "", 0
}

// RequirementSection returns the exact prose or metadata value, without
// extending an operation to the following declaration or heading.
func (d *Document) RequirementSection(field string) (string, int, error) {
	if d == nil || d.draft == nil || !inspectable(d) {
		return "", 0, fmt.Errorf("expected inspectable requirements")
	}
	switch field {
	case trackField:
		v, n := d.draft.track()
		return v, n, nil
	case noImpactsField:
		if d.draft.noImpacts != nil {
			value, line, _ := d.absenceParagraph()
			return value, line.Number, nil
		}
		return "", 0, nil
	}
	span, err := d.namedSection(Requirements, field)
	if err != nil {
		return "", 0, err
	}
	return string(d.source[span.start:span.end]), span.line, nil
}

// FocusRequirementSection shares the record identity and eligibility checks
// of focused declaration reads.
func (r Report) FocusRequirementSection(field string) (RequirementsFocus, error) {
	f, err := r.FocusRequirements("")
	if err != nil {
		return f, err
	}
	d := r.Records[Requirements]
	if !inspectable(d) {
		return RequirementsFocus{}, &RequirementError{Reason: lockedDraft, Field: sectionField, Detail: "Check the requirements structure before selecting a section."}
	}
	f.Section, err = d.focusField(field)
	if err != nil {
		return RequirementsFocus{}, &RequirementError{Reason: unknownID, Field: sectionField, Detail: err.Error()}
	}
	f.Items = nil
	f.Sections = nil
	return f, nil
}

func (d *Document) focusField(name string) (*RequirementField, error) {
	text, line, err := d.RequirementSection(name)
	if err != nil {
		return nil, err
	}
	return &RequirementField{
		Name: name, Value: text, Line: line, EndLine: line + strings.Count(text, "\n"),
		Links: d.sectionCitations(text, line),
	}, nil
}

// An earlier block can hide the entire field without changing its bytes.
// Clearing a field intentionally leaves no visible value.
func (f *RequirementField) matches(d *Document, expected string) bool {
	if f.Value != expected {
		return false
	}
	if expected == "" {
		return true
	}
	for i, l := range d.draft.lines {
		if l.Number != f.Line {
			continue
		}
		switch f.Name {
		case trackField:
			return l.QuoteLabel == "Track"
		case noImpactsField:
			return !emptyDescription(l)
		default:
			return visibleNarrative(d.draft.lines[i:], l.Offset, l.Offset+len(f.Value))
		}
	}
	return false
}

func (d *Document) sectionCitations(text string, line int) []ChoiceLink {
	if text == "" {
		return []ChoiceLink{}
	}
	return d.citationsBetween(line, line+strings.Count(text, "\n"))
}
