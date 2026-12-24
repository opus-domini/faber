package spec

import (
	"html"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/opus-domini/faber/internal/markdown"
)

// Choice describes a question or a decision. End is the next heading
// (zero at EOF). Body starts after the title and the structured list.
type Choice struct {
	ID        string            `json:"id"`
	Title     string            `json:"title"`
	Line      int               `json:"line"`
	Body      int               `json:"body"`
	End       int               `json:"end"`
	Effective string            `json:"effective"`
	Condition string            `json:"condition"`
	State     string            `json:"state"`
	Fields    map[string]string `json:"fields"`
	Links     []ChoiceLink      `json:"links"`
}

// ChoiceLink is a directed declaration. Backlinks are views of this same edge.
type ChoiceLink struct {
	Relation string `json:"relation"`
	ID       string `json:"id"`
	Line     int    `json:"line"`
}

const (
	decisionKind    = "DEC"
	answers         = "Answers"
	defers          = "Defers"
	replaces        = "Supersedes"
	affects         = "Affects"
	delegated       = "Delegated to"
	unrecorded      = "unrecorded"
	historical      = "historical"
	drafted         = "draft"
	byAgent         = "Agent"
	revisit         = "Revisit when"
	alternative     = "Alternative"
	askedBy         = "Asked by"
	sourceField     = "Source"
	choiceDateField = "Date"

	questionOpen      = "open"
	questionDelegated = "delegated"
	questionAnswered  = "answered"
	questionDeferred  = "deferred"

	decisionSuperseded = "superseded"
)

var (
	choiceTypo     = regexp.MustCompile(`(?i)^[^\pL\pN]*(Q|DEC)[^\pL\pN]*\pN+[^\pL\pN]*$`)
	choiceStart    = regexp.MustCompile("^(Q|DEC)-")
	choiceHeading  = regexp.MustCompile("^#### (Q|DEC)-[0-9]{2,}$")
	choiceField    = regexp.MustCompile("^[*][*]([^*]+)[*][*] +(.+)$")
	choiceTarget   = regexp.MustCompile(`^\[((Q|DEC)-[0-9]{2,})\]\(([^)]+)\)$`)
	choiceRelation = regexp.MustCompile("^[*][*](Answers|Defers|Supersedes|Affects)[*][*] +(.+)$")
	// plainRelation names a relation without the form of a field.
	plainRelation = regexp.MustCompile(`^(?i:[*_]*(Answers|Defers|Supersedes|Affects)\b[*_:]*) +\[?[A-Z]+-[0-9]`)
	// Joining several provisional labels still leaves the authority unknown.
	authorityPlaceholders = regexp.MustCompile(`(?i)^(pending|unrecorded|tbd)+$`)
	notApplicable         = regexp.MustCompile(`(?i)n[\s\pZ\p{Cf}]*/[\s\pZ\p{Cf}]*a`)
	// slippedField matches the label of a paragraph in another form.
	slippedField = regexp.MustCompile(`^[*_]*(?i:(Impact|Suggested|Why|Alternative|Revisit when))(?:[*_]*:[*_]*|[*_]+)(?:\s|$)`)
	choiceFields = map[string][]string{
		"Q":          {"For", delegated, "Origin", "Outcome", askedBy, choiceDateField, sourceField},
		decisionKind: {decidedBy, choiceDateField, "Origin", "Scope", sourceField},
	}
)

func (c Choice) kind() string {
	k, _, _ := strings.Cut(c.ID, "-")
	return k
}

func (c Choice) has(relation string) bool {
	return slices.ContainsFunc(c.Links, func(l ChoiceLink) bool { return l.Relation == relation })
}

// Treat near misses as declarations only when followed by the entry structure.
// A heading such as "Q1" on its own is ordinary prose.
func startsChoice(lines []markdown.Line) bool {
	l := lines[0]
	if l.Level != 0 && choiceStart.MatchString(strings.TrimSpace(l.Prose)) {
		return true
	}
	if len(lines) < 3 || !lines[2].List || invalidTitle(lines[1:]) || l.Quote || l.Nested || l.Opaque {
		return false
	}
	item := strings.TrimPrefix(lines[2].Raw, "- ")
	if !choiceRelation.MatchString(item) && !plainRelation.MatchString(item) {
		field := choiceField.FindStringSubmatch(item)
		if field == nil || !knownChoiceField(field[1]) {
			return false
		}
	}
	id := l.WithLabels
	if l.Level == 0 {
		if !strings.HasPrefix(l.Raw, "####") {
			return false
		}
		id = strings.TrimSpace(strings.TrimPrefix(l.Raw, "####"))
	}
	return choiceTypo.MatchString(id)
}

