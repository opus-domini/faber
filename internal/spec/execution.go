package spec

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/opus-domini/faber/internal/lang"
	"github.com/opus-domini/faber/internal/markdown"
)

// Words that open the lines of an entry. They stay the same in every language,
// like the labels under the title.
const (
	recordedWord     = "Recorded"
	repairsWord      = "Repairs"
	doneWord         = "Done"
	passedWord       = "Passed"
	failedWord       = "Failed"
	reopenedWord     = "Reopened"
	alsoReopenedWord = "Also reopened"
	archivedWord     = "Archived"
	observedWord     = "Observed"
	limitWord        = "Limit"
	liftedWord       = "Lifted"
	correctsWord     = "Corrects"
)

// entryWords is the order in which Faber writes the lines of an entry.
var entryWords = []string{
	recordedWord, repairsWord, doneWord, passedWord, failedWord, reopenedWord, alsoReopenedWord,
	archivedWord, observedWord, limitWord, liftedWord, correctsWord,
}

// Event is one entry of the evidence. Line belongs to execution.md. The IDs
// point back to declarations in plan.md.
type Event struct {
	ID    string `json:"id"`
	Line  int    `json:"line"`
	Title string `json:"title"`
	Date  string `json:"date"`
	// Revision says what the project held when the entry was written. It does
	// not say that the checks ran there.
	Revision string    `json:"revision,omitempty"`
	Repairs  []string  `json:"repairs,omitempty"`
	Outcomes []Outcome `json:"outcomes"`
	Text     string    `json:"text,omitempty"`
}

// Outcome is one line of an entry: what happened to these items.
type Outcome struct {
	Word     string   `json:"word"`
	IDs      []string `json:"ids,omitempty"`
	Findings []string `json:"findings,omitempty"`
	Entries  []string `json:"entries,omitempty"`
	Text     string   `json:"text,omitempty"`
	Line     int      `json:"line"`
}

