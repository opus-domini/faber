package spec

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/opus-domini/faber/internal/markdown"
)

// Words that open the lines of an evaluation. They stay the same in every
// language, like the labels under the title.
const (
	verdictWord  = "Verdict"
	reviewedWord = "Reviewed"
	severityWord = "Severity"
	whereWord    = "Where"
	fixWord      = "Fix"
	carriedWord  = "Carried"
	missingWord  = "Missing"
	deferredWord = "Deferred"
	resolvedWord = "Resolved"
	partialWord  = "Partial"
	openWord     = "Open"
)

// Verdicts of an evaluation. A round that nobody finished has none, and only a
// conversion writes unrecorded for it.
const (
	approved         = "approved"
	changesRequested = "changes requested"
	blocked          = "blocked"
)

// Severities of a finding, from what holds a verdict back to what does not.
const (
	blocker    = "blocker"
	major      = "major"
	minor      = "minor"
	suggestion = "suggestion"
)

var (
	verdictWords = []string{approved, changesRequested, blocked, unrecorded}
	// resultWords and decisionWords give the order in which Faber writes the
	// lines: first what a reader has to know.
	resultWords   = []string{failedWord, missingWord, deferredWord, passedWord, carriedWord}
	decisionWords = []string{resolvedWord, partialWord, openWord}
	severities    = []string{blocker, major, minor, suggestion}
)

// Evaluation is one round of a review: what the reviewer read, what they
// concluded and how they checked it. It never grants permission.
type Evaluation struct {
	ID      string `json:"id"`
	Line    int    `json:"line"`
	Title   string `json:"title"`
	Verdict string `json:"verdict"`
	Date    string `json:"date"`
	// Revision, Content and After say what the reviewer read: the commit, the
	// digest of the project outside specs/ and the last entry of evidence.
	Revision string   `json:"revision,omitempty"`
	Content  string   `json:"content,omitempty"`
	After    string   `json:"after,omitempty"`
	Limits   []string `json:"limits,omitempty"`
	Text     string   `json:"text,omitempty"`
	// Open lists the findings that stay open after this evaluation.
	Open      []string   `json:"open_findings"`
	Decisions []Decision `json:"decisions,omitempty"`
	Results   []Result   `json:"results,omitempty"`
	Checks    string     `json:"checks,omitempty"`

	Raised             []Finding `json:"-"`
	Opening, Procedure Section   `json:"-"`
}

// ReviewRound is an evaluation without its text.
type ReviewRound struct {
	ID       string   `json:"id"`
	Line     int      `json:"line"`
	Title    string   `json:"title"`
	Verdict  string   `json:"verdict"`
	Date     string   `json:"date"`
	Revision string   `json:"revision,omitempty"`
	Limits   []string `json:"limits,omitempty"`
	Open     []string `json:"open_findings"`
}

// Header leaves out of an evaluation what only its reader needs.
func (e Evaluation) Header() ReviewRound {
	return ReviewRound{ID: e.ID, Line: e.Line, Title: e.Title, Verdict: e.Verdict, Date: e.Date, Revision: e.Revision, Limits: e.Limits, Open: e.Open}
}

// Result is what an evaluation concluded about some criteria. From names the
// evaluation that checked them, when this one only carried its result.
type Result struct {
	Word     string   `json:"word"`
	IDs      []string `json:"ids"`
	Findings []string `json:"findings,omitempty"`
	From     string   `json:"from,omitempty"`
	Text     string   `json:"text"`
	Line     int      `json:"line"`
	Sources  []string `json:"sources,omitempty"`
}

// Decision is what an evaluation decided about findings raised earlier.
type Decision struct {
	Word    string   `json:"word"`
	IDs     []string `json:"ids"`
	Text    string   `json:"text"`
	Line    int      `json:"line"`
	Sources []string `json:"sources,omitempty"`
}

// Finding is a problem that a reviewer raised. Word says where it stands now
// and Evaluation which one said so. End is exclusive, or zero at the end of the file.
type Finding struct {
	ID         string  `json:"id"`
	Line       int     `json:"line"`
	End        int     `json:"end"`
	Title      string  `json:"title"`
	Severity   string  `json:"severity"`
	Where      string  `json:"where,omitempty"`
	Text       string  `json:"text,omitempty"`
	Fix        string  `json:"fix,omitempty"`
	Raised     string  `json:"raised"`
	Word       string  `json:"word"`
	Evaluation string  `json:"evaluation"`
	Body       Section `json:"-"`
}

