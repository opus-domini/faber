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

const researchEditHelp = `Inspect the dated research with research show --index, --section or --item.
Use the research role and specs/<id>/research.md as the destination.
Supply a JSON array even for one operation.

  set-section     field, old, new. Use the exact prose or "" in an empty slot.
  clear-section   field, old. Name question, comparison, recommendation or
                  challenge. Set challenge with old "" to open the group.
  complete        id, old and the four source fields to fill a placeholder.
  replace         id, old and the four source fields to correct a live source.
  add             kind REF, source, revision (version or date), claim and
                  limitation. Optional as names the generated ID locally.
  remove          id and old. Retire only an uncited source.

Use the field name, REF for additions or the existing ID as the scope target.
Grant Cites and Uncites links and the generated retire effect explicitly.
Use direct prose without code fences for set-section. A research draft can
cite its own registered IDs. Complete the register before citing it from
requirements or plan. A citation in either record blocks removal.
Any review file blocks edits. Research materials remain untouched.`

const researchExamples = `  faber research show <id> --index --json
  faber research show <id> --item REF-01 --json
  faber research show <id> --section comparison --json

  Choose one request for stdin and verify its targets.
  [{"op":"complete","id":"REF-01","old":"...","source":"Project guide","revision":"2026-12-01","claim":"Documents the retry limit.","limitation":"Does not cover offline use."}]
  [{"op":"set-section","field":"question","old":"","new":"How do retry limits compare?"}]

  faber research edit <id> --input - --scope '<scope>' --dry-run --json
  faber research edit <id> --from - --review <reference> --json
  faber research reconcile <id> --from - --review <reference> --writer-status <exit> --receipt '<receipt>' --json`

func researchDomain() authorDomain {
	return authorDomain{Kind: spec.Research, Role: spec.Research, Help: researchEditHelp, Example: researchExamples,
		Prepare: prepareResearch, Observe: observeDraft}
}

func prepareResearch(snapshot map[string]string, id string, input []byte) (authorPlan, error) {
	return prepareDraft(spec.Research, snapshot, id, input, researchCapabilities())
}

func researchCapabilities() []authorCapability {
	ops := sectionCapabilities(spec.Research, "question", "comparison", "recommendation", "challenge")
	fields := []string{"source", revisionField, "claim", "limitation"}
	for _, action := range []string{addDraftItem, completeDraftItem, replaceDraftItem, removeDraftItem} {
		names := []string{"id", oldField}
		if action == addDraftItem {
			names = []string{"kind", "as?"}
		}
		if action != removeDraftItem {
			names = slices.Concat(names, fields)
		}
		ops = append(ops, draftCapability(spec.Research, "REF", action, names...))
	}
	return ops
}

func sectionCapabilities(kind string, fields ...string) []authorCapability {
	var ops []authorCapability
	for _, field := range fields {
		ops = append(ops, draftCapability(kind, field, setDraftSection, "field", oldField, newField),
			draftCapability(kind, field, clearDraftSection, "field", oldField))
	}
	return ops
}

func draftCapability(kind, subject, action string, fields ...string) authorCapability {
	op := authorCapability{Role: kind, Command: kind + " edit", Subject: subject, Action: action, Fields: fields,
		Phase: "before review", Refusal: "Requires a known dependency set and an exact selector. A cited source cannot be retired."}
	if kind == spec.Plan {
		op.Phase = "before execution"
		op.Refusal = "Requires exact scope approval, an unapproved or superseded plan and an exact selector. Preserve decisions, coverage and the execution boundary."
	}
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
