package spec

import (
	"bytes"
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/opus-domini/faber/internal/markdown"
)

const (
	withdrawFinding  = "withdraw-finding"
	reviewIndexField = "index"
	reviewVerdict    = "verdict"
	completeReview   = "complete"
	incompleteReview = "incomplete"
	reviewDecision   = "decision"
	reviewFinding    = "finding"
	approvedReview   = "APPROVED"
	unverifiedReview = "unverified"
)

// ReviewOperation addresses one proposal in one pending evaluation. The
// command requires Old to be present, even when the value is empty.
type ReviewOperation struct {
	Op       string   `json:"op"`
	Round    string   `json:"round"`
	Field    string   `json:"field,omitempty"`
	ID       string   `json:"id,omitempty"`
	Old      string   `json:"old"`
	Text     string   `json:"text,omitempty"`
	Title    string   `json:"title,omitempty"`
	Severity string   `json:"severity,omitempty"`
	Status   string   `json:"status,omitempty"`
	Evidence string   `json:"evidence,omitempty"`
	Sources  []string `json:"sources,omitempty"`
	Verdict  string   `json:"verdict,omitempty"`
}

// ReviewChange includes the derived changes that need their own grants.
type ReviewChange struct {
	Op     string       `json:"op"`
	Round  string       `json:"round"`
	Target string       `json:"target"`
	ID     string       `json:"id"`
	Before string       `json:"before"`
	After  string       `json:"after"`
	Links  []ChoiceLink `json:"links,omitempty"`
}

type reviewReplacement struct {
	start, end int
	text       string
}

type reviewBatch struct {
	report  Report
	doc     *Document
	page    reviewPage
	patches []reviewReplacement
	changes []ReviewChange
	edited  map[string]bool
	added   strings.Builder
	retired strings.Builder
	high    uint64
}

// PrepareReview renders the addressed fields against one immutable reading.
// The caller publishes the body and the generated index as a single file.
func (r Report) PrepareReview(ops []ReviewOperation) (string, []ReviewChange, error) {
	d := r.Records[Review]
	n := len(d.Evaluations) - 1
	if n < 0 || d.State != markdown.Partial || d.index == "" || d.Evaluations[n].Complete {
		return "", nil, &RequirementError{Reason: lockedDraft, Detail: "Edit only a pending review. Use review new or review reassess to begin one."}
	}
	page, err := d.reviewPage(n)
	if err != nil {
		return "", nil, err
	}
	b := reviewBatch{report: r, doc: d, page: page, edited: map[string]bool{}}
	for i, op := range ops {
		if err := b.change(op); err != nil {
			err.Index = &i
			return "", nil, err
		}
	}
	return b.finish(n)
}

func (op ReviewOperation) subject() string {
	switch op.Op {
	case "set-field":
		return op.Field
	case completeReview:
		return reviewVerdict
	default:
		return op.ID
	}
}

func (b *reviewBatch) change(op ReviewOperation) *RequirementError {
	if op.Round != b.page.ID {
		return &RequirementError{Reason: lockedDraft, ID: op.Round, Detail: "Address only the pending round " + b.page.ID + "."}
	}
	if op.Op == "add-finding" {
		return b.add(op)
	}
	id := op.subject()
	f, ok := b.page.field(id)
	if !ok {
		return &RequirementError{Reason: unknownID, ID: id, Detail: "Read the subjects in " + op.Round + "."}
	}
	if b.edited[id] {
		return &RequirementError{Reason: duplicateTarget, ID: id, Detail: "Change each field only once in the batch."}
	}
	b.edited[id] = true
	if op.Old != f.Value {
		return &RequirementError{Reason: "stale_value", Field: "old", ID: id, Line: f.Line, Detail: "Compare the exact value from review show before preparing an edit."}
	}
	if op.Op == withdrawFinding {
		if f.Kind != reviewFinding {
			return &RequirementError{Reason: lockedDraft, ID: id, Detail: "Withdraw only a new finding of the current pending round."}
		}
		return b.withdraw(f)
	}
	next, reason := op.render(f)
	if reason != "" {
		return &RequirementError{Reason: invalidInput, ID: id, Line: f.Line, Detail: reason}
	}
	next = ending(b.doc.source, next)
	if next == f.Source && op.Op != completeReview {
		return &RequirementError{Reason: "unchanged", ID: id, Line: f.Line, Detail: "Supply a different value."}
	}
	e := ReviewChange{Op: op.Op, Round: op.Round, Target: id, ID: id, Before: f.Source, After: next}
	if op.Op == completeReview {
		e.Target = op.Round
	}
	if f.Kind == sectionField && f.start == f.end {
		next = ending(b.doc.source, gap(b.doc.source[:f.start])) + next + ending(b.doc.source, "\n\n")
	}
	b.patches = append(b.patches, reviewReplacement{f.start, f.end, next})
	e.Links = reviewProofChanges(f, op.Sources)
	b.changes = append(b.changes, e)
	return nil
}

