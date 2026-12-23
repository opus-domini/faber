package spec

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/pkg/faber"
)

// Batch records one action. Only completion and reopening change marks.
type Batch struct {
	Done, Reopen []string
	Findings     []string
	Observe      string
	Correct      string
	Evidence     string
}

// Update describes the proposed checkbox at an exact source line.
type Update struct {
	ID      string `json:"id"`
	Line    int    `json:"line"`
	Checked bool   `json:"checked"`
}

func (b Batch) event(events []Event) (Event, error) {
	e := Event{ID: eventID(len(events)), Text: strings.ReplaceAll(b.Evidence, "\r\n", "\n"), Findings: b.Findings}
	actions := 0
	if len(b.Done) > 0 {
		actions++
		e.Action, e.IDs = completed, b.Done
		e.Group = milestoneOf(b.Done[0])
	}
	if len(b.Reopen) > 0 {
		actions++
		e.Action, e.IDs = reopened, b.Reopen
		e.Group = milestoneOf(b.Reopen[0])
	}
	if b.Observe != "" {
		actions++
		e.Action, e.Group = observed, b.Observe
		if strings.Contains(b.Observe, ",") {
			e.Milestones = strings.Split(b.Observe, ",")
			e.Group = e.Milestones[0]
		}
	}
	if b.Correct != "" {
		actions++
		e.Action, e.Corrects = corrected, b.Correct
		for _, earlier := range events {
			if earlier.ID == b.Correct {
				e.Group = earlier.Group
				e.Milestones = earlier.Milestones
			}
		}
	}
	if actions != 1 || !validEvidence(e.Text) {
		return Event{}, fmt.Errorf("%w: choose --done, --reopen, --observe or --correct and provide --evidence", faber.ErrUsage)
	}
	return e, nil
}

var blockStart = regexp.MustCompile(`^(?:(?:#{1,6}|[-+]|[0-9]+[.)])(?: |$)|[-=]+$|[-=~]{3}|-(?: +-)+$)`)

func (e Event) markdown() string {
	action := "**" + e.Action + "**"
	if e.Action == observed && len(e.Milestones) > 0 {
		action += " `" + strings.Join(e.Milestones, "`, `") + "`"
	}
	if len(e.IDs) > 0 {
		action += " `" + strings.Join(e.IDs, "`, `") + "`"
	}
	if e.Corrects != "" {
		action += " `" + e.Corrects + "`"
	}
	var body strings.Builder
	fmt.Fprintf(&body, "#### %s\n\n%s\n\n_%s · %s · %s_\n\n", e.ID, action, e.Date, evidenceField(e.Phase), evidenceField(e.Revision))
	if len(e.Findings) > 0 {
		fmt.Fprintf(&body, "**Findings** %s\n\n", strings.Join(e.Findings, ", "))
	}
	for line := range strings.SplitSeq(e.Text, "\n") {
		value := literal(line)
		if blockStart.MatchString(value) {
			value = fmt.Sprintf("&#%d;%s", value[0], value[1:])
		}
		body.WriteString(value + "\n")
	}
	return body.String()
}

func validEvidence(s string) bool {
	if markdown.Empty(s) || strings.TrimSpace(s) != s {
		return false
	}
	for line := range strings.SplitSeq(s, "\n") {
		if line != "" && !singleLine(line) {
			return false
		}
	}
	return true
}

func milestoneOf(id string) string {
	if strings.HasPrefix(id, finalGroup) {
		return finalGroup
	}
	m, _, _ := strings.Cut(id, ".")
	return m
}

