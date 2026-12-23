package spec

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/markdown"
)

// The numbered sections of a plan that hold more than prose.
const (
	planDecisions = iota + 2
	planStrategy
	planMilestones
	planFinal
)

// Labels of the fields that open the strategy and a milestone. They stay the
// same in every language, like the labels under the title.
const (
	branchLabel   = "Branch"
	deliversLabel = "Delivers"
)

// Headings of the groups without IDs, in the languages Faber writes.
var (
	boundaryHeadings = []string{"### Boundaries", "### Limites"}
	riskHeadings     = []string{"### Open risks", "### Riscos em aberto"}

	boundaryStart = regexp.MustCompile("^- [*][*](?:`([^`]+)`|([^*`]+))[*][*] —(?: +(.*)|$)")
)

// Boundary names one part of the project and its role in the design.
type Boundary struct {
	Name string `json:"name"`
	Text string `json:"text"`
	Line int    `json:"line"`
}

// Milestone is a step of the plan. Delivers says what holds once it closes,
// when the title alone does not.
type Milestone struct {
	Passage
	Delivers *Rule `json:"delivers,omitempty"`
}

// readDesign reads what the design states outside its numbered declarations:
// the boundaries, the branch and the risks that stay open.
func (d *Document) readDesign(lines []markdown.Line) {
	section, group := 0, ""
	for i, l := range lines {
		if l.Level == 2 {
			section++
			if section == planStrategy {
				d.Branch = d.openingField(lines[i+1:], branchLabel)
			}
		}
		if l.Level > 0 {
			group = l.Raw
			continue
		}
		switch {
		case section == planDecisions && slices.Contains(boundaryHeadings, group) && listOpener(l) && !l.Nested:
			d.addBoundary(l, lines[i+1:])
		case section == planStrategy && slices.Contains(riskHeadings, group):
			d.addOpenRisk(l, lines[i+1:])
		}
	}
}

// openingField reads - **Label** value from the first line under a heading. The
// same label further down, before the next heading, is misplaced.
func (d *Document) openingField(lines []markdown.Line, label string) (found *Rule) {
	for i, l := range lines {
		if l.Level > 0 {
			break
		}
		if m := fieldStart.FindStringSubmatch(l.Raw); !l.List || m == nil || m[1] != label {
			continue
		}
		m := fieldLine.FindStringSubmatch(l.Raw)
		switch {
		case i > 0:
			d.Problem(l.Number, "field", "Keep one "+label+" field, on the first line under its heading")
		case m == nil || l.ItemLines != 1:
			d.Problem(l.Number, "field", "Write the field on one line as - **"+label+"** value")
		default:
			found = &Rule{Line: l.Number, Text: strings.TrimSpace(m[2])}
			if markdown.EmptyInline(m[2]) || markdown.Empty(strings.TrimPrefix(l.WithLabels, label)) {
				d.Incomplete(l.Number, "the "+label+" field, or remove it")
			}
		}
	}
	return found
}

func (d *Document) addBoundary(l markdown.Line, rest []markdown.Line) {
	m := boundaryStart.FindStringSubmatch(l.Raw)
	if m == nil {
		d.Problem(l.Number, "boundary", "Use - **name** — followed by the role of that part in the design")
		return
	}
	b := Boundary{Name: m[1] + m[2], Text: paragraphValue(m[3], rest), Line: l.Number}
	if slices.ContainsFunc(d.Boundaries, func(other Boundary) bool { return other.Name == b.Name }) {
		d.Problem(l.Number, "boundary", "Name each boundary once. Repeated "+b.Name)
		return
	}
	if _, role, _ := strings.Cut(l.WithLabels, " —"); markdown.Empty(role) {
		d.Incomplete(l.Number, "the role of "+b.Name)
	}
	d.Boundaries = append(d.Boundaries, b)
}

// The approval shows each open risk, so prose beside the list would go unread.
func (d *Document) addOpenRisk(l markdown.Line, rest []markdown.Line) {
	if l.Nested || l.Continued {
		return
	}
	text, item := strings.CutPrefix(l.Raw, "- ")
	if !l.List || !item {
		d.Problem(l.Number, "risk", "Write each open risk as one item of a list, or leave the group empty")
		return
	}
	if markdown.Empty(l.WithLabels) {
		d.Incomplete(l.Number, "the open risk")
	}
	d.OpenRisks = append(d.OpenRisks, Rule{Line: l.Number, Text: paragraphValue(text, rest)})
}

// Fields of a plan that are edited one at a time. Each one names its place: the
// strategy has a single branch, a milestone delivers one thing, and a boundary
// has a name.
const (
	fieldSet      = "set-field"
	fieldClear    = "clear-field"
	designField   = "field"
	branchField   = "branch"
	deliversField = "delivers"
	boundaryField = "boundary"
	strategyField = "strategy"
	risksField    = "risks"
)