var (
	evaluationHeading = regexp.MustCompile(`^### (EVAL-[0-9]{3,})$`)
	findingHeading    = regexp.MustCompile(`^##### (REV-[0-9]{3,})$`)
	reviewedValue     = regexp.MustCompile(`^([0-9]{4}-[0-9]{2}-[0-9]{2}|` + unrecorded + `)(?: on (\S.*))?$`)
	reviewedNote      = regexp.MustCompile(`^<!-- faber:reviewed(?: content (sha256:[0-9a-f]{64}))?(?: after (EV-[0-9]{3,}))? -->$`)
	decisionValue     = regexp.MustCompile(`^` + linkList("REV") + `: +(\S.*)$`)
	resultValue       = regexp.MustCompile(`^(AC-[0-9]{2,}[AC0-9–, -]*?)(?: \(` + linkList("REV") + `\))?(?: from ` + linkList("EVAL") + `)?: +(\S.*)$`)
)

// validReading tells whether a text gives a day, or says that nobody recorded it,
// and what was read on it.
func validReading(value string) bool {
	m := reviewedValue.FindStringSubmatch(value)
	if m == nil || m[2] != "" && !markdown.OneParagraph(m[2]) {
		return false
	}
	_, err := time.Parse(time.DateOnly, m[1])
	return err == nil || m[1] == unrecorded
}

func evaluationID(index int) string { return fmt.Sprintf("EVAL-%03d", index+1) }

type reviewLayout struct {
	title, verdict, computed, findings, criteria, history, evaluations, checks string
	table, none, noLimit, noFindings, noCriteria, resolved, partial            string
}

func reviewForm(pt bool) reviewLayout {
	if pt {
		return reviewLayout{
			title: "Revisão", verdict: "## 1. Veredito", computed: "<!-- O Faber calcula esta seção a partir da seção 2. -->", findings: "Achados", criteria: "Critérios", history: "Histórico",
			evaluations: "## 2. Avaliações", checks: "Verificação", table: "| Avaliação | Revisado | Veredito | Em aberto |",
			none: "Nenhuma avaliação ainda.", noLimit: "nenhum declarado", noFindings: "Nenhum achado.", noCriteria: "Nenhum critério avaliado.", resolved: "resolvido em ", partial: "resolvido em parte em ",
		}
	}
	return reviewLayout{
		title: "Review", verdict: "## 1. Verdict", computed: "<!-- Faber computes this section from section 2. -->", findings: "Findings", criteria: "Criteria", history: "History",
		evaluations: "## 2. Evaluations", checks: "Checks", table: "| Evaluation | Reviewed | Verdict | Open |",
		none: "No evaluation yet.", noLimit: "none stated", noFindings: "No findings.", noCriteria: "No criterion has a result.", resolved: "resolved in ", partial: "resolved in part in ",
	}
}

// reviewDraft writes a review without an evaluation. It names every record that
// the reviewer has to read.
func (r Report) reviewDraft(language string, pt bool) []byte {
	f := reviewForm(pt)
	head := Record{r.ID, Review}.title(language, f.title) + "\n" + scopeLink + "\n"
	if r.Records[Plan].State != markdown.Absent {
		head += planLink + "\n"
	}
	if r.Records[Execution].State != markdown.Absent {
		head += proofLink + "\n"
	}
	return []byte(head + "\n" + newVerdicts(nil).section(pt) + "\n" + f.evaluations + "\n")
}

// inspectReview reads every evaluation, replays them and compares section 1 with
// the result. A review that breaks its format concludes nothing.
func (d *Document) inspectReview(lines []markdown.Line, scope, execution *Document) {
	defer func() {
		if d.State == markdown.Invalid {
			d.Evaluations, d.Findings = nil, nil
		}
	}()
	if !scope.Valid() {
		d.Problem(1, "requirements", "Check the requirements before reviewing")
		return
	}
	f := reviewForm(d.portuguese())
	first := slices.IndexFunc(lines, func(l markdown.Line) bool { return l.Level == 2 })
	last := slices.IndexFunc(lines, func(l markdown.Line) bool { return l.Level == 2 && l.Raw == f.evaluations })
	if first < 0 || last <= first || lines[first].Raw != f.verdict {
		d.Problem(1, "header", "Expected the sections "+f.verdict+" and "+f.evaluations+", in this order")
		return
	}
	d.readEvaluations(lines[last+1:], lines[last], execution)
	d.judged = newVerdicts(scope.Criteria)
	for i := range d.Evaluations {
		if !d.Valid() {
			return
		}
		if line, err := d.judged.apply(&d.Evaluations[i]); err != nil {
			d.Problem(line, "evaluation", sentence(err.Error()))
		}
	}
	d.Findings = d.judged.stand(d.Findings)
	d.computedAt, d.entriesAt = lines[first].Offset, lines[last].Offset
	if !d.Valid() {
		return
	}
	d.checkComputed(lines[first].Number, d.judged.section(d.portuguese()), "the evaluations", "faber review record")
	if len(d.Evaluations) == 0 {
		d.Incomplete(lines[last].Number, "the first evaluation, with `faber review record`")
	}
}

