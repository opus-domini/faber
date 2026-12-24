package markdown_test

import (
	"testing"

	"github.com/opus-domini/faber/internal/markdown"
)

// A refusal names what is wrong, so each kind of text has its own answer.
func TestTextFaults(t *testing.T) {
	for text, want := range map[string]struct{ line, passage string }{
		"Read `a.go` and [b](b.md).":   {},
		"One < two and a > b.":         {},
		"One.\n\n- two\n- three":       {"it has more than one line", ""},
		"One.\n\n| a |\n| - |\n| b |":  {"it has more than one line", ""},
		"One.\n\n```\n<b>\n```":        {"it has more than one line", ""},
		"One.\n\n```\nx":               {"it has more than one line", "it leaves code open"},
		"One.\n\n## Two":               {"it has more than one line", "it has a heading"},
		"One.\n\n- [ ] two":            {"it has more than one line", "it has a checkbox"},
		"One.\n\n> two":                {"it has more than one line", "it has a quotation"},
		"One.\n\n---":                  {"it has more than one line", "it has a rule across the page"},
		"<b>One.</b>":                  {"it has HTML", "it has HTML"},
		"<!-- faber:reviewed --> One.": {"it opens with HTML", "it opens with HTML"},
		"![One](one.png)":              {"it has an image", "it has an image"},
		"# One":                        {"it opens with a heading", "it opens with a heading"},
		"- One":                        {"it opens with a list", "it opens with a list"},
		" One":                         {"it starts or ends with blank space", "it starts or ends with blank space"},
		"One\x07":                      {"it has a character that nobody can see", "it has a character that nobody can see"},
		"":                             {"it has no visible words", "it has no visible words"},
		"[](one.md)":                   {"it has no visible words", "it has no visible words"},
	} {
		if line, passage := markdown.LineFault(text), markdown.PassageFault(text); line != want.line || passage != want.passage {
			t.Errorf("%q: line %q, passage %q", text, line, passage)
		}
	}
}