func knownChoiceField(name string) bool {
	for _, fields := range choiceFields {
		if slices.Contains(fields, name) {
			return true
		}
	}
	return false
}

func (d *Document) readChoices(lines []markdown.Line, section int, plan bool) {
	current := 0
	for i, l := range lines {
		if l.Level == 2 {
			current++
		}
		if !startsChoice(lines[i:]) {
			continue
		}
		if current != section || !choiceHeading.MatchString(l.Raw) || (plan && !strings.HasPrefix(l.Prose, "DEC-")) {
			d.Problem(l.Number, "choice", "Use #### Q-01 or #### DEC-01 in the last section of the requirements, or #### DEC-01 in section 2 of the plan")
			continue
		}
		end := i + 1
		for end < len(lines) && lines[end].Level == 0 {
			end++
		}
		c := Choice{ID: l.Prose, Line: l.Number, Fields: map[string]string{}, Links: []ChoiceLink{}}
		if end < len(lines) {
			c.End = lines[end].Number
		}
		d.claimID(c.ID, c.Line)
		d.readChoice(&c, lines[i+1:end], plan)
		d.Choices = append(d.Choices, c)
	}
}

func (d *Document) readChoice(c *Choice, lines []markdown.Line, plan bool) {
	if invalidTitle(lines) {
		d.Incomplete(c.Line, "bold title of "+c.ID)
		return
	}
	c.Title = strings.TrimSuffix(strings.TrimPrefix(lines[0].Raw, "**"), "**")
	c.Body = lines[0].Number + 1
	prose := false
	for i, l := range lines[1:] {
		if l.Nested || l.Quote || l.Opaque || l.Continued {
			continue
		}
		if l.List {
			d.readChoiceItem(c, l, prose, plan)
			continue
		}
		if !emptyCriterionValue(l.Prose) && !strings.HasPrefix(l.Raw, "**Revisit when** ") {
			prose = true
		}
		if field := choiceField.FindStringSubmatch(l.Raw); field != nil && slices.Contains([]string{"Impact", "Suggested", "Why", alternative, revisit}, field[1]) {
			d.setChoiceField(c, l, field[1], paragraphValue(field[2], lines[i+2:]))
		} else if m := slippedField.FindStringSubmatch(l.Raw); m != nil {
			label := sentence(strings.ToLower(m[1]))
			d.Problem(l.Number, "choice", "Open the paragraph with **"+label+"**, without a colon, and then its text")
		}
	}
	d.checkChoice(c, prose)
}

// Soft wraps belong to the same value. Preserve inline Markdown and stop at
// the paragraph boundary that the Markdown parser identified.
func paragraphValue(first string, rest []markdown.Line) string {
	parts := []string{strings.TrimSpace(first)}
	for _, line := range rest {
		if !line.Continued {
			break
		}
		parts = append(parts, strings.TrimSpace(line.Raw))
	}
	return strings.Join(parts, " ")
}

func (d *Document) readField(c *Choice, l markdown.Line) {
	field := choiceField.FindStringSubmatch(strings.TrimPrefix(l.Raw, "- "))
	if field == nil || !slices.Contains(choiceFields[c.kind()], field[1]) {
		d.Problem(l.Number, "choice", "Unknown field of "+c.ID+". Expected "+strings.Join(append(slices.Clone(choiceFields[c.kind()]), c.relations()...), ", "))
		return
	}
	d.setChoiceField(c, l, field[1], field[2])
}

