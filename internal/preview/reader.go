package preview

import (
	"html"
	"io"
	"strings"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/extension"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer"
	web "github.com/yuin/goldmark/v2/renderer/html"
)

// Render CommonMark and tables, but never emit a project-controlled resource,
// hyperlink or raw tag. Only this renderer supplies HTML to the reader.
func formatRecord(source []byte) (string, error) {
	doc := parser.New(parser.WithExtensions(extension.NewTableParser())).Parse(source)
	inert := web.NodeRendererFunc(renderLiteral)
	view := web.New(web.WithExtensions(extension.NewTableHTMLRenderer()), web.WithNodeRenderers(map[ast.NodeKind]web.NodeRenderer{
		ast.KindLink: inert, ast.KindImage: inert, ast.KindAutoLink: inert, ast.KindHTMLBlock: inert, ast.KindRawHTML: inert,
	}))
	var b strings.Builder
	err := view.Render(&b, source, doc)
	return b.String(), err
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
