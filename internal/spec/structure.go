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
	trackStart       = regexp.MustCompile(`^\s*>\s*Track\s*:`)
	declaration      = regexp.MustCompile(`^- ((FR|NFR|AC|REF)-[0-9]{2,})(?: \((` + localTargets + `)\))?: *(.*)$`)
	declarationStart = regexp.MustCompile(`^\s*(?:[-*+]|\d+[.)])\s+(FR|NFR|AC|REF)-`)
	milestone        = regexp.MustCompile(`^### (M[0-9]{2,}): *(.*)$`)
	finalCheck       = regexp.MustCompile(`^(FINAL[0-9]{2,}): *(.*)$`)
	task             = regexp.MustCompile(`^((M[0-9]{2,})\.(TASK|VAL|CLOSE)[0-9]{2,})(?: \(((?:AC|IMP)-[0-9]{2,}(?:, *(?:AC|IMP)-[0-9]{2,})*)\))?: *(.*)$`)

	startsMilestone = regexp.MustCompile(`^\s*###\s+M[0-9]`)
	looksTask       = regexp.MustCompile(`^\s*(?:[-*+]|\d+[.)])\s*(?:\[[^]]{0,1}\](?:\s|$)|\[[^]]*\]\s*M[0-9]+\.|M[0-9]+\.|FINAL[0-9]+)`)
)

func (d *Document) inspectRequirements(lines []markdown.Line) {
	if len(lines) != 0 && lines[0].Level == 1 {
		lines = lines[1:]
	}
	compact := d.requirementsHeader(lines)
	d.CheckSections(lines, len(form(Requirements, compact, false).sections))
	d.findPurpose(lines)
	d.draft = &draftFacts{lines: lines, compact: compact}

	sections := map[string]int{"FR": 5, "NFR": 6, "AC": 7}
	if compact {
		sections = map[string]int{"FR": 2, "NFR": 2, "AC": 3}
	}
	d.Rules = make(map[string]Rule)
	d.readScope(lines, compact)
	d.declarations(lines, sections)
	d.readImpacts(lines, compact)
	d.checkResponses()
	d.readChoices(lines, len(form(Requirements, compact, false).sections), false)
}

// Only the first paragraph of the opening quotation carries v6 metadata.
// The editor checks for ambiguity in the whole block separately.
func (d *Document) requirementsHeader(lines []markdown.Line) bool {
	var compact bool
	var tracks int
	for i, l := range lines {
		if !l.Quote || i > 0 && !l.Continued {
			break
		}
		if strings.HasPrefix(l.Raw, "> Decision: ") {
			if d.Decision != "" {
				d.Problem(l.Number, "decision", "Duplicate decision")
				continue
			}
			d.Decision = strings.TrimPrefix(l.Raw, "> Decision: ")
		}
		if !trackStart.MatchString(l.Raw) {
			continue
		}
		tracks++
		switch l.Raw {
		case "> Track: standard (compact)":
			compact = true
		case "> Track: standard", "> Track: architectural":
		default:
			d.Problem(l.Number, "track", "Choose standard, standard (compact) or architectural")
		}
	}
	if markdown.Empty(d.Decision) {
		d.Incomplete(1, "the decision status")
	}
	if tracks != 1 {
		d.Problem(1, "track", "Declare exactly one track")
	}
	return compact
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
			d.Problem(l.Number, "requirement", "Use - "+prefix[1]+"-01: followed by a description")
			continue
		}
		id, kind := parts[1], parts[2]
		d.claimID(id, l.Number)
		if sections[kind] != section {
			d.Problem(l.Number, "location", "Move "+id+" to its numbered section")
		}
		seen[kind] = true
		if kind == "AC" {
			d.addCriterion(lines[i:i+l.ItemLines], id, parts[3], parts[4])
			i += l.ItemLines - 1
			continue
		}
		d.addRequirement(lines[i:i+l.ItemLines], kind, id, parts[3], parts[4])
	}
	for _, kind := range slices.Sorted(maps.Keys(sections)) {
		if !seen[kind] {
			d.Incomplete(1, "at least one "+kind+" declaration")
		}
	}
}

// Item locates a plan declaration. Inspection joins its state from the verified execution log.
type Item struct {
	Phase   string `json:"phase,omitempty"`
	anchor  string
	ID      string `json:"id,omitempty"`
	Text    string `json:"text"`
	Line    int    `json:"line"`
	Checked bool   `json:"checked"`
	// Mark is the line of the checkbox in execution.md, or zero without one.
	Mark     int      `json:"-"`
	Criteria []string `json:"criteria,omitempty"`
	Impacts  []string `json:"impacts,omitempty"`
}