func (op DraftEdit) designID() string {
	switch op.Field {
	case deliversField:
		return op.Parent + "." + deliversField
	case boundaryField:
		return boundaryField + ":" + op.Name
	default:
		return op.Field
	}
}

// designFields lists what readDesign found, with the exact text of each value.
func (d *Document) designFields(byLine map[int]markdown.Line) []DraftField {
	var fields []DraftField
	add := func(id, parent, opener string, line int) {
		l := byLine[line]
		end := max(l.ItemEnd, l.Offset+len(l.Raw))
		_, text, _ := strings.Cut(string(d.source[l.Offset:end]), opener)
		text = strings.TrimLeft(text, " ")
		fields = append(fields, DraftField{ID: id, Kind: designField, Parent: parent, Text: text, Line: line, start: l.Offset, end: end,
			Hidden: markdown.Empty(l.WithLabels)})
	}
	if d.Branch != nil {
		add(branchField, "", "**"+branchLabel+"**", d.Branch.Line)
	}
	for _, b := range d.Boundaries {
		add(boundaryField+":"+b.Name, "", "** —", b.Line)
	}
	for _, m := range d.Milestones {
		if m.Delivers != nil {
			add(m.ID+"."+deliversField, m.ID, "**"+deliversLabel+"**", m.Delivers.Line)
		}
	}
	return fields
}

// setDesignField writes, replaces or clears one field and leaves the prose and
// the other fields around it alone.
func (d *Document) setDesignField(kind string, op DraftEdit, fields []DraftField) (ChoiceChange, error) {
	change := ChoiceChange{ID: op.designID(), Target: op.Field}
	switch {
	case kind != Plan || !slices.Contains([]string{branchField, deliversField, boundaryField}, op.Field):
		return change, fmt.Errorf("%s has no field %q", kind, op.Field)
	case op.Op == fieldSet && !visibleLine(op.New):
		return change, fmt.Errorf("supply one visible line for %s", op.Field)
	}
	switch op.Field {
	case deliversField:
		change.Selector = map[string]string{"parent": op.Parent}
	case boundaryField:
		change.Selector = map[string]string{"name": op.Name}
	}
	f, old := fieldByID(fields, change.ID), ""
	if f != nil {
		old = f.Text
	}
	switch {
	case f == nil && (op.Op == fieldClear || op.Old != ""):
		return change, fmt.Errorf("the plan has no %s", change.ID)
	case op.Old != old:
		return change, fmt.Errorf("stale text for %s", change.ID)
	}
	var err error
	switch {
	case op.Op == fieldClear:
		var without []byte
		without, err = d.withoutDeclaration(f.start, f.end)
		change.Source = string(without)
	case f != nil:
		change.Source = string(d.source[:f.end-len(old)]) + op.New + string(d.source[f.end:])
	default:
		change.Source, err = d.addDesignField(op, fields)
	}
	return change, err
}

func (d *Document) addDesignField(op DraftEdit, fields []DraftField) (string, error) {
	opening := func(at int, label string) string {
		return d.writeNarrative(sectionRange{start: at, end: at}, "- **"+label+"** "+op.New)
	}
	switch op.Field {
	case deliversField:
		if m := fieldByID(fields, op.Parent); m != nil && m.Kind == "M" {
			return opening(m.end, deliversLabel), nil
		}
		return "", fmt.Errorf("select a live milestone as the parent of %s", op.Field)
	case branchField:
		section := 0
		for _, l := range markdown.Parse(d.source) {
			if l.Level == 2 {
				section++
			}
			if section == planStrategy {
				return opening(l.Offset+len(l.Raw), branchLabel), nil
			}
		}
		return "", fmt.Errorf("missing numbered plan section")
	}
	if !visibleLine(op.Name) || strings.ContainsAny(op.Name, "*`") {
		return "", fmt.Errorf("name the boundary on one visible line, without markup")
	}
	at, present, err := d.groupEnd(planDecisions, boundaryHeadings)
	if err != nil || !present {
		return "", fmt.Errorf("missing or ambiguous group %s in section %d", boundaryHeadings[0], planDecisions)
	}
	// A list stays tight, and it follows whatever prose opens the group.
	separator := "\n\n"
	at = len(bytes.TrimRight(d.source[:at], "\r\n"))
	if n := len(d.Boundaries); n > 0 {
		at, separator = fieldByID(fields, boundaryField+":"+d.Boundaries[n-1].Name).end, "\n"
	}
	return string(d.source[:at]) + ending(d.source, separator+"- **"+op.Name+"** — "+op.New) + string(d.source[at:]), nil
}
