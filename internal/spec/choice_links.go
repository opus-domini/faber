package spec

import (
	"github.com/opus-domini/faber/internal/markdown"
	"slices"
)

// Resolve each record as a unit. Until the complete plan is consistent it
// cannot contribute even a partial answer to an independent scope check.
func (d *Document) resolveChoices(scope *Document) {
	index := map[string]*Choice{}
	plan := d != scope
	if plan {
		for i := range scope.Choices {
			c := &scope.Choices[i]
			index[c.ID] = c
		}
	}
	local := map[string]*Choice{}
	for i := range d.Choices {
		c := &d.Choices[i]
		index[c.ID] = c
		local[c.ID] = c
	}
	next := map[string]string{}
	for _, c := range d.Choices {
		for _, l := range c.Links {
			if l.Relation == replaces {
				d.replacement(local[l.ID], c, l, next)
			} else {
				d.checkTarget(scope, c, l, index[l.ID], local)
			}
		}
	}
	d.setOutcomes(index, next)
	if d.Valid() && scope.Valid() {
		d.linkScopeChoices(scope)
	}
}

func (d *Document) linkScopeChoices(scope *Document) {
	for _, c := range d.Choices {
		for _, l := range c.Links {
			if (l.Relation == affects || l.Relation == changes) && (scope.hasScope(l.ID, "") || scope.hasImpact(l.ID)) {
				relation := "Affected by"
				if l.Relation == changes {
					relation = "Changed by"
				}
				scope.scopeLink(l.ID, relation, c.ID, l.Line)
			}
		}
	}
}

func (d *Document) replacement(prior *Choice, c Choice, l ChoiceLink, next map[string]string) {
	if prior == nil || prior.kind() != decisionKind || next[l.ID] != "" {
		d.Problem(l.Line, "choice", "Expected a distinct decision in this record with only one successor: "+l.ID)
		return
	}
	for _, old := range prior.Links {
		if (old.Relation == answers || old.Relation == defers) && !slices.ContainsFunc(c.Links, func(link ChoiceLink) bool {
			return link.ID == old.ID && (link.Relation == answers || link.Relation == defers)
		}) {
			d.Problem(l.Line, "choice", "Restate the outcome for "+old.ID+" when superseding "+prior.ID)
		}
	}
	next[l.ID] = c.ID
}

func (d *Document) setOutcomes(index map[string]*Choice, next map[string]string) {
	dispositions := map[string]ChoiceLink{}
	terminals := map[string]string{}
	for i := range d.Choices {
		c := &d.Choices[i]
		d.followReplacements(c, next, terminals)
		for _, link := range c.Links {
			if link.Relation == authority && next[link.ID] != "" {
				d.Problem(link.Line, "choice", "Revisit the superseded authorization "+link.ID)
			}
			if c.State == decisionSuperseded || (link.Relation != answers && link.Relation != defers) {
				continue
			}
			if _, ok := dispositions[link.ID]; ok {
				d.Problem(link.Line, "choice", "Competing outcomes for "+link.ID)
			}
			dispositions[link.ID] = ChoiceLink{Relation: link.Relation, ID: c.ID, Line: link.Line}
		}
	}
	if !d.Valid() {
		d.Choices = nil
		// An incomplete requirements draft still needs the effective local
		// decisions. A partial plan must never update the scope's choices.
		if d.draft == nil || d.State != markdown.Partial {
			return
		}
	}
	for id, link := range dispositions {
		q := index[id]
		q.State = questionAnswered
		q.Effective = link.ID
		if link.Relation == defers {
			q.State = questionDeferred
			q.Condition = index[link.ID].Fields[revisit]
		}
	}
}

func (c *Choice) canAuthorize() bool {
	return c != nil && c.kind() == decisionKind && !c.has(defers) && c.Fields["Decided by"] != unrecorded && c.Fields["Date"] != unrecorded
}

func (q *Choice) canAnswer(plan bool, decision Choice) bool {
	if q == nil || q.kind() != "Q" || q.State == "historical" {
		return false
	}
	if plan {
		return q.State == questionDelegated && decision.Fields["Decided by"] != unrecorded
	}
	return q.State == questionOpen && q.Fields["For"] == decision.Fields["Decided by"]
}

func (d *Document) checkTarget(scope *Document, c Choice, l ChoiceLink, target *Choice, local map[string]*Choice) {
	switch l.Relation {
	case answers, defers:
		if !target.canAnswer(d != scope, c) {
			d.Problem(l.Line, "choice", "No question this record can answer: "+l.ID)
		}
	case authority:
		decision := local[l.ID]
		if !decision.canAuthorize() || !c.authorizedOnce() {
			d.Problem(l.Line, "choice", "Expected an authorizing decision with a known actor and date")
		}
	case changes, affects:
		if l.Relation == changes && local[l.ID] != nil && local[l.ID].kind() == decisionKind {
			return
		}
		if scope.Rules[l.ID].Line == 0 && !slices.Contains(scope.Criteria, l.ID) && !scope.hasScope(l.ID, "") && !scope.hasImpact(l.ID) {
			d.Problem(l.Line, "choice", "Unknown target "+l.ID)
		}
	}
}

// Cache the final decision, while leaving the direct links intact for readers.
func (d *Document) followReplacements(c *Choice, next, terminals map[string]string) {
	if next[c.ID] == "" {
		return
	}
	c.State = decisionSuperseded
	id := c.ID
	var path []string
	for next[id] != "" {
		if last, ok := terminals[id]; ok {
			if last == "" {
				d.Problem(c.Line, "choice", "Replacement cycle at "+id)
				return
			}
			id = last
			break
		}
		terminals[id] = ""
		path = append(path, id)
		id = next[id]
	}
	for _, prior := range path {
		terminals[prior] = id
	}
	c.Effective = id
}
