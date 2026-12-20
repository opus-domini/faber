package spec

import (
	"slices"

	"github.com/opus-domini/faber/internal/markdown"
)

const (
	unknownEffect   = "unknown"
	matchingEffect  = "matches"
	missingEffect   = "missing"
	differentEffect = "different"
)

// RequirementEffect reports one operation and its own links in grant order.
type RequirementEffect struct {
	Status string
	Item   *RequirementItem
	Field  *RequirementField
	Links  []string
}

// ObserveRequirements compares the selected values at one inspection, without
// re-running edits whose eligibility or dependencies may since have changed.
func (r Report) ObserveRequirements(want Report, changes []RequirementChange) []RequirementEffect {
	out := make([]RequirementEffect, len(changes))
	current, err := r.draftIndex()
	expected, errExpected := want.draftIndex()
	for i, c := range changes {
		if err != nil || errExpected != nil || !inspectable(current.doc) || !inspectable(expected.doc) {
			out[i].Status = unknownEffect
			continue
		}
		switch {
		case c.Kind == fieldKind:
			out[i] = observeField(current.doc, expected.doc, c)
		case c.Op == removeItem || c.Op == "retire":
			out[i] = observeRemoval(current, expected, c)
		default:
			out[i] = observeDeclaration(current, expected, c, changes)
		}
	}
	return out
}

func inspectable(d *Document) bool {
	return d.State == markdown.Recognized || d.State == markdown.Partial
}

func effectStatus(same bool) string {
	if same {
		return matchingEffect
	}
	return differentEffect
}

func observeField(current, want *Document, c RequirementChange) RequirementEffect {
	expected, _, err := want.RequirementSection(c.ID)
	if err != nil {
		return RequirementEffect{Status: unknownEffect}
	}
	field, err := current.focusField(c.ID)
	if err != nil {
		return RequirementEffect{Status: missingEffect}
	}
	result := RequirementEffect{Status: effectStatus(field.Value == expected), Field: field}
	result.observeLinks(c, field.Links)
	return result
}

func observeDeclaration(current, expected *draftIndex, c RequirementChange, changes []RequirementChange) RequirementEffect {
	result := RequirementEffect{Status: unknownEffect}
	actual, target := current.byID[c.ID], expected.byID[c.ID]
	if target == nil {
		return result
	}
	if actual == nil {
		result.Status = missingEffect
		for range c.Effects {
			result.Links = append(result.Links, missingEffect)
		}
		return result
	}
	result.Item = &actual.RequirementItem
	if !actual.Complete || !target.Complete {
		return result
	}
	links := actual.Links
	switch c.Op {
	case responseAdd, responseRemove, responseReplace, responseLink, responseUnlink:
		result.Status, links = observeResponse(actual, c, changes)
	case moveItem:
		result.Status = observeMove(current, actual, c.Selector)
	case areaSet, areaClear:
		result.Status = effectStatus(actual.Area == c.New)
	case linkItem, unlinkItem:
		result.Status = matchingEffect
	case addOperation:
		if actual.Kind == riskKind {
			// Responses are separate grants, including on a newly added risk.
			result.Status = effectStatus(actual.Value == target.Value)
			links = actual.paragraphCitations(actual.Line)
		} else {
			result.Status = effectStatus(actual.Block == target.Block)
		}
	case fillItem, replaceText:
		result.Status = observeProse(actual, target, c)
	case editScenario, editStep, editExample, replaceCell:
		result.Status, links = observeCriterion(actual, target, c)
	default:
		result.Status = effectStatus(actual.Block == target.Block)
	}
	result.observeLinks(c, links)
	return result
}

// Removing the declaration and reserving its number are independent. A
// missing reservation does not restore the declaration or its outgoing links.
func observeRemoval(current, expected *draftIndex, c RequirementChange) RequirementEffect {
	retired := func(r RuleLocation) bool { return r.ID == c.ID }
	out := RequirementEffect{Status: unknownEffect}
	if !slices.ContainsFunc(expected.doc.Retired, retired) {
		return out
	}
	if current.doc.ConflictingID(c.ID) {
		return out
	}
	if item := current.byID[c.ID]; item != nil {
		out.Status, out.Item = differentEffect, &item.RequirementItem
		out.observeLinks(c, item.Links)
		return out
	}
	out.Status = matchingEffect
	if c.Op != removeItem && !slices.ContainsFunc(current.doc.Retired, retired) {
		out.Status = missingEffect
	}
	out.observeLinks(c, nil)
	return out
}

