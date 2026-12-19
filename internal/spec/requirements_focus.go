package spec

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/pkg/faber"
)

// Keep source facts separate from the public projection. An unfinished
// section can suppress that projection without removing an effective choice.
type draftFacts struct {
	compact       bool
	lines         []markdown.Line
	scope         []ScopeItem
	links         map[string][]ChoiceLink
	choices       []Choice
	untitledLinks map[string][]ChoiceLink
}

// RequirementError addresses an invocation or a particular source obstacle.
type RequirementError struct {
	Reason string `json:"reason"`
	Index  *int   `json:"index,omitempty"`
	Field  string `json:"field,omitempty"`
	ID     string `json:"id,omitempty"`
	Line   int    `json:"line,omitempty"`
	Detail string `json:"-"`
}

func (e *RequirementError) Error() string {
	path := e.ID
	if e.Index != nil {
		path = fmt.Sprintf("operation %d %s", *e.Index, path)
	}
	if e.Field != "" {
		path += " " + e.Field
	}
	if e.Line > 0 {
		path += fmt.Sprintf(" L%d", e.Line)
	}
	return strings.TrimSpace(path + " " + e.Reason + " — " + e.Detail)
}

func (e *RequirementError) Unwrap() error {
	switch e.Reason {
	case invalidInput, "unknown_alias", wrongFamily, duplicateTarget:
		return faber.ErrUsage
	}
	return nil
}

// RequirementSummary describes the declaration itself. File restrictions
// are independent of an incomplete or owner-protected item.
type RequirementSummary struct {
	ID          string   `json:"id"`
	Kind        string   `json:"kind"`
	Line        int      `json:"line"`
	EndLine     int      `json:"end_line"`
	Summary     string   `json:"summary"`
	Truncated   bool     `json:"truncated"`
	Complete    bool     `json:"complete"`
	ProtectedBy []string `json:"protected_by"`
}

// RequirementItem pairs one original block with the edges declared in this record.
type RequirementItem struct {
	RequirementSummary
	Block    string       `json:"block"`
	Links    []ChoiceLink `json:"links"`
	Incoming []ChoiceLink `json:"incoming"`
}

// RequirementsFocus describes a single revision, including why it may be locked.
type RequirementsFocus struct {
	Record
	Path     string                `json:"path"`
	State    string                `json:"state"`
	Digest   string                `json:"digest"`
	Eligible bool                  `json:"eligible"`
	Reasons  []string              `json:"reasons"`
	Items    *[]RequirementSummary `json:"items,omitempty"`
	Item     *RequirementItem      `json:"item,omitempty"`
}

type draftItem struct {
	RequirementItem
	lines      []markdown.Line
	start, end int
	criterion  *Criterion
}

type draftIndex struct {
	doc     *Document
	ordered []*draftItem
	byID    map[string]*draftItem
	reasons []string
}

func (r Report) draftIndex() (*draftIndex, error) {
	d := r.Records[Requirements]
	if d.State == markdown.Absent || !utf8.Valid(d.source) || bytes.IndexByte(d.source, 0) >= 0 || d.draft == nil {
		return nil, &RequirementError{Reason: lockedDraft, Detail: "Read the original Markdown. Expected UTF-8 requirements v5 without NUL bytes."}
	}
	idx := &draftIndex{doc: d, byID: map[string]*draftItem{}, reasons: []string{}}
	if d.State != markdown.Recognized && d.State != markdown.Partial {
		idx.reasons = append(idx.reasons, "Invalid structure. Run requirements check.")
	}
	if d.Decision != "PENDING" {
		idx.reasons = append(idx.reasons, "Expected a single explicit pending decision.")
	}
	idx.checkHeader()
	for _, kind := range []string{Plan, Execution, Review} {
		if rec := r.Records[kind]; rec != nil && rec.State != markdown.Absent {
			idx.reasons = append(idx.reasons, kind+".md already exists.")
		}
	}
	idx.collect()
	idx.relations()
	idx.checkIssues()
	return idx, nil
}

// A direct paragraph or heading inside the opening quotation can
// contradict v5 metadata. Nested lists, code and separate quotes are examples.
func (idx *draftIndex) checkHeader() {
	lines := idx.doc.draft.lines
	if len(lines) == 0 {
		return
	}
	seen := map[string]bool{}
	header := true
	for i, l := range lines[:lines[0].QuoteLines] {
		if i > 0 && !l.Continued {
			header = false
		}
		// The v5 reader uses the raw first paragraph. A comment or code
		// span can hide its canonical field from the rendered quotation.
		if header && l.Quote && (l.Raw == "> Decision: PENDING" && l.QuoteLabel != "Decision" ||
			trackStart.MatchString(l.Raw) && l.QuoteLabel != "Track") {
			idx.reasons = append(idx.reasons, fmt.Sprintf("L%d — Hidden metadata in the opening quotation.", l.Number))
			return
		}
		for _, name := range []string{"decision", "track"} {
			if !strings.EqualFold(l.QuoteLabel, name) {
				continue
			}
			if seen[name] {
				idx.reasons = append(idx.reasons, fmt.Sprintf("L%d — Repeated %s in the opening quotation.", l.Number, name))
				return
			}
			seen[name] = true
		}
	}
}

