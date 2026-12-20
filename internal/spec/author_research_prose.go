package spec

import (
	"bytes"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/opus-domini/faber/internal/markdown"
)

func (d *Document) replaceNarrative(kind, field, old, value string) (string, error) {
	lines := markdown.Parse(d.source)
	fields, err := d.narrativeRanges(kind, lines)
	if err != nil {
		return "", err
	}
	if value != "" && !narrativeText(value) {
		return "", fmt.Errorf("use visible prose without headings, declarations or metadata")
	}
	span, ok := fields[field]
	if !ok && field == challengeField && old == "" && value != "" {
		return d.addChallenge(kind, value)
	}
	if !ok || old != string(d.source[span.start:span.end]) {
		return "", fmt.Errorf("unknown field or stale text in %s", kind)
	}
	value = ending(d.source, value)
	if value == old {
		return "", fmt.Errorf("expected a different section value")
	}
	return d.writeNarrative(span, value), nil
}

func (d *Document) writeNarrative(span sectionRange, value string) string {
	if value == "" {
		span.start = d.clearStart(span.start, span.end)
	}
	if span.start == span.end {
		value = ending(d.source, "\n\n") + value
		if span.end < len(d.source) && bytes.Count(leadingBreaks(d.source[span.end:]), []byte("\n")) == 1 && !onlyBreaks(d.source[span.end:]) {
			value += ending(d.source, "\n")
		}
	}
	return string(d.source[:span.start]) + value + string(d.source[span.end:])
}

// Insertion supplies a blank line before an empty field. Consume just
// that separator on clear. Keep the spacing before any following block.
func (d *Document) clearStart(start, end int) int {
	line := ending(d.source, "\n")
	if !bytes.HasSuffix(d.source[:start], []byte(line+line)) {
		return start
	}
	tail := d.source[end:]
	if onlyBreaks(tail) || bytes.HasPrefix(tail, []byte(line+line)) {
		return start - 2*len(line)
	}
	if bytes.HasPrefix(tail, []byte(line)) {
		return start - len(line)
	}
	return start
}

func leadingBreaks(src []byte) []byte {
	return src[:len(src)-len(bytes.TrimLeft(src, "\r\n"))]
}

func onlyBreaks(src []byte) bool {
	return len(bytes.Trim(src, "\r\n")) == 0
}

func (d *Document) addChallenge(kind string, value string) (string, error) {
	section := 2
	if kind == Research {
		section = 4
	}
	if kind == Requirements {
		section = 9
		if d.draft.compact {
			section = 4
		}
	}
	headings, at, err := d.choiceHeadings(section)
	if err != nil {
		return "", err
	}
	if kind == Requirements && d.draft.compact {
		for _, h := range headings {
			if groupFamily(h) != "" {
				at = h.Offset
				break
			}
		}
	}
	title := challengeHeading
	if bytes.Contains(d.source, []byte("> Registro · pt-BR ·")) {
		title = "### Resumo do consenso adversarial"
	}
	text := gap(d.source[:at]) + title + "\n\n" + value
	if at < len(d.source) {
		text += "\n\n"
	} else if bytes.HasSuffix(d.source, []byte("\n")) {
		text += "\n"
	}
	return string(d.source[:at]) + ending(d.source, text) + string(d.source[at:]), nil
}

func narrativeText(text string) bool {
	if !utf8.ValidString(text) || strings.ContainsFunc(text, func(r rune) bool {
		return r != '\n' && r != '\t' && unicode.IsControl(r) || unicode.In(r, unicode.Bidi_Control)
	}) {
		return false
	}
	if markdown.Empty(text) || strings.TrimSpace(text) != text || strings.ContainsAny(text, "\r\x00") ||
		markdown.HasComment(text) || definitionLine.MatchString(text) {
		return false
	}
	visible := false
	for _, l := range markdown.Parse([]byte(text)) {
		if structuredNarrative(l) {
			return false
		}
		visible = visible || !markdown.Empty(l.WithLabels)
	}
	return visible
}

func structuredNarrative(l markdown.Line) bool {
	return l.Level != 0 || l.Opaque || l.QuoteLabel != "" || l.Quote && (strings.Contains(l.Raw, "Decision:") || strings.Contains(l.Raw, "Track:")) || declarationStart.MatchString(l.Raw) || scopeStart.MatchString(l.Raw) ||
		looksTask.MatchString(l.Raw) || retiredStart.MatchString(l.Raw) || isImpact(l)
}