func (d *Document) setChoiceField(c *Choice, l markdown.Line, label, value string) {
	value = strings.TrimSpace(value)
	visible := strings.TrimSpace(strings.TrimPrefix(l.Prose, label))
	// A source may consist entirely of one or more citations and punctuation.
	if label == sourceField && len(l.Links) != 0 && authorityName(visible) == "" &&
		!slices.ContainsFunc(l.Links, func(link markdown.Link) bool { return link.Target == "" }) {
		visible = strings.TrimSpace(strings.TrimPrefix(l.WithLabels, label))
	}
	if _, ok := c.Fields[label]; ok || emptyCriterionValue(value) || emptyCriterionValue(visible) {
		d.Problem(l.Number, "choice", "Write "+label+" once for "+c.ID+", with a text")
		return
	}
	switch label {
	case "For", decidedBy, sourceField, askedBy:
		// A comment, emphasis or an entity cannot turn a missing authority
		// into a name. Keep the actual citation intact for the reader.
		withLabels := strings.TrimPrefix(l.WithLabels, label)
		if missingAuthority(visible, value) || missingAuthority(withLabels, value) {
			d.Problem(l.Number, "choice", "Expected an unambiguous "+label+" for "+c.ID)
			return
		}
	}
	c.Fields[label] = value
}

// Compare only the letters and digits of a name. Formatting, punctuation
// and invisible characters cannot distinguish a name from a reserved token.
func authorityName(text string) string {
	// Recognize N/A before stripping punctuation. NA alone can be initials.
	text = notApplicable.ReplaceAllString(html.UnescapeString(text), "pending")
	return strings.Map(func(r rune) rune {
		if (unicode.IsLetter(r) || unicode.IsNumber(r)) && !unicode.Is(unicode.Other_Default_Ignorable_Code_Point, r) {
			return r
		}
		return -1
	}, text)
}

func missingAuthority(text, value string) bool {
	name := authorityName(text)
	return name == "" || (value != unrecorded && authorityPlaceholders.MatchString(name))
}

func (d *Document) readRelation(c *Choice, l markdown.Line, name, value string, plan bool) {
	if !slices.Contains(c.relations(), name) {
		d.Problem(l.Number, "choice", "Unexpected "+name+" on "+c.ID)
		return
	}
	for part := range strings.SplitSeq(value, ",") {
		id := strings.TrimSpace(part)
		if match := choiceTarget.FindStringSubmatch(id); match != nil {
			id = match[1]
			target := "#" + strings.ToLower(id)
			if plan && match[2] == "Q" {
				target = "requirements.md" + target
			}
			if match[3] != target || !slices.Contains(l.Links, markdown.Link{Label: id, Target: target}) {
				d.Problem(l.Number, "choice", "Expected "+id+" to link to "+target)
			}
		} else if choiceStart.MatchString(id) {
			d.Problem(l.Number, "choice", "Use a Markdown link to "+id)
		}
		for _, link := range c.Links {
			if link.ID == id {
				d.Problem(l.Number, "choice", "Duplicate "+name+" target "+id)
			}
		}
		c.Links = append(c.Links, ChoiceLink{Relation: name, ID: id, Line: l.Number})
	}
}

func (c Choice) relations() []string {
	if c.kind() == decisionKind {
		return []string{answers, defers, replaces, affects}
	}
	return []string{affects}
}

func (d *Document) checkChoice(c *Choice, prose bool) {
	f := c.Fields
	if f["Origin"] != "" && f["Origin"] != historical && (c.kind() != "Q" || f["Origin"] != drafted) {
		d.Problem(c.Line, "choice", "Expected a historical origin")
	}
	switch c.kind() {
	case "Q":
		if f[askedBy] != "" || f[choiceDateField] != "" || f[sourceField] != "" {
			d.checkProvenance(c, askedBy, choiceDateField, sourceField)
		}
		d.checkQuestion(c)
	case decisionKind:
		if f[sourceField] != "" && f[decidedBy] != byAgent {
			d.checkProvenance(c, decidedBy, choiceDateField, sourceField)
		}
		d.checkDecision(c, prose)
	}
}

func (d *Document) checkProvenance(c *Choice, who, when, where string) {
	f := c.Fields
	if f[who] == "" || f[who] == unrecorded || f[where] == "" || f[where] == unrecorded || !choiceDate(f[when], "") {
		d.Problem(c.Line, "choice", "Supply an explicit actor, date and source for "+c.ID)
	}
}

