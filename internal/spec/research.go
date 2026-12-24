package spec

import (
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/opus-domini/faber/internal/markdown"
)

// Words that say what to do with something that a research found. They stay the
// same in every language, like the words of an evaluation.
const (
	adoptWord  = "Adopt"
	keepWord   = "Keep"
	deferWord  = "Defer"
	rejectWord = "Reject"
)

const (
	examinedLabel      = "Examined"
	recommendationKind = "REC"
	referenceKind      = "REF"
)

var (
	// recommendationWords gives the order in which a refusal names them. The
	// first three ask the requirements or the plan for an answer.
	recommendationWords = []string{fixWord, adoptWord, openWord, keepWord, deferWord, rejectWord}
	recommendationText  = regexp.MustCompile(`^\*\*([^*]+)\*\* —(?: +(.*))?$`)
	answeringID         = regexp.MustCompile(`^(?:(?:G|NG|N?FR|AC|IMP|RISK|Q|DEC|AMD)-[0-9]{2,}|M[0-9]{2,}(?:\.(?:TASK|VAL|CLOSE)[0-9]{2,})?|FINAL[0-9]{2,})$`)
	// limitSlip matches the word of a limit in another form, such as Limits.
	limitSlip = regexp.MustCompile(`^(?i:limit)`)
)

// Answer is what a research concludes about its question. Date and Revision say
// which state of the project the author examined.
type Answer struct {
	Question string   `json:"question"`
	Line     int      `json:"line"`
	Date     string   `json:"date"`
	Revision string   `json:"revision,omitempty"`
	Limits   []string `json:"limits,omitempty"`
	Text     Section  `json:"-"`
}

// Recommendation is one thing that a research found and what to do with it.
// AnsweredBy names the items of the requirements and the plan that cite it.
type Recommendation struct {
	ID         string   `json:"id"`
	Word       string   `json:"word"`
	Title      string   `json:"title"`
	Line       int      `json:"line"`
	Sources    []string `json:"sources"`
	AnsweredBy []string `json:"answered_by"`
}

// Source is something that a research read, ran or measured.
type Source struct {
	ID   string `json:"id"`
	Line int    `json:"line"`
	Text string `json:"text"`
}

// asks tells whether the requirements or the plan should say something about it.
func (rec Recommendation) asks() bool { return slices.Contains(recommendationWords[:3], rec.Word) }

// The three sections that every research has. Evidence can follow them.
const (
	researchAnswer = iota + 1
	researchRecommendations
	researchSources
	researchEvidence
)

func (d *Document) inspectResearch(lines []markdown.Line) {
	sections := bySection(lines)
	count := researchSources
	if slices.ContainsFunc(sections, func(s []markdown.Line) bool { return strings.HasPrefix(s[0].Raw, "## 4. ") }) {
		count = researchEvidence
	}
	d.CheckSections(lines, count)
	if len(sections) > 0 {
		end := len(d.source)
		if len(sections) > 1 {
			end = sections[1][0].Offset
		}
		d.readAnswer(sections[0], end)
	}
	d.checkResearchItems(sections)
	d.declarations(researchParts(lines), map[string]int{recommendationKind: researchRecommendations, referenceKind: researchSources})
	for _, rec := range d.Recommendations {
		for _, id := range rec.Sources {
			if !d.hasSource(id) {
				d.Problem(rec.Line, "reference", "Section 3 has no "+id)
			}
		}
	}
}

// checkResearchItems wants an ID on every item of the two sections that later
// records cite. An item that hides under another one would drop out in silence.
func (d *Document) checkResearchItems(sections [][]markdown.Line) {
	for i, example := range map[int]string{researchRecommendations: "REC-01: **" + fixWord + "** — title", researchSources: "REF-01: source"} {
		if len(sections) < i {
			continue
		}
		for _, l := range sections[i-1] {
			declared := declarationStart.MatchString(l.Raw)
			switch {
			case l.Nested && !l.Continued && declared:
				d.Problem(l.Number, "item", "Write an item with an ID at the start of the line, without indentation")
			case l.ItemLines > 0 && !l.Nested && !declared:
				d.Problem(l.Number, "item", "Give each item of this section an ID, as - "+example)
			}
		}
	}
}

