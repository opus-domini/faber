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

// Choice describes a question, decision or amendment. End is the next heading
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
	changes         = "Changes"
	affects         = "Affects"
	authority       = "Authorized by"
	delegated       = "Delegated to"
	unrecorded      = "Unrecorded"
	historical      = "Historical"
	confirmation    = "Confirmation"
	confirmedBy     = "Confirmed by"
	confirmedDate   = "Confirmed"
	revisit         = "Revisit when"
	alternative     = "Alternative"
	askedBy         = "Asked by"
	proposedBy      = "Proposed by"
	proposalSource  = "Proposal source"
	sourceField     = "Source"
	choiceDateField = "Date"

	questionOpen      = "open"
	questionDelegated = "delegated"
	questionAnswered  = "answered"
	questionDeferred  = "deferred"

	amendmentConfirmed = "confirmed"
	decisionSuperseded = "superseded"
)

var (
	choiceTypo     = regexp.MustCompile(`(?i)^[^\pL\pN]*(Q|DEC|AMD)[^\pL\pN]*\pN+[^\pL\pN]*$`)
	choiceStart    = regexp.MustCompile("^(Q|DEC|AMD)-")
	choiceHeading  = regexp.MustCompile("^#### (Q|DEC|AMD)-[0-9]{2,}$")
	choiceField    = regexp.MustCompile("^[*][*]([^*]+)[*][*] (.+)$")
	choiceTarget   = regexp.MustCompile(`^\[((Q|DEC)-[0-9]{2,})\]\(([^)]+)\)$`)
	choiceRelation = regexp.MustCompile("^(Answers|Defers|Supersedes|Changes|Affects|Authorized by) (.+)$")
	// Joining several provisional labels still leaves the authority unknown.
	authorityPlaceholders = regexp.MustCompile(`(?i)^(pending|unrecorded|tbd)+$`)
	notApplicable         = regexp.MustCompile(`(?i)n[\s\pZ\p{Cf}]*/[\s\pZ\p{Cf}]*a`)
	choiceFields          = map[string][]string{
		"Q":          {"For", delegated, "Origin", "Outcome", askedBy, choiceDateField, sourceField},
		decisionKind: {"Decided by", choiceDateField, "Origin", "Scope", sourceField},
		"AMD":        {"Changed", "Recorded", confirmation, confirmedBy, confirmedDate, sourceField, "Origin", proposedBy, proposalSource},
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
	if !choiceRelation.MatchString(item) {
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
	return choiceTypo.MatchString(id) || amendmentFields(lines[2:])
}

// The change list and its date identify an amendment even if the author
// mistyped the prefix itself (for example, ADM-01).
func amendmentFields(items []markdown.Line) bool {
	var changed, dated bool
	for _, item := range items {
		if !item.List {
			break
		}
		switch {
		case strings.HasPrefix(item.Raw, "- Changes "):
			changed = true
		case strings.HasPrefix(item.Raw, "- **Changed** "), strings.HasPrefix(item.Raw, "- **Recorded** "):
			dated = true
		}
	}
	return changed && dated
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
			d.Problem(l.Number, "choice", "Use a level-four choice ID in the final requirements section or a decision ID in plan section 2")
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
		if d.draft != nil {
			d.draft.keepUntitledTargets(c, lines)
		}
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
		if field := choiceField.FindStringSubmatch(l.Raw); field != nil && slices.Contains([]string{"Impact", "Suggested", "Why", alternative, "Before", "After", revisit}, field[1]) {
			d.setChoiceField(c, l, field[1], paragraphValue(field[2], lines[i+2:]))
		}
	}
	d.checkChoice(c, prose)
}

// A choice without a title cannot participate in v6 resolution. Retain
// explicit one-line targets for focused reads without assigning an outcome.
func (f *draftFacts) keepUntitledTargets(c *Choice, lines []markdown.Line) {
	if f.untitledLinks == nil {
		f.untitledLinks = map[string][]ChoiceLink{}
	}
	for _, l := range lines {
		if l.ItemLines != 1 {
			continue
		}
		m := choiceRelation.FindStringSubmatch(strings.TrimPrefix(l.Raw, "- "))
		if m == nil || (m[1] != affects && m[1] != changes) || !c.allows(m[1]) {
			continue
		}
		for part := range strings.SplitSeq(m[2], ",") {
			id := strings.TrimSpace(part)
			if itemID.MatchString(id) {
				f.untitledLinks[id] = append(f.untitledLinks[id], ChoiceLink{m[1], c.ID, l.Number})
			}
		}
	}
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
		d.Problem(l.Number, "choice", "Unknown "+c.ID+" field or relationship")
		return
	}
	d.setChoiceField(c, l, field[1], field[2])
}

