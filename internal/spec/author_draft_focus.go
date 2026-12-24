package spec

import (
	"bytes"
	"fmt"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/markdown"
)

// DraftField describes one named section, draft declaration or reservation.
// Text is the exact value a replacement must select. Block includes its
// structural Markdown and any subordinate notes.
type DraftField struct {
	ID         string       `json:"id"`
	Kind       string       `json:"kind"`
	Parent     string       `json:"parent,omitempty"`
	Line       int          `json:"line"`
	EndLine    int          `json:"end_line"`
	Text       string       `json:"text"`
	Block      string       `json:"block"`
	Complete   bool         `json:"complete"`
	Hidden     bool         `json:"-"` // A visible milestone may still need children before it is complete.
	Retired    bool         `json:"retired,omitempty"`
	Links      []ChoiceLink `json:"links"`
	Incoming   []ChoiceLink `json:"incoming"`
	start, end int
}

// DraftFields inspects the existing research or plan, including an unfinished
// template. Its source is never read again to resolve the reported links.
func (r Report) DraftFields(kind string) ([]DraftField, error) {
	d := r.Records[kind]
	if kind != Research && kind != Plan || d == nil || d.State == markdown.Absent {
		return nil, fmt.Errorf("missing %s draft", kind)
	}
	if !draftReadable(d) {
		return nil, fmt.Errorf("cannot inspect %s.md (%s)", kind, d.State)
	}
	lines := markdown.Parse(d.source)
	ranges, err := d.narrativeRanges(kind, lines)
	if err != nil {
		return nil, err
	}
	var fields []DraftField
	for name, span := range ranges {
		text := string(d.source[span.start:span.end])
		fields = append(fields, DraftField{ID: name, Kind: sectionField, Text: text, Line: span.line, start: span.start, end: span.end,
			Hidden: text != "" && span.hidden})
	}
	if kind == Plan {
		fields = slices.Concat(fields, reservations(lines), d.planFields(lines))
	} else {
		fields = append(fields, d.researchItems(lines)...)
	}
	for i := range fields {
		if fields[i].start < 0 || fields[i].end < fields[i].start || fields[i].end > len(d.source) {
			return nil, fmt.Errorf("unknown source range for %s", fields[i].ID)
		}
		d.finishDraftField(&fields[i])
	}
	slices.SortStableFunc(fields, func(a, b DraftField) int { return a.start - b.start })
	if kind == Research {
		r.citingRecords(fields)
	} else {
		planParents(fields)
	}
	return fields, nil
}

// Section diagnostics point to the heading, outside the selected bytes.
// Inspect the actual passage in context, including markup opened before it.
func visibleNarrative(lines []markdown.Line, start, end int) bool {
	return slices.ContainsFunc(lines, func(l markdown.Line) bool {
		return l.Offset >= start && l.Offset < end && !markdown.Empty(l.WithLabels)
	})
}

// An ID alone cannot make a description visible. An explicit draft
// placeholder is incomplete but can already carry a link.
func hiddenDescription(l markdown.Line, text string) bool {
	return markdown.Empty(l.WithLabels) || !markdown.Empty(text) && emptyDescription(l)
}

// researchItems lists what a research declares, with the sources of each
// recommendation.
func (d *Document) researchItems(lines []markdown.Line) []DraftField {
	var fields []DraftField
	for _, l := range researchParts(lines) {
		parts := declaration.FindStringSubmatch(l.Raw)
		if !l.List || parts == nil || parts[2] != recommendationKind && parts[2] != referenceKind {
			continue
		}
		f := DraftField{ID: parts[1], Kind: parts[2], Text: parts[4], Line: l.Number, start: l.Offset, end: l.ItemEnd, Hidden: hiddenDescription(l, parts[4])}
		if at := slices.IndexFunc(d.Recommendations, func(rec Recommendation) bool { return rec.ID == f.ID }); at >= 0 {
			for _, id := range d.Recommendations[at].Sources {
				f.Links = append(f.Links, ChoiceLink{"Rests on", id, l.Number})
			}
		}
		fields = append(fields, f)
	}
	return fields
}

func reservations(lines []markdown.Line) []DraftField {
	var fields []DraftField
	for _, l := range lines {
		if retiredStart.MatchString(l.Raw) && l.List {
			fields = append(fields, DraftField{ID: strings.TrimPrefix(l.Raw, "- Retired: "), Kind: "reservation", Line: l.Number,
				Retired: true, start: l.Offset, end: l.Offset + len(l.Raw)})
		}
	}
	return fields
}

