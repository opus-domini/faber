package spec

import (
	"cmp"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/markdown"
)

var (
	validPhase       = regexp.MustCompile(`^[\pL\d]+(?:[ -][\pL\d]+)*$`)
	declaration      = regexp.MustCompile(`^- ((FR|NFR|AC|REC|REF)-[0-9]{2,})(?: \((` + localTargets + `)\))?: *(.*)$`)
	declarationStart = regexp.MustCompile(`^\s*(?:[-*+]|\d+[.)])\s+(FR|NFR|AC|REC|REF)-`)
	milestone        = regexp.MustCompile(`^### (M[0-9]{2,}): *(.*)$`)
	finalCheck       = regexp.MustCompile(`^(FINAL[0-9]{2,}): *(.*)$`)
	task             = regexp.MustCompile(`^((M[0-9]{2,})\.(TASK|VAL|CLOSE)[0-9]{2,})(?: \(((?:AC|IMP)-[0-9]{2,}(?:, *(?:AC|IMP)-[0-9]{2,})*)\))?: *(.*)$`)

	startsMilestone = regexp.MustCompile(`^\s*###\s+M[0-9]`)
	checkbox        = regexp.MustCompile(`^\s*(?:[-*+]|\d+[.)])\s*\[`)
	looksTask       = regexp.MustCompile(`^\s*(?:[-*+]|\d+[.)])\s*(?:\[[^]]{0,1}\](?:\s|$)|\[[^]]*\]\s*M[0-9]+\.|M[0-9]+\.|FINAL[0-9]+)`)
)

func (d *Document) inspectRequirements(lines []markdown.Line) {
	if len(lines) != 0 && lines[0].Level == 1 {
		lines = lines[1:]
	}
	compact := d.header().value(trackLabel) == compactTrack
	f := form(Requirements, compact, d.portuguese())
	d.CheckSections(lines, f.sections)
	d.findPurpose(lines)

	sections := map[string]int{"FR": 5, guaranteeKind: 6, "AC": 7}
	if compact {
		sections = map[string]int{"FR": 2, guaranteeKind: 2, "AC": 3}
	}
	d.Rules = make(map[string]Rule)
	d.readScope(lines, compact)
	d.declarations(lines, sections)
	d.readImpacts(lines, compact)
	d.checkResponses()
	d.readChoices(lines, len(f.sections), false)
	d.checkOpenings(Requirements, lines, compact)
}

// A Setext underline makes a list item's first paragraph a heading. Its
// top-level marker still needs a diagnostic at the declaration itself.
func declarationCandidate(l markdown.Line) bool {
	return l.ItemLines > 0 || l.Nested && !l.Continued && strings.HasPrefix(l.Raw, "- ")
}

func (d *Document) declarations(lines []markdown.Line, sections map[string]int) {
	seen := map[string]bool{}
	section := 0
	for i := 0; i < len(lines); i++ {
		l := lines[i]
		if l.Level == 2 {
			section++
		}
		if acceptance := sections["AC"]; acceptance != 0 && section == acceptance {
			d.checkCriterionBoundary(l)
		}
		prefix := declarationStart.FindStringSubmatch(l.Raw)
		if prefix == nil || sections[prefix[1]] == 0 || !declarationCandidate(l) {
			continue
		}
		parts := declaration.FindStringSubmatch(l.Raw)
		if l.ItemLines == 0 || parts == nil {
			d.Problem(l.Number, "requirement", declarationForm(prefix[1]))
			continue
		}
		id, kind := parts[1], parts[2]
		d.claimID(id, l.Number)
		if sections[kind] != section {
			d.Problem(l.Number, "location", "Move "+id+" to "+d.place(kind))
		}
		seen[kind] = true
		d.declare(lines[i:i+l.ItemLines], kind, id, parts[3], parts[4])
		if kind == "AC" {
			i += l.ItemLines - 1
		}
	}
	d.requireKinds(slices.Sorted(maps.Keys(sections)), seen)
}

