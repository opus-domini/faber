package spec

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/markdown"
)

var (
	trackStart       = regexp.MustCompile(`^\s*>\s*Track\s*:`)
	declaration      = regexp.MustCompile(`^- ((FR|NFR|AC|REF)-[0-9]{2,}): *(.*)$`)
	declarationStart = regexp.MustCompile(`^\s*(?:[-*+]|\d+[.)])\s+(FR|NFR|AC|REF)-`)
	milestone        = regexp.MustCompile(`^### (M[0-9]{2,}): *(.*)$`)
	checkbox         = regexp.MustCompile(`^- \[([ xX])\] (.+)$`)
	task             = regexp.MustCompile(`^((M[0-9]{2,})\.(TASK|VAL|CLOSE)[0-9]{2,})(?: \((AC-[0-9]{2,}(?:, *AC-[0-9]{2,})*)\))?: *(.*)$`)
	startsWithID     = regexp.MustCompile(`^\s*M[0-9]+\.`)
	startsMilestone  = regexp.MustCompile(`^\s*###\s+M[0-9]`)
	looksTask        = regexp.MustCompile(`^\s*(?:[-*+]|\d+[.)])\s*(?:\[[^]]{0,1}\](?:\s|$)|\[[^]]*\]\s*M[0-9]+\.|M[0-9]+\.)`)
)