func (d *Document) inspectPlan(lines []markdown.Line, scope *Document) {
	section := 0
	current, anchor, phase := "", "", ""
	anchors := map[string]bool{}
	subsection := 0
	for _, l := range lines {
		if l.Level == 2 {
			section++
			if l.Raw == "## Evidence" {
				d.Problem(l.Number, "evidence", "Record results in execution.md")
			}
			current = ""
		}
		if section == 5 && l.Level == 3 && startsMilestone.MatchString(l.Raw) {
			current = d.addMilestone(l)
			subsection = 0
		}
		if current != "" {
			subsection = d.checkItemGroup(l, current, subsection)
			if l.Level == 4 {
				anchor = headingAnchor(strings.TrimPrefix(l.Raw, "#### "))
				anchors[anchor] = true
			}
		}
		if section == 6 && l.Level == 3 {
			phase = strings.TrimPrefix(l.Raw, "### ")
			anchor = headingAnchor(phase)
			if anchors[anchor] {
				d.Problem(l.Number, "phase", "Give each final phase a distinct heading")
			}
			anchors[anchor] = true
		}
		if looksTask.MatchString(l.Raw) && !l.Quote {
			d.addItem(l, current, section, Item{Line: l.Number, anchor: anchor, Phase: phase})
		}
	}
	d.checkMilestones(lines)
	d.coverage(scope)
	if len(d.Final) == 0 {
		d.Incomplete(1, "final integration checks")
	}
}

func headingAnchor(title string) string {
	return strings.ReplaceAll(strings.ToLower(title), " ", "-")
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

func (d *Document) addItem(l markdown.Line, current string, section int, item Item) {
	text, ok := strings.CutPrefix(l.Raw, "- ")
	if !l.List || !ok || strings.HasPrefix(text, "[") {
		d.Problem(l.Number, "checkbox", "Declare a top-level item by ID without a checkbox")
		return
	}
	if strings.HasSuffix(strings.TrimSpace(text), ":") {
		d.Problem(l.Number, "title", "Give the item a self-contained title before its details")
	}
	if section == 6 {
		if !validPhase.MatchString(item.Phase) {
			d.Problem(l.Number, "phase", "Group final checks under a named phase such as ### Local")
		}
		d.addFinal(l, item, text)
		return
	}
	fields := task.FindStringSubmatch(text)
	if fields == nil || fields[2] != current {
		d.Problem(l.Number, "task", "Use a unique TASK, VAL or CLOSE ID under its own milestone")
		return
	}
	item.ID, item.Text = fields[1], fields[5]
	d.claimID(item.ID, item.Line)
	if markdown.EmptyInline(item.Text) || emptyDescription(l) {
		d.Incomplete(l.Number, item.ID)
	}
	d.readItemLinks(&item, fields[3], fields[4])
	d.Items = append(d.Items, item)
}

func (d *Document) readItemLinks(item *Item, kind, targets string) {
	if kind == "VAL" && targets == "" {
		d.Problem(item.Line, "trace", "A VAL item requires an (AC-01) reference")
	}
	if targets != "" {
		for _, id := range d.distinctTargets(item.Line, targets) {
			switch {
			case kind == "TASK" && strings.HasPrefix(id, "IMP-"):
				item.Impacts = append(item.Impacts, id)
			case kind == "VAL" && strings.HasPrefix(id, "AC-"):
				item.Criteria = append(item.Criteria, id)
			default:
				d.Problem(item.Line, "trace", "Only TASK can address impacts and only VAL can reference criteria")
			}
		}
	}
}

func (d *Document) addFinal(l markdown.Line, item Item, text string) {
	parts := finalCheck.FindStringSubmatch(text)
	if parts == nil {
		d.Problem(item.Line, "final", "Use - FINAL01: followed by a description")
		return
	}
	item.ID, item.Text = parts[1], parts[2]
	d.claimID(item.ID, item.Line)
	if markdown.EmptyInline(item.Text) || emptyDescription(l) {
		d.Incomplete(item.Line, item.ID)
	}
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

func (d *Document) addMilestone(l markdown.Line) string {
	parts := milestone.FindStringSubmatch(l.Raw)
	if parts == nil {
		d.Problem(l.Number, "milestone", "Expected ### M01: title")
		return ""
	}
	current := parts[1]
	d.Milestones = append(d.Milestones, Passage{current, parts[2], l.Number})
	if markdown.EmptyInline(parts[2]) || emptyDescription(l) {
		d.Incomplete(l.Number, current)
	}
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

func (d *Document) addRequirement(lines []markdown.Line, kind, id, refs, text string) {
	l := lines[0]
	if kind == "REF" {
		if markdown.EmptyInline(text) || emptyDescription(l) {
			d.Incomplete(l.Number, id)
		}
		d.References = append(d.References, id)
	} else {
		if emptyDescription(l) {
			d.Incomplete(l.Number, id)
		}
		d.Rules[id] = Rule{Line: l.Number, Text: paragraphValue(text, lines[1:])}
	}
	if refs == "" {
		return
	}
	for _, goal := range d.distinctTargets(l.Number, refs) {
		if kind == "REF" || !d.hasScope(goal, "G") {
			d.Problem(l.Number, "coverage", "Link "+id+" only to declared goals")
			continue
		}
		d.scopeLink(id, "Supports", goal, l.Number)
		d.scopeLink(goal, "Supported by", id, l.Number)
	}
}