// requireKinds wants one item of each family. A research can rest on the code of
// the project alone, which needs no ID, and no change owes a guarantee of its own.
func (d *Document) requireKinds(kinds []string, seen map[string]bool) {
	for _, kind := range kinds {
		if !seen[kind] && kind != referenceKind && kind != guaranteeKind {
			d.Incomplete(1, "at least one "+kind+" declaration")
		}
	}
}

func (d *Document) declare(lines []markdown.Line, kind, id, refs, text string) {
	switch kind {
	case "AC":
		d.addCriterion(lines, id, refs, text)
	case recommendationKind:
		d.addRecommendation(lines, id, refs, text)
	case referenceKind:
		d.addReference(lines, id, refs, text)
	default:
		d.addRequirement(lines, id, refs, text)
	}
}

func declarationForm(kind string) string {
	if kind == recommendationKind {
		return "Use - REC-01 (REF-01): **" + fixWord + "** — title"
	}
	return "Use - " + kind + "-01: followed by a description"
}

// Item locates a plan declaration. Inspection joins its state from the verified execution log.
type Item struct {
	Phase   string `json:"phase,omitempty"`
	ID      string `json:"id,omitempty"`
	Text    string `json:"text"`
	Line    int    `json:"line"`
	Checked bool   `json:"checked"`
	// Mark is the line of the checkbox in execution.md, or zero without one.
	Mark int `json:"-"`
	// Outcome is the last word of the evidence about the item, and Entry is
	// where it stands. Both are empty while nothing was recorded.
	Outcome  string   `json:"outcome,omitempty"`
	Entry    string   `json:"entry,omitempty"`
	Criteria []string `json:"criteria,omitempty"`
	Impacts  []string `json:"impacts,omitempty"`
}

func (d *Document) inspectPlan(lines []markdown.Line, scope *Document) {
	section := 0
	current, phase := "", ""
	phases := map[string]bool{}
	subsection := 0
	for i, l := range lines {
		if l.Level == 2 {
			section++
			if l.Raw == "## Evidence" {
				d.Problem(l.Number, "evidence", "Record results in execution.md")
			}
			current = ""
		}
		if section == planMilestones && l.Level == 3 && startsMilestone.MatchString(l.Raw) {
			current = d.addMilestone(l, lines[i+1:])
			subsection = 0
		}
		if current != "" {
			subsection = d.checkItemGroup(l, current, subsection)
		}
		if section == planFinal && l.Level == 3 {
			phase = strings.TrimPrefix(l.Raw, "### ")
			if phases[strings.ToLower(phase)] {
				d.Problem(l.Number, "phase", "Give each final phase a distinct heading")
			}
			phases[strings.ToLower(phase)] = true
		}
		if looksTask.MatchString(l.Raw) && !l.Quote {
			d.addItem(lines[i:], current, section, Item{Line: l.Number, Phase: phase})
		}
	}
	d.checkMilestones(lines)
	d.coverage(scope)
	if len(d.Final) == 0 {
		d.Incomplete(1, "final integration checks")
	}
}

func (d *Document) checkItemGroup(l markdown.Line, current string, subsection int) int {
	if l.Level == 4 {
		title := strings.TrimPrefix(l.Raw, "#### "+current+" ")
		if !strings.HasPrefix(l.Raw, "#### "+current+" ") || subsection >= len(milestoneKinds) || (title != milestoneHeadings(false)[subsection] && title != milestoneHeadings(true)[subsection]) {
			d.Problem(l.Number, "group", "Group tasks, validations and closure criteria under their own headings in order")
		}
		return subsection + 1
	}
	if l.List {
		fields := task.FindStringSubmatch(strings.TrimPrefix(l.Raw, "- "))
		if fields != nil && subsection != slices.Index(milestoneKinds, fields[3])+1 {
			d.Problem(l.Number, "group", "Place "+fields[1]+" under its own level-four heading")
		}
	}
	return subsection
}

