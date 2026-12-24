package spec

import "slices"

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
				d.checkTarget(scope, c, l, index[l.ID])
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
			if l.Relation == affects && (scope.hasScope(l.ID, "") || scope.hasImpact(l.ID)) {
				scope.scopeLink(l.ID, "Affected by", c.ID, l.Line)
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
		return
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

// cannotAnswer tells why a decision of this record settles nothing. A person
// answers in the requirements, which reopens their approval, and only a
// delegated question waits for the plan.
func (q *Choice) cannotAnswer(id string, plan bool, decision Choice) string {
	switch {
	case q == nil || q.kind() != "Q":
		return "There is no question " + id
	case q.State == historical:
		return "Nobody recorded the answer to " + id + ", so no decision can settle it now"
	case plan && q.State != questionDelegated:
		return id + " is for " + q.Fields["For"] + ". Answer it in requirements.md"
	case plan && decision.Fields[decidedBy] == unrecorded:
		return "Name who answered " + id
	case !plan && q.State == questionDelegated:
		return id + " is delegated to the plan. Answer it in plan.md"
	case !plan && q.Fields["For"] != decision.Fields[decidedBy]:
		return id + " is for " + q.Fields["For"] + ", and " + decision.Fields[decidedBy] + " decided here"
	}
	return ""
}

func (d *Document) checkTarget(scope *Document, c Choice, l ChoiceLink, target *Choice) {
	switch l.Relation {
	case answers, defers:
		if reason := target.cannotAnswer(l.ID, d != scope, c); reason != "" {
			d.Problem(l.Line, "choice", reason)
		}
	case affects:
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
