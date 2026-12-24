package markdown

import (
	"strings"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/extension"
	ext "github.com/yuin/goldmark/v2/extension/ast"
	"github.com/yuin/goldmark/v2/parser"
)

// Use the reader's table and task syntax for editing. Keep the record
// grammar on CommonMark so that an Examples table retains its physical rows.
var rendered = parser.New(parser.WithExtensions(extension.NewTableParser(), extension.NewTaskListItemParser()))

// Span is a half-open byte range in the original Markdown.
type Span struct{ Start, End int }

// PlainText returns literal runs directly inside ordinary paragraphs. A
// link label, emphasized phrase, table cell or code span is never prose here.
func PlainText(data []byte) []Span {
	return literalRuns(data, func(n ast.Node) bool {
		_, ok := n.(*ast.Paragraph)
		return ok
	})
}

// HasComment rejects comment openers outside inline code, including
// unfinished comments that could swallow the following declaration.
func HasComment(body string) bool {
	const opener = "<!--"
	remaining := strings.Count(body, opener)
	if remaining == 0 {
		return false
	}
	data := []byte(body)
	var visit func(ast.Node)
	visit = func(n ast.Node) {
		if code, ok := n.(*ast.CodeSpan); ok {
			remaining -= strings.Count(code.Value.Value(data), opener)
		}
		for child := n.FirstChild(); child != nil; child = child.NextSibling() {
			visit(child)
		}
	}
	visit(rendered.Parse(data))
	return remaining != 0
}

// Comments returns the HTML comments of a document. An example of one in a code
// block or a code span is text.
func Comments(data []byte) []string {
	var out []string
	_ = ast.Walk(commonMark.Parse(data), func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		text := ""
		switch node := n.(type) {
		case *ast.HTMLBlock:
			text = node.Value.Str(data)
		case *ast.RawHTML:
			text = node.Value.Value(data)
		}
		if entering && strings.HasPrefix(strings.TrimSpace(text), "<!--") {
			out = append(out, text)
		}
		return ast.WalkContinue, nil
	})
	return out
}

// LiteralCell checks one value in table context. Underscores can denote
// emphasis and an entity can display as a different character.
func LiteralCell(value string) bool {
	const prefix = "| key |\n| --- |\n| "
	data := []byte(prefix + value + " |\n")
	spans := CellText(data)
	return len(spans) == 2 && spans[1] == (Span{len(prefix), len(prefix) + len(value)})
}

// CellText returns the literal spans after resolving references in the document.
func CellText(data []byte) []Span {
	return literalRuns(data, func(n ast.Node) bool {
		_, ok := n.(*ext.TableCell)
		return ok
	})
}

func literalRuns(data []byte, parent func(ast.Node) bool) []Span {
	var spans []Span
	var visit func(ast.Node)
	visit = func(n ast.Node) {
		if t, ok := n.(*ast.Text); ok && parent(t.Parent()) && !t.Value.IsOwned() {
			i := t.Value.Index()
			if i.IsEmpty() || string(data[i.Start:i.Stop]) != t.Value.Value(data) {
				return
			}
			// Markdown can split a literal run at an unused delimiter.
			if last := len(spans) - 1; last >= 0 && spans[last].End == i.Start {
				spans[last].End = i.Stop
			} else {
				spans = append(spans, Span{i.Start, i.Stop})
			}
		}
		for c := n.FirstChild(); c != nil; c = c.NextSibling() {
			visit(c)
		}
	}
	visit(rendered.Parse(data))
	return spans
}

// OneParagraph checks one line of written text: words, code and links, and
// nothing that a reader could not see or that would start another block.
func OneParagraph(text string) bool { return LineFault(text) == "" }

// Passage checks a text of paragraphs, lists, tables and code. It opens with a
// sentence, because a list would join the one written above it.
func Passage(text string) bool { return PassageFault(text) == "" }

// LineFault says what keeps a text from being one paragraph, or nothing.
func LineFault(text string) string {
	if strings.ContainsAny(text, "\r\n") {
		return "it has more than one line"
	}
	return fault(text, false)
}

// PassageFault says what keeps a text from being a passage, or nothing.
func PassageFault(text string) string { return fault(text, true) }

func fault(text string, blocks bool) string {
	switch {
	case strings.TrimSpace(text) != text:
		return "it starts or ends with blank space"
	case !ValidProseCharacters(text):
		return "it has a character that nobody can see"
	}
	document := narrative.Parse([]byte(text))
	if _, sentence := document.FirstChild().(*ast.Paragraph); document.FirstChild() != nil && !sentence {
		return "it opens with " + nameOf(document.FirstChild())
	}
	found := ""
	_ = ast.Walk(document, func(node ast.Node, _ bool) (ast.WalkStatus, error) {
		switch node.(type) {
		case *ast.Document, *ast.Paragraph, *ast.List, *ast.ListItem, *ast.CodeBlock, *ast.CodeSpan,
			*ast.Text, *ast.Emphasis, *ast.Strong, *ast.Link, *ast.AutoLink, *ext.Strikethrough,
			*ext.Table, *ext.TableHeader, *ext.TableBody, *ext.TableRow, *ext.TableCell:
			// A checkbox in a text would look like a mark of the record.
			if !extension.IsTask(node) {
				return ast.WalkContinue, nil
			}
			found = "it has a checkbox"
			return ast.WalkStop, nil
		}
		found = "it has " + nameOf(node)
		return ast.WalkStop, nil
	})
	if found != "" {
		return found
	}
	if _, closed := ParseFragment(text); !closed {
		return "it leaves code open"
	}
	if !HasVisibleContent([]byte(text)) || EmptyInline(text) {
		return "it has no visible words"
	}
	if !blocks && document.FirstChild().NextSibling() != nil {
		return "it has more than one paragraph"
	}
	return ""
}

func nameOf(node ast.Node) string {
	switch node.(type) {
	case *ast.HTMLBlock, *ast.RawHTML:
		return "HTML"
	case *ast.Heading:
		return "a heading"
	case *ast.Image:
		return "an image"
	case *ast.List:
		return "a list"
	case *ast.CodeBlock:
		return "a block of code"
	case *ast.Blockquote:
		return "a quotation"
	case *ast.ThematicBreak:
		return "a rule across the page"
	case *ext.Table:
		return "a table"
	default:
		return "something else than text"
	}
}
