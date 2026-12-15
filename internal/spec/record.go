package spec

import (
	"bytes"
	"errors"
	"fmt"
	"html"
	"os"
	"strings"
	"time"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/pkg/faber"
)

// Batch applies exactly one direction within one milestone.
type Batch struct {
	Done, Reopen []string
	Evidence     string
}

// Update describes the proposed checkbox at an exact source line.
type Update struct {
	ID      string `json:"id"`
	Line    int    `json:"line"`
	Checked bool   `json:"checked"`
}

func (b Batch) selection(d *Document) ([]Item, error) {
	if (len(b.Done) == 0) == (len(b.Reopen) == 0) || !singleLine(b.Evidence) {
		return nil, fmt.Errorf("%w: choose --done or --reopen and provide single-line --evidence", faber.ErrUsage)
	}
	ids := b.Done
	if len(ids) == 0 {
		ids = b.Reopen
	}
	available := map[string]Item{}
	for _, item := range d.Items {
		available[item.ID] = item
	}
	var selected []Item
	for _, id := range ids {
		item, ok := available[id]
		if !ok {
			return nil, fmt.Errorf("unknown or repeated plan item %q", id)
		}
		if item.Checked == (len(b.Done) > 0) {
			return nil, fmt.Errorf("%s already has the requested state", id)
		}
		if milestoneOf(ids[0]) != milestoneOf(id) {
			return nil, errors.New("select items from one milestone")
		}
		selected = append(selected, item)
		delete(available, id)
	}
	return selected, nil
}

func milestoneOf(id string) string {
	m, _, _ := strings.Cut(id, ".")
	return m
}

// Record edits selected source bytes only. Commands in evidence are inert text.
func (r Report) Record(root *os.Root, c Change, b Batch) (Edit, error) {
	d := r.Records[Plan]
	if err := c.validate(d); err != nil {
		return Edit{}, err
	}
	selected, err := b.selection(d)
	if err != nil {
		return Edit{}, err
	}
	data := bytes.Clone(d.source)
	var changes []Update
	mark, verb := byte('x'), "Completed"
	if len(b.Reopen) > 0 {
		mark, verb = ' ', "Reopened"
	}
	ids := make([]string, 0, len(selected))
	for _, item := range selected {
		data[item.offset] = mark
		changes = append(changes, Update{item.ID, item.Line, mark == 'x'})
		ids = append(ids, item.ID)
	}
	line := fmt.Sprintf("- %s · %s %s · %s · %s · %s", time.Now().Format(time.DateOnly), verb, strings.Join(ids, ", "), evidenceField(c.Phase), evidenceField(c.Revision), evidenceField(b.Evidence))
	entry := "\n" + line + "\n"
	if !endsWithEvidence(markdown.Parse(data)) {
		entry = gap(data) + evidenceHeading + "\n" + entry
	}
	appended := ending(data, entry)
	data = append(data, appended...)
	candidate := Document{source: data}
	candidate.analyze(Plan, r.Records[Requirements])
	if !candidate.Valid() {
		return Edit{}, fmt.Errorf("refusing invalid result: %s", candidate.Issues[0].Message)
	}
	lines := markdown.Parse(data)
	if !endsWithEvidence(lines) || !lines[len(lines)-1].List || lines[len(lines)-1].Raw != line {
		return Edit{}, errors.New("cannot append visible evidence. Check the end of the Markdown file")
	}
	edit, err := r.publish(root, d, data, appended, c.Preview)
	edit.Updates = changes
	return edit, err
}

// evidenceHeading is a stable token, like the review's ## Re-evaluation.
const evidenceHeading = "## Evidence"

// Reserve literal middle dots for the field boundaries in a plan record.
func evidenceField(s string) string {
	return strings.ReplaceAll(literal(s), "·", "&#183;")
}

// endsWithEvidence reports whether the last heading opens the evidence list.
func endsWithEvidence(lines []markdown.Line) bool {
	for i := len(lines) - 1; i >= 0; i-- {
		if lines[i].Level > 0 {
			return lines[i].Level == 2 && lines[i].Raw == evidenceHeading
		}
	}
	return false
}

// Escape inline markup so a paste cannot add active HTML or a second item.
func literal(s string) string {
	return strings.NewReplacer("`", "&#96;", "[", "&#91;", "]", "&#93;", "\\", "&#92;", "*", "&#42;", "_", "&#95;").Replace(html.EscapeString(s))
}