func (d *Document) setChoiceField(c *Choice, l markdown.Line, label, value string) {
	value = strings.TrimSpace(value)
	visible := strings.TrimSpace(strings.TrimPrefix(l.Prose, label))
	// A source may consist entirely of one or more citations and punctuation.
	if (label == sourceField || label == proposalSource) && len(l.Links) != 0 && authorityName(visible) == "" &&
		!slices.ContainsFunc(l.Links, func(link markdown.Link) bool { return link.Target == "" }) {
		visible = strings.TrimSpace(strings.TrimPrefix(l.WithLabels, label))
	}
	if _, ok := c.Fields[label]; ok || emptyCriterionValue(value) || emptyCriterionValue(visible) {
		d.Problem(l.Number, "choice", "Expected one nonempty "+label+" for "+c.ID)
		return
	}
	switch label {
	case "For", "Decided by", confirmedBy, sourceField, askedBy, proposedBy, proposalSource:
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
	if !c.allows(name) {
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

func (c Choice) allows(rel string) bool {
	switch c.kind() {
	case "Q":
		return rel == affects
	case decisionKind:
		return rel == answers || rel == defers || rel == replaces || rel == affects
	default:
		return rel == changes || rel == authority
	}
}

func (d *Document) checkChoice(c *Choice, prose bool) {
	f := c.Fields
	if f["Origin"] != "" && f["Origin"] != historical && (c.kind() != "Q" || f["Origin"] != "Draft") {
		d.Problem(c.Line, "choice", "Expected a historical origin")
	}
	switch c.kind() {
	case "Q":
		if f[askedBy] != "" || f[choiceDateField] != "" || f[sourceField] != "" {
			d.checkProvenance(c, askedBy, choiceDateField, sourceField)
		}
		d.checkQuestion(c)
	case decisionKind:
		if f[sourceField] != "" {
			d.checkProvenance(c, "Decided by", choiceDateField, sourceField)
		}
		d.checkDecision(c, prose)
	case "AMD":
		if f[proposedBy] != "" || f[proposalSource] != "" {
			d.checkProvenance(c, proposedBy, "Changed", proposalSource)
		}
		d.checkAmendment(c)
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
	return err == nil || origin == historical && (s == unrecorded || s == "Before release")
}

func (d *Document) checkQuestion(c *Choice) {
	f := c.Fields
	switch {
	case f["Origin"] != "":
		c.State = "historical"
		if f["Outcome"] != unrecorded || f["For"] != "" || f[delegated] != "" {
			d.Problem(c.Line, "choice", "Preserve uncertain drafting questions with Outcome Unrecorded")
		}
	case f[delegated] == "Plan" && f["For"] == "":
		c.State = questionDelegated
	case f["For"] != "" && f["For"] != unrecorded && f[delegated] == "":
		c.State = questionOpen
	default:
		d.Problem(c.Line, "choice", "Name who should answer or delegate the question to Plan")
	}
	if c.State != "historical" && (f["Impact"] == "" || f["Outcome"] != "") {
		d.Problem(c.Line, "choice", "An active question needs Impact and no recorded outcome")
	}
}

func (d *Document) checkAmendment(c *Choice) {
	f := c.Fields
	when := f["Changed"]
	if when == "" && f["Origin"] == historical {
		when = f["Recorded"]
	}
	if f["Recorded"] != "" && (f["Changed"] != "" || f["Origin"] != historical) {
		d.Problem(c.Line, "choice", "Use Recorded only for historical changes without a known date")
	}
	if !c.has(changes) || !choiceDate(when, f["Origin"]) || f["Before"] == "" || f["After"] == "" || f["Why"] == "" || f["Impact"] == "" {
		d.Incomplete(c.Line, "changed IDs, date, before, after and impact for "+c.ID)
	}
	d.checkConfirmation(c)
}

func (d *Document) checkConfirmation(c *Choice) {
	f := c.Fields
	switch {
	case c.has(authority):
		if f[confirmation] != "" || f[confirmedBy] != "" || f[confirmedDate] != "" {
			d.Problem(c.Line, "choice", "Cite one authorization or record the confirmation directly")
		}
		c.State = amendmentConfirmed
	case f[confirmedBy] != "" || f[confirmedDate] != "":
		if !validConfirmation(f) {
			d.Problem(c.Line, "choice", "Record the confirming person, date and source separately")
		}
		c.State = amendmentConfirmed
	case f[confirmation] == "Pending":
		c.State = "pending"
	case f[confirmation] == unrecorded && f["Origin"] == historical:
		c.State = "unknown"
	default:
		d.Incomplete(c.Line, "confirmation or an explicit pending state for "+c.ID)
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
	match := choiceRelation.FindStringSubmatch(strings.TrimPrefix(l.Raw, "- "))
	if prose && match == nil {
		field := choiceField.FindStringSubmatch(strings.TrimPrefix(l.Raw, "- "))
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

func (c Choice) authorizedOnce() bool {
	count := 0
	for _, l := range c.Links {
		if l.Relation == authority {
			count++
		}
	}
	return count == 1
}

func (d *Document) checkDecision(c *Choice, prose bool) {
	f := c.Fields
	c.State = "recorded"
	if f["Decided by"] == "" || !choiceDate(f[choiceDateField], f["Origin"]) || !prose {
		d.Incomplete(c.Line, "responsible party, date and rationale for "+c.ID)
	}
	if f["Origin"] == "" && (f["Decided by"] == unrecorded || !c.has(affects) && f["Scope"] == "") {
		d.Incomplete(c.Line, "a known decision maker and the scope or affected rules for "+c.ID)
	}
	if c.has(defers) && (f[revisit] == "" || c.has(answers)) {
		d.Problem(c.Line, "choice", "Pair Defers with Revisit when and keep answers separate")
	}
}

func validConfirmation(f map[string]string) bool {
	return f[confirmation] == "" && f[confirmedBy] != "" && f[confirmedBy] != unrecorded &&
		choiceDate(f[confirmedDate], f["Origin"]) && f[confirmedDate] != unrecorded &&
		f[sourceField] != "" && f[sourceField] != unrecorded
}
