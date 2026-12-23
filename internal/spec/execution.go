package spec

import (
	"fmt"
	"html"
	"slices"
	"strings"
	"time"

	"github.com/opus-domini/faber/internal/lang"
	"github.com/opus-domini/faber/internal/markdown"
)

const (
	finalGroup = "FINAL"
	completed  = "Completed"
	reopened   = "Reopened"
	observed   = "Observed"
	corrected  = "Corrected"
	archived   = "Archived"
)

// Event is one immutable verification, reopening, observation or correction.
// Line belongs to execution.md. The IDs point back to declarations in plan.md.
type Event struct {
	Milestones []string `json:"milestones,omitempty"`
	Findings   []string `json:"findings,omitempty"`
	ID         string   `json:"id"`
	Group      string   `json:"group"`
	Line       int      `json:"line"`
	Date       string   `json:"date"`
	Action     string   `json:"action"`
	IDs        []string `json:"ids"`
	Corrects   string   `json:"corrects,omitempty"`
	Phase      string   `json:"phase"`
	Revision   string   `json:"revision"`
	Text       string   `json:"text"`
}

type mark struct {
	checked      bool
	line, offset int
}

type insertion struct {
	offset  int
	heading string
}

// A group is generated from the plan, keeping the same wording and links.
// Matching those lines on read prevents a mark from describing a different job.
type executionGroup struct {
	id    string
	lines []string
}

func executionGroups(plan *Document, pt bool) []executionGroup {
	labels := milestoneHeadings(pt)
	titles := map[string]string{finalGroup: form(Plan, false, pt).sections[planFinal-1]}
	for _, m := range plan.Milestones {
		titles[m.ID] = m.Text
	}
	var groups []executionGroup
	var last, phase string
	for _, item := range slices.Concat(plan.Items, plan.Final) {
		id := milestoneOf(item.ID)
		if len(groups) == 0 || groups[len(groups)-1].id != id {
			groups = append(groups, executionGroup{id, []string{"## " + id + ": " + titles[id]}})
		}
		g := &groups[len(groups)-1]
		kind := strings.TrimRight(item.ID, "0123456789")
		if id != finalGroup && kind != last {
			index := slices.Index(milestoneKinds, strings.TrimPrefix(kind, id+"."))
			g.lines = append(g.lines, "", "### "+labels[index], "")
		} else if id == finalGroup && phase != item.Phase {
			phase = item.Phase
			g.lines = append(g.lines, "", "### "+phase, "")
		}
		last = kind
		line := "- [ ] [" + item.ID + "](plan.md#" + item.anchor + ") " + item.Text
		if links := slices.Concat(item.Criteria, item.Impacts); len(links) > 0 {
			line += " (" + strings.Join(links, ", ") + ")"
		}
		g.lines = append(g.lines, line)
	}
	return groups
}

type executionLayout struct {
	title, evidence string
}

func executionForm(pt bool) executionLayout {
	if pt {
		return executionLayout{"Execução", "### Evidências"}
	}
	return executionLayout{"Execution", "### Evidence"}
}

func baseline(plan, scope *Document) string {
	return fmt.Sprintf("<!-- faber:baseline\n     plan.md %s\n     requirements.md %s -->", plan.Digest, scope.Digest)
}

func (r Report) executionDraft(language string) ([]byte, error) {
	plan := r.Records[Plan]
	if !plan.Valid() {
		return nil, fmt.Errorf("check the plan with `faber plan check %s` before starting execution", r.ID)
	}
	for _, kind := range []string{Requirements, Plan} {
		if err := r.requireApproval(kind); err != nil {
			return nil, err
		}
	}
	return r.renderChecklist(language), nil
}

func (r Report) renderChecklist(language string) []byte {
	pt := lang.Template(language) == "pt-BR"
	plan := r.Records[Plan]
	var body strings.Builder
	fmt.Fprintf(&body, "%s\n%s\n%s\n\n%s\n", Record{r.ID, Execution}.title(language, executionForm(pt).title), planLink, scopeLink, baseline(plan, r.Records[Requirements]))
	for _, g := range executionGroups(plan, pt) {
		body.WriteString("\n" + strings.Join(g.lines, "\n") + "\n")
	}
	return []byte(body.String())
}

