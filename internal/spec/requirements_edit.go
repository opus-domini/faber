package spec

import (
	"bytes"
	"cmp"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/markdown"
)

// RequirementChange describes one splice in original byte coordinates.
// Line and EndLine locate the resulting declaration. EditLine locates the
// change. ProseColumn counts bytes from one within the edited paragraph or clause.
type RequirementChange struct {
	Target         string            `json:"target,omitempty"`
	Selector       map[string]string `json:"selector,omitempty"`
	Effects        []ChoiceLink      `json:"effects,omitempty"`
	PriorCitations []ChoiceLink      `json:"prior_citations,omitempty"`
	Index          int               `json:"index"`
	Op             string            `json:"op"`
	Kind           string            `json:"kind"`
	ID             string            `json:"id"`
	As             string            `json:"as,omitempty"`
	Links          []ChoiceLink      `json:"links"`
	Line           int               `json:"line"`
	EndLine        int               `json:"end_line"`
	EditLine       int               `json:"edit_line"`
	ProseColumn    int               `json:"prose_column,omitempty"`
	Offset         int               `json:"offset"`
	Old            string            `json:"old"`
	New            string            `json:"new"`
	Cell           *ExampleEdit      `json:"cell,omitempty"`
	expected       string
	targets        []string
	resultOffset   int
}

// ExampleEdit preserves the requested selector even if another selector
// could have produced the same bytes.
type ExampleEdit struct {
	Outline string            `json:"outline"`
	Column  string            `json:"column"`
	Where   map[string]string `json:"where,omitempty"`
	Columns []string          `json:"columns"`
	Row     []string          `json:"row"`
}

// RequirementsEdit contains the reviewable result, with no writer or reservation.
type RequirementsEdit struct {
	Record
	Path   string `json:"path"`
	Before string `json:"before"`
	After  string `json:"after"`

	State   string              `json:"state"`
	Changes []RequirementChange `json:"changes"`
	Aliases map[string]string   `json:"aliases"`

	data []byte
}

type draftBatch struct {
	plain, cells []markdown.Span
	index        *draftIndex
	ops          []RequirementOperation
	aliases      map[string]string
	changes      []RequirementChange
}

// Result returns the reviewed Markdown, including the original line endings.
func (e RequirementsEdit) Result() string { return string(e.data) }

// PrepareRequirements computes an entire change against this inspection.
// It never touches the filesystem or the caller's operations.
func (r Report) PrepareRequirements(ops []RequirementOperation) (RequirementsEdit, error) {
	if len(ops) > 0 && ops[0].Choice != nil {
		gate := r.Approval(Requirements)
		if gate.State != gatePending {
			edit, err := r.amendRule(ops, gate)
			if err != nil {
				return RequirementsEdit{}, ops[0].failure(0, lockedDraft, "op", err.Error())
			}
			return edit, nil
		}
	}
	if slices.ContainsFunc(ops, func(op RequirementOperation) bool { return !op.spliceOnly() }) {
		return r.prepareTransitions(ops)
	}
	idx, err := r.draftIndex()
	if err != nil {
		return RequirementsEdit{}, err
	}
	return r.prepareSplices(idx, ops)
}

func (r Report) prepareSplices(idx *draftIndex, ops []RequirementOperation) (RequirementsEdit, error) {
	d := r.Records[Requirements]
	high, err := idx.numbers()
	if err != nil {
		return RequirementsEdit{}, err
	}
	if len(idx.reasons) > 0 {
		return RequirementsEdit{}, &RequirementError{Reason: lockedDraft, Detail: strings.Join(idx.reasons, " ")}
	}
	if len(ops) == 0 {
		return RequirementsEdit{}, &RequirementError{Reason: invalidInput, Field: "input", Detail: "Expected a nonempty array."}
	}
	b := draftBatch{index: idx, ops: slices.Clone(ops), aliases: map[string]string{}}
	if err := b.allocate(high); err != nil {
		return RequirementsEdit{}, err
	}
	if err := b.resolve(); err != nil {
		return RequirementsEdit{}, err
	}
	data, err := b.splice()
	if err != nil {
		return RequirementsEdit{}, err
	}
	candidate := r.requirementsSnapshot(data)
	result := candidate.Records[Requirements]
	next, err := candidate.draftIndex()
	if err != nil {
		return RequirementsEdit{}, err
	}
	if err := b.verify(next); err != nil {
		return RequirementsEdit{}, err
	}
	edit := RequirementsEdit{Record: Record{r.ID, Requirements}, Path: d.Path, Before: d.Digest, After: result.Digest, State: result.State, Aliases: b.aliases, Changes: b.changes, data: data}
	return edit, nil
}