func (d *Document) addItem(lines []markdown.Line, current string, section int, item Item) {
	l := lines[0]
	text, ok := strings.CutPrefix(l.Raw, "- ")
	switch boxed := checkbox.MatchString(l.Raw); {
	case boxed:
		d.Problem(l.Number, "checkbox", "Remove the checkbox. The plan says what to do, and execution.md says what is done")
		return
	case !l.List || !ok:
		d.Problem(l.Number, "location", "Start the item at the beginning of the line, as - M01.TASK01: title")
		return
	}
	if strings.HasSuffix(strings.TrimSpace(text), ":") {
		d.Problem(l.Number, "title", "Give the item a self-contained title before its details")
	}
	if section == planFinal {
		if !validPhase.MatchString(item.Phase) {
			d.Problem(l.Number, "phase", "Group final checks under a named phase such as ### Local")
		}
		d.addFinal(lines, item, text)
		return
	}
	fields := task.FindStringSubmatch(text)
	switch {
	case fields == nil:
		d.Problem(l.Number, "task", "Write the item as - M01.TASK01: title, - M01.VAL01 (AC-01): title or - M01.CLOSE01: title")
		return
	case fields[2] != current:
		d.Problem(l.Number, "task", "Move "+fields[1]+" under the heading of "+fields[2])
		return
	}
	item.ID, item.Text = fields[1], fields[5]
	d.claimID(item.ID, item.Line)
	if markdown.EmptyInline(item.Text) || emptyDescription(l) {
		d.Incomplete(l.Number, item.ID)
	}
	d.checkFirstLine(l.Number, item.ID, item.Text, wraps(lines))
	d.readItemLinks(&item, fields[3], fields[4])
	d.Items = append(d.Items, item)
}

func (d *Document) readItemLinks(item *Item, kind, targets string) {
	if kind == validationKind && targets == "" {
		d.Problem(item.Line, "trace", "A VAL item requires an (AC-01) reference")
	}
	if targets != "" {
		for _, id := range d.distinctTargets(item.Line, targets) {
			switch {
			case kind == "TASK" && strings.HasPrefix(id, "IMP-"):
				item.Impacts = append(item.Impacts, id)
			case kind == validationKind && strings.HasPrefix(id, "AC-"):
				item.Criteria = append(item.Criteria, id)
			default:
				d.Problem(item.Line, "trace", "Only TASK can address impacts and only VAL can reference criteria")
			}
		}
	}
}

func (d *Document) addFinal(lines []markdown.Line, item Item, text string) {
	parts := finalCheck.FindStringSubmatch(text)
	if parts == nil {
		d.Problem(item.Line, "final", "Use - FINAL01: followed by a description")
		return
	}
	item.ID, item.Text = parts[1], parts[2]
	d.claimID(item.ID, item.Line)
	if markdown.EmptyInline(item.Text) || emptyDescription(lines[0]) {
		d.Incomplete(item.Line, item.ID)
	}
	d.checkFirstLine(item.Line, item.ID, item.Text, wraps(lines))
	d.Final = append(d.Final, item)
}

func (d *Document) coverage(scope *Document) {
	if !scope.Valid() {
		d.Problem(1, "requirements", "Check the requirements before tracing criteria")
		return
	}
	if len(d.Items) == 0 {
		d.Incomplete(1, "milestone items")
	}
	covered := map[string]bool{}
	for _, item := range d.Items {
		for _, id := range item.Impacts {
			if !scope.hasImpact(id) {
				d.Problem(item.Line, "unknown_impact", "No active impact declaration for "+id)
			}
		}
		for _, id := range item.Criteria {
			if !slices.Contains(scope.Criteria, id) {
				d.Problem(item.Line, "unknown_ac", "No declaration for "+id)
			}
			covered[id] = true
		}
	}
	for _, id := range scope.Criteria {
		if !covered[id] {
			d.Problem(1, "uncovered_ac", fmt.Sprintf("Add a validation for %s", id))
		}
	}
}

