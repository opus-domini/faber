package preview

import (
	"bytes"
	"html"
	"io"
	"strings"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/extension"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer"
	web "github.com/yuin/goldmark/v2/renderer/html"
	"github.com/yuin/goldmark/v2/text"

	"github.com/opus-domini/faber/internal/spec"
)

// Render CommonMark and tables, but never emit a project-controlled resource,
// hyperlink or raw tag. Only this renderer supplies HTML to the reader.
func formatRecord(source []byte, criteria []spec.Passage) (string, error) {
	doc := parser.New(parser.WithExtensions(extension.NewTableParser())).Parse(source)
	if len(criteria) > 0 {
		markCriteria(doc, source, criteria)
	}
	inert := web.NodeRendererFunc(renderLiteral)
	view := web.New(web.WithExtensions(extension.NewTableHTMLRenderer()), web.WithNodeRenderers(map[ast.NodeKind]web.NodeRenderer{
		ast.KindLink: inert, ast.KindImage: inert, ast.KindAutoLink: inert, ast.KindHTMLBlock: inert, ast.KindRawHTML: inert,
	}))
	var b strings.Builder
	err := view.Render(&b, source, doc)
	return b.String(), err
}

// Identify the inspected list items before inline formatting erases the
// difference between a declaration and an example such as "- **AC-01**:".
func markCriteria(doc ast.Node, source []byte, criteria []spec.Passage) {
	byLine := make(map[int]string, len(criteria))
	for _, c := range criteria {
		byLine[c.Line] = c.ID
	}
	line, offset := 1, 0
	for list := doc.FirstChild(); list != nil; list = list.NextSibling() {
		if list.Kind() != ast.KindList {
			continue
		}
		for item := list.FirstChild(); item != nil; item = item.NextSibling() {
			p, ok := item.FirstChild().(*ast.Paragraph)
			if !ok || p.Pos() < offset {
				continue
			}
			line += bytes.Count(source[offset:p.Pos()], []byte("\n"))
			offset = p.Pos()
			if id := byLine[line]; id != "" {
				item.SetAttribute("data-criterion", text.NewMultiLineValue(id, nil))
			}
		}
	}
}

func renderLiteral(w io.Writer, src []byte, node ast.Node, enter bool, _ renderer.Context) (ast.WalkStatus, error) {
	var text string
	switch n := node.(type) {
	case *ast.Link:
		if !enter {
			text = " (" + n.Destination.Value(src) + ")"
		}
	case *ast.Image:
		if !enter {
			text = " (" + n.Destination.Value(src) + ")"
		}
	case *ast.AutoLink:
		if enter {
			text = n.Label.Value(src)
		}
	case *ast.RawHTML:
		if enter {
			text = n.Value.Value(src)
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
	_, err := io.WriteString(w, html.EscapeString(text))
	return ast.WalkContinue, err
}
