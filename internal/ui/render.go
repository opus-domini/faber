package ui

import (
	"bytes"
	"html"
	"io"
	"strconv"
	"strings"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/extension"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer"
	web "github.com/yuin/goldmark/v2/renderer/html"
	"github.com/yuin/goldmark/v2/text"
)

var (
	commonMark = parser.New(parser.WithExtensions(extension.NewTableParser()))
	inert      = web.NodeRendererFunc(renderLiteral)
	// Tables align through the align attribute: a style attribute would need
	// 'unsafe-inline' in the policy of the page. No heading gets an automatic ID,
	// so the text of a record never names an element of the page.
	view = web.New(
		web.WithExtensions(extension.NewTableHTMLRenderer(extension.WithTableCellAlignMethod(extension.TableCellAlignAttribute))),
		web.WithNodeRenderers(map[ast.NodeKind]web.NodeRenderer{
			ast.KindLink: inert, ast.KindImage: inert, ast.KindAutoLink: inert, ast.KindHTMLBlock: inert, ast.KindRawHTML: inert,
		}))
)

// formatRecord renders CommonMark and tables, but never a resource, a hyperlink or
// a raw tag the record names. Only this renderer gives HTML to the interface.
// first is the line of the record where source starts: every block carries its own
// line in data-line, and each inspected criterion its ID in data-criterion.
func formatRecord(source []byte, first int, criteria []Passage) (string, error) {
	doc := commonMark.Parse(source)
	markLines(doc, source, first, criteria)
	var b strings.Builder
	err := view.Render(&b, source, doc)
	return b.String(), err
}

// fragment renders the lines start to end, exclusive, of a record. An end of zero
// runs to the end of the file. Lines out of the record give an empty fragment.
func fragment(source []byte, start, end int) (string, error) {
	lines := bytes.SplitAfter(source, []byte("\n"))
	if start < 1 || start > len(lines) {
		return "", nil
	}
	if end == 0 || end > len(lines)+1 {
		end = len(lines) + 1
	}
	if end <= start {
		return "", nil
	}
	return formatRecord(bytes.Join(lines[start-1:end-1], nil), start, nil)
}

// markLines gives each block its line. An inspected criterion is a list item whose
// line the inspection read, so an example such as "- **AC-01**:" never becomes one.
func markLines(doc ast.Node, source []byte, first int, criteria []Passage) {
	byLine := make(map[int]string, len(criteria))
	for _, c := range criteria {
		byLine[c.Line] = c.ID
	}
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if _, block := n.(ast.BlockNode); !entering || !block || n.Kind() == ast.KindDocument || n.Pos() < 0 {
			return ast.WalkContinue, nil
		}
		line := first + bytes.Count(source[:n.Pos()], []byte("\n"))
		n.SetAttribute("data-line", text.NewMultiLineValue(strconv.Itoa(line), nil))
		if item, ok := n.(*ast.ListItem); ok && item.Parent().Parent().Kind() == ast.KindDocument {
			if p, ok := item.FirstChild().(*ast.Paragraph); ok {
				if id := byLine[first+bytes.Count(source[:p.Pos()], []byte("\n"))]; id != "" {
					item.SetAttribute("data-criterion", text.NewMultiLineValue(id, nil))
				}
			}
		}
		return ast.WalkContinue, nil
	})
}

func renderLiteral(w io.Writer, src []byte, node ast.Node, enter bool, _ renderer.Context) (ast.WalkStatus, error) {
	var literal string
	switch n := node.(type) {
	case *ast.Link:
		if !enter {
			literal = " (" + n.Destination.Value(src) + ")"
		}
	case *ast.Image:
		if !enter {
			literal = " (" + n.Destination.Value(src) + ")"
		}
	case *ast.AutoLink:
		if enter {
			literal = n.Label.Value(src)
		}
	case *ast.RawHTML:
		if enter {
			literal = n.Value.Value(src)
		}
	case *ast.HTMLBlock:
		if enter {
			var block strings.Builder
			if _, err := n.Value.WriteTo(&block, src); err != nil {
				return ast.WalkStop, err
			}
			_, err := io.WriteString(w, "<pre>"+html.EscapeString(block.String())+"</pre>\n")
			return ast.WalkContinue, err
		}
	}
	_, err := io.WriteString(w, html.EscapeString(literal))
	return ast.WalkContinue, err
}
