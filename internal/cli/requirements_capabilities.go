package cli

import (
	"strings"

	"github.com/opus-domini/faber/internal/spec"
)

const (
	askOp             = "ask"
	nonFunctional     = "NFR"
	confirmOp         = "confirm"
	removeResponseOp  = "remove-response"
	replaceResponseOp = "replace-response"
)

var choiceActions = []string{askOp, decideOp, answerOp, deferOp, supersedeOp, amendOp, confirmOp}

func requirementsCapabilities() []authorCapability {
	var ops []authorCapability
	for _, kind := range []string{"G", "NG", "FR", nonFunctional, "AC", "IMP", "RISK"} {
		add := requirementCapability(kind, "add", strings.Fields(operationFields(spec.RequirementOperation{Op: "add", Kind: kind}))[1:]...)
		rel := map[string]string{"FR": "Supports", nonFunctional: "Supports", "AC": "Covers", "IMP": "Sourced from"}[kind]
		add.Relations = []string{citesRelation}
		if rel != "" {
			add.Relations = []string{rel, citesRelation}
		}
		// A removal grants every outgoing link under its original name.
		ops = append(ops, add, requirementAction(kind, textOperation, ""), requirementAction(kind, "remove", "", add.Relations...))
		if kind != "AC" {
			ops = append(ops, requirementAction(kind, "complete", "", citesRelation))
		}
		if rel != "" {
			for _, op := range []string{"link", "unlink"} {
				ops = append(ops, requirementAction(kind, op, "", rel))
			}
		}
	}
	for _, op := range []string{"set-area", "clear-area", moveOp} {
		capability := requirementAction("IMP", op, "")
		if op == moveOp {
			capability.Selector = []string{"before?", "after?"}
		}
		ops = append(ops, capability)
	}
	for _, op := range []string{addResponseOp, replaceResponseOp, removeResponseOp, "link-response", "unlink-response"} {
		selectors, relations := "kind text", []string{"Mitigation", "Check"}
		switch op {
		case addResponseOp:
			selectors = "kind"
			relations = append(relations, citesRelation)
		case replaceResponseOp:
			relations = []string{uncitesRelation, citesRelation}
		case removeResponseOp:
			relations = append(relations, uncitesRelation)
		}
		ops = append(ops, requirementAction("RISK", op, selectors, relations...))
	}
	ops = append(ops,
		requirementAction("AC", cellOperation, "outline column key? value?"),
		requirementAction("AC", "replace-scenario", "scenario", uncitesRelation, citesRelation),
		requirementAction("AC", "replace-step", "scenario keyword text", uncitesRelation, citesRelation),
		requirementAction("AC", "replace-example", "outline key value"),
		requirementAction("track", "set-track", ""),
		requirementAction("no-impacts", "set-no-impacts", "", uncitesRelation, citesRelation),
		requirementAction("no-impacts", "clear-no-impacts", "", uncitesRelation))
	for _, field := range spec.RequirementFields() {
		ops = append(ops, requirementAction(field, "set-section", "", uncitesRelation, citesRelation), requirementAction(field, "clear-section", "", uncitesRelation))
	}
	return append(ops, requirementChoices()...)
}

func requirementAction(kind, op, selector string, relations ...string) authorCapability {
	a := requirementCapability(kind, op, strings.Fields(editFields[op])...)
	if op == textOperation {
		a.Exact = newField
	}
	if op == textOperation && (kind == "FR" || kind == nonFunctional) {
		relations = []string{uncitesRelation, citesRelation}
		a.Phase = "pending or confirming an approved rule amendment"
		a.Refusal = "Require an eligible pending draft or the exact rule replacement alongside its sourced confirmation before execution."
	}
	if op == removeDraftItem {
		a.Generated = []string{draftRetire}
	}
	a.Selector = strings.Fields(selector)
	a.Relations = relations
	return a
}

func requirementChoices() []authorCapability {
	fields := map[string]string{
		askOp:       "title for? delegated_to? impact suggested? affects?",
		decideOp:    "title affects? scope? why alternative? revisit_when?",
		answerOp:    "title affects? scope? why alternative? answers revisit_when?",
		deferOp:     "title affects? scope? why alternative? defers revisit_when",
		supersedeOp: "id title affects? scope? why alternative? answers? defers? revisit_when?",
		amendOp:     "title changes before after why impact",
		confirmOp:   "id",
	}
	var ops []authorCapability
	for _, action := range choiceActions {
		kind := "DEC"
		if action == askOp {
			kind = "Q"
		}
		if action == amendOp || action == confirmOp {
			kind = amendmentSubject
		}
		a := requirementCapability(kind, action, strings.Fields("actor date source "+fields[action])...)
		a.Relations = choiceRelations(action)
		a.Phase = "before execution"
		switch action {
		case askOp, decideOp:
			a.Refusal = "Require an explicit instruction and source. Refuse once execution or review begins."
		case answerOp, deferOp, supersedeOp:
			a.Refusal = "Require an explicit instruction and source, a valid predecessor and no execution or review."
		case amendOp, confirmOp:
			a.Phase = "pending draft or sourced change to an approved rule, before execution"
			if action == amendOp {
				a.Generated = []string{invalidateOp}
				a.Refusal = "On an approved FR or NFR, grant invalidate for requirements and any approved plan. Keep the original rule until confirmation."
			} else {
				a.Refusal = "Require explicit confirmation. For a proposed change to an approved rule, grant and submit its exact replace-text together with confirm. For a draft amendment, confirm alone."
			}
		}
		ops = append(ops, a)
	}
	return ops
}

// The grant order follows the links in the declaration, then its citations.
func choiceRelations(action string) []string {
	switch action {
	case answerOp:
		return []string{"Answers", affectsRelation, citesRelation}
	case deferOp:
		return []string{"Defers", affectsRelation, citesRelation}
	case supersedeOp:
		return []string{"Supersedes", "Answers", "Defers", affectsRelation, citesRelation}
	case amendOp:
		return []string{"Changes", citesRelation}
	case confirmOp:
		return []string{citesRelation}
	default:
		return []string{affectsRelation, citesRelation}
	}
}
