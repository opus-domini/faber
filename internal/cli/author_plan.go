package cli

import (
	"slices"

	"github.com/opus-domini/faber/internal/spec"
)

const (
	draftDecision     = "DEC"
	draftDifferent    = "different"
	draftRetire       = "retire"
	setDraftSection   = "set-section"
	clearDraftSection = "clear-section"
	setDraftField     = "set-field"
	clearDraftField   = "clear-field"
	completeDraftItem = "complete"
	replaceDraftItem  = "replace"
	removeDraftItem   = "remove"
	unlinkDraftItem   = "unlink"
	linkDraftItem     = "link"
	addDraftItem      = "add"
)

const planEditHelp = `Inspect an existing dated plan with plan show --index, --section or --item.
Use the plan role and specs/<id>/plan.md as the destination. Supply one JSON
array even for one operation. Inspect the resulting check for remaining gaps.

  set-section     field, old, new. Use "" in an empty slot. Name summary,
                  decisions, strategy or risks. Write risks as a list with
                  one open risk per item.
  clear-section   field, old.
  set-field       field, old, new. Name branch, boundary with its name or
                  delivers with the milestone as its parent. Use old "" to
                  write the first value.
  clear-field     field, old and the same name or parent.
  add             kind, text and optional as. M opens a milestone with three
                  groups. Supply parent for TASK, VAL and CLOSE (milestone)
                  or FINAL (phase title). Use @name for an earlier addition.
                  TASK takes optional impacts. VAL requires criteria.
  complete        id, old, text. Fill a placeholder such as "...".
  replace         id, old, text. Change only the exact authored value.
  link, unlink    id and target. TASK addresses an IMP, VAL validates an AC.
  remove          id and old. Retire a declaration without removing children.
  decide          title, actor, date (YYYY-MM-DD), source, why and either
                  affects or scope. Add the alternative that lost and
                  revisit_when if known. Record only an explicit instruction.
  answer, defer   decision fields plus answers or defers. A deferral
                  requires revisit_when.
  supersede       decision fields and id of the predecessor. Keep history.

Target a named field, a new family or an existing ID in scope. Include parent
in the selector for grouped additions and delivers, and name for a boundary. Grant each changed link in order,
including Cites and Uncites. Grant retire for the removed ID. Addresses
and Validates have separate targets. Use direct prose without code fences
for set-section. No plan edit creates execution marks. Any execution or
review file blocks edits. A person approves the plan with faber approve.`

const planExamples = `  faber plan show <id> --index --json
  faber plan show <id> --item M01.TASK01 --json
  faber plan show <id> --section strategy --json

  Choose one request for stdin and verify its targets.
  [{"op":"complete","id":"M01.TASK01","old":"...","text":"Document retries."},{"op":"link","id":"M01.TASK01","target":"IMP-01"}]
  [{"op":"add","kind":"M","as":"test","text":"Verify retries"},{"op":"add","kind":"VAL","parent":"@test","criteria":["AC-01"],"text":"Test expiry."}]
  [{"op":"set-field","field":"boundary","name":"internal/retry","old":"","new":"Owns the retry limit."}]

  faber plan edit <id> --input - --scope '<scope>' --dry-run --json
  faber plan edit <id> --from - --review <reference> --json
  faber plan reconcile <id> --from - --review <reference> --writer-status <exit> --receipt '<receipt>' --json`

func planDomain() authorDomain {
	return authorDomain{Kind: spec.Plan, Role: spec.Plan, Help: planEditHelp, Example: planExamples,
		Prepare: preparePlan, Observe: observeDraft}
}

func preparePlan(snapshot map[string]string, id string, input []byte) (authorPlan, error) {
	if err := refuseApproval(id, input); err != nil {
		return authorPlan{}, err
	}
	return prepareDraft(snapshot, id, input)
}

func planCapabilities() []authorCapability {
	ops := slices.Concat(sectionCapabilities("summary", "decisions", "strategy", "risks"), planFieldCapabilities())
	for _, family := range []string{"M", "TASK", "VAL", "CLOSE", "FINAL"} {
		add := draftCapability(family, addDraftItem, "kind", "text", "as?")
		remove := draftCapability(family, removeDraftItem, "id", oldField)
		if family != "M" {
			add.Fields = append(add.Fields, "parent")
			add.Selector = []string{"parent"}
		}
		if family == "TASK" || family == "VAL" {
			target, relation := "impacts?", "Addresses"
			if family == "VAL" {
				target, relation = "criteria", "Validates"
			}
			add.Fields = append(add.Fields, target)
			add.Relations = append([]string{relation}, add.Relations...)
			remove.Relations = []string{relation, uncitesRelation}
			for _, action := range []string{linkDraftItem, unlinkDraftItem} {
				link := draftCapability(family, action, "id", "target")
				link.Relations = []string{relation}
				ops = append(ops, link)
			}
		}
		ops = append(ops, add, remove, draftCapability(family, completeDraftItem, "id", oldField, "text"),
			draftCapability(family, replaceDraftItem, "id", oldField, "text"))
	}
	for _, action := range []string{decideOp, answerOp, deferOp, supersedeOp} {
		ops = append(ops, planDecisionCapability(action))
	}
	return ops
}

// planFieldCapabilities covers the fields that stand on a line of their own. The
// selector tells which milestone or which boundary the line belongs to.
func planFieldCapabilities() []authorCapability {
	var ops []authorCapability
	for _, field := range planFields {
		var selector []string
		switch field {
		case "delivers":
			selector = []string{"parent"}
		case "boundary":
			selector = []string{"name"}
		}
		set := draftCapability(field, setDraftField, slices.Concat([]string{"field"}, selector, []string{oldField, newField})...)
		remove := draftCapability(field, clearDraftField, slices.Concat([]string{"field"}, selector, []string{oldField})...)
		set.Selector, remove.Selector = selector, selector
		ops = append(ops, set, remove)
	}
	return ops
}

func planDecisionCapability(action string) authorCapability {
	op := draftCapability(draftDecision, action, "actor", "date", "source", "title", "why", "alternative?", "scope?", "affects?")
	op.Relations = choiceRelations(action)
	switch action {
	case decideOp:
		op.Fields = append(op.Fields, "revisit_when?")
	case answerOp:
		op.Fields = append(op.Fields, "answers", "revisit_when?")
	case deferOp:
		op.Fields = append(op.Fields, "defers", "revisit_when")
	case supersedeOp:
		op.Fields = append(op.Fields, "id", "answers?", "defers?", "revisit_when?")
	}
	return op
}

func sectionCapabilities(fields ...string) []authorCapability {
	var ops []authorCapability
	for _, field := range fields {
		ops = append(ops, draftCapability(field, setDraftSection, "field", oldField, newField),
			draftCapability(field, clearDraftSection, "field", oldField))
	}
	return ops
}

func draftCapability(subject, action string, fields ...string) authorCapability {
	op := authorCapability{Role: spec.Plan, Command: planEditCommand, Subject: subject, Action: action, Fields: fields, Phase: "before execution",
		Refusal: "Requires exact scope approval, an unapproved or superseded plan and an exact selector. Preserve decisions, coverage and the execution boundary."}
	switch action {
	case addDraftItem, completeDraftItem:
		op.Relations = []string{citesRelation}
	case removeDraftItem:
		op.Generated = []string{draftRetire}
		op.Relations = []string{uncitesRelation}
	case clearDraftSection, clearDraftField:
		op.Relations = []string{uncitesRelation}
	case replaceDraftItem, setDraftSection, setDraftField:
		op.Relations = []string{uncitesRelation, citesRelation}
	}
	return op
}