func (idx *draftIndex) collect() {
	d := idx.doc
	items := map[int]*draftItem{}
	add := func(id, text string, line int) *draftItem {
		kind, _, _ := strings.Cut(id, "-")
		summary := RequirementSummary{ID: id, Kind: kind, Line: line, Complete: true, ProtectedBy: []string{}}
		const limit = 120
		if utf8.RuneCountInString(text) > limit {
			text = string([]rune(text)[:limit])
			summary.Truncated = true
		}
		summary.Summary = text
		item := &draftItem{RequirementItem: RequirementItem{RequirementSummary: summary, Links: []ChoiceLink{}, Incoming: []ChoiceLink{}}}
		items[line] = item
		return item
	}
	for _, s := range d.draft.scope {
		if s.Kind != riskKind {
			add(s.ID, s.Text, s.Line)
		}
	}
	for id, r := range d.Rules {
		add(id, r.Text, r.Line)
	}
	for i, c := range d.Declarations {
		add(c.ID, c.Text, c.Line).criterion = &d.Declarations[i]
	}
	lines := d.draft.lines
	for i, l := range lines {
		item := items[l.Number]
		if l.ItemLines == 0 || item == nil {
			continue
		}
		item.lines = lines[i : i+l.ItemLines]
		item.start, item.end = l.Offset, l.ItemEnd
		item.Block = string(d.source[item.start:item.end])
		item.EndLine = l.Number + strings.Count(item.Block, "\n")
		idx.byID[item.ID] = item
		idx.ordered = append(idx.ordered, item)
	}
}

func (idx *draftIndex) checkIssues() {
	d := idx.doc
	choices := map[int]bool{}
	uncertain := false
	for _, c := range d.draft.choices {
		choices[c.Line] = true
	}
	for _, issue := range d.Issues {
		if issue.Line == 1 && strings.HasPrefix(issue.Message, "Complete sections through") {
			idx.reasons = append(idx.reasons, issue.Message)
		}
		i, _ := slices.BinarySearchFunc(idx.ordered, issue.Line, func(item *draftItem, line int) int { return item.EndLine - line })
		if i < len(idx.ordered) && idx.ordered[i].Line <= issue.Line {
			idx.ordered[i].Complete = false
		}
		if choices[issue.Line] {
			uncertain = true
			idx.reasons = append(idx.reasons, fmt.Sprintf("L%d — %s", issue.Line, issue.Message))
		}
	}
	if uncertain && d.State == markdown.Partial {
		idx.reasons = append(idx.reasons, "Choice relationships may be incomplete. Review the original Markdown.")
		for _, item := range idx.ordered {
			item.Incoming = append(item.Incoming, d.draft.untitledLinks[item.ID]...)
			if len(item.Incoming) == 0 {
				item.Incoming = nil
			}
			item.ProtectedBy = nil
		}
	}
}

func (idx *draftIndex) relations() {
	d := idx.doc
	if d.State == markdown.Invalid {
		for _, item := range idx.ordered {
			item.Links, item.Incoming, item.ProtectedBy = nil, nil, nil
		}
		return
	}

	for _, item := range idx.ordered {
		for _, l := range d.draft.links[item.ID] {
			if l.Relation == "Supports" {
				idx.edge(item.ID, l.Relation, l.ID, l.Line)
			}
		}
		for _, id := range d.Coverage[item.ID] {
			idx.edge(item.ID, "Covers", id, item.Line)
		}
		for _, l := range item.lines {
			for _, m := range researchLink.FindAllStringSubmatch(l.Raw, -1) {
				idx.edge(item.ID, "Cites", m[1], l.Number)
			}
		}
	}
	idx.relatedChoices()
}

func (idx *draftIndex) relatedChoices() {
	d := idx.doc
	for _, s := range d.draft.scope {
		for _, res := range s.Responses {
			for _, id := range res.Targets {
				idx.edge(s.ID, res.Kind, id, res.Line)
			}
		}
	}
	for _, c := range d.draft.choices {
		for _, l := range c.Links {
			target := idx.byID[l.ID]
			if target == nil {
				continue
			}
			idx.edge(c.ID, l.Relation, l.ID, l.Line)
			if c.protectsTarget() {
				target.ProtectedBy = append(target.ProtectedBy, c.ID)
			}
		}
	}
}

func (c Choice) protectsTarget() bool {
	if c.kind() == "Q" {
		return c.State == "open" || c.State == "delegated" || c.State == "deferred"
	}
	return c.State != "superseded"
}

func (idx *draftIndex) edge(from, rel, to string, line int) {
	if a := idx.byID[from]; a != nil {
		a.Links = append(a.Links, ChoiceLink{rel, to, line})
	}
	if b := idx.byID[to]; b != nil {
		b.Incoming = append(b.Incoming, ChoiceLink{rel, from, line})
	}
}

// FocusRequirements returns the index or one exact declaration at a single revision.
func (r Report) FocusRequirements(id string) (RequirementsFocus, error) {
	idx, err := r.draftIndex()
	if err != nil {
		return RequirementsFocus{}, err
	}
	if _, err := idx.numbers(); err != nil {
		idx.reasons = append(idx.reasons, err.Error())
	}
	d := idx.doc
	f := RequirementsFocus{Record: Record{r.ID, Requirements}, Path: d.Path, State: d.State, Digest: d.Digest, Eligible: len(idx.reasons) == 0, Reasons: idx.reasons}
	if id == "" {
		items := make([]RequirementSummary, 0, len(idx.ordered))
		for _, item := range idx.ordered {
			items = append(items, item.RequirementSummary)
		}
		f.Items = &items
	} else {
		item := idx.byID[id]
		if item == nil {
			return RequirementsFocus{}, &RequirementError{Reason: unknownID, ID: id, Field: "item", Detail: "Inspect the requirements index."}
		}
		if slices.ContainsFunc(d.Issues, func(i markdown.Issue) bool { return i.Code == "duplicate" && i.Message == "Duplicate "+id }) {
			return RequirementsFocus{}, &RequirementError{Reason: ambiguousPassage, ID: id, Detail: "Check the invalid declarations."}
		}
		f.Item = &item.RequirementItem
	}
	return f, nil
}
