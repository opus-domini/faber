package spec

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

const (
	fieldKind       = "field"
	removeItem      = "remove"
	linkItem        = "link"
	unlinkItem      = "unlink"
	moveItem        = "move"
	areaSet         = "set-area"
	areaClear       = "clear-area"
	fillItem        = "complete"
	sectionSet      = "set-section"
	sectionClear    = "clear-section"
	trackSet        = "set-track"
	absenceSet      = "set-no-impacts"
	absenceClear    = "clear-no-impacts"
	noImpactsField  = "no-impacts"
	responseAdd     = "add-response"
	responseReplace = "replace-response"
	responseRemove  = "remove-response"
	responseLink    = "link-response"
	responseUnlink  = "unlink-response"
	editScenario    = "replace-scenario"
	editStep        = "replace-step"
	editExample     = "replace-example"
)

func (op RequirementOperation) spliceOnly() bool {
	return op.Op == addOperation || op.Op == replaceText || op.Op == replaceCell
}

func (op RequirementOperation) fieldName() string {
	switch op.Op {
	case sectionSet, sectionClear:
		return op.Field
	case trackSet:
		return "track"
	case absenceSet, absenceClear:
		return noImpactsField
	}
	return ""
}

func (op RequirementOperation) validateTransition(i int) error {
	if op.Choice != nil {
		if err := op.Choice.validate(Requirements); err != nil || op.Choice.Op != op.Op {
			return op.failure(i, invalidInput, "op", fmt.Sprintf("Check the choice fields for %s: %v", op.Op, err))
		}
		return nil
	}
	if field := op.fieldName(); field != "" {
		if strings.HasPrefix(op.Op, "set-") && op.New == "" || op.Old == op.New {
			return op.failure(i, invalidInput, "new", "Set a different visible value or explicitly clear the existing field.")
		}
		return nil
	}
	if !itemID.MatchString(op.ID) && (op.Op != responseAdd || !strings.HasPrefix(op.ID, "@")) {
		return op.failure(i, invalidInput, "id", "Select an existing declaration in this record.")
	}
	if !op.validSubjectInput() {
		return op.failure(i, invalidInput, "op", "Check the operation, subject, exact prior value and selector.")
	}
	return nil
}

func (op RequirementOperation) validSubjectInput() bool {
	switch op.Op {
	case linkItem, unlinkItem:
		return op.Target != ""
	case moveItem:
		return (op.Before == "") != (op.After == "")
	case removeItem, areaClear:
		return op.Old != ""
	case areaSet, fillItem:
		return singleLine(op.New) && op.Old != op.New
	case editScenario, editStep:
		return singleLine(op.Old) && singleLine(op.New) && op.Old != op.New
	case editExample:
		return op.Where != nil && len(op.Prior) > 0 && !maps.Equal(op.Values, op.Prior)
	}
	return op.validResponse()
}

func (op RequirementOperation) validResponse() bool {
	if op.Kind != "Mitigation" && op.Kind != "Check" {
		return false
	}
	switch op.Op {
	case responseAdd:
		return singleLine(op.Text)
	case responseRemove:
		return op.Old != ""
	case responseReplace:
		return op.Old != "" && singleLine(op.New) && op.Old != op.New
	case responseLink, responseUnlink:
		return op.Old != "" && op.Target != ""
	}
	return false
}

// Prepare the entire request on snapshots. Regular declarations in a group
// keep forward aliases. Explicit transitions see preceding changes, never
// writes to disk. A failed operation discards the whole candidate.
func (r Report) prepareTransitions(ops []RequirementOperation) (RequirementsEdit, error) {
	d := r.Records[Requirements]
	orig, err := r.draftIndex()
	if err != nil {
		return RequirementsEdit{}, err
	}
	if _, err := orig.numbers(); err != nil {
		return RequirementsEdit{}, err
	}
	b := transitionBatch{initial: orig, current: r, aliases: map[string]string{}, touched: map[string]bool{}}
	for i, op := range ops {
		if err := op.Validate(i); err != nil {
			return RequirementsEdit{}, err
		}
	}
	for i := 0; i < len(ops); {
		var n int
		n, err = b.apply(ops[i:], i)
		if err != nil {
			return RequirementsEdit{}, err
		}
		i += n
	}
	after := b.current.Records[Requirements]
	if d.Digest == after.Digest {
		return RequirementsEdit{}, &RequirementError{Reason: duplicateTarget, Detail: "The batch has no net change."}
	}
	next, err := b.current.draftIndex()
	if err != nil {
		return RequirementsEdit{}, err
	}
	for i := range b.changes {
		if err := b.changes[i].locateSource(orig); err != nil {
			return RequirementsEdit{}, err
		}
		if err := b.changes[i].locateResult(next); err != nil {
			return RequirementsEdit{}, err
		}
	}
	return RequirementsEdit{Record: Record{r.ID, Requirements}, Path: d.Path, Before: d.Digest, After: after.Digest, State: after.State, Changes: b.changes, Aliases: b.aliases, data: after.source}, nil
}

