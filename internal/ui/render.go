package ui

import (
	"bytes"
	"errors"
	"html"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/extension"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer"
	web "github.com/yuin/goldmark/v2/renderer/html"
	"github.com/yuin/goldmark/v2/text"
	"github.com/yuin/goldmark/v2/util"
)

var (
	commonMark = parser.New(parser.WithExtensions(extension.NewTableParser(), extension.NewTaskListItemParser()))
	inert      = web.NodeRendererFunc(renderLiteral)
	// Tables align through the align attribute: a style attribute would need
	// 'unsafe-inline' in the policy of the page. No heading gets an automatic ID,
	// so the text of a record never names an element of the page. An item of a
	// checklist shows its box, which no reader can change.
	view = web.New(
		web.WithExtensions(
			extension.NewTableHTMLRenderer(extension.WithTableCellAlignMethod(extension.TableCellAlignAttribute)),
			extension.NewTaskListItemHTMLRenderer(),
		),
		web.WithNodeRenderers(map[ast.NodeKind]web.NodeRenderer{
			ast.KindLink: inert, ast.KindImage: inert, ast.KindAutoLink: inert, ast.KindHTMLBlock: inert, ast.KindRawHTML: inert,
			ast.KindCodeSpan:  web.NodeRendererFunc(renderCode),
			ast.KindCodeBlock: web.NodeRendererFunc(renderCodeBlock),
		}))
)

// formatRecord renders CommonMark and tables, but never a resource, a hyperlink or
// a raw tag the record names. Only this renderer gives HTML to the interface.
// first is the line of the record where source starts: every block carries its own
// line in data-line, and inspected requirements and criteria carry their IDs.
func formatRecord(source []byte, first int, declarations map[int]string) (string, error) {
	doc := commonMark.Parse(source)
	markLines(doc, source, first, declarations)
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

// Only a top-level list item at an inspected line can be a declaration.
func markLines(doc ast.Node, source []byte, first int, declarations map[int]string) {
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if _, block := n.(ast.BlockNode); !entering || !block || n.Kind() == ast.KindDocument || n.Pos() < 0 {
			return ast.WalkContinue, nil
		}
		line := first + bytes.Count(source[:n.Pos()], []byte("\n"))
		n.SetAttribute("data-line", text.NewMultiLineValue(strconv.Itoa(line), nil))
		if item, ok := n.(*ast.ListItem); ok && item.Parent().Parent().Kind() == ast.KindDocument {
			// The table extension can turn the first paragraph into a table.
			// The list marker still belongs to the inspected source line.
			if id := declarations[line]; id != "" {
				attr := "data-requirement"
				if strings.HasPrefix(id, "AC-") {
					attr = "data-criterion"
				}
				item.SetAttribute(attr, text.NewMultiLineValue(id, nil))
			}
		}
		return ast.WalkContinue, nil
	})
}

// Only annotate references to records of this spec. The client resolves these
// against inspected IDs and builds its own routes, never a URL from Markdown.
var recordTarget = regexp.MustCompile(`^(?:` +
	`(?:review\.md)?#(?:eval|rev)-[0-9]{3,}|(?:execution\.md)?#ev-[0-9]{3,}|` +
	`(?:requirements\.md)?#(?:q|dec)-[0-9]{2,}|plan\.md#[\pL0-9-]+|` +
	`(?:requirements|plan|execution|research|review)\.md)$`)

func renderLiteral(w io.Writer, src []byte, node ast.Node, enter bool, _ renderer.Context) (ast.WalkStatus, error) {
	var literal string
	switch n := node.(type) {
	case *ast.Link:
		return renderReference(w, src, n, enter)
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
			if comment(block.String()) {
				return ast.WalkContinue, nil
			}
			open := "<pre>"
			if line, ok := n.Attribute("data-line"); ok {
				open = `<pre data-line="` + html.EscapeString(line.Value(src)) + `">`
			}
			_, err := io.WriteString(w, open+html.EscapeString(block.String())+"</pre>\n")
			return ast.WalkContinue, err
		}
	}
	_, err := io.WriteString(w, html.EscapeString(literal))
	return ast.WalkContinue, err
}

// comment tells whether a block of raw HTML is one comment and nothing else, such
// as the marker of a record's format. No reader of Markdown shows a comment, so
// the rendered record leaves it out; its source keeps it.
func comment(block string) bool {
	block = strings.TrimSpace(block)
	return strings.HasPrefix(block, "<!--") && strings.Index(block, "-->") == len(block)-len("-->")
}