func (d *Document) readEvaluations(lines []markdown.Line, section markdown.Line, execution *Document) {
	if len(lines) > 0 && lines[0].Level != 3 || len(lines) == 0 && strings.TrimSpace(string(d.source[section.Offset+len(section.Raw):])) != "" {
		d.Problem(section.Number+1, "evaluation", "Expected the evaluations under "+section.Raw)
		return
	}
	for len(lines) > 0 {
		n := groupEnd(lines, 3)
		if !evaluationHeading.MatchString(lines[0].Raw) {
			d.Problem(lines[0].Number, "evaluation", "Expected ### "+evaluationID(len(d.Evaluations))+" here, got "+lines[0].Raw+". The parts of an evaluation are ####, and its findings #####")
			return
		}
		e := d.readEvaluation(lines[:n], d.offsetAt(lines, n))
		if want := evaluationID(len(d.Evaluations)); e.ID != want {
			d.Problem(lines[0].Number, "evaluation", "Expected ### "+want+" here. Evaluations follow each other and none is removed")
		}
		d.checkProofs(&e, lines[:n], execution)
		d.Evaluations = append(d.Evaluations, e)
		lines = lines[n:]
	}
}

// groupEnd counts the lines of the first heading and of all that belongs to it.
func groupEnd(lines []markdown.Line, level int) int {
	n := 1
	for n < len(lines) && (lines[n].Level == 0 || lines[n].Level > level) {
		n++
	}
	return n
}

// offsetAt is where line n starts, or the end of the file.
func (d *Document) offsetAt(lines []markdown.Line, n int) int {
	if n < len(lines) {
		return lines[n].Offset
	}
	return len(d.source)
}

// passage returns the text between two offsets and the lines that it takes.
func (d *Document) passage(from, to int) (string, Section) {
	text := d.source[from:to]
	trimmed := bytes.TrimSpace(text)
	if len(trimmed) == 0 {
		return "", Section{}
	}
	start := 1 + bytes.Count(d.source[:from+bytes.Index(text, trimmed)], []byte("\n"))
	return newlines(trimmed), Section{Start: start, End: start + bytes.Count(trimmed, []byte("\n")) + 1}
}

// readFieldLines reads the list right under a title and returns the offset where it ends.
func readFieldLines(lines []markdown.Line, at int) (fields []field, end int) {
	for _, l := range lines {
		m := fieldLine.FindStringSubmatch(l.Raw)
		if m == nil || !l.List || len(fields) > 0 && l.Number != fields[len(fields)-1].line+1 {
			break
		}
		at = l.Offset + len(l.Raw)
		if l.ItemLines != 1 {
			// The rest of the item is not a value on one line.
			m[2] = ""
		}
		fields = append(fields, field{label: m[1], value: strings.TrimSpace(m[2]), line: l.Number, end: at})
	}
	return fields, at
}

func boldTitle(lines []markdown.Line) (string, bool) {
	if len(lines) < 3 || lines[1].Level != 0 || lines[2].Number < lines[1].Number+2 {
		return "", false
	}
	title, bold := strings.CutPrefix(lines[1].Raw, "**")
	title, closed := strings.CutSuffix(title, "**")
	return title, bold && closed && markdown.OneParagraph(title) && !strings.Contains(title, "**")
}

