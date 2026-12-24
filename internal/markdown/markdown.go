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
	"unicode"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/text"
	"golang.org/x/net/html"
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
	// ItemLines counts emitted lines belonging to this top-level list item, including its opener.
	ItemLines int
	// ItemEnd is the byte after the last content line, excluding its line ending.
	// Nested blocks and unreported comments still belong to this range.
	ItemEnd int
	// The first line of a paragraph carries its visible explanation and
	// links, resolved in the context of the original document.
	Prose string
	// WithLabels includes visible link labels, autolinks and literal code
	// in reading order. Neither projection includes hidden evidence.
	WithLabels string
	Links      []Link
	// LinkLines records each link's opening line in Links order, including
	// links on continuation lines and those with later definitions.
	LinkLines []int
	Continued bool
	// Nested marks text below the top level, such as a list under a list item.
	// It counts as content and is never an editable item.
	Nested bool
	// NestedHeading distinguishes a heading in a quote or list from
	// its body without making it part of the record's top-level outline.
	NestedHeading bool
	// NestedItem marks the opening paragraph of a nested list item, excluding headings.
	NestedItem bool
	// Opaque marks a code or HTML block. It exposes no structural text.
	Opaque     bool
	emptyBlock bool
}

type reader struct {
	data   []byte
	starts []int
	out    []Line
	// An obscuring element can span several Markdown blocks.
	scope       htmlScope
	literalTags map[int]bool
}

func newReader(data []byte, literalTags map[int]bool) reader {
	r := reader{data: data, starts: []int{0}, literalTags: literalTags}
	for i, b := range data {
		if b == '\n' {
			r.starts = append(r.starts, i+1)
		}
	}
	return r
}

// commonMark reads Markdown by the CommonMark rules alone. It keeps no state
// between calls, so every caller shares it.
var commonMark = parser.New()

// ParseFragment parses a passage destined for a larger document. The
// following heading must survive as a visible block at its exact offset.
// This catches an open code fence, comment or hidden HTML element even
// when the passage itself starts with visible words.
func ParseFragment(text string) ([]Line, bool) {
	const heading = "Next section"
	lines := Parse([]byte(text + "\n\n## " + heading))
	if len(lines) == 0 {
		return nil, false
	}
	last := lines[len(lines)-1]
	if last.Offset != len(text)+2 || last.Level != 2 || last.WithLabels != heading {
		return nil, false
	}
	return lines[:len(lines)-1], true
}

var closingFence = regexp.MustCompile("^[\\s>]*(?:`{3,}|~{3,})\\s*$")

// Unclosed returns the line of the first code fence or comment without its own
// closing mark, or zero. A fence inside an item ends with the item, and its mark
// at the margin then opens another fence, which hides everything up to the next.
func Unclosed(data []byte) int {
	type fence struct{ line, next int }
	var fences []fence
	opens := map[int]bool{}
	doc := commonMark.Parse(data)
	r := newReader(data, nil)
	source := strings.Split(string(data), "\n")
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if b, ok := n.(*ast.CodeBlock); ok && entering && b.CodeBlockKind == ast.CodeBlockKindFenced {
			line := r.lineNumber(b.Pos())
			fences, opens[line] = append(fences, fence{line, line + len(b.Value.Segments()) + 1}), true
		}
		return ast.WalkContinue, nil
	})
	for _, f := range fences {
		if f.next > len(source) || opens[f.next] || !closingFence.MatchString(source[f.next-1]) {
			return f.line
		}
	}
	// The second kind of HTML block is a comment.
	if last, ok := doc.LastChild().(*ast.HTMLBlock); ok && last.HTMLBlockKind == ast.HTMLBlockKind2 && !strings.Contains(last.Value.Str(data), "-->") {
		return r.lineNumber(last.Pos())
	}
	return 0
}

// Parse returns source locations for headings, lists, quotations, paragraphs
// and the blocks nested under them. HTML comments are ignored.
func Parse(data []byte) []Line {
	return ParseWithLiteralTags(data, nil)
}