func (d *Document) inspectRequirements(lines []markdown.Line) {
	var compact bool
	var tracks int
	for _, l := range lines {
		if !l.Quote || !trackStart.MatchString(l.Raw) {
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
	if tracks != 1 {
		d.Problem(1, "track", "Declare exactly one track")
	}
	d.CheckSections(lines, len(form(Requirements, compact, false).sections))
	d.findPurpose(lines)

	sections := map[string]int{"FR": 5, "NFR": 6, "AC": 7}
	if compact {
		sections = map[string]int{"FR": 2, "NFR": 2, "AC": 3}
	}
	d.declarations(lines, sections)
}

func (d *Document) declarations(lines []markdown.Line, sections map[string]int) {
	seen := map[string]bool{}
	section := 0
	for _, l := range lines {
		if l.Level == 2 {
			section++
		}
		if !l.List {
			continue
		}
		prefix := declarationStart.FindStringSubmatch(l.Raw)
		if prefix == nil || sections[prefix[1]] == 0 {
			continue
		}
		parts := declaration.FindStringSubmatch(l.Raw)
		if parts == nil {
			d.Problem(l.Number, "requirement", "Use - "+prefix[1]+"-01: followed by a description")
			continue
		}
		id, kind := parts[1], parts[2]
		if seen[id] {
			d.Problem(l.Number, "duplicate", "Duplicate "+id)
		}
		if sections[kind] != section {
			d.Problem(l.Number, "location", "Move "+id+" to its numbered section")
		}
		if markdown.Empty(parts[3]) {
			d.Incomplete(l.Number, id)
		}
		seen[id], seen[kind] = true, true
		if kind == "AC" {
			d.Criteria = append(d.Criteria, id)
			d.Declarations = append(d.Declarations, Passage{id, parts[3], l.Number})
		}
	}
	for _, kind := range slices.Sorted(maps.Keys(sections)) {
		if !seen[kind] {
			d.Incomplete(1, "at least one "+kind+" declaration")
		}
	}
}

// Item locates one editable task or one human-owned integration check.
type Item struct {
	ID       string   `json:"id,omitempty"`
	Text     string   `json:"text"`
	Line     int      `json:"line"`
	Checked  bool     `json:"checked"`
	Criteria []string `json:"criteria,omitempty"`
	offset   int
}

func (d *Document) inspectPlan(lines []markdown.Line, scope *Document) {
	section := 0
	current := ""
	seen := map[string]bool{}
	for _, l := range lines {
		if l.Level == 2 {
			section++
			current = ""
		}
		if section == 5 && l.Level == 3 && startsMilestone.MatchString(l.Raw) {
			parts := milestone.FindStringSubmatch(l.Raw)
			if parts == nil {
				d.Problem(l.Number, "milestone", "Expected ### M01: title")
				current = ""
				continue
			}
			current = parts[1]
			d.Milestones = append(d.Milestones, Passage{current, parts[2], l.Number})
			if markdown.Empty(parts[2]) {
				d.Incomplete(l.Number, current)
			}
			if seen[current] {
				d.Problem(l.Number, "duplicate", "Duplicate "+current)
			}
			seen[current] = true
		}
		if looksTask.MatchString(l.Raw) && !l.Quote {
			d.addItem(l, current, section, seen)
		}
	}
	d.checkMilestones(lines)
	d.coverage(scope)
	d.readEvidence(lines)
	if len(d.Final) == 0 {
		d.Incomplete(1, "final integration checks")
	}
}

func (d *Document) addItem(l markdown.Line, current string, section int, seen map[string]bool) {
	parts := checkbox.FindStringSubmatch(l.Raw)
	if !l.List || parts == nil {
		d.Problem(l.Number, "checkbox", "Expected - [ ] or - [x] at the top level")
		return
	}
	item := Item{Line: l.Number, Checked: parts[1] != " ", Text: parts[2], offset: l.Offset + 3}
	fields := task.FindStringSubmatch(parts[2])
	if section == 6 && !startsWithID.MatchString(parts[2]) {
		if markdown.Empty(item.Text) {
			d.Incomplete(l.Number, "the final check")
		}
		d.Final = append(d.Final, item)
		return
	}
	if fields == nil || fields[2] != current {
		d.Problem(l.Number, "task", "Use a unique TASK, VAL or CLOSE ID under its own milestone")
		return
	}
	item.ID, item.Text = fields[1], fields[5]
	if seen[item.ID] {
		d.Problem(l.Number, "duplicate", "Duplicate "+item.ID)
	}
	seen[item.ID] = true
	if markdown.Empty(item.Text) {
		d.Incomplete(l.Number, item.ID)
	}
	if (fields[3] == "VAL") != (fields[4] != "") {
		d.Problem(l.Number, "trace", "Only VAL items require an (AC-01) reference")
	}
	if fields[4] != "" {
		for ref := range strings.SplitSeq(fields[4], ",") {
			id := strings.TrimSpace(ref)
			if slices.Contains(item.Criteria, id) {
				d.Problem(l.Number, "duplicate", "Repeated validation reference "+id)
			}
			item.Criteria = append(item.Criteria, id)
		}
	}
	d.Items = append(d.Items, item)
}

func (d *Document) coverage(scope *Document) {
	if !scope.Valid() {
		d.Problem(1, "requirements", "Check the requirements before tracing criteria")
		return
	}
	if len(d.Items) == 0 {
		d.Incomplete(1, "a milestone checklist")
	}
	covered := map[string]bool{}
	for _, item := range d.Items {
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
	open := map[string]bool{}
	for _, item := range d.Items {
		m := milestoneOf(item.ID)
		kind := strings.TrimRight(item.ID, "0123456789")
		types[kind] = true
		if !item.Checked && kind != m+".CLOSE" {
			open[m] = true
		}
	}
	for _, l := range lines {
		parts := milestone.FindStringSubmatch(l.Raw)
		if l.Level != 3 || parts == nil {
			continue
		}
		for _, kind := range []string{".TASK", ".VAL", ".CLOSE"} {
			if !types[parts[1]+kind] {
				d.Incomplete(l.Number, parts[1]+kind+" checklist")
			}
		}
	}
	for _, item := range d.Items {
		if item.Checked && strings.Contains(item.ID, ".CLOSE") && open[milestoneOf(item.ID)] {
			d.Problem(item.Line, "closure", "Open tasks or validations require an open milestone closure")
		}
	}
}