// readEvaluation reads one evaluation and reports what is wrong at its line. It
// goes on after a problem, because execution.md names findings of the whole file.
func (d *Document) readEvaluation(lines []markdown.Line, end int) Evaluation {
	head := lines[0]
	e := Evaluation{ID: strings.TrimPrefix(head.Raw, "### "), Line: head.Number, Open: []string{}}
	problem := func(line int, format string, args ...any) {
		d.Problem(line, "evaluation", fmt.Sprintf(format, args...))
	}
	title, ok := boldTitle(lines)
	if !ok || utf8.RuneCountInString(title) > titleLimit {
		problem(head.Number, "Give %s a visible title in bold, on a line of its own and with up to %d characters", e.ID, titleLimit)
	}
	e.Title = title
	body := lines[min(2, len(lines)):]
	fields, at := readFieldLines(body, head.Offset+len(head.Raw))
	body = body[len(fields):]
	for i, f := range fields {
		if message := e.readField(i, f); message != "" {
			problem(f.line, "%s", message)
		}
	}
	if e.Verdict == "" || e.Date == "" {
		problem(head.Number, "Open %s with - **Verdict** and - **Reviewed** YYYY-MM-DD, and then each - **Limit**", e.ID)
	}
	next := slices.IndexFunc(body, func(l markdown.Line) bool { return l.Level > 0 })
	if next < 0 {
		next = len(body)
	}
	opening := d.offsetAt(body, next)
	if next == len(body) {
		opening = end
	}
	e.Text, e.Opening = d.passage(at, opening)
	d.readNote(&e)
	if e.Text != "" && !markdown.Passage(e.Text) {
		problem(e.Opening.Start, "Open the text of %s with a sentence, and use paragraphs, lists, tables and code only: no headings, images, checkboxes or HTML", e.ID)
	}
	d.readParts(&e, body[next:], end)
	return e
}

func (e *Evaluation) readField(index int, f field) string {
	switch {
	case index == 0 && f.label == verdictWord:
		if !slices.Contains(verdictWords, f.value) {
			return "Expected - **Verdict** approved, changes requested or blocked"
		}
		e.Verdict = f.value
	case index == 1 && f.label == reviewedWord:
		if !validReading(f.value) {
			return "Expected - **Reviewed** YYYY-MM-DD on the revision, with a valid date"
		}
		m := reviewedValue.FindStringSubmatch(f.value)
		e.Date, e.Revision = m[1], m[2]
	case index > 1 && f.label == limitWord:
		if !markdown.OneParagraph(f.value) {
			return "Write the limit on one line of visible text, without HTML or images"
		}
		e.Limits = append(e.Limits, f.value)
	default:
		return "Open " + e.ID + " with - **Verdict** and - **Reviewed** YYYY-MM-DD, and then each - **Limit**"
	}
	return ""
}

// readNote takes the comment that says what the reviewer read off the opening.
func (d *Document) readNote(e *Evaluation) {
	first, rest, _ := strings.Cut(e.Text, "\n")
	if !strings.HasPrefix(first, "<!-- faber:reviewed") {
		return
	}
	m := reviewedNote.FindStringSubmatch(first)
	if m == nil || m[1]+m[2] == "" {
		d.Problem(e.Opening.Start, "evaluation", "Only `faber review record` writes the comment about what "+e.ID+" covers")
		return
	}
	e.Content, e.After = m[1], m[2]
	text := strings.TrimLeft(rest, "\n")
	e.Opening.Start += 1 + strings.Count(rest[:len(rest)-len(text)], "\n")
	e.Text = text
	if text == "" {
		e.Opening = Section{}
	}
}

// readParts reads the findings, the criteria and the checks, in this order.
func (d *Document) readParts(e *Evaluation, lines []markdown.Line, end int) {
	f := reviewForm(d.portuguese())
	names := []string{f.findings, f.criteria, f.checks}
	next := 0
	var missing []string
	for i, name := range names {
		if len(lines) == 0 || lines[0].Raw != "#### "+name {
			if i > 0 && e.Verdict != unrecorded {
				missing = append(missing, "#### "+name)
			}
			continue
		}
		next = groupEnd(lines, 4)
		to := d.offsetAt(lines, next)
		if next == len(lines) {
			to = end
		}
		switch i {
		case 0:
			d.readFindings(e, lines[1:next], to)
		case 1:
			d.readResults(e, lines[1:next])
		case 2:
			e.Checks, e.Procedure = d.passage(lines[0].Offset+len(lines[0].Raw), to)
			if !markdown.Passage(e.Checks) {
				d.Problem(lines[0].Number, "evaluation", "Say how "+e.ID+" was checked. Open with a sentence, and use paragraphs, lists, tables and code only: no headings, images, checkboxes or HTML")
			}
		}
		lines = lines[next:]
	}
	if len(missing) > 0 {
		d.Problem(e.Line, "evaluation", e.ID+" needs "+strings.Join(missing, " and "))
	}
	if len(lines) > 0 {
		d.Problem(lines[0].Number, "evaluation", "Expected only #### "+strings.Join(names, ", #### ")+" in "+e.ID+", in this order")
	}
}