// Findings lists the findings that the lines of the entry name.
func (e Event) Findings() []string {
	var ids []string
	for _, o := range e.Outcomes {
		for _, id := range o.Findings {
			if !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
	}
	return ids
}

// reopens tells whether the entry took the mark of an item away.
func (o Outcome) reopens() bool { return o.Word == reopenedWord || o.Word == alsoReopenedWord }

// archived marks a transcription. It repeats old marks and proves nothing.
func (e Event) archived() bool {
	return slices.ContainsFunc(e.Outcomes, func(o Outcome) bool { return o.Word == archivedWord })
}

var (
	recordedValue = regexp.MustCompile(`^([0-9]{4}-[0-9]{2}-[0-9]{2})(?: on (\S.*))?$`)
	outcomeValue  = regexp.MustCompile(`^([A-Z0-9][A-Z0-9., –]*?)(?: \(` + linkList("REV") + `\))?(?:: +(\S.*))?$`)
	entriesValue  = regexp.MustCompile(`^` + linkList("EV") + `(?: ([A-Z0-9][A-Z0-9., –]*?))?(?: \(` + linkList("REV") + `\))?(?:: +(\S.*))?$`)
	entryHeading  = regexp.MustCompile(`^### (EV-[0-9]{3,})$`)
)

func eventID(index int) string { return fmt.Sprintf("EV-%03d", index+1) }

type executionLayout struct {
	title, progress, computed, evidence string
	table, count                        string
}

func executionForm(pt bool) executionLayout {
	if pt {
		return executionLayout{"Execução", "## 1. Progresso", "<!-- O Faber calcula esta seção a partir do plano e da seção 2. -->", "## 2. Evidências", "| Marco | Feito | Em aberto |", "%d de %d"}
	}
	return executionLayout{"Execution", "## 1. Progress", "<!-- Faber computes this section from the plan and section 2. -->", "## 2. Evidence", "| Milestone | Done | Open |", "%d of %d"}
}

func baseline(plan, scope *Document) string {
	return fmt.Sprintf("<!-- faber:baseline\n     requirements.md %s\n     plan.md %s -->", scope.Digest, plan.Digest)
}

func (r Report) executionDraft(language string) ([]byte, error) {
	plan := r.Records[Plan]
	if !plan.Valid() {
		return nil, fmt.Errorf("check the plan with `faber plan check %s` before starting execution", r.ID)
	}
	for _, kind := range []string{Requirements, Plan} {
		if err := r.requireApproval(kind); err != nil {
			return nil, err
		}
	}
	return r.renderExecution(language), nil
}

// renderExecution writes a record without evidence. Every item is open.
func (r Report) renderExecution(language string) []byte {
	pt := lang.Template(language) == "pt-BR"
	plan, f := r.Records[Plan], executionForm(pt)
	head := Record{r.ID, Execution}.title(language, f.title) + "\n" + scopeLink + "\n" + planLink + "\n\n" + baseline(plan, r.Records[Requirements])
	return []byte(head + "\n\n" + newHistory(plan).progress(pt) + "\n" + f.evidence + "\n")
}

// inspectExecution replays the evidence over the plan and compares section 1 with
// the result.
func (d *Document) inspectExecution(lines []markdown.Line, plan, scope *Document) {
	if !plan.Valid() || !scope.Valid() {
		d.Problem(1, "plan", "Check the plan and requirements before checking execution")
		return
	}
	fields := d.header().fields
	if !d.Valid() {
		return
	}
	f := executionForm(d.portuguese())
	first := slices.IndexFunc(lines, func(l markdown.Line) bool { return l.Level == 2 })
	last := slices.IndexFunc(lines, func(l markdown.Line) bool { return l.Level == 2 && l.Raw == f.evidence })
	if first < 0 || last <= first || lines[first].Raw != f.progress {
		d.Problem(1, "header", "Expected the sections "+f.progress+" and "+f.evidence+", in this order")
		return
	}
	switch pins, want := strings.TrimSpace(newlines(d.source[fields[len(fields)-1].end:lines[first].Offset])), baseline(plan, scope); {
	case pins == want:
	case strings.Contains(pins, want):
		d.Problem(fields[len(fields)-1].line+1, "header", "Only the fields and the comment of Faber go above "+f.progress+". Write the rest in an entry")
		return
	default:
		d.Problem(1, "stale", "The plan or the requirements are not the ones that this execution started from. Read what changed before you go on")
		return
	}
	d.past = newHistory(plan)
	d.readEntries(lines[last+1:], lines[last])
	if !d.Valid() {
		return
	}
	d.computedAt, d.entriesAt = lines[first].Offset, lines[last].Offset
	d.checkComputed(lines[first].Number, d.past.progress(d.portuguese()), "the evidence", "faber execution record")
	d.past.locateItems(lines[first].Number, d.computedText())
}

func newlines(source []byte) string { return strings.ReplaceAll(string(source), "\r\n", "\n") }

func (d *Document) computedText() string { return newlines(d.source[d.computedAt:d.entriesAt]) }

var (
	cellEdge = regexp.MustCompile(`\s*\|\s*`)
	cellRule = regexp.MustCompile(`:?-{2,}:?`)
)

// plainLine drops what an editor changes when it formats a table.
func plainLine(line string) string {
	line = strings.TrimRight(line, " \t")
	if strings.HasPrefix(line, "|") {
		line = cellRule.ReplaceAllString(cellEdge.ReplaceAllString(line, "|"), "---")
	}
	return line
}

// computedLines are the lines of section 1 that say something.
func computedLines(section string) []string {
	var out []string
	for line := range strings.SplitSeq(section, "\n") {
		if line = plainLine(line); line != "" {
			out = append(out, line)
		}
	}
	return out
}

// checkComputed compares section 1 with the one that the log gives. The log
// decides, so a difference breaks nothing: the next entry writes section 1 again.
func (d *Document) checkComputed(line int, section, source, command string) {
	want := computedLines(section)
	for i, got := range strings.Split(d.computedText(), "\n") {
		if got = plainLine(got); got == "" {
			continue
		}
		if len(want) == 0 || got != want[0] {
			d.outdate(line+i, source, command)
			return
		}
		want = want[1:]
	}
	if len(want) > 0 {
		d.outdate(line, source, command)
	}
}

func (d *Document) outdate(line int, source, command string) {
	d.outdated = true
	d.Issues = append(d.Issues, markdown.Issue{Line: line, Code: "computed", Message: "Section 1 does not match " + source + ". The next `" + command + "` writes it again"})
	d.State = markdown.Partial
}

// Replays tells whether the log of an execution or a review can be read, also
// when section 1 says something else.
func (d *Document) Replays() bool { return d.Valid() || d.outdated }

// dropped lists the lines of section 1 that the log does not give.
func (d *Document) dropped(section string) []string {
	var out []string
	want := computedLines(section)
	for line := range strings.SplitSeq(d.computedText(), "\n") {
		if got := plainLine(line); got != "" && !slices.Contains(want, got) {
			out = append(out, strings.TrimSpace(line))
		}
	}
	return out
}

// locateItems finds the line of each checkbox in section 1.
func (h *history) locateItems(line int, section string) {
	for i, text := range strings.Split(section, "\n") {
		if m := progressItem.FindStringSubmatch(text); m != nil {
			h.lines[m[1]] = line + i
		}
	}
}

func (d *Document) readEntries(lines []markdown.Line, section markdown.Line) {
	if len(lines) > 0 && lines[0].Level != 3 || len(lines) == 0 && strings.TrimSpace(string(d.source[section.Offset+len(section.Raw):])) != "" {
		d.Problem(section.Number+1, "event", "Expected the entries of evidence under "+section.Raw)
		return
	}
	for len(lines) > 0 {
		n := 1
		for n < len(lines) && (lines[n].Level == 0 || lines[n].Level > 3) {
			n++
		}
		end := len(d.source)
		if n < len(lines) {
			end = lines[n].Offset
		}
		e, err := d.nextEvent(lines[:n], end)
		if err != nil {
			line := lines[0].Number
			if at, ok := errors.AsType[lineError](err); ok && at.line > 0 {
				line = at.line
			}
			d.Problem(line, "event", sentence(err.Error()))
			return
		}
		d.Evidence = append(d.Evidence, e)
		lines = lines[n:]
	}
}

// nextEvent reads the entry that follows the ones already read, and applies it.
func (d *Document) nextEvent(lines []markdown.Line, end int) (Event, error) {
	e, err := d.readEvent(lines, end)
	if err != nil {
		return e, err
	}
	if next := eventID(len(d.Evidence)); e.ID != next {
		return e, fmt.Errorf("expected %s here. Entries follow each other and none is removed", next)
	}
	return e, d.past.apply(e)
}

// lineError says at which line of the record an entry is wrong.
type lineError struct {
	line int
	error
}

func (e lineError) Unwrap() error { return e.error }

func sentence(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	return strings.ToUpper(string(r)) + s[size:]
}

// readEvent reads one entry: its ID, its title, its lines and its text.
func (d *Document) readEvent(lines []markdown.Line, end int) (Event, error) {
	id := entryHeading.FindStringSubmatch(lines[0].Raw)
	if id == nil || len(lines) < 3 {
		return Event{}, fmt.Errorf("expected ### %s, a bold title and the list that says what happened", eventID(len(d.Evidence)))
	}
	e := Event{ID: id[1], Line: lines[0].Number, Outcomes: []Outcome{}}
	title, bold := strings.CutPrefix(lines[1].Raw, "**")
	title, closed := strings.CutSuffix(title, "**")
	if lines[1].Level != 0 || !bold || !closed || lines[2].Number < lines[1].Number+2 {
		return e, fmt.Errorf("give %s a title in bold, on a line of its own", e.ID)
	}
	e.Title = title
	at := lines[1].Offset + len(lines[1].Raw)
	last := 0
	for _, l := range lines[2:] {
		if !l.List || last > 0 && l.Number != last+1 {
			break
		}
		m := fieldLine.FindStringSubmatch(l.Raw)
		if m == nil || l.ItemLines != 1 {
			return e, lineError{l.Number, fmt.Errorf("write each line of %s as - **Word** followed by what happened", e.ID)}
		}
		if err := e.readLine(m[1], strings.TrimSpace(m[2]), l.Number); err != nil {
			return e, lineError{l.Number, err}
		}
		last, at = l.Number, l.Offset+len(l.Raw)
	}
	e.Text = strings.TrimSpace(newlines(d.source[at:end]))
	return e, e.check()
}

func (e *Event) readLine(word, value string, line int) error {
	if (e.Date == "") != (word == recordedWord) {
		return fmt.Errorf("start %s with one line - **%s** YYYY-MM-DD", e.ID, recordedWord)
	}
	switch word {
	case recordedWord:
		m := recordedValue.FindStringSubmatch(value)
		if m == nil {
			return fmt.Errorf("start %s with one line - **%s** YYYY-MM-DD", e.ID, recordedWord)
		}
		e.Date, e.Revision = m[1], m[2]
		return nil
	case repairsWord:
		ids, err := readLinks(value, Execution)
		if err != nil || e.Repairs != nil {
			return fmt.Errorf("link the entries that %s repairs once, as [EV-001](#ev-001)", e.ID)
		}
		e.Repairs = ids
		return nil
	}
	return e.readOutcome(word, value, line)
}

func (e *Event) readOutcome(word, value string, line int) error {
	o := Outcome{Word: word, Line: line}
	var ids, refs string
	switch {
	case !slices.Contains(entryWords, word):
		return fmt.Errorf("unknown word %s in %s. Expected %s", word, e.ID, strings.Join(entryWords, ", "))
	case word == liftedWord || word == correctsWord:
		m := entriesValue.FindStringSubmatch(value)
		if m == nil {
			return fmt.Errorf("write %s in %s as - **%s** [EV-001](#ev-001)%s: why", word, e.ID, word, map[bool]string{true: " M01.VAL01"}[word == liftedWord])
		}
		entries, err := readLinks(m[1], Execution)
		if err != nil {
			return err
		}
		o.Entries, ids, refs, o.Text = entries, m[2], m[3], m[4]
	default:
		m := outcomeValue.FindStringSubmatch(value)
		if m == nil {
			return fmt.Errorf("write %s in %s as - **%s** M01.VAL01: what happened", word, e.ID, word)
		}
		ids, refs, o.Text = m[1], m[2], m[3]
	}
	var err error
	if o.IDs, err = expandIDs(ids); err == nil && refs != "" {
		o.Findings, err = readLinks(refs, Execution)
	}
	if err != nil {
		return fmt.Errorf("%s in %s: %w", word, e.ID, err)
	}
	e.Outcomes = append(e.Outcomes, o)
	return nil
}

// check covers what the text of an entry has to be, whoever wrote it.
func (e Event) check() error {
	switch {
	case e.Date == "":
		return fmt.Errorf("start %s with one line - **%s** YYYY-MM-DD", e.ID, recordedWord)
	case !markdown.OneParagraph(e.Title) || strings.Contains(e.Title, "**"):
		return fmt.Errorf("give %s a visible title on one line, without bold, links to files or HTML", e.ID)
	case utf8.RuneCountInString(e.Title) > titleLimit:
		return fmt.Errorf("the title of %s has %d characters. Use up to %d and put the rest in the text", e.ID, utf8.RuneCountInString(e.Title), titleLimit)
	case e.Revision != "" && !markdown.OneParagraph(e.Revision):
		return fmt.Errorf("name the revision of %s in visible text on one line", e.ID)
	case len(e.Outcomes) == 0:
		return fmt.Errorf("say what happened to at least one item in %s", e.ID)
	case e.Text != "" && !markdown.Passage(e.Text):
		return fmt.Errorf("open the text of %s with a sentence, and use paragraphs, lists, tables and code only: no headings, images, checkboxes or HTML, and no code left open", e.ID)
	}
	if _, err := time.Parse(time.DateOnly, e.Date); err != nil {
		return fmt.Errorf("the date of %s is not valid", e.ID)
	}
	for _, o := range e.Outcomes {
		if err := o.check(e); err != nil {
			return lineError{o.Line, err}
		}
	}
	return nil
}

func (o Outcome) check(e Event) error {
	lifts, corrects := o.Word == liftedWord, o.Word == correctsWord
	own := lifts || o.Word == limitWord
	switch {
	case (len(o.IDs) == 0) != corrects || (len(o.Entries) > 0) != (lifts || corrects) || lifts && len(o.Entries) != 1:
		return fmt.Errorf("%s in %s names the wrong subjects", o.Word, e.ID)
	case o.Text != "" && !markdown.OneParagraph(o.Text):
		return fmt.Errorf("%s in %s: write the text on one line, without HTML, images or a comment", o.Word, e.ID)
	case o.Text == "" && own:
		return fmt.Errorf("%s in %s: say it in the text of the same line", o.Word, e.ID)
	case o.Text == "" && e.Text == "" && o.Word != doneWord && o.Word != alsoReopenedWord:
		return fmt.Errorf("%s in %s: say what was seen, in the text of the line or of the entry", o.Word, e.ID)
	}
	return nil
}

// markdown writes the entry the way readEvent reads it.
func (e Event) markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "### %s\n\n**%s**\n\n- **%s** %s", e.ID, e.Title, recordedWord, e.Date)
	if e.Revision != "" {
		b.WriteString(" on " + e.Revision)
	}
	b.WriteString("\n")
	if len(e.Repairs) > 0 {
		fmt.Fprintf(&b, "- **%s** %s\n", repairsWord, idLinks(e.Repairs, Execution))
	}
	for _, o := range e.Outcomes {
		b.WriteString("- **" + o.Word + "**")
		if len(o.Entries) > 0 {
			b.WriteString(" " + idLinks(o.Entries, Execution))
		}
		if len(o.IDs) > 0 {
			b.WriteString(" " + compactIDs(o.IDs))
		}
		if len(o.Findings) > 0 {
			b.WriteString(" (" + idLinks(o.Findings, Execution) + ")")
		}
		if o.Text != "" {
			b.WriteString(": " + o.Text)
		}
		b.WriteString("\n")
	}
	if e.Text != "" {
		b.WriteString("\n" + e.Text + "\n")
	}
	return b.String()
}

