// Package markdown reads top-level record structure without rendering document content.
package markdown

import (
	"bytes"
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

// Report holds structural diagnostics for one Markdown snapshot.
type Report struct {
	Path   string  `json:"path"`
	State  string  `json:"state"`
	Digest string  `json:"digest,omitempty"`
	Issues []Issue `json:"diagnostics,omitempty"`
}

// Issue addresses one diagnostic in its containing document.
type Issue struct {
	Line    int    `json:"line"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Structural states shared by all record checks.
const (
	Recognized   = "recognized"
	Unrecognized = "unrecognized"
	Absent       = "absent"
	Invalid      = "invalid"
	Partial      = "partial"
)

// Valid reports structural recognition only.
func (d Report) Valid() bool { return d.State == Recognized }

// Problem records a contradiction in a supported format.
func (d *Report) Problem(line int, code, message string) {
	d.Issues = append(d.Issues, Issue{line, code, message})
	if d.State == Recognized || d.State == Partial {
		d.State = Invalid
	}
}

// Incomplete identifies a required value that the author still needs to supply.
func (d *Report) Incomplete(line int, what string) {
	d.Issues = append(d.Issues, Issue{line, "incomplete", "Complete " + what})
	if d.State == Recognized {
		d.State = Partial
	}
}

// Sort orders diagnostics by line and keeps the reporting order within a line.
func (d *Report) Sort() {
	slices.SortStableFunc(d.Issues, func(a, b Issue) int { return cmp.Compare(a.Line, b.Line) })
}

// Line locates a source line. Level, List and Quote describe top-level
// headings, list items and quotations, the only places that carry record syntax.
type Line struct {
	Number, Offset, Level int
	Raw                   string
	List, Quote           bool
	// Nested marks text below the top level, such as a list under a list item.
	// It counts as content and is never an editable item.
	Nested bool
	// Opaque marks a code or HTML block. It counts as content and exposes no text.
	Opaque bool
}

type reader struct {
	data   []byte
	starts []int
	out    []Line
}

// Parse returns source locations for headings, lists, quotations, paragraphs
// and the blocks nested under them. HTML comments are ignored.
func Parse(data []byte) []Line {
	doc := goldmark.DefaultParser().Parse(text.NewReader(data))
	r := reader{data: data, starts: []int{0}}
	for i, b := range data {
		if b == '\n' {
			r.starts = append(r.starts, i+1)
		}
	}
	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		switch b := n.(type) {
		case *ast.Heading:
			r.text(n, Line{Level: b.Level})
		case *ast.Paragraph:
			r.text(n, Line{})
		case *ast.List:
			for item := n.FirstChild(); item != nil; item = item.NextSibling() {
				rest := item.FirstChild()
				if rest != nil && (rest.Kind() == ast.KindTextBlock || rest.Kind() == ast.KindParagraph) {
					r.text(rest, Line{List: true})
					rest = rest.NextSibling()
				}
				for ; rest != nil; rest = rest.NextSibling() {
					r.nested(rest)
				}
			}
		case *ast.Blockquote:
			for child := n.FirstChild(); child != nil; child = child.NextSibling() {
				if child.Kind() == ast.KindParagraph {
					r.text(child, Line{Quote: true})
				} else {
					r.nested(child)
				}
			}
		default:
			r.nested(n)
		}
	}
	return r.out
}

// text emits every source line of one heading or paragraph.
func (r *reader) text(n ast.Node, kind Line) {
	for i := range n.Lines().Len() {
		r.emit(n.Lines().At(i).Start, kind, true)
	}
}

func (r *reader) emit(at int, l Line, raw bool) {
	l.Number = sort.Search(len(r.starts), func(j int) bool { return r.starts[j] > at })
	l.Offset = r.starts[l.Number-1]
	if raw {
		line, _, _ := bytes.Cut(r.data[l.Offset:], []byte("\n"))
		l.Raw = strings.TrimSuffix(string(line), "\r")
	}
	r.out = append(r.out, l)
}

// nested emits content that carries no record syntax.
func (r *reader) nested(n ast.Node) {
	switch b := n.(type) {
	case *ast.FencedCodeBlock, *ast.CodeBlock:
		r.opaque(n)
	case *ast.HTMLBlock:
		if b.HTMLBlockType != ast.HTMLBlockType2 {
			r.opaque(n)
		}
	case *ast.Paragraph, *ast.TextBlock, *ast.Heading:
		r.text(n, Line{Nested: true})
	default:
		for child := n.FirstChild(); child != nil; child = child.NextSibling() {
			if child.Type() == ast.TypeBlock {
				r.nested(child)
			}
		}
	}
}

// opaque emits one line for a block that contains text.
func (r *reader) opaque(n ast.Node) {
	for i := range n.Lines().Len() {
		if line := n.Lines().At(i); len(bytes.TrimSpace(line.Value(r.data))) > 0 {
			r.emit(line.Start, Line{Opaque: true}, false)
			return
		}
	}
}

var (
	numberedHeading = regexp.MustCompile(`^\s*##\s+\d+\.`)
	// A quotation or list marker around a placeholder adds no content.
	placeholderPrefix = regexp.MustCompile(`^\s*(?:>\s*)*(?:(?:[-*+]|\d+[.)])(?:\s+|$))?`)
)

// CheckSections validates the numbered outline and requires content in each section.
func (d *Report) CheckSections(lines []Line, count int) {
	next := 1
	content := false
	last := 0
	for _, l := range lines {
		if l.Level != 2 {
			if l.Level == 0 && (l.Opaque || !Empty(placeholderPrefix.ReplaceAllString(l.Raw, ""))) {
				content = true
			}
			continue
		}
		if last != 0 && !content {
			d.Incomplete(last, "the empty section")
		}
		if next > count {
			// Unnumbered appendices cannot supply missing section content.
			last = 0
			if numberedHeading.MatchString(l.Raw) {
				d.Problem(l.Number, "section", fmt.Sprintf("Expected only %d numbered sections", count))
			}
			continue
		}
		prefix := fmt.Sprintf("## %d. ", next)
		if !strings.HasPrefix(l.Raw, prefix) || Empty(strings.TrimPrefix(l.Raw, prefix)) {
			d.Problem(l.Number, "section", "Expected "+prefix+"followed by a heading")
		}
		next++
		content = false
		last = l.Number
	}
	if next <= count {
		d.Incomplete(1, fmt.Sprintf("sections through %d", count))
	} else if last != 0 && !content {
		d.Incomplete(last, "the final section")
	}
}

// Empty recognizes blank values and draft placeholders.
func Empty(s string) bool {
	v := strings.TrimSpace(s)
	return v == "" || v == "..." || v == "…"
}
