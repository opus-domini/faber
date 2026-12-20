package spec

import (
	"fmt"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/markdown"
)

// An approved rule cannot be edited through ordinary draft permissions.
// Keep a proposal pending and bind the owner's later confirmation to the
// exact terms. Both operations carry the effects of the changed gates.
func (r Report) amendRule(ops []RequirementOperation, prior Approval) (RequirementsEdit, error) {
	if err := r.openBaseline(); err != nil {
		return RequirementsEdit{}, err
	}
	for i, op := range ops {
		if err := op.Validate(i); err != nil {
			return RequirementsEdit{}, err
		}
	}
	if len(ops) == 0 || ops[0].Choice == nil {
		return RequirementsEdit{}, fmt.Errorf("submit a sourced amendment before changing an approved rule")
	}
	return r.prepareAmendment(ops, prior)
}

func (r Report) prepareAmendment(ops []RequirementOperation, prior Approval) (RequirementsEdit, error) {
	proposal := *ops[0].Choice
	if proposal.Date < prior.Date || !ValidApprovalAttribution(proposal.Actor) || !ValidApprovalAttribution(proposal.Source) {
		return RequirementsEdit{}, fmt.Errorf("supply the actor, source and a date on or after the recorded gate")
	}
	change, err := r.prepareChoice(Requirements, proposal)
	if err != nil {
		return RequirementsEdit{}, err
	}
	d := r.Records[Requirements]
	gate := Approval{State: gateProposed, Amendment: change.ID, Actor: proposal.Actor, Date: proposal.Date, Source: proposal.Source, Digest: d.Digest}
	body := change.Source
	edits := []RequirementChange{{Index: 0, ID: change.ID, Kind: amendmentKind, Op: proposal.Op, Target: change.Target, Effects: change.Links}}
	switch {
	case prior.State == gateApproved && proposal.Op == amendChoice && len(ops) == 1:
		if err := r.proposedRule(proposal); err != nil {
			return RequirementsEdit{}, err
		}
	case prior.State == gateProposed && proposal.Op == confirmChoice && prior.Amendment == proposal.ID && len(ops) == 2:
		gate.State = gateRenew
		updated, c, err := d.confirmedRule(body, proposal.ID, ops[1])
		if err != nil {
			return RequirementsEdit{}, err
		}
		body = updated
		edits = append(edits, c)
	default:
		return RequirementsEdit{}, fmt.Errorf("propose one change, then confirm its AMD ID with the matching replace-text in a separate batch")
	}
	after, err := r.writeGate(Requirements, body, gate)
	if err != nil {
		return RequirementsEdit{}, err
	}
	// The new gate precedes the entire amendment, including its citations.
	edits[0].shiftEffects(strings.Count(after, "\n") - strings.Count(body, "\n"))
	return r.inspectAmendment(edits, after)
}

func (r Report) proposedRule(c ChoiceEdit) error {
	d := r.Records[Requirements]
	if len(c.Changes) != 1 || c.Before == c.After {
		return fmt.Errorf("change one rule with its exact before and after text")
	}
	id := c.Changes[0]
	at, err := d.ruleOffset(id, c.Before)
	if err != nil {
		return err
	}
	source := string(d.source[:at]) + c.After + string(d.source[at+len(c.Before):])
	revised := r.withRequirements(source).Records[Requirements]
	if !revised.Valid() || revised.Rules[id].Text != c.After {
		return fmt.Errorf("the replacement must remain visible and preserve the rule's structure")
	}
	return nil
}

func (d *Document) ruleOffset(id, value string) (int, error) {
	rule, ok := d.Rules[id]
	if ok && rule.Text == value {
		for _, l := range d.draft.lines {
			if l.Number == rule.Line && strings.HasSuffix(l.Raw, ": "+value) {
				return l.Offset + len(l.Raw) - len(value), nil
			}
		}
	}
	return 0, fmt.Errorf("select a single FR or NFR with the exact opening line of text")
}

func (d *Document) confirmedRule(body, amd string, op RequirementOperation) (string, RequirementChange, error) {
	c := RequirementChange{Index: 1, ID: op.ID, Op: op.Op, Old: op.Old, New: op.New, PriorCitations: d.sectionCitations(op.Old, d.Rules[op.ID].Line)}
	c.Kind, _, _ = strings.Cut(op.ID, "-")
	if op.Op != replaceText || markdown.HasComment(op.New) || !d.matchesTerms(amd, op) {
		return "", c, fmt.Errorf("confirm %s with exactly the proposed rule and values", amd)
	}
	offset, err := d.ruleOffset(op.ID, op.Old)
	if err != nil {
		return "", c, err
	}
	end := offset + len(op.Old)
	if end > len(body) || body[:end] != string(d.source[:end]) {
		return "", c, fmt.Errorf("unexpected change before the amendment")
	}
	c.Offset = offset
	return body[:offset] + op.New + body[end:], c, nil
}

func (d *Document) matchesTerms(amd string, op RequirementOperation) bool {
	for _, choice := range d.Choices {
		if choice.ID != amd || choice.State != gatePending || len(choice.Links) != 1 || choice.Links[0].Relation != changes || choice.Links[0].ID != op.ID {
			continue
		}
		var before, after bool
		for _, line := range d.draft.lines {
			if line.Number < choice.Body || choice.End > 0 && line.Number >= choice.End {
				continue
			}
			before = before || line.Raw == "**Before** "+op.Old
			after = after || line.Raw == "**After** "+op.New
		}
		return before && after
	}
	return false
}

func (r Report) inspectAmendment(edits []RequirementChange, body string) (RequirementsEdit, error) {
	next := r.withRequirements(body)
	d := next.Records[Requirements]
	idx, err := next.draftIndex()
	if err != nil {
		return RequirementsEdit{}, err
	}
	for i, edit := range edits {
		item := idx.byID[edit.ID]
		if item == nil || !item.Complete || edit.Op == replaceText && item.Value != edit.New {
			return RequirementsEdit{}, fmt.Errorf("could not verify %s", edit.ID)
		}
		if edit.Op == replaceText {
			edits[i].Effects = changedCitations(edit.PriorCitations, d.sectionCitations(edit.New, item.Line))
		}
		if edit.Op == confirmChoice {
			prior, err := r.draftIndex()
			if err != nil {
				return RequirementsEdit{}, err
			}
			amd := prior.byID[edit.ID]
			if amd == nil {
				return RequirementsEdit{}, fmt.Errorf("missing pending amendment %s", edit.ID)
			}
			edits[i].PriorCitations = prior.doc.citationsBetween(amd.Line, amd.EndLine)
		}
		edits[i].Line, edits[i].EndLine, edits[i].Links = item.Line, item.EndLine, item.Links
	}
	if !samePlanState(r.Records[Plan], next.Records[Plan]) {
		return RequirementsEdit{}, fmt.Errorf("the amendment breaks a plan dependency")
	}
	return RequirementsEdit{Record: Record{r.ID, Requirements}, Path: d.Path, Before: r.Records[Requirements].Digest, After: d.Digest, State: d.State, Changes: edits, data: d.source}, nil
}

func samePlanState(before, after *Document) bool {
	return before != nil && after != nil && before.State == after.State &&
		before.Digest == after.Digest && slices.Equal(before.Issues, after.Issues)
}
