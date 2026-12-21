package cli

import (
	"github.com/opus-domini/faber/internal/spec"
)

const planEditHelp = `Inspect an existing dated plan with plan show --index, --section or --item.
Use the plan role and specs/<id>/plan.md as the destination. Supply one JSON
array even for one operation. Inspect the resulting check for remaining gaps.

  approve         digest, requirements, actor, date, source. Use an independent
                  instruction and both exact current digests. Send alone.
  set-section     field, old, new. Use "" in an empty slot.
  clear-section   field, old. Name summary, decisions, docs, strategy or
                  challenge. Set challenge with old "" to open that group.
  add             kind, text and optional as. M opens a milestone with three
                  groups. Supply parent for TASK, VAL and CLOSE (milestone)
                  or FINAL (phase title). Use @name for an earlier addition.
                  TASK takes optional impacts. VAL requires criteria.
  complete        id, old, text. Fill a placeholder such as "...".
  replace         id, old, text. Change only the exact authored value.
  link, unlink    id and target. TASK addresses an IMP, VAL validates an AC.
  remove          id and old. Retire a declaration without removing children.
  decide          title, actor, date (YYYY-MM-DD), source, why and either
                  affects or scope. Record only an explicit instruction.
  answer, defer   decision fields plus answers or defers and revisit_when.
  supersede       decision fields and id of the predecessor. Keep history.

Target a named field, a new family or an existing ID in scope. Include parent
in the selector for grouped additions. Grant each changed link in order,
including Cites and Uncites. Grant retire for the removed ID. Addresses
and Validates have separate targets. Use direct prose without code fences
for set-section. No plan edit creates execution marks. Any execution or
review file blocks edits.`

const planExamples = `  faber plan show <id> --index --json
  faber plan show <id> --item M01.TASK01 --json
  faber plan show <id> --section strategy --json

  Choose one request for stdin and verify its targets.
  [{"op":"complete","id":"M01.TASK01","old":"...","text":"Document retries."},{"op":"link","id":"M01.TASK01","target":"IMP-01"}]
  [{"op":"add","kind":"M","as":"test","text":"Verify retries"},{"op":"add","kind":"VAL","parent":"@test","criteria":["AC-01"],"text":"Test expiry."}]

  faber plan edit <id> --input - --scope '<scope>' --dry-run --json
  faber plan edit <id> --from - --review <reference> --json
  faber plan reconcile <id> --from - --review <reference> --writer-status <exit> --receipt '<receipt>' --json`

func planDomain() authorDomain {
	return authorDomain{Kind: spec.Plan, Role: spec.Plan, Help: planEditHelp, Example: planExamples,
		Prepare: preparePlan, Observe: observeDraft}
}

func preparePlan(snapshot map[string]string, id string, input []byte) (authorPlan, error) {
	if submittedApproval(input) {
		return prepareApproval(snapshot, id, spec.Plan, input)
	}
	return prepareDraft(spec.Plan, snapshot, id, input, planCapabilities())
}

func planCapabilities() []authorCapability {
	ops := sectionCapabilities(spec.Plan, "summary", "decisions", "docs", "strategy", "challenge")
	for _, family := range []string{"M", "TASK", "VAL", "CLOSE", "FINAL"} {
		add := draftCapability(spec.Plan, family, addDraftItem, "kind", "text", "as?")
		remove := draftCapability(spec.Plan, family, removeDraftItem, "id", oldField)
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
				link := draftCapability(spec.Plan, family, action, "id", "target")
				link.Relations = []string{relation}
				ops = append(ops, link)
			}
		}
		ops = append(ops, add, remove, draftCapability(spec.Plan, family, completeDraftItem, "id", oldField, "text"),
			draftCapability(spec.Plan, family, replaceDraftItem, "id", oldField, "text"))
	}
	for _, action := range []string{decideOp, answerOp, deferOp, supersedeOp} {
		ops = append(ops, planDecisionCapability(action))
	}
	return ops
}

func planDecisionCapability(action string) authorCapability {
	op := draftCapability(spec.Plan, draftDecision, action, "actor", "date", "source", "title", "why", "scope?", "affects?")
	op.Relations = choiceRelations(action)
	switch action {
	case answerOp:
		op.Fields = append(op.Fields, "answers")
	case deferOp:
		op.Fields = append(op.Fields, "defers", "revisit_when")
	case supersedeOp:
		op.Fields = append(op.Fields, "id", "answers?", "defers?", "revisit_when?")
	}
	return op
}