func planParents(fields []DraftField) {
	for _, field := range fields {
		if field.Parent != "" && field.Kind != "FINAL" {
			if parent := fieldByID(fields, field.Parent); parent != nil {
				parent.Incoming = append(parent.Incoming, ChoiceLink{"Child", field.ID, field.Line})
			}
		}
		for _, link := range field.Links {
			if link.Relation == replaces {
				if prior := fieldByID(fields, link.ID); prior != nil {
					prior.Incoming = append(prior.Incoming, ChoiceLink{"Superseded by", field.ID, link.Line})
				}
			}
		}
	}
}

func (d *Document) planFields(lines []markdown.Line) []DraftField {
	byLine := map[int]markdown.Line{}
	for _, l := range lines {
		byLine[l.Number] = l
	}
	var fields []DraftField
	for _, m := range d.Milestones {
		l := byLine[m.Line]
		fields = append(fields, DraftField{ID: m.ID, Kind: "M", Text: m.Text, Line: m.Line,
			start: l.Offset, end: l.Offset + len(l.Raw), Hidden: hiddenDescription(l, m.Text)})
	}
	items, final, _ := d.PlanDeclarations()
	for _, item := range slices.Concat(items, final) {
		l := byLine[item.Line]
		f := DraftField{ID: item.ID, Kind: planFamily(item.ID), Text: item.Text, Line: item.Line,
			start: l.Offset, end: l.ItemEnd, Parent: item.Phase, Hidden: hiddenDescription(l, item.Text)}
		if parent, _, nested := strings.Cut(item.ID, "."); nested {
			f.Parent = parent
		}
		for _, id := range item.Impacts {
			f.Links = append(f.Links, ChoiceLink{"Addresses", id, item.Line})
		}
		for _, id := range item.Criteria {
			f.Links = append(f.Links, ChoiceLink{"Validates", id, item.Line})
		}
		fields = append(fields, f)
	}
	fields = append(fields, d.designFields(byLine)...)
	for _, c := range d.authorChoices() {
		end := len(d.source)
		if c.End != 0 {
			end = byLine[c.End].Offset
		}
		end = len(bytes.TrimRight(d.source[:end], "\r\n"))
		fields = append(fields, DraftField{ID: c.ID, Kind: decisionKind, Text: c.Title, Line: c.Line, Links: slices.Clone(c.Links),
			start: byLine[c.Line].Offset, end: end})
	}
	return fields
}

func (d *Document) finishDraftField(f *DraftField) {
	f.Block = string(d.source[f.start:f.end])
	f.EndLine = f.Line + strings.Count(f.Block, "\n")
	f.Complete = !f.Retired && !f.Hidden && !markdown.Empty(f.Text) && !slices.ContainsFunc(d.Issues, func(i markdown.Issue) bool {
		return i.Line >= f.Line && i.Line <= f.EndLine
	})
	if f.Links == nil {
		f.Links = []ChoiceLink{}
	}
	f.Incoming = []ChoiceLink{}
	f.Links = append(f.Links, d.sectionCitations(f.Block, f.Line)...)
}

// citingRecords names each record that cites a source or a recommendation. A
// record that cannot be read leaves the question open for all of them.
func (r Report) citingRecords(fields []DraftField) {
	refs := map[string]*DraftField{}
	for i := range fields {
		if fields[i].Kind != sectionField {
			refs[fields[i].ID] = &fields[i]
		}
	}
	for _, field := range fields {
		for _, link := range field.Links {
			if ref := refs[link.ID]; ref != nil && link.Relation == "Rests on" {
				ref.Incoming = append(ref.Incoming, ChoiceLink{"Supports", field.ID, field.Line})
			}
		}
	}
	for _, kind := range []string{Research, Requirements, Plan} {
		d := r.Records[kind]
		if d == nil || d.State != markdown.Absent && !draftReadable(d) {
			for _, ref := range refs {
				ref.Incoming = nil
			}
			return
		}
		for _, link := range d.citations {
			if ref := refs[link.ID]; ref != nil {
				ref.Incoming = append(ref.Incoming, ChoiceLink{"Cited by", d.Path, link.Line})
			}
		}
	}
}

func planFamily(id string) string {
	if !retiredIDs[Plan].MatchString(id) {
		return ""
	}
	if _, child, ok := strings.Cut(id, "."); ok {
		return strings.TrimRight(child, "0123456789")
	}
	return strings.TrimRight(id, "0123456789-")
}

func fieldByID(fields []DraftField, id string) *DraftField {
	for i := range fields {
		if fields[i].ID == id {
			return &fields[i]
		}
	}
	return nil
}