// researchParts are the lines that can declare an item. The evidence after them
// is free text, where a line can open with an ID and declare nothing.
func researchParts(lines []markdown.Line) []markdown.Line {
	sections := bySection(lines)
	return slices.Concat(sections[:min(len(sections), researchSources)]...)
}

// bySection splits the lines at each heading of the second level.
func bySection(lines []markdown.Line) (sections [][]markdown.Line) {
	for _, l := range lines {
		if l.Level == 2 {
			sections = append(sections, nil)
		}
		if n := len(sections); n > 0 {
			sections[n-1] = append(sections[n-1], l)
		}
	}
	return sections
}

// readAnswer reads the question in bold, the answer and what limits it.
func (d *Document) readAnswer(lines []markdown.Line, end int) {
	if len(lines) < 2 {
		return
	}
	head := lines[1]
	// A question that still waits for its answer is a title like any other.
	question, ok := boldTitle(append(lines[:len(lines):len(lines)], markdown.Line{Number: head.Number + 2}))
	switch {
	case head.Raw == "**...**":
		d.Incomplete(head.Number, "the question")
	case !ok || utf8.RuneCountInString(question) > titleLimit:
		d.Problem(head.Number, "answer", "Start section 1 with the question in bold, on a line of its own, with up to 100 characters and a blank line after it")
		return
	}
	a := &Answer{Question: question, Line: head.Number}
	if m := reviewedValue.FindStringSubmatch(d.header().value(examinedLabel)); m != nil {
		a.Date, a.Revision = m[1], m[2]
	}
	d.Answer = a
	body := lines[2:]
	if i := slices.IndexFunc(body, func(l markdown.Line) bool { return l.Level > 0 }); i >= 0 {
		d.Problem(body[i].Number, "answer", "Keep the answer short, without subheadings. The detail goes in section 4")
		return
	}
	limits := slices.IndexFunc(body, func(l markdown.Line) bool {
		m := fieldStart.FindStringSubmatch(l.Raw)
		return l.List && m != nil && limitSlip.MatchString(m[1])
	})
	if limits >= 0 {
		end = body[limits].Offset
		d.readLimits(a, body[limits:])
	}
	text := ""
	text, a.Text = d.passage(head.Offset+len(head.Raw), end)
	switch fault := markdown.PassageFault(text); {
	case markdown.Empty(text):
		d.Incomplete(max(head.Number, a.Text.Start), "the answer to the question")
	case fault != "":
		d.Problem(a.Text.Start, "answer", "Open the answer with a sentence, and then use paragraphs, lists, tables and code only"+because(fault))
	}
}

func (d *Document) readLimits(a *Answer, lines []markdown.Line) {
	for _, l := range lines {
		m := fieldLine.FindStringSubmatch(l.Raw)
		switch {
		case m != nil && m[1] == limitWord && markdown.Empty(m[2]):
			d.Incomplete(l.Number, "the limit, or remove it")
			continue
		case m == nil || m[1] != limitWord || l.ItemLines != 1 || !markdown.OneParagraph(strings.TrimSpace(m[2])):
			d.Problem(l.Number, "answer", "Close section 1 with one line for each limit, as - **"+limitWord+"** text")
			return
		}
		a.Limits = append(a.Limits, strings.TrimSpace(m[2]))
	}
}