// splitID separates the number that ends an ID.
func splitID(id string) (prefix string, number int) {
	prefix = strings.TrimRight(id, "0123456789")
	number, _ = strconv.Atoi(id[len(prefix):])
	return prefix, number
}

// compactIDs shortens three or more consecutive IDs to the first and the last
// one, as in M01.VAL03–VAL06.
func compactIDs(ids []string) string {
	var parts []string
	for i := 0; i < len(ids); {
		j := i
		prefix, number := splitID(ids[i])
		for j+1 < len(ids) {
			p, n := splitID(ids[j+1])
			if p != prefix || n != number+j+1-i || len(ids[j+1]) != len(ids[i]) {
				break
			}
			j++
		}
		if j-i < 2 {
			parts = append(parts, ids[i])
			i++
			continue
		}
		parts = append(parts, ids[i]+"–"+ids[j][strings.LastIndex(ids[j], ".")+1:])
		i = j + 1
	}
	return strings.Join(parts, ", ")
}

// rangeLimit bounds what one range of a hand-edited file can stand for.
const rangeLimit = 1000

func expandIDs(value string) ([]string, error) {
	if value == "" {
		return nil, nil
	}
	var ids []string
	for part := range strings.SplitSeq(value, ", ") {
		first, short, isRange := strings.Cut(part, "–")
		if !isRange {
			ids = append(ids, part)
			continue
		}
		prefix, from := splitID(first)
		last, to := splitID(prefix[:strings.LastIndex(prefix, ".")+1] + short)
		if last != prefix || to <= from || to-from >= rangeLimit {
			return nil, fmt.Errorf("write a range of IDs from the first to the last one, as in M01.VAL03–VAL06")
		}
		for n := from; n <= to; n++ {
			ids = append(ids, fmt.Sprintf("%s%0*d", prefix, len(first)-len(prefix), n))
		}
	}
	return ids, nil
}