type transitionBatch struct {
	initial *draftIndex
	current Report
	aliases map[string]string
	touched map[string]bool
	changes []RequirementChange
}

func (op RequirementOperation) subjectKey() string {
	switch op.Op {
	case linkItem, unlinkItem:
		return "edge/" + op.Target
	case areaSet, areaClear:
		return "area"
	case moveItem:
		return moveItem
	case responseAdd:
		return "response/" + op.Kind + "/" + op.Text
	case responseLink, responseUnlink:
		return "response-link/" + op.Kind + "/" + op.Old + "/" + op.Target
	case responseReplace, responseRemove:
		return "response/" + op.Kind + "/" + op.Old
	}
	return "content"
}

// Claim resolved IDs and link targets before applying a transition, keeping
// the original response selector even when its text changes in this batch.
func (b *transitionBatch) claim(i int, op RequirementOperation) error {
	if op.Choice != nil {
		op.ID = op.Choice.ID
		if op.ID == "" {
			return nil
		}
	}
	if b.touched["added/"+op.ID] && op.Op != responseAdd {
		if op.Choice != nil {
			return op.failure(i, duplicateTarget, "id", "Review the new choice before confirming or superseding it in a separate request.")
		}
		return op.failure(i, duplicateTarget, "id", "This request creates the selected ID. Supply its text and links in add and submit later edits separately.")
	}
	key := op.ID + "/" + op.subjectKey()
	if name := op.fieldName(); name != "" {
		key = "field/" + name
	}
	if b.touched[key] || op.ID != "" && (b.touched["removed/"+op.ID] || op.Op == removeItem && b.touched["item/"+op.ID]) {
		return op.failure(i, duplicateTarget, "id", "Do not change the same passage twice or combine removal with edits to the removed subject.")
	}
	b.touched[key] = true
	if op.ID != "" {
		b.touched["item/"+op.ID] = true
	}
	if op.Op == removeItem {
		b.touched["removed/"+op.ID] = true
	}
	return nil
}

func (b *transitionBatch) apply(ops []RequirementOperation, i int) (int, error) {
	idx, err := b.current.draftIndex()
	if err != nil {
		return 0, err
	}
	idx.retainProtections(b.initial)
	if ops[0].spliceOnly() {
		return b.splices(idx, ops, i)
	}
	op := ops[0]
	if err := b.resolveLocal(&op, i); err != nil {
		return 0, err
	}
	if err := b.claim(i, op); err != nil {
		return 0, err
	}
	// A link can be changed before or after its response text. Select
	// against the original value, and retain that selector in the scope.
	selector := op.Old
	if err := b.resolveResponse(&op, i); err != nil {
		return 0, err
	}
	source, c, err := b.change(idx, op, i)
	if err != nil {
		return 0, err
	}
	if op.Op == responseLink || op.Op == responseUnlink {
		c.Selector["text"] = selector
		c.Old = selector
	}
	next := b.current.withRequirements(source)
	after, err := next.draftIndex()
	if err != nil {
		return 0, err
	}
	if !inspectable(after.doc) || source == string(idx.doc.source) {
		return 0, op.failure(i, invalidInput, "input", "The transition is invalid or would have no effect. Check the record and links.")
	}
	if err := verifyTransition(idx, after, op, &c); err != nil {
		return 0, op.failure(i, invalidInput, "input", err.Error())
	}
	if op.Choice != nil && op.Op != confirmChoice {
		b.touched["added/"+c.ID] = true
	}
	b.changes = append(b.changes, c)
	b.current = next
	return 1, nil
}

// The edited passage can depend on reference definitions outside its block.
func (c *RequirementChange) recordCitations(before, after *draftIndex) error {
	var selected []ChoiceLink
	switch c.Op {
	case confirmChoice:
		item := before.byID[c.ID]
		c.PriorCitations = before.doc.citationsBetween(item.Line, item.EndLine)
	case sectionSet, sectionClear, absenceSet, absenceClear:
		text, line, err := after.doc.RequirementSection(c.ID)
		if err != nil {
			return err
		}
		c.Line = line
		selected = after.doc.sectionCitations(text, line)
	case responseAdd, responseReplace, editScenario, editStep, fillItem:
		selected = after.doc.citationsBetween(c.EditLine, c.EditLine)
	}
	if c.Op != confirmChoice {
		c.Effects = append(c.Effects, changedCitations(c.PriorCitations, selected)...)
	}
	if !before.doc.citationsMatch(after.doc, c.Effects, c.Op == removeItem) {
		return fmt.Errorf("the edit would change research citations outside its permitted scope")
	}
	return nil
}