func (b *reviewBatch) add(op ReviewOperation) *RequirementError {
	if b.page.addAt == 0 {
		return &RequirementError{Reason: lockedDraft, Detail: "Complete the numbered review outline before adding a finding."}
	}
	if b.high == 0 {
		for id := range b.doc.identities {
			suffix, ok := strings.CutPrefix(id, "REV-")
			if !ok {
				continue
			}
			n, err := strconv.ParseUint(suffix, 10, 64)
			if err != nil {
				return &RequirementError{Reason: lockedDraft, Detail: "The highest finding ID exceeds the supported range."}
			}
			b.high = max(b.high, n)
		}
	}
	if b.high == math.MaxUint64 {
		return &RequirementError{Reason: lockedDraft, Detail: "No larger finding ID is available."}
	}
	b.high++
	id := fmt.Sprintf("REV-%03d", b.high)
	text, reason := op.render(ReviewField{ID: id, Kind: reviewFinding})
	if reason != "" {
		return &RequirementError{Reason: invalidInput, ID: id, Detail: reason}
	}
	b.added.WriteString(text + "\n\n")
	b.changes = append(b.changes, ReviewChange{Op: op.Op, Target: "REV", ID: id, Round: op.Round, After: ending(b.doc.source, text), Links: reviewProofChanges(ReviewField{}, op.Sources)})
	return nil
}

func (b *reviewBatch) withdraw(f ReviewField) *RequirementError {
	exec := b.report.Records[Execution]
	if !exec.Valid() && exec.State != markdown.Absent {
		return &RequirementError{Reason: lockedDraft, ID: f.ID, Detail: "Unable to rule out references from execution.md."}
	}
	b.report.reviewIncoming(&f)
	if len(f.Incoming) > 0 {
		var ids []string
		for _, link := range f.Incoming {
			ids = append(ids, link.ID)
		}
		return &RequirementError{Reason: lockedDraft, ID: f.ID, Detail: "Preserve the finding referenced by " + strings.Join(ids, ", ") + "."}
	}
	b.patches = append(b.patches, reviewReplacement{f.start, f.end, ""})
	reservation := "- Retired: " + f.ID
	b.retired.WriteString(reservation + "\n")
	b.changes = append(b.changes,
		ReviewChange{Op: withdrawFinding, Target: f.ID, ID: f.ID, Round: b.page.ID, Before: f.Source, Links: reviewProofChanges(f, nil)},
		ReviewChange{Op: "retire", Target: f.ID, ID: f.ID, Round: b.page.ID, After: reservation})
	return nil
}

func reviewProofChanges(f ReviewField, sources []string) []ChoiceLink {
	var links []ChoiceLink
	for _, l := range f.Links {
		if l.Relation == citesReference && !slices.Contains(sources, l.ID) {
			links = append(links, ChoiceLink{Relation: uncitesReference, ID: l.ID})
		}
	}
	for _, id := range sources {
		links = append(links, ChoiceLink{Relation: citesReference, ID: id})
	}
	return links
}

