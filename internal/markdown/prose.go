package markdown

import (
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

// LiteralCell checks one value in table context. Underscores can denote
// emphasis and an entity can display as a different character.
func LiteralCell(value string) bool {
	const prefix = "| key |\n| --- |\n| "
	data := []byte(prefix + value + " |\n")
	spans := literalRuns(data, func(n ast.Node) bool {
		_, ok := n.(*ext.TableCell)
		return ok
	})
	return len(spans) == 2 && spans[1] == (Span{len(prefix), len(prefix) + len(value)})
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