// Retain the other records and their lifecycle restrictions after each
// operation. The report is never shared with the caller's previous graph.
func (r Report) withRequirements(source string) Report {
	return r.withBaseline(Requirements, source)
}

func (b *transitionBatch) resolveResponse(op *RequirementOperation, i int) error {
	switch op.Op {
	case responseLink, responseUnlink, responseReplace, responseRemove:
	default:
		return nil
	}
	for _, change := range b.changes {
		if change.ID != op.ID || change.Selector["kind"] != op.Kind {
			continue
		}
		if change.Op == responseAdd && change.New == op.Old {
			return op.failure(i, duplicateTarget, "old", "This request creates the response. Supply its text and links in add-response.")
		}
		if change.Old == op.Old && (change.Op == responseRemove || op.Op == responseRemove) {
			return op.failure(i, duplicateTarget, "old", "Do not edit the links of a response being removed.")
		}
		if change.Op != responseReplace {
			continue
		}
		if change.New == op.Old {
			return op.failure(i, duplicateTarget, "old", "Select the original response text, not a value supplied by a preceding edit.")
		}
		if change.Old == op.Old {
			op.Old = change.New
			break
		}
	}
	return nil
}

func (b *transitionBatch) resolveLocal(op *RequirementOperation, i int) error {
	op.Targets = slices.Clone(op.Targets)
	items := []*string{&op.ID, &op.Target}
	for j := range op.Targets {
		items = append(items, &op.Targets[j])
	}
	for _, p := range items {
		if name, ok := strings.CutPrefix(*p, "@"); ok {
			if b.aliases[name] == "" {
				return op.failure(i, "unknown_alias", "id", "Use an earlier local name for this operation.")
			}
			*p = b.aliases[name]
		}
	}
	return nil
}

// A choice in this batch can add protection, but lifting an existing one
// takes effect only in the next request. Apply this to both ends of links.
func (idx *draftIndex) retainProtections(initial *draftIndex) {
	for _, item := range idx.ordered {
		original := initial.byID[item.ID]
		if original == nil {
			continue
		}
		for _, id := range original.ProtectedBy {
			if !slices.Contains(item.ProtectedBy, id) {
				item.ProtectedBy = append(item.ProtectedBy, id)
			}
		}
	}
}

func (b *transitionBatch) splices(idx *draftIndex, ops []RequirementOperation, i int) (int, error) {
	n := 0
	for n < len(ops) && ops[n].spliceOnly() {
		n++
	}
	part := slices.Clone(ops[:n])
	for j, op := range part {
		if op.Op == addOperation {
			if b.aliases[op.As] != "" {
				return 0, op.failure(i+j, duplicateTarget, "as", "Use a distinct local name throughout the request.")
			}
		} else if err := b.claim(i+j, op); err != nil {
			return 0, err
		}
		b.resolveSpliceNames(&part[j])
	}
	result, err := b.current.prepareSplices(idx, part)
	if err != nil {
		var issue *RequirementError
		if errors.As(err, &issue) && issue.Index != nil {
			*issue.Index += i
		}
		return 0, err
	}
	maps.Copy(b.aliases, result.Aliases)
	for _, c := range result.Changes {
		c.Index += i
		if c.Op == addOperation {
			b.touched["added/"+c.ID] = true
		}
		b.changes = append(b.changes, c)
	}
	b.current = b.current.withRequirements(result.Result())
	return n, nil
}

func (b *transitionBatch) change(idx *draftIndex, op RequirementOperation, i int) (string, RequirementChange, error) {
	c := RequirementChange{Index: i, ID: op.ID, Op: op.Op, Target: op.ID, Old: op.Old, New: op.New}
	if op.Choice != nil {
		change, err := b.current.PrepareChoice(Requirements, *op.Choice)
		if err != nil {
			return "", c, op.failure(i, lockedDraft, "op", err.Error())
		}
		c.Kind, c.Target, c.ID, c.Effects = op.Choice.family(), change.Target, change.ID, change.Links
		return change.Source, c, nil
	}
	if err := b.guard(idx, op, i); err != nil {
		return "", c, err
	}
	var source string
	var err error
	if name := op.fieldName(); name != "" {
		c.Kind, c.Target, c.ID = fieldKind, name, name
		source, err = idx.editField(op, &c)
	} else {
		item := idx.byID[op.ID]
		c.Kind, c.Line, c.EndLine = item.Kind, item.Line, item.EndLine
		source, err = idx.editSubject(item, op, &c)
	}
	if err != nil {
		return "", c, op.failure(i, invalidInput, "input", err.Error())
	}
	return source, c, nil
}