func (b *reviewBatch) result() ([]byte, error) {
	if b.retired.Len() > 0 {
		start := b.doc.indexFrom - len(indexStart)
		b.patches = append(b.patches, reviewReplacement{start, start, ending(b.doc.source, gap(b.doc.source[:start])+b.retired.String()+"\n")})
	}
	if b.added.Len() > 0 {
		start := b.page.addAt
		b.patches = append(b.patches, reviewReplacement{start, start, ending(b.doc.source, gap(b.doc.source[:start])+b.added.String())})
	}
	// An empty introduction can start at the first finding or decision.
	// Insert it before consuming the bytes of that separate field.
	slices.SortStableFunc(b.patches, func(a, z reviewReplacement) int {
		return cmp.Or(cmp.Compare(a.start, z.start), cmp.Compare(a.end, z.end))
	})
	var out bytes.Buffer
	at := 0
	for _, p := range b.patches {
		if p.start < at {
			return nil, &RequirementError{Reason: duplicateTarget, Detail: "The selected review fields overlap."}
		}
		out.Write(b.doc.source[at:p.start])
		out.WriteString(p.text)
		at = p.end
	}
	out.Write(b.doc.source[at:])
	return out.Bytes(), nil
}

// Reparse before and after indexing. No operation except complete can
// promote a draft, even if a reviewer already typed a verdict by hand.
func (b *reviewBatch) finish(n int) (string, []ReviewChange, error) {
	raw, err := b.result()
	if err != nil {
		return "", nil, err
	}
	d := b.candidate(raw)
	if d.index == "" || d.State == markdown.Invalid {
		return "", nil, invalidReview(d)
	}
	before := string(b.doc.source[b.doc.indexFrom:b.doc.indexTo])
	if d.index != before {
		b.changes = append(b.changes, ReviewChange{Op: reviewIndexField, Target: b.page.ID, ID: reviewIndexField, Round: b.page.ID, Before: before, After: d.index})
	}
	d = b.candidate(d.indexed())
	if d.State == markdown.Invalid || len(d.Evaluations) != n+1 {
		return "", nil, invalidReview(d)
	}
	if b.edited[reviewVerdict] != d.Evaluations[n].Complete || b.edited[reviewVerdict] != d.Valid() {
		return "", nil, &RequirementError{Reason: incompleteReview, Detail: "Complete all required review sections, evidence and decisions. Supply the verdict through complete in the same batch."}
	}
	if err := b.verify(d, n); err != nil {
		return "", nil, err
	}
	return string(d.source), b.changes, nil
}

func (b *reviewBatch) verify(d *Document, n int) error {
	page, err := d.reviewPage(n)
	if err != nil {
		return err
	}
	if err := b.verifyPreserved(page); err != nil {
		return err
	}
	if !b.doc.preservesReviewLinks(d, b.patches) {
		return &RequirementError{Reason: unverifiedReview, Detail: "The edit changed a Markdown link or image outside its permitted scope."}
	}
	for _, e := range b.changes {
		f, ok := page.field(e.ID)
		switch e.Op {
		case "retire":
			ok = slices.ContainsFunc(d.Retired, func(r RuleLocation) bool { return r.ID == e.ID })
		case withdrawFinding:
			ok = !ok
		case reviewIndexField:
			ok = string(d.source[d.indexFrom:d.indexTo]) == e.After
		default:
			ok = ok && f.Source == e.After && (f.Complete || f.Kind == sectionField && e.After == "") && exactReviewCitations(f, e.Links)
		}
		if !ok {
			return &RequirementError{Reason: unverifiedReview, ID: e.ID, Detail: "The requested field did not survive review inspection."}
		}
		if err := b.verifyFindingLinks(e, f, d.findingLinks[e.ID]); err != nil {
			return err
		}
	}
	return nil
}

// A link title or an image can change without changing the text or
// citations of a field. Include the generated index and any reservation
// when locating untouched passages in the final document.
func (d *Document) preservesReviewLinks(next *Document, patches []reviewReplacement) bool {
	index := reviewReplacement{d.indexFrom, d.indexTo, next.index}
	at, _ := slices.BinarySearchFunc(patches, index.start, func(p reviewReplacement, pos int) int {
		return cmp.Compare(p.start, pos)
	})
	patches = slices.Insert(slices.Clone(patches), at, index)
	var removed, added []markdown.Span
	shift := 0
	for _, p := range patches {
		start := p.start + shift
		removed = append(removed, markdown.Span{Start: p.start, End: p.end})
		added = append(added, markdown.Span{Start: start, End: start + len(p.text)})
		shift += len(p.text) - (p.end - p.start)
	}
	return markdown.PreservesLinksOutside(d.source, next.source, removed, added)
}

