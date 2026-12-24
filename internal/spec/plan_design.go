package spec

import (
	"regexp"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/markdown"
)

// The numbered sections of a plan that hold more than prose.
const (
	planSummary = iota + 1
	planDecisions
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
	partHeadings = []string{"### Parts", "### Partes"}
	riskHeadings = []string{"### Open risks", "### Riscos em aberto"}
	noOpenRisk   = []string{"None known.", "Nenhum conhecido."}

	boldStart = regexp.MustCompile(`^[*_]{2}\s*([^*_:]+?)\s*:?\s*[*_]{2}`)
	partStart = regexp.MustCompile("^- [*][*](?:`([^`]+)`|([^*`]+))[*][*] —(?: +(.*)|$)")
)

// PlanPart names one part of the project and its role in the design.
type PlanPart struct {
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
// the parts, the branch and the risks that stay open.
func (d *Document) readDesign(lines []markdown.Line) {
	section, group := 0, ""
	found := map[string]bool{}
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
		case section == planDecisions && slices.Contains(partHeadings, group) && listOpener(l) && !l.Nested:
			found[partHeadings[0]] = true
			d.addPart(l, lines[i+1:])
		case section == planStrategy && slices.Contains(riskHeadings, group):
			found[riskHeadings[0]] = true
			d.addOpenRisk(l, lines[i+1:])
		}
	}
	if d.header().value(statusLabel) == GateUnrecorded {
		// A plan from before Faber recorded approvals never answered these two.
		return
	}
	if !found[partHeadings[0]] {
		d.Incomplete(1, "section 2 with "+d.inLanguage(partHeadings)+" and one item for each part that carries the design")
	}
	if !found[riskHeadings[0]] {
		d.Incomplete(1, "section 3 with "+d.inLanguage(riskHeadings)+" and one item for each risk, or "+d.inLanguage(noOpenRisk))
	}
}

// inLanguage picks the English or the Portuguese form.
func (d *Document) inLanguage(forms []string) string {
	if d.portuguese() {
		return forms[1]
	}
	return forms[0]
}

// openingField reads - **Label** value from the first line under a heading. The
// list that opens there holds nothing else, and the same label further down,
// before the next heading, is misplaced.
func (d *Document) openingField(lines []markdown.Line, label string) (found *Rule) {
	opening := true
	for i, l := range lines {
		if l.Level > 0 {
			break
		}
		opening = opening && (l.List || l.Nested || l.Continued)
		if m := fieldStart.FindStringSubmatch(l.Raw); !l.List || m == nil || m[1] != label {
			d.checkFieldOpening(l, label, opening)
			continue
		}
		if i > 0 {
			d.Problem(l.Number, "field", "Keep one "+label+" field, on the first line under its heading")
			continue
		}
		found = d.fieldValue(l, label)
	}
	return found
}

// checkFieldOpening refuses the label in another form, and another item in the
// list that opens the part.
func (d *Document) checkFieldOpening(l markdown.Line, label string, opening bool) {
	switch m := boldStart.FindStringSubmatch(l.Raw); {
	case !l.List && m != nil && strings.EqualFold(m[1], label):
		d.Problem(l.Number, "field", "Write the field on one line as - **"+label+"** value")
	case opening && l.List && l.ItemLines > 0 && !looksTask.MatchString(l.Raw):
		d.Problem(l.Number, "field", "Only - **"+label+"** belongs in the list that opens this part. Write the rest as a paragraph or below it")
	}
}

func (d *Document) fieldValue(l markdown.Line, label string) *Rule {
	m := fieldLine.FindStringSubmatch(l.Raw)
	if m == nil || m[1] != label || l.ItemLines != 1 {
		d.Problem(l.Number, "field", "Write the field on one line as - **"+label+"** value")
		return nil
	}
	if markdown.EmptyInline(m[2]) || markdown.Empty(strings.TrimPrefix(l.WithLabels, label)) {
		d.Incomplete(l.Number, "the "+label+" field, or remove it")
	}
	return &Rule{Line: l.Number, Text: strings.TrimSpace(m[2])}
}

func (d *Document) addPart(l markdown.Line, rest []markdown.Line) {
	m := partStart.FindStringSubmatch(l.Raw)
	if m == nil {
		d.Problem(l.Number, "part", "Write each part as - **name** — what it does in the design")
		return
	}
	p := PlanPart{Name: m[1] + m[2], Text: paragraphValue(m[3], rest), Line: l.Number}
	if slices.ContainsFunc(d.Parts, func(other PlanPart) bool { return other.Name == p.Name }) {
		d.Problem(l.Number, "part", "Name each part once. Repeated "+p.Name)
		return
	}
	if _, role, _ := strings.Cut(l.WithLabels, " —"); markdown.Empty(role) || markdown.Empty(p.Name) {
		d.Incomplete(l.Number, "the part "+p.Name+" with its name and what it does")
	}
	d.Parts = append(d.Parts, p)
}

// The approval shows each open risk, so prose beside the list would go unread.
func (d *Document) addOpenRisk(l markdown.Line, rest []markdown.Line) {
	if l.Nested || l.Continued {
		return
	}
	text, item := strings.CutPrefix(l.Raw, "- ")
	switch {
	case slices.Contains(noOpenRisk, l.Raw) && len(d.OpenRisks) == 0:
		d.riskFree = true
		return
	case !l.List || !item || d.riskFree:
		d.Problem(l.Number, "risk", "Write each open risk as one item of a list, or "+d.inLanguage(noOpenRisk)+" alone")
		return
	case markdown.Empty(l.WithLabels):
		d.Incomplete(l.Number, "the open risk, or write "+d.inLanguage(noOpenRisk))
	}
	d.OpenRisks = append(d.OpenRisks, Rule{Line: l.Number, Text: paragraphValue(text, rest)})
}
