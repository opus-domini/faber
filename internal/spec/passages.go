package spec

import (
	"strings"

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

// Passage locates a declaration in its original record.
type Passage struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	Line int    `json:"line"`
}

// Section begins at a top-level heading. End is exclusive, or zero at EOF.
type Section struct {
	Start int `json:"start"`
	End   int `json:"end"`
}
