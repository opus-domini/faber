package spec

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/pkg/faber"
)

// EntryEdit is one operation of a new entry. Each one writes a line, except
// title and text, which an entry has once.
type EntryEdit struct {
	Op       string   `json:"op"`
	IDs      []string `json:"ids"`
	Findings []string `json:"findings"`
	Entries  []string `json:"entries"`
	Text     string   `json:"text"`
}

const (
	entryTitle = "title"
	entryText  = "text"
)

// EntryWords gives the word that each operation writes.
var EntryWords = map[string]string{
	"done": doneWord, "pass": passedWord, "fail": failedWord, "reopen": reopenedWord,
	"observe": observedWord, "limit": limitWord, "lift": liftedWord, "correct": correctsWord,
}

// Update describes the proposed checkbox at a source line of the result.
type Update struct {
	ID      string `json:"id"`
	Line    int    `json:"line"`
	Checked bool   `json:"checked"`
}

func entryError(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{faber.ErrUsage}, args...)...)
}

// newEntry turns the operations into an entry, with everything that follows
// from the history: what it repairs and which later marks fall with a reopening.
func (d *Document) newEntry(edits []EntryEdit, revision string) (Event, error) {
	e := Event{ID: eventID(len(d.Evidence)), Date: time.Now().Format(time.DateOnly), Revision: revision, Outcomes: []Outcome{}}
	for i, op := range edits {
		op.Text = strings.TrimSpace(strings.ReplaceAll(op.Text, "\r\n", "\n"))
		word, line := EntryWords[op.Op]
		if !line {
			if err := e.describe(op); err != nil {
				return e, entryError("operation %d: %v", i+1, err)
			}
			continue
		}
		slices.Sort(op.Findings)
		e.Outcomes = append(e.Outcomes, Outcome{Word: word, IDs: d.past.sorted(op.IDs), Findings: op.Findings, Entries: op.Entries, Text: d.linkEntries(op.Text)})
	}
	e.Text = d.linkEntries(e.Text)
	if e.Title == "" {
		return e, entryError("supply a title that says the result, for example {\"op\":\"title\",\"text\":\"The deadline itself is refused\"}")
	}
	if ids := d.past.cascade(e.Outcomes); len(ids) > 0 {
		e.Outcomes = append(e.Outcomes, Outcome{Word: alsoReopenedWord, IDs: ids})
	}
	slices.SortStableFunc(e.Outcomes, func(a, b Outcome) int {
		return slices.Index(entryWords, a.Word) - slices.Index(entryWords, b.Word)
	})
	e.Repairs = d.past.repairs(e)
	return e, e.check()
}

// describe takes the title or the text, which belong to the whole entry.
func (e *Event) describe(op EntryEdit) error {
	field := map[string]*string{entryTitle: &e.Title, entryText: &e.Text}[op.Op]
	switch {
	case field == nil:
		return fmt.Errorf("choose title, text, %s", strings.Join(sortedOps(), ", "))
	case op.IDs != nil || op.Findings != nil || op.Entries != nil || op.Text == "":
		return fmt.Errorf("%s takes only a text", op.Op)
	case *field != "":
		return fmt.Errorf("supply one %s", op.Op)
	}
	*field = op.Text
	return nil
}

func sortedOps() []string {
	ops := make([]string, 0, len(EntryWords))
	for op := range EntryWords {
		ops = append(ops, op)
	}
	slices.SortFunc(ops, func(a, b string) int {
		return slices.Index(entryWords, EntryWords[a]) - slices.Index(entryWords, EntryWords[b])
	})
	return ops
}

// sorted puts the items in the order of the plan. Unknown ones stay last, for
// the check to name them.
func (h *history) sorted(ids []string) []string {
	place := func(id string) int {
		if i := slices.Index(h.order, id); i >= 0 {
			return i
		}
		return len(h.order)
	}
	ids = slices.Clone(ids)
	slices.SortStableFunc(ids, func(a, b string) int { return place(a) - place(b) })
	return ids
}

var citedRecord = regexp.MustCompile(`\bEV-[0-9]{3,}\b`)

