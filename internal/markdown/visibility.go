package markdown

import (
	"strings"

	"golang.org/x/net/html"
)

// Inline markup may open and close in separate Markdown nodes. Track the
// obscuring element and nested elements of the same name. Visible words
// on either side still count. This is not a CSS or script interpreter.
type htmlScope struct {
	tag   string
	depth int
}

// read consumes raw markup, never Markdown code samples. Its result
// reports whether the markup itself contains visible words.
func (s *htmlScope) read(raw string) bool {
	content := false
	tokens := html.NewTokenizer(strings.NewReader(raw))
	for {
		switch tokens.Next() {
		case html.ErrorToken:
			return content
		case html.EndTagToken:
			if s.depth > 0 && tokens.Token().Data == s.tag {
				s.depth--
			}
		case html.CommentToken, html.DoctypeToken:
		case html.TextToken:
			if s.depth == 0 && !Empty(string(tokens.Text())) {
				content = true
			}
		case html.StartTagToken, html.SelfClosingTagToken:
			s.open(tokens.Token())
		}
	}
}

func (s *htmlScope) open(tag html.Token) {
	if s.depth > 0 {
		if tag.Data == s.tag {
			s.depth++
		}
		return
	}
	switch tag.Data {
	case "area", "base", "br", "col", "embed", "hr", "img", "input", "link", "meta", "param", "source", "track", "wbr":
		return // Void elements never contain the words that follow.
	}
	if obscuresText(tag) {
		s.tag, s.depth = tag.Data, 1
	}
}

func (l Line) hasContent() bool {
	if l.Opaque {
		return !l.emptyBlock
	}
	return !Empty(l.WithLabels)
}

func obscuresText(tag html.Token) bool {
	switch tag.Data {
	case "script", "style", "template", "noscript":
		return true
	}
	for _, a := range tag.Attr {
		if a.Key == "hidden" || a.Key == "aria-hidden" && strings.EqualFold(a.Val, "true") ||
			a.Key == "style" && strings.TrimSpace(a.Val) != "" {
			return true
		}
	}
	return false
}