// Interpret saved or proposed bytes without applying later lifecycle records
// to a draft that predates them. Research links must still resolve.
func (r Report) requirementsSnapshot(data []byte) Report {
	d := &Document{Report: markdown.Report{Path: r.Records[Requirements].Path, Digest: manifest.HashContent(data)}, source: data}
	snapshot := Report{ID: r.ID, Records: map[string]*Document{Requirements: d, Research: r.Records[Research]}}
	snapshot.analyze(Requirements, d)
	return snapshot
}

func (b *draftBatch) resolve() error {
	for i, op := range b.ops {
		var c RequirementChange
		var err error
		if op.Op == addOperation {
			c, err = b.addition(i)
		} else {
			c, err = b.correction(i)
		}
		if err != nil {
			return err
		}
		b.changes = append(b.changes, c)
	}
	return nil
}

// Retain operation order for reporting and use a separate physical order
// for splicing. Several missing families can share a compact section.
func (b *draftBatch) splice() ([]byte, error) {
	src := b.index.doc.source
	order := make([]int, len(b.changes))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(i, j int) int {
		a, z := b.changes[i], b.changes[j]
		if a.Offset != z.Offset {
			return cmp.Compare(a.Offset, z.Offset)
		}
		return cmp.Compare(slices.Index(families, a.Kind), slices.Index(families, z.Kind))
	})
	var out bytes.Buffer
	cursor := 0
	line := 1
	for _, i := range order {
		c := &b.changes[i]
		if c.Offset < cursor || !bytes.HasPrefix(src[c.Offset:], []byte(c.Old)) {
			return nil, b.ops[i].failure(i, lockedDraft, "id", "Overlapping or uncertain source ranges.")
		}
		gap := src[cursor:c.Offset]
		out.Write(gap)
		line += bytes.Count(gap, []byte("\n"))
		c.resultOffset = out.Len()
		c.EditLine = line
		if c.Op == addOperation {
			c.EditLine += strings.Count(strings.TrimSuffix(c.New, c.expected), "\n")
		}
		out.WriteString(c.New)
		line += strings.Count(c.New, "\n")
		cursor = c.Offset + len(c.Old)
	}
	out.Write(src[cursor:])
	return out.Bytes(), nil
}

func (b *draftBatch) issue(c RequirementChange, detail string) *RequirementError {
	field := "new"
	if c.Op == addOperation {
		field = "text"
		if c.Kind == acceptance {
			field = "body"
		}
	}
	err := b.ops[c.Index].failure(c.Index, invalidInput, field, detail)
	err.Line = c.EditLine
	return err
}

func (b *draftBatch) shifted(line int) int {
	result := line
	for _, c := range b.changes {
		if c.Op == addOperation && line > 1 && c.Offset < b.index.lineStart(line) {
			result += strings.Count(c.New, "\n")
		}
	}
	return result
}

func (idx *draftIndex) lineStart(line int) int {
	i, ok := slices.BinarySearchFunc(idx.doc.draft.lines, line, func(l markdown.Line, n int) int { return l.Number - n })
	if !ok {
		return len(idx.doc.source)
	}
	return idx.doc.draft.lines[i].Offset
}

func (b *draftBatch) verify(next *draftIndex) error {
	allowed := map[markdown.Issue]bool{}
	for _, issue := range b.index.doc.Issues {
		issue.Line = b.shifted(issue.Line)
		allowed[issue] = true
	}
	for _, issue := range next.doc.Issues {
		if !allowed[issue] {
			return b.issueAt(issue.Line, issue.Message)
		}
	}
	if len(next.reasons) != 0 {
		return b.issue(b.changes[0], "The result would change draft eligibility.")
	}
	if err := b.checkLiterals(next); err != nil {
		return err
	}
	return b.verifyItems(next)
}

func (b *draftBatch) verifyItems(next *draftIndex) error {
	var effects []ChoiceLink
	expected := make(map[string]string, len(b.index.ordered))
	for _, item := range b.index.ordered {
		expected[item.ID] = item.Block
	}
	for i, c := range b.changes {
		item := next.byID[c.ID]
		if item == nil || !item.Complete || item.Block != c.expected {
			return b.issue(c, "Expected one complete declaration owning the requested content.")
		}
		if err := b.verifyDeclaration(c, item); err != nil {
			return err
		}
		expected[c.ID] = c.expected
		b.changes[i].Line, b.changes[i].EndLine, b.changes[i].Links = item.Line, item.EndLine, item.Links
		if c.Op == addOperation {
			b.changes[i].Effects = item.Links
			effects = append(effects, item.Links...)
		}
	}
	if !b.index.doc.citationsMatch(next.doc, effects, false) {
		return b.issue(b.changes[0], "Unexpected changes to research citations.")
	}
	if len(expected) != len(next.ordered) {
		return b.issue(b.changes[0], "Unexpected declaration count.")
	}
	for _, item := range next.ordered {
		if expected[item.ID] != item.Block {
			return b.issueAt(item.Line, "The edit would change another item.")
		}
	}
	return b.preserved(next.doc.source)
}