func (out *RequirementEffect) observeLinks(c RequirementChange, links []ChoiceLink) {
	if out.Status == unknownEffect || len(c.Effects) == 0 {
		return
	}
	// A citation can occur several times in a selected passage. Count the
	// change from its old text, ignoring line numbers after other edits.
	counts := make(map[ChoiceLink]int)
	for _, link := range links {
		link.Line = 0
		counts[link]++
	}
	for _, link := range c.PriorCitations {
		link.Line = 0
		counts[link]--
	}
	for _, link := range c.Effects {
		status := missingEffect
		if out.Status != missingEffect {
			status = c.observeLink(link, counts)
		}
		out.Links = append(out.Links, status)
		switch c.Op {
		case linkItem, unlinkItem, responseLink, responseUnlink:
			out.Status = status
		case responseAdd:
			if status != matchingEffect && out.Status == matchingEffect {
				out.Status = differentEffect
			}
		}
	}
}

func (c RequirementChange) observeLink(link ChoiceLink, counts map[ChoiceLink]int) string {
	link.Line = 0
	if link.Relation == uncitesReference {
		link.Relation = citesReference
		if counts[link] < 0 {
			counts[link]++
			return matchingEffect
		}
		return differentEffect
	}
	present := counts[link] > 0
	if present {
		counts[link]--
	}
	switch c.Op {
	case removeItem, responseRemove, unlinkItem, responseUnlink:
		return effectStatus(!present)
	}
	if present {
		return matchingEffect
	}
	return missingEffect
}

func observeMove(current *draftIndex, actual *draftItem, selector map[string]string) string {
	i := slices.Index(current.ordered, actual)
	if before, ok := selector["before"]; ok {
		return effectStatus(i+1 < len(current.ordered) && current.ordered[i+1].ID == before)
	}
	return effectStatus(i > 0 && current.ordered[i-1].ID == selector["after"])
}

// Responses have no ID. A link names the original text even when the same
// batch also replaced it. A sibling with the same target proves nothing.
func (c RequirementChange) responseText(changes []RequirementChange) string {
	if c.Op == responseLink || c.Op == responseUnlink {
		for _, change := range changes {
			if change.ID == c.ID && change.Op == responseReplace && change.Selector["kind"] == c.Selector["kind"] && change.Old == c.Old {
				return change.New
			}
		}
	}
	return c.New
}

func observeResponse(item *draftItem, c RequirementChange, changes []RequirementChange) (string, []ChoiceLink) {
	kind, text := c.Selector["kind"], c.responseText(changes)
	var found *Response
	for i, r := range item.Responses {
		if r.Kind != kind || r.Text != text && r.Text != c.Old {
			continue
		}
		if found != nil {
			return unknownEffect, nil
		}
		found = &item.Responses[i]
	}
	if found == nil {
		if c.Op == responseRemove {
			return matchingEffect, nil
		}
		return missingEffect, nil
	}
	links := item.paragraphCitations(found.Line)
	for _, id := range found.Targets {
		links = append(links, ChoiceLink{Relation: kind, ID: id, Line: found.Line})
	}
	return effectStatus(c.Op != responseRemove && (c.Op != responseReplace || found.Text == c.New)), links
}

// The editor can correct prose in the opening paragraph, a constraint, a
// note or a step. A changed link or example elsewhere is a separate fact.
func observeProse(actual, target *draftItem, c RequirementChange) string {
	if actual.Block == target.Block {
		return matchingEffect
	}
	if target.Criterion == nil {
		return effectStatus(actual.Value == target.Value)
	}
	// EditLine belongs to the reviewed result. Current line numbers can
	// differ and the new text may already occur in another clause.
	line := c.EditLine
	if line == target.Line {
		return effectStatus(actual.Value == target.Value)
	}
	for _, s := range target.Criterion.Scenarios {
		for _, step := range s.Steps {
			if step.Line == line {
				status, _ := observeStep(actual, target.Criterion, s.Title, step.Keyword, step.Text)
				return status
			}
		}
	}
	for _, family := range []struct{ got, want []Clause }{
		{actual.Criterion.Constraints, target.Criterion.Constraints},
		{actual.Criterion.Notes, target.Criterion.Notes},
	} {
		for _, clause := range family.want {
			if clause.Line == line {
				return effectStatus(clauseCount(family.got, clause.Text) == clauseCount(family.want, clause.Text))
			}
		}
	}
	return unknownEffect
}