func choiceDate(s, origin string) bool {
	_, err := time.Parse(time.DateOnly, s)
	return err == nil || origin == historical && s == unrecorded
}

func (d *Document) checkQuestion(c *Choice) {
	f := c.Fields
	switch {
	case f["Origin"] != "":
		c.State = historical
		if f["Outcome"] != unrecorded || f["For"] != "" || f[delegated] != "" {
			d.Problem(c.Line, "choice", "Write - **Outcome** unrecorded for a question whose answer nobody recorded")
		}
	case f[delegated] == "Plan" && f["For"] == "":
		c.State = questionDelegated
	case f["For"] != "" && f["For"] != unrecorded && f[delegated] == "":
		c.State = questionOpen
	default:
		d.Problem(c.Line, "choice", "Name who should answer or delegate the question to Plan")
	}
	if c.State != historical && (f["Impact"] == "" || f["Outcome"] != "") {
		d.Problem(c.Line, "choice", "An active question needs Impact and no recorded outcome")
	}
}

func invalidTitle(lines []markdown.Line) bool {
	if len(lines) == 0 || len(lines) > 1 && lines[1].Continued {
		return true
	}
	title := lines[0]
	return title.Quote || title.Nested || !strings.HasPrefix(title.Raw, "**") || !strings.HasSuffix(title.Raw, "**") || emptyCriterionValue(title.Prose)
}

func (d *Document) readChoiceItem(c *Choice, l markdown.Line, prose, plan bool) {
	item := strings.TrimPrefix(l.Raw, "- ")
	match := choiceRelation.FindStringSubmatch(item)
	if plain := plainRelation.FindStringSubmatch(item); match == nil && plain != nil {
		d.Problem(l.Number, "choice", "Write the relation as - **"+sentence(strings.ToLower(plain[1]))+"** and its IDs, on one line below the title")
		return
	}
	if prose && match == nil {
		field := choiceField.FindStringSubmatch(item)
		if field == nil || !slices.Contains(choiceFields[c.kind()], field[1]) {
			return
		}
	}
	if prose || l.ItemLines != 1 {
		d.Problem(l.Number, "choice", "Keep each field and relationship on one line below the title")
	}
	if match != nil {
		d.readRelation(c, l, match[1], match[2], plan)
	} else {
		d.readField(c, l)
	}
	c.Body = l.Number + 1
}

func (d *Document) checkDecision(c *Choice, prose bool) {
	f := c.Fields
	c.State = "recorded"
	if dated := d.checkAuthor(c); f[decidedBy] == "" || !dated || !prose {
		d.Incomplete(c.Line, c.ID+" with who decided, the date and the reason")
	}
	if f["Origin"] == "" && (f[decidedBy] == unrecorded || !c.has(affects) && f["Scope"] == "") {
		d.Incomplete(c.Line, c.ID+" with a known decision maker, and with - **Affects** FR-01 or - **Scope** text")
	}
	if c.has(defers) && (f[revisit] == "" || c.has(answers)) {
		d.Problem(c.Line, "choice", "Pair Defers with Revisit when and keep answers separate")
	}
}

// checkAuthor tells whether a choice has its date. The approval of the record
// dates the one of an agent. A person needs the source too while the owner still
// has to approve the record. An older one can lack it.
func (d *Document) checkAuthor(c *Choice) (dated bool) {
	f := c.Fields
	if strings.EqualFold(f[decidedBy], byAgent) {
		if f[decidedBy] != byAgent || f[choiceDateField] != "" || f[sourceField] != "" || f["Origin"] != "" {
			d.Problem(c.Line, "choice", "Write only - **"+decidedBy+"** "+byAgent+" for a choice of the author of "+c.ID+". The approval of the record dates it")
		}
		return true
	}
	if f[decidedBy] != "" && f[decidedBy] != unrecorded && f["Origin"] == "" && f[sourceField] == "" && d.header().value(statusLabel) == GatePending {
		d.Incomplete(c.Line, c.ID+" with - **"+sourceField+"** and where "+f[decidedBy]+" decided it")
	}
	return choiceDate(f[choiceDateField], f["Origin"])
}