// A correction can be near the end of an item. Measure the block from
// its declaration in the candidate, independently of request order.
func (b *draftBatch) issueAt(line int, detail string) *RequirementError {
	for _, c := range b.changes {
		start := c.EditLine
		if c.Op != addOperation {
			start = b.shifted(b.index.byID[c.ID].Line)
		}
		if line >= start && line <= start+strings.Count(c.expected, "\n") {
			problem := b.issue(c, detail)
			problem.Line = line
			return problem
		}
	}
	return &RequirementError{Reason: invalidInput, Field: "input", Line: line, Detail: detail}
}

func (b *draftBatch) verifyAddition(c RequirementChange, item *draftItem) error {
	if c.Kind == acceptance && !allLinesOwned(item) {
		return b.issue(c, "The criterion has content outside its parsed clauses.")
	}
	if c.Kind == impactKind && (item.Area != b.ops[c.Index].Area || item.Value != b.ops[c.Index].Text) {
		return b.issue(c, "Expected the exact area and impact text.")
	}
	return nil
}

func (b *draftBatch) verifyDeclaration(c RequirementChange, item *draftItem) error {
	var ids []string
	for _, link := range item.Links {
		if link.Relation != citesReference {
			ids = append(ids, link.ID)
		}
	}
	if !slices.Equal(ids, c.targets) {
		return b.issue(c, "The resulting relationships differ from the request.")
	}
	if c.Op == addOperation {
		return b.verifyAddition(c, item)
	}
	before := b.index.byID[c.ID]
	if item.Area != before.Area {
		return b.issue(c, "A text correction must preserve the impact area.")
	}
	if len(changedCitations(before.Links, item.Links)) > 0 {
		return b.issue(c, "A literal correction must preserve research citations.")
	}
	return nil
}

// Reconstruct the original from just the reported edits. An unexpected
// change outside a splice, including a duplicate or moved row, must fail.
func (b *draftBatch) preserved(data []byte) error {
	edits := slices.Clone(b.changes)
	slices.SortFunc(edits, func(a, z RequirementChange) int { return cmp.Compare(a.resultOffset, z.resultOffset) })
	cursor := 0
	var original bytes.Buffer
	for _, c := range edits {
		if c.resultOffset < cursor || c.resultOffset > len(data) || !bytes.HasPrefix(data[c.resultOffset:], []byte(c.New)) {
			return b.issue(c, "The reported change does not match the result.")
		}
		original.Write(data[cursor:c.resultOffset])
		original.WriteString(c.Old)
		cursor = c.resultOffset + len(c.New)
	}
	original.Write(data[cursor:])
	if !bytes.Equal(original.Bytes(), b.index.doc.source) {
		return b.issue(edits[0], "Unrequested source changes.")
	}
	return nil
}

// Comments and reference definitions may disappear during block parsing.
// Only whitespace may be omitted in a submitted criterion.
func allLinesOwned(item *draftItem) bool {
	n := 0
	for line := range strings.SplitSeq(item.Block, "\n") {
		if strings.TrimSpace(line) != "" {
			n++
		}
	}
	return n == len(item.lines)
}

func (b *draftBatch) checkLiterals(next *draftIndex) error {
	var plain, cells []markdown.Span
	for _, c := range b.changes {
		switch c.Op {
		case replaceCell:
			if cells == nil {
				cells = markdown.CellText(next.doc.source)
			}
			if _, ok := literalContext(cells, c.resultOffset, len(c.New)); !ok {
				return b.issue(c, "The new cell would become protected Markdown.")
			}
			continue
		case addOperation:
			continue
		}
		if plain == nil {
			plain = markdown.PlainText(next.doc.source)
		}
		start := next.lineStart(c.EditLine)
		rest, _, _ := bytes.Cut(next.doc.source[start:], []byte("\n"))
		before, ok := literalContext(b.plain, c.Offset, len(c.Old))
		after, literal := literalContext(plain, c.resultOffset, len(c.New))
		if !ok || !literal || before != after || !sameProtection(rest, c.resultOffset-start, c.Old, c.New) {
			return b.issue(c, "The new passage would become protected Markdown.")
		}
	}
	return nil
}
