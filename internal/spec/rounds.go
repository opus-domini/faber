package spec

import (
	"bytes"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/pkg/faber"
)

const (
	indexStart = "<!-- faber:index -->"
	indexEnd   = "<!-- /faber:index -->"
)

func evaluationID(n int) string { return fmt.Sprintf("EVAL-%03d", n) }

// Both the first review and every reassessment use the same outline.
func roundDraft(pt bool, n int, date, phase, revision string, criteria, open []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "\n## %s\n\n- **Verdict** PENDING\n- **Date** %s\n- **Phase** %s\n- **Revision** %s\n", evaluationID(n), date, literal(phase), literal(revision))
	for i, title := range form(Review, false, pt).sections {
		fmt.Fprintf(&b, "\n### %d. %s\n", i+1, title)
		switch i {
		case 2:
			writeTrace(&b, criteria)
		case 3:
			for _, id := range open {
				fmt.Fprintf(&b, "\n- %s: OPEN — ...\n", id)
			}
		}
	}
	return b.String()
}

func indexedDraft(body, date string, pt bool) []byte {
	rows := []Evaluation{{ID: evaluationID(1), Date: date, Phase: "...", Revision: "..."}}
	return []byte(strings.Replace(body, indexStart+"\n", indexStart+"\n"+reviewIndex(rows, pt), 1))
}

func indexCell(value string) string {
	if markdown.Empty(value) {
		return "—"
	}
	if runes := []rune(value); len(runes) > 32 {
		value = string(runes[:31]) + "…"
	}
	return strings.ReplaceAll(literal(value), "|", "&#124;")
}

func reviewIndex(rounds []Evaluation, pt bool) string {
	var b strings.Builder
	last, draft := "—", "—"
	for _, e := range rounds {
		link := "[" + e.ID + "](#" + strings.ToLower(e.ID) + ")"
		if e.Complete {
			last = link
		} else {
			draft = link
		}
	}
	if pt {
		fmt.Fprintf(&b, "**Última avaliação completa** · %s · **Pendente** · %s\n\n", last, draft)
		b.WriteString("| Avaliação | Data | Fase | Revisão | Veredito | Em aberto |\n")
	} else {
		fmt.Fprintf(&b, "**Last complete** · %s · **Pending** · %s\n\n", last, draft)
		b.WriteString("| Evaluation | Date | Phase | Revision | Verdict | Open |\n")
	}
	b.WriteString("| --- | --- | --- | --- | --- | ---: |\n")
	for _, e := range slices.Backward(rounds) {
		verdict, open := pending, "—"
		if e.Complete {
			verdict, open = e.Verdict, fmt.Sprint(len(e.Open))
		}
		fmt.Fprintf(&b, "| [%s](#%s) | %s | %s | %s | %s | %s |\n", e.ID, strings.ToLower(e.ID), indexCell(e.Date), indexCell(e.Phase), indexCell(e.Revision), verdict, open)
	}
	return b.String()
}

// The replaceable index is isolated from the immutable evaluation bodies.
func (d *Document) inspectIndex(header []byte) {
	start, end := []byte(indexStart), []byte(indexEnd)
	if bytes.Count(d.source, start) != 1 || bytes.Count(d.source, end) != 1 || !bytes.Contains(header, start) || !bytes.Contains(header, end) {
		d.Problem(1, "index", "Expected exactly one delimited review index before EVAL-001")
		return
	}
	a, z := bytes.Index(header, start)+len(start), bytes.Index(header, end)
	if a >= z || len(bytes.TrimSpace(header[z+len(end):])) != 0 {
		d.Problem(1, "index", "The index must end immediately before EVAL-001")
		return
	}
	d.indexFrom, d.indexTo = a, z
	d.index = ending(header, "\n"+reviewIndex(d.Evaluations, d.portuguese()))
	if string(header[a:z]) != d.index {
		d.Incomplete(1, "the generated index with `faber review index`")
	}
}

func (d *Document) indexed() []byte {
	var b bytes.Buffer
	b.Write(d.source[:d.indexFrom])
	b.WriteString(d.index)
	b.Write(d.source[d.indexTo:])
	return b.Bytes()
}

// IndexReview refreshes only the derived header after a reviewer edits a draft.
func (r Report) IndexReview(root *os.Root, expect string, preview bool) (Edit, error) {
	d := r.Records[Review]
	if expect == "" {
		return Edit{}, fmt.Errorf("%w: supply --expect with the review digest", faber.ErrUsage)
	}
	if d.Digest != expect {
		return Edit{}, fmt.Errorf("stale digest for %s. Someone else wrote first, so read what changed before retrying", d.Path)
	}
	if d.index == "" || (!d.Valid() && d.State != markdown.Partial) {
		return Edit{}, fmt.Errorf("check the review structure before indexing")
	}
	data := d.indexed()
	candidate := Document{source: data}
	r.analyze(Review, &candidate)
	if candidate.State == markdown.Invalid || candidate.index != d.index || !d.preservesReviewLinks(&candidate, nil) {
		return Edit{}, fmt.Errorf("cannot safely refresh the review index")
	}
	edit, err := r.publish(root, d, data, "", preview)
	edit.Index = d.index
	return edit, err
}

// Keep prose, quoted output and names like FUZZ_TIME readable in the source.
// An underscore between letters or digits cannot open or close Markdown emphasis.
func literal(s string) string {
	var b strings.Builder
	for i, ch := range s {
		switch ch {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '_', '`', '[', ']', '\\', '*':
			if ch == '_' && i > 0 && i+1 < len(s) && alphanumeric(s[i-1]) && alphanumeric(s[i+1]) {
				b.WriteRune(ch)
			} else {
				fmt.Fprintf(&b, "&#%d;", ch)
			}
		default:
			b.WriteRune(ch)
		}
	}
	return b.String()
}

func alphanumeric(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}