// Events stay with the work they describe. Their sequential IDs preserve
// chronology across milestones even when an earlier one is reopened.
func (d *Document) inspectExecution(lines []markdown.Line, plan, scope *Document) {
	if !plan.Valid() || !scope.Valid() {
		d.Problem(1, "plan", "Check the plan and requirements before checking execution")
		return
	}
	fields := d.header().fields
	if !d.Valid() {
		return
	}
	if len(lines) < 4 || lines[0].Level != 1 {
		d.Problem(1, "header", "Expected the execution title and its milestones")
		return
	}
	pt := d.portuguese()
	f := executionForm(pt)
	pins := string(d.source[fields[len(fields)-1].end:lines[3].Offset])
	if strings.TrimSpace(strings.ReplaceAll(pins, "\r\n", "\n")) != baseline(plan, scope) {
		d.Problem(1, "stale", "The plan or requirements differ from the execution baseline. Review the changes before continuing.")
		return
	}
	d.marks = map[string]mark{}
	d.insert = map[string]insertion{}
	last := lines[len(lines)-1]
	if strings.TrimSpace(string(d.source[last.Offset+len(last.Raw):])) != "" {
		d.Problem(last.Number, "execution", "Unexpected trailing content after the execution record")
		return
	}
	lines = lines[3:]
	for _, group := range executionGroups(plan, pt) {
		heading := f.evidence
		var present bool
		lines, present = d.readGroup(lines, group, heading)
		if !d.Valid() {
			return
		}
		if present {
			heading = ""
		}
		at := len(d.source)
		if len(lines) > 0 {
			at = lines[0].Offset
		}
		d.insert[group.id] = insertion{at, heading}
	}
	if len(lines) > 0 {
		d.Problem(lines[0].Number, "execution", "Unexpected content after final checks")
		return
	}
	d.checkHistory()
}

func (d *Document) readGroup(lines []markdown.Line, group executionGroup, heading string) ([]markdown.Line, bool) {
	for _, want := range group.lines {
		if want == "" {
			continue
		}
		if len(lines) == 0 || !d.readProgress(lines[0], want) {
			n := 1
			if len(lines) > 0 {
				n = lines[0].Number
			}
			d.Problem(n, "progress", "Expected the plan heading or item "+want)
			return nil, false
		}
		lines = lines[1:]
	}

	if len(lines) == 0 || lines[0].Level != 3 || lines[0].Raw != heading {
		return lines, false
	}
	return d.readEvents(lines[1:], group.id), true
}

func (d *Document) readEvents(lines []markdown.Line, group string) []markdown.Line {
	if len(lines) == 0 || lines[0].Level == 2 {
		d.Problem(1, "event", "An evidence section needs at least one event")
		return nil
	}
	for len(lines) > 0 && lines[0].Level != 2 {
		n := 1
		for n < len(lines) && lines[n].Level == 0 {
			n++
		}
		if n < 4 || !d.readEvent(lines[:n], group) {
			d.Problem(lines[0].Number, "event", "Expected the action, evidence and dated event reference in "+group)
			return nil
		}
		lines = lines[n:]
	}
	return lines
}

func (d *Document) readProgress(l markdown.Line, want string) bool {
	if markdown.Empty(l.WithLabels) {
		return false
	}
	if !strings.HasPrefix(want, "- [ ] ") {
		return l.Level > 0 && l.Raw == want
	}
	if !l.List || (l.Raw != want && l.Raw != "- [x] "+want[6:]) {
		return false
	}
	id, _, _ := strings.Cut(strings.TrimPrefix(want, "- [ ] ["), "]")
	d.marks[id] = mark{checked: strings.HasPrefix(l.Raw, "- [x] "), line: l.Number, offset: l.Offset + 3}
	return true
}

func eventID(index int) string { return fmt.Sprintf("EV-%03d", index+1) }

func plainParagraph(l markdown.Line) bool {
	return l.Level == 0 && !l.Nested && !l.Opaque && !l.List && !l.Quote
}

func (d *Document) readEvent(lines []markdown.Line, group string) bool {
	if lines[0].Level != 4 || !strings.HasPrefix(lines[0].Raw, "#### EV-") {
		return false
	}
	for _, l := range lines[1:] {
		if !plainParagraph(l) {
			return false
		}
	}
	action, rest, ok := strings.Cut(strings.TrimPrefix(lines[1].Raw, "**"), "**")
	meta := lines[2].Raw
	if !ok || !strings.HasPrefix(lines[1].Raw, "**") || len(meta) < 2 || meta[0] != '_' || meta[len(meta)-1] != '_' {
		return false
	}
	fields := strings.Split(meta[1:len(meta)-1], " · ")
	if len(fields) != 3 || markdown.EmptyInline(fields[1]) || markdown.EmptyInline(fields[2]) {
		return false
	}
	e := Event{ID: strings.TrimPrefix(lines[0].Raw, "#### "), Group: group, Action: action, Line: lines[0].Number,
		Date: fields[0], Phase: html.UnescapeString(fields[1]), Revision: html.UnescapeString(fields[2]), IDs: []string{}}
	if !e.readBody(d.source, lines[3:]) {
		return false
	}
	if !e.readTargets(rest) {
		return false
	}
	d.Evidence = append(d.Evidence, e)
	return true
}