// listLine reads one line of a list as a word and what follows it.
func (d *Document) listLine(e *Evaluation, l markdown.Line, words []string) (word, value string, ok bool) {
	m := fieldLine.FindStringSubmatch(l.Raw)
	if !l.List || m == nil || l.ItemLines != 1 || !slices.Contains(words, m[1]) {
		d.Problem(l.Number, "evaluation", "Write each line of "+e.ID+" here as - **Word**, with one of "+strings.Join(words, ", "))
		return "", "", false
	}
	return m[1], strings.TrimSpace(m[2]), true
}

func (d *Document) readFindings(e *Evaluation, lines []markdown.Line, end int) {
	for len(lines) > 0 && lines[0].Level == 0 {
		l := lines[0]
		lines = lines[1:]
		word, value, ok := d.listLine(e, l, decisionWords)
		if !ok {
			continue
		}
		m := decisionValue.FindStringSubmatch(value)
		if m == nil || !markdown.OneParagraph(m[2]) {
			d.Problem(l.Number, "resolution", "Write - **"+word+"** [REV-001](#rev-001): what was checked, on one line")
			continue
		}
		ids, err := readLinks(m[1], Review)
		if err != nil {
			d.Problem(l.Number, "resolution", sentence(err.Error()))
			continue
		}
		e.Decisions = append(e.Decisions, Decision{Word: word, IDs: ids, Text: m[2], Line: l.Number})
	}
	for len(lines) > 0 {
		n := groupEnd(lines, 5)
		to := d.offsetAt(lines, n)
		if n == len(lines) {
			to = end
		}
		d.readFinding(e, lines[:n], to)
		lines = lines[n:]
	}
}

func (d *Document) readFinding(e *Evaluation, lines []markdown.Line, end int) {
	head := lines[0]
	m := findingHeading.FindStringSubmatch(head.Raw)
	title, ok := boldTitle(lines)
	if ok && m != nil {
		d.checkFirstLine(head.Number, m[1], title, false)
	}
	if m == nil || !ok {
		d.Problem(head.Number, "finding", "Use ##### REV-001, a visible title in bold on a line of its own, and - **Severity**")
		if m == nil {
			return
		}
	}
	f := Finding{ID: m[1], Line: head.Number, Title: title, Raised: e.ID, Word: openWord, Evaluation: e.ID}
	d.claimID(f.ID, f.Line)
	d.raised = append(d.raised, f.ID)
	body := lines[min(2, len(lines)):]
	fields, at := readFieldLines(body, head.Offset+len(head.Raw))
	d.readFindingFields(&f, fields)
	to := d.readFix(&f, body[len(fields):], end)
	f.Text, f.Body = d.passage(at, to)
	if f.Text == "" {
		d.Problem(head.Number, "finding", "Say what is wrong in "+f.ID+" under its fields")
	} else if !markdown.Passage(f.Text) {
		d.Problem(f.Body.Start, "finding", "Open the text of "+f.ID+" with a sentence, and use paragraphs, lists, tables and code only: no headings, images, checkboxes or HTML")
	}
	if end < len(d.source) {
		f.End = 1 + bytes.Count(d.source[:end], []byte("\n"))
	}
	e.Raised = append(e.Raised, f)
	d.Findings = append(d.Findings, f)
}

// readFindingFields reads what opens a finding: its severity and, if the reviewer
// gave one, where it is.
func (d *Document) readFindingFields(f *Finding, fields []field) {
	for i, value := range fields {
		switch {
		case i == 0 && value.label == severityWord && slices.Contains(severities, value.value):
			f.Severity = value.value
		case i == 1 && value.label == whereWord && markdown.OneParagraph(value.value):
			f.Where = value.value
		default:
			d.Problem(value.line, "finding", "Open "+f.ID+" with - **Severity** "+strings.Join(severities, ", ")+", and then - **Where** on one line")
		}
	}
	if len(fields) == 0 {
		d.Problem(f.Line, "finding", "Give "+f.ID+" a - **Severity**")
	}
}