// Record publishes marks and their evidence together in execution.md.
// Neither the plan nor the earlier events are rewritten.
func (r Report) Record(root *os.Root, c Change, b Batch) (Edit, error) {
	d := r.Records[Execution]
	if err := c.validate(d); err != nil {
		return Edit{}, err
	}
	e, err := b.event(d.Evidence)
	if err != nil {
		return Edit{}, err
	}
	// An unrelated new event must not turn a missing citation into proof
	// of a decision that was already written, even on the same day.
	if review := r.Records[Review]; review != nil && slices.Contains(review.missingProof, e.ID) {
		return Edit{}, fmt.Errorf("review.md already cites the unrecorded %s. Correct the citation before recording", e.ID)
	}
	if c.Phase == "archive" {
		return Edit{}, errors.New("archive is reserved for historical transcriptions")
	}
	if !validFindings(b.Findings, r.Records[Review]) {
		return Edit{}, fmt.Errorf("select distinct, declared findings with --finding")
	}
	position, ok := d.insert[e.Group]
	if !ok {
		return Edit{}, errors.New("select an existing milestone, FINAL or the ID of an earlier event")
	}
	if !d.validMilestones(e.Milestones) {
		return Edit{}, errors.New("select distinct, declared milestones with --observe")
	}
	data, appended, changes, err := r.appendEvent(c, d, e, position)
	if err != nil {
		return Edit{}, err
	}
	edit, err := r.publish(root, d, data, appended, c.Preview)
	edit.Updates = changes
	if e.Action == completed {
		edit.Warnings = r.openClosures(e.Group)
	}
	return edit, err
}

// openClosures lists the milestones before a group that still have an open
// closure. Working on two at once can be right, so the record only says it.
func (r Report) openClosures(group string) []string {
	plan := r.Records[Plan]
	var warnings []string
	for _, m := range plan.Milestones {
		if m.ID == group {
			break
		}
		var open []string
		for _, item := range plan.Items {
			if !item.Checked && strings.HasPrefix(item.ID, m.ID+".CLOSE") {
				open = append(open, item.ID)
			}
		}
		if len(open) > 0 {
			warnings = append(warnings, m.ID+" is not closed yet. Open: "+strings.Join(open, ", "))
		}
	}
	return warnings
}

func (r Report) appendEvent(c Change, d *Document, e Event, position insertion) ([]byte, string, []Update, error) {
	data := bytes.Clone(d.source)
	var changes []Update
	done := e.Action == completed
	for _, id := range e.IDs {
		m, ok := d.marks[id]
		if !ok {
			return nil, "", nil, fmt.Errorf("unknown plan item %q", id)
		}
		data[m.offset] = ' '
		if done {
			data[m.offset] = 'x'
		}
		changes = append(changes, Update{id, m.line, done})
	}
	e.Phase, e.Revision, e.Date = c.Phase, c.Revision, time.Now().Format(time.DateOnly)
	entry := gap(data[:position.offset])
	if position.heading != "" {
		entry += position.heading + "\n\n"
	}
	entry += e.markdown()
	if position.offset < len(data) {
		entry += "\n"
	}
	appended := ending(data, entry)
	data = slices.Insert(data, position.offset, []byte(appended)...)
	candidate := Document{source: data}
	r.analyze(Execution, &candidate)
	if !candidate.Valid() {
		return nil, "", nil, fmt.Errorf("refusing invalid result: %s", candidate.Issues[0].Message)
	}
	if len(candidate.Evidence) != len(d.Evidence)+1 {
		return nil, "", nil, errors.New("cannot append visible evidence. Check the end of the Markdown file")
	}
	read := candidate.Evidence[len(candidate.Evidence)-1]
	if !read.sameEvent(e) {
		return nil, "", nil, errors.New("cannot preserve the supplied event in execution.md")
	}
	return data, appended, changes, nil
}

func (read Event) sameEvent(e Event) bool {
	return read.ID == e.ID && read.Text == e.Text && read.Phase == e.Phase && read.Revision == e.Revision &&
		read.Action == e.Action && read.Group == e.Group && read.Corrects == e.Corrects && read.Date == e.Date &&
		slices.Equal(read.IDs, e.IDs) && slices.Equal(read.Findings, e.Findings) && slices.Equal(read.Milestones, e.Milestones)
}

// Reserve literal middle dots for the field boundaries in an execution record.
func evidenceField(s string) string {
	return strings.ReplaceAll(literal(s), "·", "&#183;")
}

// Keep prose, quoted output and names like FUZZ_TIME readable in the source.
// An underscore between letters or digits cannot open or close Markdown emphasis.
func literal(s string) string {
	var b strings.Builder
	for i, ch := range s {
		switch ch {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '_', '`', '[', ']', '\\', '*':
			if ch == '_' && i > 0 && i+1 < len(s) && alphanumeric(s[i-1]) && alphanumeric(s[i+1]) {
				b.WriteRune(ch)
			} else {
				fmt.Fprintf(&b, "&#%d;", ch)
			}
		default:
			b.WriteRune(ch)
		}
	}
	return b.String()
}

func alphanumeric(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}