func (e *Event) readTargets(rest string) bool {
	switch e.Action {
	case observed, corrected, completed, reopened, archived:
		if e.Action == observed && rest == "" {
			return true
		}
		if len(rest) < 4 || !strings.HasPrefix(rest, " `") || !strings.HasSuffix(rest, "`") {
			return false
		}
		target := rest[2 : len(rest)-1]
		if e.Action == observed {
			e.Milestones = strings.Split(target, "`, `")
			return len(e.Milestones) >= 2 && e.Milestones[0] == e.Group
		}
		if e.Action == corrected {
			e.Corrects = target
		} else {
			e.IDs = strings.Split(target, "`, `")
		}
	default:
		return false
	}
	return true
}

func (d *Document) checkHistory() {
	slices.SortFunc(d.Evidence, func(a, b Event) int {
		if len(a.ID) != len(b.ID) {
			return len(a.ID) - len(b.ID)
		}
		return strings.Compare(a.ID, b.ID)
	})
	state := map[string]bool{}
	for id := range d.marks {
		state[id] = false
	}
	groups := map[string]Event{}
	last := map[string]int{}
	for i, e := range d.Evidence {
		if e.ID != eventID(i) || last[e.Group] >= e.Line {
			d.Problem(e.Line, "sequence", "Expected "+eventID(i)+" in chronological order within its group")
			return
		}
		if !d.validMilestones(e.Milestones) {
			d.Problem(e.Line, "milestones", "Select distinct, declared milestones for a shared observation")
			return
		}
		if e.Action == corrected {
			original := groups[e.Corrects]
			if original.Group != e.Group {
				d.Problem(e.Line, "correction", "Correct an earlier event in the same group")
				return
			}
			e.Milestones = original.Milestones
			d.Evidence[i].Milestones = original.Milestones
		}
		if len(e.IDs) > 0 {
			if err := transition(state, e.IDs, e.Group, e.Action == completed || e.Action == archived); err != nil {
				d.Problem(e.Line, "transition", err.Error())
				return
			}
		}
		groups[e.ID] = e
		last[e.Group] = e.Line
	}
	for id, m := range d.marks {
		if m.checked != state[id] {
			d.Problem(m.line, "history", "The history disagrees with "+id)
		}
	}
}

func (d *Document) validMilestones(ids []string) bool {
	for i, id := range ids {
		if _, ok := d.insert[id]; !ok || id == finalGroup || slices.Contains(ids[:i], id) {
			return false
		}
	}
	return true
}

func transition(state map[string]bool, ids []string, group string, done bool) error {
	for _, id := range ids {
		checked, ok := state[id]
		if !ok || checked == done || milestoneOf(id) != group {
			return fmt.Errorf("invalid transition for %q: select distinct items in one milestone or final checks", id)
		}
		state[id] = done
	}
	var closed, open bool
	for id, checked := range state {
		if milestoneOf(id) != group {
			continue
		}
		if strings.Contains(id, ".CLOSE") {
			closed = closed || checked
		} else {
			open = open || !checked
		}
	}
	if closed && open {
		return fmt.Errorf("open tasks or validations require an open milestone closure in %s", group)
	}
	return nil
}

func (e *Event) readBody(source []byte, body []markdown.Line) bool {
	if refs, found := strings.CutPrefix(body[0].Raw, "**Findings** "); found {
		if len(body) == 1 {
			return false
		}
		e.Findings = strings.Split(refs, ", ")
		body = body[1:]
	}
	if !visibleEvidence(source, body) {
		return false
	}
	var text strings.Builder
	for i, l := range body {
		if i > 0 {
			text.WriteString(strings.Repeat("\n", l.Number-body[i-1].Number))
		}
		text.WriteString(html.UnescapeString(l.Raw))
	}
	e.Text = text.String()
	_, err := time.Parse(time.DateOnly, e.Date)
	return err == nil && singleLine(e.Phase) && singleLine(e.Revision) && validEvidence(e.Text) && (e.Action == archived) == (e.Phase == "archive")
}

// Check the evidence itself, before decoding the writer's literal text.
// A handwritten event must not hide an existing or future event.
func visibleEvidence(source []byte, body []markdown.Line) bool {
	if !slices.ContainsFunc(body, func(l markdown.Line) bool { return !markdown.Empty(l.WithLabels) }) {
		return false
	}
	last := body[len(body)-1]
	_, closed := markdown.ParseFragment(string(source[body[0].Offset : last.Offset+len(last.Raw)]))
	return closed
}
