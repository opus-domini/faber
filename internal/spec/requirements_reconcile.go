package spec

import (
	"errors"
	"slices"
	"strings"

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
	live := draftBatch{index: current}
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
		if out[i].Status == matchingEffect && current.doc.Digest != expected.doc.Digest && !c.literalSurvives(&live, expected) {
			out[i].Status = differentEffect
		}
	}
	return out
}

// A definition elsewhere can turn the same bytes into a link. Reuse the
// resolved spans for every correction in this revision. A confirmed
// amendment replaces a whole rule, including links, and has no EditLine.
func (c RequirementChange) literalSurvives(live *draftBatch, reviewed *draftIndex) bool {
	switch {
	case c.Op == replaceText && c.EditLine > 0:
		if live.plain == nil {
			live.plain = markdown.PlainText(live.index.doc.source)
		}
		return c.plainCorrection(reviewed.byID[c.ID], live.index.byID[c.ID], live.plain)
	case c.Op == editExample || c.Op == replaceCell:
		if live.cells == nil {
			live.cells = markdown.CellText(live.index.doc.source)
		}
		return c.plainExample(live.index.byID[c.ID], live.cells)
	}
	return true
}

// Only the reviewed occurrence must stay literal. A peer can resolve
// another copy of the word as a link without changing this correction.
// Paragraphs can wrap differently, while criterion clauses occupy one line.
func (c RequirementChange) plainCorrection(want, got *draftItem, spans []markdown.Span) bool {
	pos := c.ProseColumn - 1
	var clause string
	if want.Criterion != nil {
		line := want.sourceLine(c.EditLine)
		start, ok := want.proseLines()[c.EditLine]
		if !ok || start > len(line.Raw) {
			return false
		}
		clause = strings.TrimSpace(line.Raw[start:])
	}
	starts := got.proseLines()
	for _, l := range got.lines {
		start, ok := starts[l.Number]
		if !ok {
			continue
		}
		text := strings.TrimSpace(l.Raw[start:])
		if clause != "" && text != clause {
			continue
		}
		if pos >= 0 && pos < len(text) {
			at := l.Offset + proseStart(l.Raw, start) + pos
			_, plain := literalContext(spans, at, len(c.New))
			return plain && strings.HasPrefix(text[pos:], c.New)
		}
		pos -= len(text) + 1
	}
	return false
}

func (item *draftItem) sourceLine(number int) markdown.Line {
	i, ok := slices.BinarySearchFunc(item.lines, number, func(l markdown.Line, n int) int { return l.Number - n })
	if !ok {
		return markdown.Line{}
	}
	return item.lines[i]
}

// The exact row or cell already matched. Check the current physical row,
// including a named key, without requiring unrelated columns to be plain.
func (c RequirementChange) plainExample(item *draftItem, spans []markdown.Span) bool {
	s, _ := observedScenario(item.Criterion, c.Selector["outline"])
	table := s.Examples
	key := slices.Index(table.Columns, c.Selector["key"])
	column := slices.Index(table.Columns, c.Selector["column"])
	var selected []int
	if c.Op == replaceCell {
		selected = []int{column, key}
	}
	for i, row := range table.Rows {
		if key >= 0 && row[key] != c.Selector["value"] || key < 0 && row[column] != c.New {
			continue
		}
		line := item.sourceLine(table.HeaderLine + 2 + i)
		if line.Number == 0 || !plainExampleRow(spans, line.Offset, line.Raw, selected...) {
			return false
		}
	}
	return true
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
		var problem *RequirementError
		if errors.As(err, &problem) && problem.Reason == ambiguousPassage {
			return RequirementEffect{Status: unknownEffect}
		}
		return RequirementEffect{Status: missingEffect}
	}
	result := RequirementEffect{Status: effectStatus(field.matches(current, expected)), Field: field}
	result.observeLinks(c, field.Links)
	return result
}

func observeDeclaration(current, expected *draftIndex, c RequirementChange, changes []RequirementChange) RequirementEffect {
	result := RequirementEffect{Status: unknownEffect}
	actual, target := current.byID[c.ID], expected.byID[c.ID]
	if target == nil || current.doc.ConflictingID(c.ID) {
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
		result.Status, links = observeAddition(actual, target)
	case confirmChoice:
		result.Status = effectStatus(actual.Block == target.Block)
		links = current.doc.confirmationCitations(actual.Choice)
	case fillItem, replaceText, editStep:
		result.Status, links = observeProse(actual, target, c)
	case editScenario, editExample, replaceCell:
		result.Status, links = observeCriterion(actual, target, c)
	default:
		result.Status = effectStatus(actual.Block == target.Block)
	}
	result.observeLinks(c, links)
	return result
}

func observeAddition(actual, target *draftItem) (string, []ChoiceLink) {
	// Only a new AC includes subordinate content in its grant.
	if actual.Kind == acceptance {
		return effectStatus(actual.Block == target.Block), actual.Links
	}
	links := slices.DeleteFunc(slices.Clone(actual.Links), func(l ChoiceLink) bool { return l.Line != actual.Line })
	if actual.Kind == riskKind {
		// Responses are separate grants, including on a newly added risk.
		return effectStatus(actual.Value == target.Value), links
	}
	return effectStatus(actual.Block == target.Block), links
}