// ParseWithLiteralTags treats inline tags at the given byte offsets as text.
// A record can reserve angle-bracket syntax without changing source offsets
// or disabling HTML visibility checks elsewhere in the document.
func ParseWithLiteralTags(data []byte, offsets map[int]bool) []Line {
	doc := commonMark.Parse(data)
	r := newReader(data, offsets)
	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		switch b := n.(type) {
		case *ast.Heading:
			r.text(b, Line{Level: b.Level})
		case *ast.Paragraph:
			r.text(b, Line{})
		case *ast.List:
			for item := n.FirstChild(); item != nil; item = item.NextSibling() {
				start := len(r.out)
				rest := item.FirstChild()
				if first, ok := rest.(*ast.Paragraph); ok {
					r.text(first, Line{List: true})
					rest = rest.NextSibling()
				}
				for ; rest != nil; rest = rest.NextSibling() {
					r.nested(rest)
				}
				if start < len(r.out) && r.out[start].List {
					r.out[start].ItemLines = len(r.out) - start
					r.out[start].ItemEnd = r.itemEnd(r.out[start].Offset, item)
				}
			}
		case *ast.Blockquote:
			r.quotation(b)
		default:
			r.nested(n)
		}
	}
	return r.out
}

func (r *reader) quotation(n *ast.Blockquote) {
	for child := n.FirstChild(); child != nil; child = child.NextSibling() {
		switch quoted := child.(type) {
		case *ast.Paragraph:
			r.text(quoted, Line{Quote: true})
		case *ast.Heading:
			// An underline in the quotation turns a label into a heading.
			// Keep it nested for the record grammar.
			r.text(quoted, Line{Nested: true, NestedHeading: true})
		default:
			r.nested(child)
		}
	}
}

func (r *reader) itemEnd(start int, item ast.Node) int {
	next := item.NextSibling()
	if next == nil {
		next = item.Parent().NextSibling()
	}
	stop := len(r.data)
	if next != nil && next.Pos() > start {
		line := sort.Search(len(r.starts), func(i int) bool { return r.starts[i] > next.Pos() })
		stop = r.starts[line-1]
	}
	trimmed := bytes.TrimRight(r.data[start:stop], " \t\r\n")
	end := start + len(trimmed)
	if i := bytes.IndexByte(r.data[end:stop], '\n'); i >= 0 {
		return end + len(bytes.TrimSuffix(r.data[end:end+i], []byte("\r")))
	}
	return stop
}

// text emits every source line of one heading or paragraph.
func (r *reader) text(n ast.BlockNode, kind Line) {
	r.inline(n, &kind)
	for _, line := range n.Source() {
		r.emit(line.Start, kind, true)
		kind.Prose, kind.WithLabels, kind.Links, kind.LinkLines, kind.Continued = "", "", nil, nil, true
	}
}

func (r *reader) lineNumber(at int) int {
	return sort.Search(len(r.starts), func(j int) bool { return r.starts[j] > at })
}

func (r *reader) emit(at int, l Line, raw bool) {
	l.Number = r.lineNumber(at)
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
	case *ast.CodeBlock:
		r.opaque(b.Value, r.scope.depth != 0 || Empty(b.Value.Str(r.data)))
	case *ast.HTMLBlock:
		// The second kind of HTML block is a comment.
		if b.HTMLBlockKind != ast.HTMLBlockKind2 {
			r.opaque(b.Value, !r.scope.read(b.Value.Str(r.data)))
		}
	case *ast.Paragraph:
		item, ok := b.Parent().(*ast.ListItem)
		r.text(b, Line{Nested: true, NestedItem: ok && item.FirstChild() == b})
	case *ast.Heading:
		r.text(b, Line{Nested: true, NestedHeading: true})
	default:
		for child := n.FirstChild(); child != nil; child = child.NextSibling() {
			r.nested(child)
		}
	}
}

// opaque emits one line for a block that contains text.
func (r *reader) opaque(lines text.Lines, empty bool) {
	for _, line := range lines.Segments() {
		if len(bytes.TrimSpace(r.data[line.Start:line.Stop])) > 0 {
			r.emit(line.Start, Line{Opaque: true, emptyBlock: empty}, false)
			return
		}
	}
}