func (b *transitionBatch) guard(idx *draftIndex, op RequirementOperation, i int) error {
	reasons := slices.Clone(idx.reasons)
	if op.ID != "" {
		item := idx.byID[op.ID]
		if item == nil {
			return op.failure(i, unknownID, "id", "Use a live declaration at the inspected revision.")
		}
		if !item.Complete && op.Op != fillItem || item.Complete && op.Op == fillItem {
			reasons = append(reasons, "Select an incomplete placeholder for complete, or a complete declaration for other changes.")
		}
		reasons = append(reasons, b.blockers(item, op)...)
		if op.Op == removeItem {
			for _, link := range item.Links {
				if link.Relation == citesReference {
					continue
				}
				if err := idx.checkTarget(link.ID); err != nil {
					reasons = append(reasons, err.Error()+".")
				}
			}
		}
	}
	if len(reasons) > 0 {
		return op.failure(i, lockedDraft, "id", strings.Join(reasons, " "))
	}
	return nil
}

func (b *transitionBatch) blockers(item *draftItem, op RequirementOperation) []string {
	var reasons []string
	for _, id := range item.ProtectedBy {
		reasons = append(reasons, "Protected by "+id+".")
	}
	if original := b.initial.byID[item.ID]; original != nil && op.Op == removeItem {
		for _, l := range original.Incoming {
			if !b.released(l, item.ID) {
				reasons = append(reasons, fmt.Sprintf("Incoming %s from %s at L%d.", l.Relation, l.ID, l.Line))
			}
		}
	}
	if op.Op == removeItem {
		for _, l := range item.Incoming {
			if original := b.initial.byID[item.ID]; original == nil || !slices.ContainsFunc(original.Incoming, func(v ChoiceLink) bool { return v.ID == l.ID && v.Relation == l.Relation }) {
				reasons = append(reasons, "Incoming "+l.Relation+" from "+l.ID+".")
			}
		}
	}
	return reasons
}

func (b *transitionBatch) released(l ChoiceLink, to string) bool {
	for _, c := range b.changes {
		if c.ID != l.ID || c.Op != unlinkItem && c.Op != responseUnlink {
			continue
		}
		for _, e := range c.Effects {
			if e.ID == to && e.Relation == l.Relation {
				return true
			}
		}
	}
	return false
}

func verifyTransition(idx, next *draftIndex, op RequirementOperation, c *RequirementChange) error {
	switch {
	case c.Kind == fieldKind:
		value, _, err := next.doc.RequirementSection(c.ID)
		if err != nil || value != ending(idx.doc.source, op.New) {
			return fmt.Errorf("cannot verify the exact field and boundaries")
		}
	case op.Op == removeItem:
		if next.byID[c.ID] != nil || !slices.ContainsFunc(next.doc.Retired, func(r RuleLocation) bool { return r.ID == c.ID }) {
			return fmt.Errorf("expected a visible reservation for %s", c.ID)
		}
	default:
		if err := verifySubject(idx.byID[c.ID], next.byID[c.ID], op, c); err != nil {
			return err
		}
	}
	if err := verifyNeighbors(idx, next, op, *c); err != nil {
		return err
	}
	return c.recordCitations(idx, next)
}

func verifySubject(before, item *draftItem, op RequirementOperation, c *RequirementChange) error {
	if item == nil || !item.Complete {
		return fmt.Errorf("the resulting declaration is incomplete or missing")
	}
	if op.Choice != nil {
		c.Line = item.Line
	}
	switch op.Op {
	case areaSet, areaClear:
		if item.Area != op.New || item.Value != before.Value {
			return fmt.Errorf("the requested area would change the impact description or be read as text")
		}
	case fillItem:
		if item.Value != op.New || item.Area != before.Area {
			return fmt.Errorf("complete only the description. Change the impact area separately")
		}
	}
	return nil
}

func verifyNeighbors(idx, next *draftIndex, op RequirementOperation, c RequirementChange) error {
	for _, s := range idx.ordered {
		if s.ID == c.ID {
			continue
		}
		if actual := next.byID[s.ID]; actual == nil || s.Block != actual.Block || s.Complete != actual.Complete {
			return fmt.Errorf("unexpected change to %s", s.ID)
		}
	}
	if len(next.ordered) != len(idx.ordered) && op.Choice == nil && op.Op != removeItem {
		return fmt.Errorf("unexpected declaration count")
	}
	return nil
}

func (b *transitionBatch) resolveSpliceNames(op *RequirementOperation) {
	for _, refs := range []*[]string{&op.Goals, &op.Covers, &op.Sources} {
		*refs = slices.Clone(*refs)
		for k, ref := range *refs {
			if name, yes := strings.CutPrefix(ref, "@"); yes && b.aliases[name] != "" {
				(*refs)[k] = b.aliases[name]
			}
		}
	}
}