// linkEntries turns the plain mention of an earlier entry into a link to it.
func (d *Document) linkEntries(text string) string {
	source := []byte(text)
	for _, span := range slices.Backward(markdown.PlainText(source)) {
		linked := citedRecord.ReplaceAllFunc(source[span.Start:span.End], func(id []byte) []byte {
			if !slices.Contains(d.past.seen, string(id)) {
				return id
			}
			return []byte(eventLink(string(id)))
		})
		source = slices.Concat(source[:span.Start], linked, source[span.End:])
	}
	return string(source)
}

// Record adds one entry and computes section 1 again. Neither the plan nor the
// earlier entries are rewritten.
func (r Report) Record(root *os.Root, c Change, edits []EntryEdit) (Edit, error) {
	d := r.Records[Execution]
	if err := c.validate(d); err != nil {
		return Edit{}, err
	}
	e, err := d.newEntry(edits, c.Revision)
	if err != nil {
		return Edit{}, err
	}
	// An unrelated new entry must not turn a missing citation into proof
	// of a decision that was already written, even on the same day.
	if review := r.Records[Review]; review != nil && slices.Contains(review.missingProof, e.ID) {
		return Edit{}, fmt.Errorf("review.md already cites the unrecorded %s. Correct the citation before recording", e.ID)
	}
	for _, o := range e.Outcomes {
		if !validFindings(o.Findings, r.Records[Review]) {
			return Edit{}, fmt.Errorf("%s: name distinct findings that review.md declares, not %s", o.Word, strings.Join(o.Findings, ", "))
		}
	}
	past := d.past.clone()
	if err := past.apply(e); err != nil {
		return Edit{}, err
	}
	data, appended := d.withEntry(past, e)
	candidate := Document{source: data}
	r.analyze(Execution, &candidate)
	if !candidate.Valid() {
		return Edit{}, fmt.Errorf("refusing invalid result: %s", candidate.Issues[0].Message)
	}
	if len(candidate.Evidence) != len(d.Evidence)+1 || !candidate.Evidence[len(d.Evidence)].same(e) {
		return Edit{}, errors.New("cannot preserve the supplied entry in execution.md. Check the end of the Markdown file")
	}
	edit, err := r.publish(root, d, data, appended, c.Preview)
	edit.Updates = candidate.updates(e)
	edit.Warnings = r.openClosures(e)
	return edit, err
}

// withEntry replaces section 1 and appends the entry to section 2.
func (d *Document) withEntry(past *history, e Event) (data []byte, appended string) {
	section := ending(d.source, past.progress(d.portuguese())+"\n")
	data = slices.Concat(d.source[:d.progressAt], []byte(section), d.source[d.evidenceAt:])
	appended = ending(d.source, gap(data)+e.markdown())
	return append(bytes.TrimRight(data, " \t"), appended...), appended
}

func (e Event) same(other Event) bool {
	plain := func(e Event) Event {
		e.Line, e.Outcomes = 0, slices.Clone(e.Outcomes)
		for i := range e.Outcomes {
			e.Outcomes[i].Line = 0
		}
		return e
	}
	return reflect.DeepEqual(plain(e), plain(other))
}

func (d *Document) updates(e Event) []Update {
	var updates []Update
	for _, id := range d.past.order {
		if m := d.past.marks[id]; m.entry == e.ID {
			updates = append(updates, Update{id, d.past.lines[id], m.checked})
		}
	}
	return updates
}

// openClosures lists the milestones before the marked work that still have an
// open closure. Working on two at once can be right, so the record only says it.
func (r Report) openClosures(e Event) []string {
	last := -1
	milestones := r.Records[Plan].Milestones
	for _, o := range e.Outcomes {
		if o.Word != doneWord && o.Word != passedWord {
			continue
		}
		for _, id := range o.IDs {
			at := slices.IndexFunc(milestones, func(m Milestone) bool { return m.ID == milestoneOf(id) })
			if at < 0 {
				at = len(milestones)
			}
			last = max(last, at)
		}
	}
	var warnings []string
	past := r.Records[Execution].past.clone()
	if last < 0 || past.apply(e) != nil {
		return nil
	}
	for _, m := range milestones[:last] {
		open, closed := []string(nil), true
		for _, id := range past.order {
			if milestoneOf(id) == m.ID && !past.marks[id].checked {
				open, closed = append(open, id), closed && !isClosure(id)
			}
		}
		if !closed {
			warnings = append(warnings, m.ID+" is not closed yet. Open: "+compactIDs(open))
		}
	}
	return warnings
}
