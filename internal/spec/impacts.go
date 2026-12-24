package spec

import (
	"regexp"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/markdown"
)

// Impact is an expected consequence, with optional links to its source
// rules. Line and EndLine span its opening paragraph, inclusive.
type Impact struct {
	ID      string   `json:"id"`
	Area    string   `json:"area,omitempty"`
	Text    string   `json:"text"`
	Line    int      `json:"line"`
	EndLine int      `json:"end_line"`
	Sources []string `json:"sources"`
}

// Unreadable distinguishes a failed read from a missing or invalid record.
const Unreadable = "unreadable"

// noImpacts labels the reason that stands in place of every impact.
const (
	noImpacts   = "No impacts"
	addressedBy = "Addressed by"
)

var (
	impactStart       = regexp.MustCompile(listPrefix + `(?i:IMP(?:[-_][^:(),\s]*|\s+[-_]?\s*[0-9]+)\s*(?:[:(]|$)|[*_]*No\s+impacts\b)`)
	impactDeclaration = regexp.MustCompile(`^- (IMP-[0-9]{2,})(?: \((` + localTargets + `)\))?: *(.*)$`)
	impactArea        = regexp.MustCompile(`^\*\*([^*]*)\*\* —(?: +(.*)|$)`)
	impactBoundary    = regexp.MustCompile(`(?i)^(?:risks?|riscos?|questions|questões|decisions|decisões)(?:\s|$)`)
)

func isImpact(l markdown.Line) bool {
	return listOpener(l) && impactStart.MatchString(l.Raw)
}

// A compact record shares its last section with risks and choices. Once one
// starts, a later subheading cannot reopen the impact area.
func (d *Document) readImpacts(lines []markdown.Line, compact bool) {
	want := 8
	if compact {
		want = 4
	}
	section, heading := 0, 1
	closed := false
	for i, l := range lines {
		if l.Level == 2 {
			section++
			if section == want {
				heading = l.Number
			}
		}
		if compact && section == want && startsImpactNeighbor(l) {
			closed = true
		}
		if !isImpact(l) {
			continue
		}
		if section != want || closed || l.ItemLines == 0 {
			d.Problem(l.Number, "location", "Place impacts at the start of the line in "+d.place(impactKind)+", before risks and choices")
			continue
		}
		d.addImpact(lines[i : i+l.ItemLines])
	}
	if len(d.Impacts) == 0 && d.NoImpacts == nil {
		d.Incomplete(heading, "an expected impact or give a reason with - **"+noImpacts+"** reason")
	}
}

func startsImpactNeighbor(l markdown.Line) bool {
	return l.Level == 3 && impactBoundary.MatchString(strings.TrimSpace(l.WithLabels)) ||
		l.Level == 4 && choiceHeading.MatchString(l.Raw) ||
		l.List && strings.HasPrefix(l.Raw, "- RISK-")
}

func (d *Document) readNoImpacts(l markdown.Line, reason string) {
	if d.NoImpacts != nil || len(d.Impacts) != 0 {
		d.Problem(l.Number, "impact", "Use a single reason for no impacts in place of all impact declarations")
		return
	}
	d.NoImpacts = &Rule{Line: l.Number, Text: reason}
	if markdown.Empty(strings.TrimPrefix(l.WithLabels, noImpacts)) {
		d.Incomplete(l.Number, "the reason for no impacts")
	}
}

func (d *Document) addImpact(lines []markdown.Line) {
	l := lines[0]
	if m := fieldLine.FindStringSubmatch(l.Raw); m != nil && m[1] == noImpacts {
		d.readNoImpacts(l, paragraphValue(m[2], lines[1:]))
		return
	}
	parts := impactDeclaration.FindStringSubmatch(l.Raw)
	if parts == nil {
		d.Problem(l.Number, "impact", "Use - IMP-01 (FR-01): **Area** — consequence, or - **"+noImpacts+"** reason alone")
		return
	}
	if d.NoImpacts != nil {
		d.Problem(l.Number, "impact", "Remove the reason for no impacts before declaring "+parts[1])
	}
	d.claimID(parts[1], l.Number)
	impact := Impact{ID: parts[1], Text: paragraphValue(parts[3], lines[1:]), Line: l.Number, EndLine: l.Number, Sources: []string{}}
	for _, next := range lines[1:] {
		if !next.Continued {
			break
		}
		impact.EndLine = next.Number
	}
	area := impactArea.FindStringSubmatch(impact.Text)
	if area != nil {
		impact.Area, impact.Text = strings.TrimSpace(area[1]), strings.TrimSpace(area[2])
		if markdown.EmptyInline(impact.Area) {
			d.Incomplete(l.Number, "the area of "+impact.ID)
		}
	}
	if markdown.EmptyInline(impact.Text) || emptyImpactText(l, area != nil) {
		d.Incomplete(l.Number, impact.ID)
	}
	if parts[2] != "" {
		impact.Sources = d.distinctTargets(l.Number, parts[2])
		for _, id := range impact.Sources {
			if d.Rules[id].Line == 0 {
				d.Problem(l.Number, "impact", "Expected an active FR or NFR source for "+impact.ID+", got "+id)
				continue
			}
			d.scopeLink(id, "Source of", impact.ID, l.Number)
		}
	}
	d.Impacts = append(d.Impacts, impact)
}

// The area is a label, never evidence of a description. Use the visible
// paragraph, so hidden comments and inline markup cannot fill a placeholder.
func emptyImpactText(l markdown.Line, area bool) bool {
	_, text, _ := strings.Cut(l.WithLabels, ":")
	if area {
		_, text, _ = strings.Cut(text, " —")
	}
	return markdown.Empty(text)
}

// waits tells whether the owner still has to decide on a record.
func (r Report) waits(kind string) bool {
	return slices.Contains([]string{GatePending, GateReopened}, r.Approval(kind).State)
}

// findUnaddressed lists on the plan the impacts that no task answers.
func (r Report) findUnaddressed() {
	scope, plan := r.Records[Requirements], r.Records[Plan]
	if scope.ImpactPlan != "complete" || !r.waits(Plan) {
		return
	}
	for _, i := range scope.Impacts {
		if !slices.ContainsFunc(scope.ScopeLinks[i.ID], func(l ChoiceLink) bool { return l.Relation == addressedBy }) {
			plan.Unaddressed = append(plan.Unaddressed, i)
		}
	}
}

func (d *Document) hasImpact(id string) bool {
	return slices.ContainsFunc(d.Impacts, func(i Impact) bool { return i.ID == id })
}

// Only a complete plan can establish that no task responds. Do this before
// a bad execution log withholds the marks and items used for progress.
func (d *Document) traceImpacts(plan *Document) {
	if !d.Valid() {
		return
	}
	switch plan.State {
	case markdown.Absent:
		d.ImpactPlan = "missing"
	case markdown.Partial, Unreadable:
		d.ImpactPlan = plan.State
	case markdown.Recognized:
		d.ImpactPlan = "complete"
		for _, task := range plan.Items {
			for _, id := range task.Impacts {
				d.scopeLink(id, addressedBy, task.ID, task.Line)
			}
		}
	default:
		d.ImpactPlan = markdown.Invalid
	}
}