// Inspect the final draft too. Another operation can introduce a link to
// a heading that this batch would remove or rename, in either order.
func (b *reviewBatch) verifyFindingLinks(change ReviewChange, next ReviewField, proposed []ChoiceLink) error {
	if change.Op == withdrawFinding && len(proposed) > 0 {
		return &RequirementError{Reason: lockedDraft, ID: change.ID, Line: proposed[0].Line, Detail: "The proposed review.md would still link to the withdrawn finding."}
	}
	if change.Op != "set-finding" {
		return nil
	}
	old, _ := b.page.field(next.ID)
	if old.Title == next.Title && old.Severity == next.Severity {
		return nil
	}
	b.report.reviewIncoming(&old)
	for _, link := range append(old.Incoming, proposed...) {
		if link.Relation == headingReference {
			return &RequirementError{Reason: lockedDraft, ID: next.ID, Detail: fmt.Sprintf("Preserve the finding heading linked from %s L%d.", link.ID, link.Line)}
		}
	}
	return nil
}

func (b *reviewBatch) verifyPreserved(page reviewPage) error {
	// Reference definitions apply to the whole document. Compare resolved
	// links even when the earlier bytes are unchanged. Index updates and
	// reservations may shift the original line numbers.
	if !slices.EqualFunc(b.page.prior, page.prior, func(a, z markdown.Line) bool {
		return a.Raw == z.Raw && slices.Equal(a.Links, z.Links)
	}) {
		return &RequirementError{Reason: unverifiedReview, Detail: "The edit changed an earlier evaluation or one of its links."}
	}
	for _, f := range page.Fields {
		if b.edited[reviewVerdict] && f.Kind == reviewFinding && !f.Complete {
			return &RequirementError{Reason: incompleteReview, ID: f.ID, Line: f.Line, Detail: "Supply evidence for the pending finding before completion."}
		}
		if old, ok := b.page.field(f.ID); ok && !b.edited[f.ID] && (old.Source != f.Source || !sameReviewLinks(old, f)) {
			return &RequirementError{Reason: unverifiedReview, ID: f.ID, Detail: "The edit changed an unrelated field or citation."}
		}
	}
	for _, f := range b.page.Fields {
		if _, ok := page.field(f.ID); !ok && !b.edited[f.ID] {
			return &RequirementError{Reason: unverifiedReview, ID: f.ID, Detail: "The edit hid an unrelated field."}
		}
	}
	return nil
}

func sameReviewLinks(before, after ReviewField) bool {
	return slices.Equal(before.resolved, after.resolved) &&
		slices.EqualFunc(before.Links, after.Links, func(a, b ChoiceLink) bool { return a.Relation == b.Relation && a.ID == b.ID })
}

func exactReviewCitations(f ReviewField, changes []ChoiceLink) bool {
	var want []string
	for _, link := range changes {
		if link.Relation == citesReference {
			want = append(want, link.ID)
		}
	}
	for _, link := range f.Links {
		if link.Relation != citesReference {
			continue
		}
		if len(want) == 0 || want[0] != link.ID {
			return false
		}
		want = want[1:]
	}
	return len(want) == 0
}

func (b *reviewBatch) candidate(data []byte) *Document {
	d := &Document{source: data}
	d.Path = b.doc.Path
	b.report.analyze(Review, d)
	return d
}

func invalidReview(d *Document) error {
	for _, issue := range d.Issues {
		if issue.Code != incompleteReview {
			return &RequirementError{Reason: "invalid_review", Line: issue.Line, Detail: issue.Message}
		}
	}
	return &RequirementError{Reason: "invalid_review", Detail: "Check the review outline, evidence and verdict."}
}