// readFix reads the line that closes a finding, and says where the text ends.
func (d *Document) readFix(f *Finding, body []markdown.Line, end int) int {
	prefix := "- **" + fixWord + "** "
	last := slices.IndexFunc(body, func(l markdown.Line) bool { return l.List && strings.HasPrefix(l.Raw, prefix) })
	if last < 0 {
		return end
	}
	l := body[last]
	f.Fix = strings.TrimPrefix(l.Raw, prefix)
	if last != len(body)-1 || l.ItemLines != 1 || !markdown.OneParagraph(f.Fix) {
		d.Problem(l.Number, "finding", "Close "+f.ID+" with - **Fix** on one line")
	}
	return l.Offset
}

func (d *Document) readResults(e *Evaluation, lines []markdown.Line) {
	for _, l := range lines {
		word, value, ok := d.listLine(e, l, resultWords)
		if !ok {
			continue
		}
		r := Result{Word: word, Line: l.Number}
		m := resultValue.FindStringSubmatch(value)
		judged := word == failedWord || word == missingWord
		if m == nil || !markdown.OneParagraph(m[4]) || (m[3] != "") != (word == carriedWord) || m[2] != "" && !judged {
			d.Problem(l.Number, "trace", "Write - **"+word+"** AC-01"+map[string]string{carriedWord: " from [EVAL-001](#eval-001)", failedWord: " ([REV-001](#rev-001))", missingWord: " ([REV-001](#rev-001))"}[word]+": what was seen, on one line")
			continue
		}
		var err error
		if r.IDs, err = expandIDs(m[1]); err == nil && m[2] != "" {
			r.Findings, err = readLinks(m[2], Review)
		}
		if err == nil && m[3] != "" {
			var from []string
			if from, err = readLinks(m[3], Review); err == nil {
				r.From = from[0]
			}
		}
		if err != nil {
			d.Problem(l.Number, "trace", sentence(err.Error()))
			continue
		}
		r.Text = m[4]
		e.Results = append(e.Results, r)
	}
}

// explains tells whether a text says more than which record it cites.
func explains(l markdown.Line) bool {
	_, text, _ := strings.Cut(l.Prose, ":")
	return strings.IndexFunc(text, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }) >= 0
}

// markdown writes the evaluation the way readEvaluation reads it.
func (e Evaluation) markdown(pt bool) string {
	f := reviewForm(pt)
	var b strings.Builder
	fmt.Fprintf(&b, "### %s\n\n**%s**\n\n- **%s** %s\n- **%s** %s\n", e.ID, e.Title, verdictWord, e.Verdict, reviewedWord, e.reviewed())
	for _, limit := range e.Limits {
		fmt.Fprintf(&b, "- **%s** %s\n", limitWord, limit)
	}
	if e.Content != "" || e.After != "" {
		b.WriteString("\n<!-- faber:reviewed")
		if e.Content != "" {
			b.WriteString(" content " + e.Content)
		}
		if e.After != "" {
			b.WriteString(" after " + e.After)
		}
		b.WriteString(" -->\n")
	}
	if e.Text != "" {
		b.WriteString("\n" + e.Text + "\n")
	}
	if len(e.Decisions)+len(e.Raised) > 0 {
		b.WriteString("\n#### " + f.findings + "\n")
	}
	for i, d := range e.Decisions {
		if i == 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "- **%s** %s: %s\n", d.Word, idLinks(d.IDs, Review), d.Text)
	}
	for _, r := range e.Raised {
		b.WriteString("\n" + r.markdown())
	}
	b.WriteString("\n#### " + f.criteria + "\n\n")
	for _, r := range e.Results {
		b.WriteString(r.markdown() + "\n")
	}
	b.WriteString("\n#### " + f.checks + "\n\n" + e.Checks + "\n")
	return b.String()
}

func (e Evaluation) reviewed() string {
	if e.Revision == "" {
		return e.Date
	}
	return e.Date + " on " + e.Revision
}

func (f Finding) markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "##### %s\n\n**%s**\n\n- **%s** %s\n", f.ID, f.Title, severityWord, f.Severity)
	if f.Where != "" {
		fmt.Fprintf(&b, "- **%s** %s\n", whereWord, f.Where)
	}
	b.WriteString("\n" + f.Text + "\n")
	if f.Fix != "" {
		fmt.Fprintf(&b, "\n- **%s** %s\n", fixWord, f.Fix)
	}
	return b.String()
}

func (r Result) markdown() string {
	line := "- **" + r.Word + "** " + compactIDs(r.IDs)
	if len(r.Findings) > 0 {
		line += " (" + idLinks(r.Findings, Review) + ")"
	}
	if r.From != "" {
		line += " from " + idLink(r.From, Review)
	}
	return line + ": " + r.Text
}
