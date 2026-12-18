package spec

import (
	"regexp"
	"slices"
	"strings"
	"time"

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
	decisionKind  = "DEC"
	answers       = "Answers"
	defers        = "Defers"
	replaces      = "Supersedes"
	changes       = "Changes"
	affects       = "Affects"
	authority     = "Authorized by"
	delegated     = "Delegated to"
	unrecorded    = "Unrecorded"
	historical    = "Historical"
	confirmation  = "Confirmation"
	confirmedBy   = "Confirmed by"
	confirmedDate = "Confirmed"
	revisit       = "Revisit when"
)

var (
	choiceStart    = regexp.MustCompile("^(Q|DEC|AMD)-")
	choiceHeading  = regexp.MustCompile("^#### (Q|DEC|AMD)-[0-9]{2,}$")
	choiceField    = regexp.MustCompile("^[*][*]([^*]+)[*][*] (.+)$")
	choiceTarget   = regexp.MustCompile(`^\[((Q|DEC)-[0-9]{2,})\]\(([^)]+)\)$`)
	choiceRelation = regexp.MustCompile("^(Answers|Defers|Supersedes|Changes|Affects|Authorized by) (.+)$")
	choiceFields   = map[string][]string{
		"Q":          {"For", delegated, "Origin", "Outcome"},
		decisionKind: {"Decided by", "Date", "Origin", "Scope"},
		"AMD":        {"Changed", "Recorded", confirmation, confirmedBy, confirmedDate, "Source", "Origin"},
	}
)

func (c Choice) kind() string {
	k, _, _ := strings.Cut(c.ID, "-")
	return k
}

func (c Choice) has(relation string) bool {
	return slices.ContainsFunc(c.Links, func(l ChoiceLink) bool { return l.Relation == relation })
}

func (d *Document) readChoices(lines []markdown.Line, section int, plan bool) {
	current := 0
	for i, l := range lines {
		if l.Level == 2 {
			current++
		}
		if l.Level == 0 || !choiceStart.MatchString(strings.TrimSpace(l.Prose)) {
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
	for _, l := range lines[1:] {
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
		if field := choiceField.FindStringSubmatch(l.Raw); field != nil && slices.Contains([]string{"Impact", "Suggested", "Why", "Alternative", "Before", "After", revisit}, field[1]) {
			d.setChoiceField(c, l, field[1], field[2])
		}
	}
	d.checkChoice(c, prose)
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
	if _, ok := c.Fields[label]; ok || emptyCriterionValue(value) || emptyCriterionValue(strings.TrimPrefix(l.Prose, label)) {
		d.Problem(l.Number, "choice", "Expected one nonempty "+label+" for "+c.ID)
		return
	}
	c.Fields[label] = value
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
		d.checkQuestion(c)
	case decisionKind:
		d.checkDecision(c, prose)
	case "AMD":
		d.checkAmendment(c)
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
		c.State = "delegated"
	case f["For"] != "" && f["For"] != unrecorded && f[delegated] == "":
		c.State = "open"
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
		c.State = "confirmed"
	case f[confirmedBy] != "" || f[confirmedDate] != "":
		if !validConfirmation(f) {
			d.Problem(c.Line, "choice", "Record the confirming person, date and source separately")
		}
		c.State = "confirmed"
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
	if f["Decided by"] == "" || !choiceDate(f["Date"], f["Origin"]) || !prose {
		d.Incomplete(c.Line, "responsible party, date and rationale for "+c.ID)
	}
	if f["Origin"] == "" && (f["Decided by"] == unrecorded || !c.has(affects) && f["Scope"] == "") {
		d.Incomplete(c.Line, "a known decision maker and the scope or affected rules for "+c.ID)
	}
	if c.has(defers) != (f[revisit] != "") || (c.has(defers) && c.has(answers)) {
		d.Problem(c.Line, "choice", "Pair Defers with Revisit when and keep answers separate")
	}
}

func validConfirmation(f map[string]string) bool {
	return f[confirmation] == "" && f[confirmedBy] != "" && f[confirmedBy] != unrecorded &&
		choiceDate(f[confirmedDate], f["Origin"]) && f[confirmedDate] != unrecorded &&
		f["Source"] != "" && f["Source"] != unrecorded
}
