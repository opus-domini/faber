package spec

import (
	"github.com/opus-domini/faber/internal/markdown"
)

// Progress counts the marked items of one milestone, of the final checks or of
// a whole plan, and how many recorded entries reopened any of them.
type Progress struct {
	ID         string
	Marked     int
	Total      int
	Reopenings int
}

// Summary holds what a reader sees of a whole spec at once. It is computed from
// one report, so two readers of the same files never count differently.
type Summary struct {
	// Plan requires a recognized design and, when present, a valid execution history.
	Plan       bool
	Items      Progress
	Milestones []Progress
	Final      Progress
	// Reopenings counts, per item, the entries that reopened it.
	Reopenings map[string]int
	// Latest is the index of the latest completed evaluation, or -1 when none is.
	Latest int
	// Pending reports that the last evaluation of the review is not complete.
	Pending bool
}

// Summarize counts a report. A plan contributes only when it is recognized, and a
// review whose last evaluation is a draft still gives the evaluations before it.
func Summarize(r Report) Summary {
	s := Summary{Latest: -1, Reopenings: map[string]int{}, Milestones: []Progress{}}
	execution := r.Records[Execution]
	if plan := r.Records[Plan]; plan != nil && plan.Valid() && (execution == nil || execution.State == markdown.Absent || execution.Valid()) {
		s.Plan = true
		s.count(plan, execution)
	}
	if review := r.Records[Review]; review != nil && (review.Valid() || review.State == markdown.Partial) {
		for i, e := range review.Evaluations {
			if e.Complete {
				s.Latest = i
			}
		}
		if n := len(review.Evaluations); n > 0 {
			s.Pending = !review.Evaluations[n-1].Complete
		}
	}
	return s
}

func (s *Summary) count(plan, execution *Document) {
	index := map[string]int{}
	for _, m := range plan.Milestones {
		index[m.ID] = len(s.Milestones)
		s.Milestones = append(s.Milestones, Progress{ID: m.ID})
	}
	for _, item := range plan.Items {
		m := &s.Milestones[index[milestoneOf(item.ID)]]
		m.Total++
		s.Items.Total++
		if item.Checked {
			m.Marked++
			s.Items.Marked++
		}
	}
	for _, item := range plan.Final {
		s.Final.Total++
		if item.Checked {
			s.Final.Marked++
		}
	}
	if execution == nil {
		return
	}
	for _, event := range execution.Evidence {
		// An entry counts once in each place where it reopened something.
		groups := map[string]bool{}
		for _, o := range event.Outcomes {
			if !o.reopens() {
				continue
			}
			for _, id := range o.IDs {
				s.Reopenings[id]++
				groups[milestoneOf(id)] = true
			}
		}
		if groups[finalGroup] {
			s.Final.Reopenings++
			delete(groups, finalGroup)
		}
		if len(groups) > 0 {
			s.Items.Reopenings++
		}
		for id := range groups {
			s.Milestones[index[id]].Reopenings++
		}
	}
}

// findPurpose locates the first paragraph at the top level of the first section.
func (d *Document) findPurpose(lines []markdown.Line) {
	section := 0
	for _, l := range lines {
		if l.Level == 2 {
			section++
			if section > 1 {
				return
			}
			continue
		}
		if section == 0 {
			continue
		}
		plain := l.Level == 0 && !l.List && !l.Quote && !l.Nested && !l.Opaque
		switch {
		case d.Purpose.Start == 0 && plain:
			d.Purpose = Section{Start: l.Number, End: l.Number + 1}
		case d.Purpose.Start == 0:
		case plain && l.Number == d.Purpose.End:
			d.Purpose.End++
		default:
			return
		}
	}
}