func clauseCount(clauses []Clause, text string) int {
	n := 0
	for _, clause := range clauses {
		if clause.Text == text {
			n++
		}
	}
	return n
}

func observeCriterion(actual, target *draftItem, c RequirementChange) (string, []ChoiceLink) {
	if actual.Criterion == nil || target.Criterion == nil {
		return unknownEffect, nil
	}
	if c.Op == editStep {
		return observeStep(actual, target.Criterion, c.Selector["scenario"], c.Selector["keyword"], c.New)
	}
	if c.Op == editScenario {
		s, status := observedScenario(actual.Criterion, c.New)
		if status == missingEffect {
			if prior, ok := observedScenario(actual.Criterion, c.Old); ok == matchingEffect {
				return differentEffect, actual.paragraphCitations(prior.Line)
			}
		}
		if s == nil {
			return status, nil
		}
		return matchingEffect, actual.paragraphCitations(s.Line)
	}
	title := c.Selector["outline"]
	s, status := observedScenario(actual.Criterion, title)
	if s == nil {
		return status, nil
	}
	want, _ := observedScenario(target.Criterion, title)
	if want == nil || want.Examples == nil {
		return unknownEffect, nil
	}
	return observeExample(s.Examples, want.Examples, c), nil
}

func observedScenario(criterion *Criterion, title string) (*Scenario, string) {
	var match *Scenario
	for i, s := range criterion.Scenarios {
		if s.Title != title {
			continue
		}
		if match != nil {
			return nil, unknownEffect
		}
		match = &criterion.Scenarios[i]
	}
	if match == nil {
		return nil, missingEffect
	}
	return match, matchingEffect
}

func observeStep(actual *draftItem, target *Criterion, title, keyword, text string) (string, []ChoiceLink) {
	s, status := observedScenario(actual.Criterion, title)
	if s == nil {
		return status, nil
	}
	want, _ := observedScenario(target, title)
	if want == nil {
		return unknownEffect, nil
	}
	count := func(s *Scenario) int {
		n := 0
		for _, step := range s.Steps {
			if step.Keyword == keyword && step.Text == text {
				n++
			}
		}
		return n
	}
	if count(s) == count(want) {
		for _, step := range s.Steps {
			if step.Keyword == keyword && step.Text == text {
				return matchingEffect, actual.paragraphCitations(step.Line)
			}
		}
	}
	var candidates []Step
	for _, step := range s.Steps {
		if step.Keyword == keyword {
			candidates = append(candidates, step)
		}
	}
	if len(candidates) == 1 {
		return differentEffect, actual.paragraphCitations(candidates[0].Line)
	}
	return differentEffect, nil
}

func observeExample(actual, expected *Examples, c RequirementChange) string {
	if actual == nil {
		return missingEffect
	}
	key, value := c.Selector["key"], c.Selector["value"]
	if key == "" {
		// Without a named key the complete reviewed row is the evidence.
		if c.Cell == nil || !slices.Equal(c.Cell.Columns, actual.Columns) {
			return differentEffect
		}
		col := slices.Index(c.Cell.Columns, c.Cell.Column)
		if col < 0 || col >= len(c.Cell.Row) {
			return unknownEffect
		}
		row := slices.Clone(c.Cell.Row)
		row[col] = c.New
		count := func(table *Examples) int {
			n := 0
			for _, v := range table.Rows {
				if slices.Equal(v, row) {
					n++
				}
			}
			return n
		}
		return effectStatus(count(actual) == count(expected))
	}
	row, status := observedRow(actual, key, value)
	if status != matchingEffect {
		return status
	}
	if c.Op == replaceCell {
		col := slices.Index(actual.Columns, c.Selector["column"])
		return effectStatus(col >= 0 && row[col] == c.New)
	}
	want, status := observedRow(expected, key, value)
	if status != matchingEffect {
		return unknownEffect
	}
	return effectStatus(slices.Equal(actual.Columns, expected.Columns) && slices.Equal(row, want))
}

func observedRow(table *Examples, key, value string) ([]string, string) {
	col := slices.Index(table.Columns, key)
	if col < 0 {
		return nil, missingEffect
	}
	var match []string
	for _, row := range table.Rows {
		if row[col] != value {
			continue
		}
		if match != nil {
			return nil, unknownEffect
		}
		match = row
	}
	if match == nil {
		return nil, missingEffect
	}
	return match, matchingEffect
}
