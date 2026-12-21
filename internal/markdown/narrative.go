package markdown

import (
	"slices"
	"strings"
	"unicode"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/extension"
	ext "github.com/yuin/goldmark/v2/extension/ast"
	"github.com/yuin/goldmark/v2/parser"
)

// A rendered table or a bare URL may look like a paragraph in CommonMark.
var narrative = parser.New(parser.WithExtensions(extension.NewGFMParser()))

// HasVisibleContent checks a complete passage, including later paragraphs.
func HasVisibleContent(data []byte) bool {
	return slices.ContainsFunc(Parse(data), Line.hasContent)
}

// ValidProseCharacters allows tabs and ordinary line endings in a passage.
func ValidProseCharacters(text string) bool {
	return !strings.ContainsFunc(strings.ReplaceAll(text, "\r\n", "\n"), func(r rune) bool {
		return r != '\n' && r != '\t' && unicode.IsControl(r) || unicode.In(r, unicode.Bidi_Control)
	})
}

// ParagraphsAndLists checks the shape of a whole editable passage, including
// nested content. The caller checks visibility and record-specific syntax.
func ParagraphsAndLists(data []byte) bool {
	allowed := true
	_ = ast.Walk(narrative.Parse(data), func(node ast.Node, _ bool) (ast.WalkStatus, error) {
		switch node.(type) {
		case *ast.Document, *ast.Paragraph, *ast.List, *ast.ListItem,
			*ast.Text, *ast.Emphasis, *ast.Strong, *ext.Strikethrough:
			return ast.WalkContinue, nil
		default:
			allowed = false
			return ast.WalkStop, nil
		}
	})
	return allowed
}