// Confirm replaces the pending marker only. The proposal source and the
// rationale can independently cite the same reference as the confirmation.
func (d *Document) confirmationCitations(c *Choice) []ChoiceLink {
	var links []ChoiceLink
	for _, l := range d.draft.lines {
		if l.Number >= c.Body {
			break
		}
		if l.Number <= c.Line || !l.List {
			continue
		}
		if strings.HasPrefix(l.Raw, "- **"+confirmedBy+"** ") || strings.HasPrefix(l.Raw, "- **"+sourceField+"** ") {
			links = append(links, d.citationsBetween(l.Number, l.Number)...)
		}
	}
	return links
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
func observeProse(actual, target *draftItem, c RequirementChange) (string, []ChoiceLink) {
	if actual.Block == target.Block && len(c.Effects) == 0 {
		return matchingEffect, nil
	}
	// Only the opening paragraph belongs to a completion or an amended
	// rule. A response or a note can carry a separate copy of a citation.
	if target.Criterion == nil || c.EditLine == target.Line {
		return effectStatus(actual.Value == target.Value), actual.paragraphCitations(actual.Line)
	}
	// EditLine refers to the reviewed result. Select its clause there,
	// then find the corresponding passage independently of file offsets.
	for _, s := range target.Criterion.Scenarios {
		for _, step := range s.Steps {
			if step.Line == c.EditLine {
				return c.observeStep(actual, s, step)
			}
		}
	}
	for _, family := range []struct{ got, want []Clause }{
		{actual.Criterion.Constraints, target.Criterion.Constraints},
		{actual.Criterion.Notes, target.Criterion.Notes},
	} {
		for i, clause := range family.want {
			if clause.Line == c.EditLine {
				return c.observeClause(family.got, family.want, i), nil
			}
		}
	}
	return unknownEffect, nil
}

// The original and reviewed passages can coexist after a peer edit.
// replace-text selects only a literal within a clause or step, so compare
// the surrounding text as well before treating a sibling as the original.
func (c RequirementChange) priorPassage(text, reviewed string) bool {
	return text != reviewed && strings.Replace(text, c.Old, c.New, 1) == reviewed
}

func (c RequirementChange) observeClause(actual, expected []Clause, at int) string {
	if len(actual) != len(expected) {
		return unknownEffect
	}
	if actual[at].Text != expected[at].Text {
		return differentEffect
	}
	for _, clause := range actual {
		if c.priorPassage(clause.Text, expected[at].Text) {
			return unknownEffect
		}
	}
	return matchingEffect
}

func observeCriterion(actual, target *draftItem, c RequirementChange) (string, []ChoiceLink) {
	if actual.Criterion == nil || target.Criterion == nil {
		return unknownEffect, nil
	}
	if c.Op == editScenario {
		s, status := observedScenario(actual.Criterion, c.New)
		prior, oldStatus := observedScenario(actual.Criterion, c.Old)
		if oldStatus == unknownEffect || prior != nil && s != nil {
			return unknownEffect, nil
		}
		if status == missingEffect && prior != nil {
			return differentEffect, actual.paragraphCitations(prior.Line)
		}
		if s == nil {
			return status, nil
		}
		want, _ := observedScenario(target.Criterion, c.New)
		if want == nil {
			return unknownEffect, nil
		}
		return effectStatus((s.Examples == nil) == (want.Examples == nil)), actual.paragraphCitations(s.Line)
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

// A repeated Then or And can say the same thing about another action.
// Compare its position among steps of the same keyword and phase. When
// that sequence changed size we cannot identify the reviewed occurrence.
func (c RequirementChange) observeStep(actual *draftItem, expected Scenario, edited Step) (string, []ChoiceLink) {
	s, status := observedScenario(actual.Criterion, expected.Title)
	if s == nil {
		return status, nil
	}
	if (s.Examples == nil) != (expected.Examples == nil) {
		return unknownEffect, nil
	}
	selectSteps := func(steps []Step) []Step {
		var matches []Step
		for _, step := range steps {
			if step.Keyword == edited.Keyword && step.Phase == edited.Phase {
				matches = append(matches, step)
			}
		}
		return matches
	}
	got, want := selectSteps(s.Steps), selectSteps(expected.Steps)
	at := slices.Index(want, edited)
	if at < 0 || len(got) != len(want) {
		return unknownEffect, nil
	}
	candidate := got[at]
	if candidate.Text == edited.Text {
		for _, step := range got {
			if c.priorPassage(step.Text, edited.Text) {
				return unknownEffect, nil
			}
		}
	}
	return effectStatus(candidate.Text == edited.Text), actual.paragraphCitations(candidate.Line)
}

func observeExample(actual, expected *Examples, c RequirementChange) string {
	if actual == nil {
		return missingEffect
	}
	key, value := c.Selector["key"], c.Selector["value"]
	if key == "" {
		return observeUnkeyedCell(actual, expected, c)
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

// An unkeyed replacement needs the complete reviewed row. Seeing both
// the original and its proposed replacement leaves the edit ambiguous.
func observeUnkeyedCell(actual, expected *Examples, c RequirementChange) string {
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
	if count(actual) != count(expected) {
		return differentEffect
	}
	if slices.ContainsFunc(actual.Rows, func(v []string) bool { return slices.Equal(v, c.Cell.Row) }) {
		return unknownEffect
	}
	return matchingEffect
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
