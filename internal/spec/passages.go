package spec

import (
	"html"
	"strings"
	"time"

	"github.com/opus-domini/faber/internal/markdown"
)

// Source returns the exact revision used for inspection and hashing.
func (d *Document) Source() string { return string(d.source) }

// Title returns the first heading of the record, without the name of the form
// that faber spec new puts in front of it. A record has none before its heading.
func (d *Document) Title() string {
	for _, l := range markdown.Parse(d.source) {
		if l.Level != 1 {
			continue
		}
		title := heading(l.Raw)
		for _, kind := range kinds {
			for _, pt := range []bool{false, true} {
				if rest, ok := strings.CutPrefix(title, form(kind, false, pt).title+" — "); ok {
					return rest
				}
			}
		}
		return title
	}
	return ""
}

// heading returns the text of a first-level heading line, without the number
// sign that opens it and the run of number signs that may close it.
func heading(raw string) string {
	text := strings.TrimSpace(raw)
	rest, marked := strings.CutPrefix(text, "#")
	if !marked || (rest != "" && rest[0] != ' ' && rest[0] != '\t') {
		// The text of a heading underlined with equals signs.
		return text
	}
	text = strings.TrimSpace(rest)
	closed := strings.TrimRight(text, "#")
	if closed != text && (strings.HasSuffix(closed, " ") || strings.HasSuffix(closed, "\t")) {
		return strings.TrimSpace(closed)
	}
	return text
}

// Passage locates a declared criterion or a milestone in its original record.
type Passage struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	Line int    `json:"line"`
}

// Result locates a reviewer's explanation of one criterion.
type Result struct {
	Passage
	Status string `json:"status"`
}

// Finding locates what a reviewer raised. Text is the title of its heading, and
// the passage runs from the heading to End, exclusive, or to the end of the file at zero.
type Finding struct {
	Passage
	Severity string `json:"severity"`
	End      int    `json:"end"`
}

// Decision locates what an evaluation decided for a finding raised earlier.
type Decision struct {
	Passage
	Status string `json:"status"`
}

// Section begins at a top-level heading. End is exclusive, or zero at EOF.
type Section struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

// Event is one entry of the evidence. An entry in the form faber plan record
// writes links the explicit batch at its start. Any other entry, such as the
// final validation a person writes by hand, keeps its whole text as written,
// with no action, item, phase or revision.
type Event struct {
	Line     int      `json:"line"`
	Date     string   `json:"date"`
	Action   string   `json:"action"`
	IDs      []string `json:"ids"`
	Phase    string   `json:"phase"`
	Revision string   `json:"revision"`
	Text     string   `json:"text"`
}

func (d *Document) readEvidence(lines []markdown.Line) {
	known := make(map[string]bool, len(d.Items))
	for _, item := range d.Items {
		known[item.ID] = true
	}
	inside := false
	for _, l := range lines {
		if l.Level > 0 && l.Level <= 2 {
			if inside {
				d.EvidenceSections[len(d.EvidenceSections)-1].End = l.Number
			}
			inside = l.Level == 2 && l.Raw == evidenceHeading
			if inside {
				d.EvidenceSections = append(d.EvidenceSections, Section{Start: l.Number})
			}
			continue
		}
		if !inside || !d.Valid() || !l.List || l.Nested || !strings.HasPrefix(l.Raw, "- ") {
			continue
		}
		event, ok := parseEvent(l, known)
		if !ok {
			event = Event{Line: l.Number, Text: l.Raw[2:]}
		}
		d.Evidence = append(d.Evidence, event)
	}
}

func parseEvent(l markdown.Line, known map[string]bool) (Event, bool) {
	fields := strings.SplitN(l.Raw[2:], " · ", 5)
	if len(fields) != 5 || fields[2] == "" || fields[3] == "" || fields[4] == "" {
		return Event{}, false
	}
	if _, err := time.Parse(time.DateOnly, fields[0]); err != nil {
		return Event{}, false
	}
	action, list, _ := strings.Cut(fields[1], " ")
	if action != "Completed" && action != "Reopened" {
		return Event{}, false
	}
	ids := strings.Split(list, ", ")
	seen := map[string]bool{}
	for _, id := range ids {
		if !known[id] || seen[id] || milestoneOf(id) != milestoneOf(ids[0]) {
			return Event{}, false
		}
		seen[id] = true
	}
	event := Event{Line: l.Number, Date: fields[0], Action: action, IDs: ids}
	if strings.Contains(fields[4], " · ") {
		// Only the batch is unambiguous. Keep the rest together as recorded.
		event.Text = html.UnescapeString(strings.Join(fields[2:], " · "))
		return event, true
	}
	event.Phase = html.UnescapeString(fields[2])
	event.Revision = html.UnescapeString(fields[3])
	event.Text = html.UnescapeString(fields[4])
	return event, true
}