var numberedHeading = regexp.MustCompile(`^\s*##\s+\d+\.`)

// CheckSections validates the numbered outline and requires content in each
// section. An empty title stands for any heading.
func (d *Report) CheckSections(lines []Line, titles []string) {
	count := len(titles)
	next := 1
	content := false
	last := 0
	for _, l := range lines {
		if l.Level != 2 {
			if l.Level == 0 && l.hasContent() {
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
		d.checkSectionTitle(l, next, titles[next-1])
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

func (d *Report) checkSectionTitle(l Line, number int, want string) {
	prefix := fmt.Sprintf("## %d. ", number)
	switch {
	case want != "" && l.Raw != prefix+want:
		d.Problem(l.Number, "section", "Expected "+prefix+want)
	case !strings.HasPrefix(l.Raw, prefix) || EmptyInline(strings.TrimPrefix(l.Raw, prefix)):
		d.Problem(l.Number, "section", "Expected "+prefix+"followed by a heading")
	}
}

// Empty recognizes blank values and draft placeholders in plain text.
// Ignore formatting controls and fillers for this test only. Never rewrite
// the value stored in the document or returned to the reader.
func Empty(s string) bool {
	v := strings.TrimSpace(visibleText(s))
	return v == "" || v == "..." || v == "…"
}

func visibleText(s string) string {
	return strings.Map(func(r rune) rune {
		if r > unicode.MaxASCII && unicode.In(r, unicode.Cf, unicode.Variation_Selector, unicode.Other_Default_Ignorable_Code_Point) {
			return -1
		}
		return r
	}, s)
}

// EmptyInline checks an individual field as inline Markdown. The prefix
// gives it the same paragraph context as a declaration after its ID.
// An incomplete field must not obscure later declarations.
func EmptyInline(s string) bool {
	if !strings.ContainsAny(s, "&*_[`<\\") {
		return Empty(s)
	}
	const prefix = "Value: "
	lines, closed := ParseFragment(prefix + s)
	return !closed || len(lines) == 0 || Empty(strings.TrimPrefix(lines[0].WithLabels, prefix))
}

// Link is a labelled reference in a Markdown paragraph.
type Link struct{ Label, Target string }

// The label of a reference and text in an HTML comment cannot supply
// the explanation for an acceptance result or a review decision.
func (r *reader) inline(n ast.Node, line *Line) {
	var prose, withLabels strings.Builder
	var visit func(ast.Node, *strings.Builder)
	visit = func(n ast.Node, text *strings.Builder) {
		switch node := n.(type) {
		case *ast.RawHTML:
			raw := node.Value.Value(r.data)
			if line.NestedItem && r.literalTags[node.Pos()] {
				if r.scope.depth == 0 {
					text.WriteString(raw)
					withLabels.WriteString(raw)
				}
			} else {
				r.scope.read(raw)
			}
			return
		case *ast.Link:
			var label strings.Builder
			for child := node.FirstChild(); child != nil; child = child.NextSibling() {
				visit(child, &label)
			}
			line.Links = append(line.Links, Link{strings.TrimSpace(label.String()), node.Destination.Value(r.data)})
			line.LinkLines = append(line.LinkLines, r.lineNumber(node.Pos()))
			return
		case *ast.Image:
			return
		case *ast.Text:
			if r.scope.depth != 0 {
				return
			}
			value := visibleText(html.UnescapeString(node.Value.Value(r.data)))
			text.WriteString(value)
			withLabels.WriteString(value)
		case *ast.AutoLink:
			if r.scope.depth == 0 {
				withLabels.WriteString(node.Label.Value(r.data))
			}
		case *ast.CodeSpan:
			if r.scope.depth != 0 {
				return
			}
			// Preserve the explanatory text, never interpret a code sample as a citation.
			value := visibleText(node.Value.Value(r.data))
			text.WriteString(strings.ReplaceAll(value, "[", " "))
			withLabels.WriteString(value)
		}
		for child := n.FirstChild(); child != nil; child = child.NextSibling() {
			visit(child, text)
		}
	}
	visit(n, &prose)
	line.Prose = prose.String()
	line.WithLabels = withLabels.String()
}
