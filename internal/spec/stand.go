package spec

import (
	"fmt"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/markdown"
)

// Stands says in one sentence where a spec is and what it waits for. It states a
// fact and names no command, because only a person can give the permission that
// the next step may need.
func (r Report) Stands() string {
	for _, kind := range []string{Research, Requirements, Plan, Execution, Review} {
		d := r.Records[kind]
		switch {
		case d.State == markdown.Absent, d.Replays():
		case d.State == markdown.Partial && kind != Review:
			return kind + ".md is not complete yet"
		case d.State != markdown.Partial:
			return kind + ".md does not pass its check"
		}
	}
	if r.Records[Requirements].State == markdown.Absent {
		return "No requirements yet"
	}
	for _, kind := range []string{Requirements, Plan} {
		if r.Records[kind].State == markdown.Absent {
			return "The requirements are approved. No plan yet"
		}
		switch r.Approval(kind).State {
		case GateApproved:
		case GateReopened:
			return "Waits for the owner to approve the " + kind + " again"
		case GateInvalid:
			return "The approval of the " + kind + " covers another text"
		case GateUnrecorded:
			// Old work went on without it, so only a spec that has not started says so.
			if r.Records[Execution].State == markdown.Absent {
				return "The approval of the " + kind + " was not recorded"
			}
		default:
			return "Waits for the owner to approve the " + kind
		}
	}
	return r.workStands()
}

func (r Report) workStands() string {
	if r.Records[Execution].State == markdown.Absent {
		return "The plan is approved. No execution yet"
	}
	plan, review := r.Records[Plan], r.Records[Review]
	var open []string
	for _, item := range slices.Concat(plan.Items, plan.Final) {
		if !item.Checked {
			open = append(open, item.ID)
		}
	}
	if len(open) > 1 {
		return fmt.Sprintf("Open: %s and %d more", open[0], len(open)-1)
	}
	if len(open) == 1 {
		return "Open: " + open[0]
	}
	if len(review.Evaluations) == 0 {
		return "Every item is done. Ready for an independent review"
	}
	latest := review.Evaluations[len(review.Evaluations)-1]
	switch {
	case latest.Verdict == approved:
		return "Approved in " + latest.ID
	case len(latest.Open) == 0:
		return latest.ID + " ended without a verdict"
	}
	if latest.After != "" && latest.After != r.LastEntry() {
		return "Every item is done. Ready for another evaluation after " + latest.ID
	}
	return "Open findings: " + strings.Join(latest.Open, ", ")
}