// renderCodeBlock writes a block of code with the line it starts at, which the
// renderer of CommonMark leaves out, so a reference to a line inside it finds
// the block.
func renderCodeBlock(writer io.Writer, src []byte, node ast.Node, enter bool, rc renderer.Context) (ast.WalkStatus, error) {
	w, ok := writer.(util.BufWriter)
	if !ok {
		return ast.WalkStop, errors.New("render: the writer of a record buffers")
	}
	if !enter {
		_, err := w.WriteString("</code></pre>\n")
		return ast.WalkContinue, err
	}
	n := node.(*ast.CodeBlock)
	text := web.ContextTextWriter(rc)
	open := "<pre>"
	if line, ok := n.Attribute("data-line"); ok {
		open = `<pre data-line="` + html.EscapeString(line.Value(src)) + `">`
	}
	if _, err := w.WriteString(open + "<code"); err != nil {
		return ast.WalkStop, err
	}
	if language, ok := n.Language(src); ok {
		if _, err := w.WriteString(` class="language-`); err != nil {
			return ast.WalkStop, err
		}
		if _, err := text.WriteString(language); err != nil {
			return ast.WalkStop, err
		}
		if err := w.WriteByte('"'); err != nil {
			return ast.WalkStop, err
		}
	}
	if err := w.WriteByte('>'); err != nil {
		return ast.WalkStop, err
	}
	_, err := n.Value.WriteTo(text, src)
	return ast.WalkContinue, err
}

// longestPiece is how many characters of code fit a line of the narrowest text of
// the interface. The interface draws the code of a title by the same rule.
const longestPiece = 32

func isLong(piece []byte) bool { return utf8.RuneCount(piece) > longestPiece }

// renderCode writes a code span as pieces that hold no break of their own: a
// line of prose breaks at a space or after a slash that ends a part of a path,
// never at a hyphen, so a flag, a name or a slug stays whole, and a table that
// holds a path keeps its other columns in view. A piece that can be wider than
// its line is plain text, which goes on in the next line where the browser breaks
// it, and the style of the page draws the ground of that code without a gap.
func renderCode(writer io.Writer, src []byte, node ast.Node, enter bool, rc renderer.Context) (ast.WalkStatus, error) {
	w, ok := writer.(util.BufWriter)
	if !ok {
		return ast.WalkStop, errors.New("render: the writer of a record buffers")
	}
	if !enter {
		_, err := w.WriteString("</code>")
		return ast.WalkContinue, err
	}
	var code bytes.Buffer
	if _, err := node.(*ast.CodeSpan).Value.WriteTo(&code, src); err != nil {
		return ast.WalkStop, err
	}
	text := web.ContextTextWriter(rc)
	split := pieces(code.Bytes())
	start := "<code>"
	if slices.ContainsFunc(split, isLong) {
		start = `<code data-long="">`
	}
	if _, err := w.WriteString(start); err != nil {
		return ast.WalkStop, err
	}
	joined := false
	for _, piece := range split {
		if piece[0] == ' ' {
			if _, err := text.Write(piece); err != nil {
				return ast.WalkStop, err
			}
			joined = false
			continue
		}
		open, end := "<span>", "</span>"
		if isLong(piece) {
			open, end = "", ""
		}
		if joined {
			open = "<wbr>" + open
		}
		if _, err := w.WriteString(open); err != nil {
			return ast.WalkStop, err
		}
		if _, err := text.Write(piece); err != nil {
			return ast.WalkStop, err
		}
		if _, err := w.WriteString(end); err != nil {
			return ast.WalkStop, err
		}
		joined = true
	}
	return ast.WalkSkipChildren, nil
}

// pieces splits a code span where a line may break: each run of spaces is a
// piece of its own, and a word ends a piece after a slash that closes a part of
// a path, so a leading slash or a trailing one never stands alone.
func pieces(code []byte) [][]byte {
	var out [][]byte
	for i := 0; i < len(code); {
		j := i
		for j < len(code) && (code[j] == ' ') == (code[i] == ' ') {
			j++
		}
		if code[i] == ' ' {
			out = append(out, code[i:j])
		} else {
			out = append(out, parts(code[i:j])...)
		}
		i = j
	}
	return out
}

// parts splits a word after each slash that follows a part of a path and comes
// before another.
func parts(word []byte) [][]byte {
	var out [][]byte
	start := 0
	for i := range len(word) - 1 {
		if word[i] == '/' && word[i+1] != '/' && len(bytes.Trim(word[start:i], "/")) > 0 {
			out = append(out, word[start:i+1])
			start = i + 1
		}
	}
	return append(out, word[start:])
}

func renderReference(w io.Writer, src []byte, n *ast.Link, enter bool) (ast.WalkStatus, error) {
	if dest := n.Destination.Value(src); recordTarget.MatchString(dest) && n.ChildCount() == 1 {
		if _, plain := n.FirstChild().(*ast.Text); plain {
			tag := "</span>"
			if enter {
				tag = `<span data-record-link="` + html.EscapeString(dest) + `">`
			}
			_, err := io.WriteString(w, tag)
			return ast.WalkContinue, err
		}
	}
	if !enter {
		_, err := io.WriteString(w, html.EscapeString(" ("+n.Destination.Value(src)+")"))
		return ast.WalkContinue, err
	}
	return ast.WalkContinue, nil
}