func (d *Document) checkMilestones(lines []markdown.Line) {
	types := map[string]bool{}
	for _, item := range d.Items {
		kind := strings.TrimRight(item.ID, "0123456789")
		types[kind] = true
	}
	for _, l := range lines {
		parts := milestone.FindStringSubmatch(l.Raw)
		if l.Level != 3 || parts == nil {
			continue
		}
		for _, kind := range milestoneKinds {
			if !types[parts[1]+"."+kind] {
				d.Incomplete(l.Number, parts[1]+"."+kind+" items")
			}
		}
	}
}

func (d *Document) addCriterion(lines []markdown.Line, id, refs, text string) {
	l := lines[0]
	if markdown.EmptyInline(text) || emptyDescription(l) {
		d.Incomplete(l.Number, id)
	}
	d.checkFirstLine(l.Number, id, text, wraps(lines))
	if d.Coverage == nil {
		d.Coverage = map[string][]string{}
	}
	for ref := range strings.SplitSeq(refs, ",") {
		ref = strings.TrimSpace(ref)
		if d.Rules[ref].Line == 0 || slices.Contains(d.Coverage[id], ref) {
			d.Problem(l.Number, "coverage", "Link "+id+" to distinct declared FR or NFR IDs")
			continue
		}
		d.Coverage[id] = append(d.Coverage[id], ref)
	}
	d.Criteria = append(d.Criteria, id)
	c := Criterion{
		ID: id, Text: text, Line: l.Number, Requirements: d.Coverage[id],
		Constraints: []Clause{}, Scenarios: []Scenario{}, Notes: []Clause{},
	}
	d.readCriterion(&c, lines[1:])
	d.Declarations = append(d.Declarations, c)
}

func (d *Document) addMilestone(l markdown.Line, rest []markdown.Line) string {
	parts := milestone.FindStringSubmatch(l.Raw)
	if parts == nil {
		d.Problem(l.Number, "milestone", "Expected ### M01: title")
		return ""
	}
	current := parts[1]
	d.Milestones = append(d.Milestones, Milestone{Passage{current, parts[2], l.Number}, d.openingField(rest, deliversLabel)})
	if markdown.EmptyInline(parts[2]) || emptyDescription(l) {
		d.Incomplete(l.Number, current)
	}
	d.checkFirstLine(l.Number, current, parts[2], false)
	d.claimID(current, l.Number)
	return current
}

// RuleLocation locates an ID in its owning record.
type RuleLocation struct {
	ID   string `json:"id"`
	Line int    `json:"line"`
}

func (d *Document) findUncoveredRules() {
	linked := make(map[string]bool)
	for _, ids := range d.Coverage {
		for _, id := range ids {
			linked[id] = true
		}
	}
	for id, rule := range d.Rules {
		if !linked[id] {
			d.UncoveredRules = append(d.UncoveredRules, RuleLocation{id, rule.Line})
		}
	}
	slices.SortFunc(d.UncoveredRules, func(a, b RuleLocation) int { return cmp.Compare(a.Line, b.Line) })
}

// Rule locates a requirement and preserves its opening paragraph, excluding
// later notes, nested examples and the next declaration.
type Rule struct {
	Line int    `json:"line"`
	Text string `json:"text"`
}

func (d *Document) addRequirement(lines []markdown.Line, id, refs, text string) {
	l := lines[0]
	if emptyDescription(l) {
		d.Incomplete(l.Number, id)
	}
	d.Rules[id] = Rule{Line: l.Number, Text: paragraphValue(text, lines[1:])}
	if refs == "" {
		return
	}
	for _, goal := range d.distinctTargets(l.Number, refs) {
		if !d.hasScope(goal, "G") {
			d.Problem(l.Number, "coverage", "Link "+id+" only to declared goals")
			continue
		}
		d.scopeLink(id, supports, goal, l.Number)
		d.scopeLink(goal, "Supported by", id, l.Number)
	}
}