func (d *Document) addRecommendation(lines []markdown.Line, id, refs, text string) {
	line := lines[0].Number
	rec := Recommendation{ID: id, Line: line, Sources: []string{}, AnsweredBy: []string{}}
	m := recommendationText.FindStringSubmatch(paragraphValue(text, lines[1:]))
	if m == nil || !slices.Contains(recommendationWords, m[1]) {
		d.Problem(line, "recommendation", "Use - "+id+": **"+fixWord+"** — title, with one of the words "+strings.Join(recommendationWords, ", "))
		return
	}
	rec.Word, rec.Title = m[1], strings.TrimSpace(m[2])
	if markdown.Empty(rec.Title) {
		d.Incomplete(line, "the title of "+id)
	} else if err := checkTitle(rec.Title); err != nil {
		d.Problem(line, "recommendation", id+": "+err.Error())
	}
	for _, l := range lines[1:] {
		if text := strings.TrimLeft(l.Raw, " -"); text == "..." {
			d.Incomplete(l.Number, "what "+id+" rests on, or remove the line")
		}
	}
	if refs != "" {
		rec.Sources = d.distinctTargets(line, refs)
	}
	d.Recommendations = append(d.Recommendations, rec)
}

func (d *Document) hasSource(id string) bool {
	return slices.ContainsFunc(d.References, func(s Source) bool { return s.ID == id })
}

func (d *Document) addReference(lines []markdown.Line, id, refs, text string) {
	l := lines[0]
	if refs != "" {
		d.Problem(l.Number, "reference", "Write the source as - "+id+": source, without other IDs")
	}
	if markdown.EmptyInline(text) || emptyDescription(l) {
		d.Incomplete(l.Number, id)
	}
	d.References = append(d.References, Source{ID: id, Line: l.Number, Text: paragraphValue(text, lines[1:])})
}

// answerRecommendations joins each recommendation with the items that cite it.
// While a record waits for a decision, it also lists what no item answers yet.
// It does not matter which of the two records answers it.
func (r Report) answerRecommendations() {
	research := r.Records[Research]
	if research == nil || research.State == markdown.Absent {
		return
	}
	records := make(map[string]*Document)
	for _, kind := range []string{Requirements, Plan} {
		if d := r.Records[kind]; d != nil && inspectable(d) {
			records[kind] = d
			d.answer(research)
		}
	}
	for kind, d := range records {
		if !slices.Contains([]string{GatePending, GateProposed, GateReopened}, r.Approval(kind).State) {
			continue
		}
		if !research.Valid() {
			d.UnreadResearch = research.State
			continue
		}
		for _, rec := range research.Recommendations {
			if rec.asks() && len(rec.AnsweredBy) == 0 {
				d.Unanswered = append(d.Unanswered, rec)
			}
		}
	}
}

// answer adds the items of this record that cite a recommendation. A decision
// that another one replaced no longer answers.
func (d *Document) answer(research *Document) {
	var holder []string
	for _, link := range d.citations {
		at := slices.IndexFunc(research.Recommendations, func(rec Recommendation) bool { return rec.ID == link.ID })
		if at < 0 {
			continue
		}
		if holder == nil {
			holder = holders(d.source)
		}
		rec := &research.Recommendations[at]
		if id := holder[link.Line-1]; answeringID.MatchString(id) && !d.replaced(id) && !slices.Contains(rec.AnsweredBy, id) {
			rec.AnsweredBy = append(rec.AnsweredBy, id)
		}
	}
}

func (d *Document) replaced(id string) bool {
	return slices.ContainsFunc(d.Choices, func(c Choice) bool { return c.ID == id && c.State == decisionSuperseded })
}

// researchDraft states what the project holds when the author starts to read it.
// The evidence is optional, so the draft leaves it out.
func (r Record) researchDraft(opts Options, pt bool) []byte {
	f := form(Research, false, pt)
	examined := time.Now().Format(time.DateOnly)
	if opts.Revision != "" {
		examined += " on " + opts.Revision
	}
	return []byte(r.title(opts.Language, f.title) +
		"\n- **" + examinedLabel + "** " + examined + "\n" +
		"\n## 1. " + f.sections[0] + "\n\n**...**\n\n...\n\n- **" + limitWord + "** ...\n" +
		"\n## 2. " + f.sections[1] + "\n\n- REC-01 (REF-01): **" + adoptWord + "** — ...\n  - ...\n" +
		"\n## 3. " + f.sections[2] + "\n\n- REF-01: ...\n")
}
