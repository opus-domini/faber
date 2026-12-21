package cli

import (
	"encoding/json/v2"
	"errors"
	"maps"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/portal"
)

const (
	portalTitleKey  = "title"
	portalFieldKey  = "field"
	portalPathKey   = "path"
	portalSourceKey = "source"
	portalOldKey    = "old"
	portalNewKey    = "new"
	docsRole        = "docs"
	setADRField     = "set-field"
	catalogOp       = "catalog"
	linkOp          = "link"
	unlinkOp        = "unlink"
	sidebarOp       = "set-link"
	previewRole     = "preview"
	challengeRole   = "challenge"
	handoffOp       = "handoff"
)

// All portal operations use exact string members. Presence matters even for
// empty values such as an unlisted decision's missing catalog row.
func portalInput(input []byte) ([]map[string]string, error) {
	if err := validateAuthorJSON(input, "input", '['); err != nil {
		return nil, err
	}
	var raw []map[string]string
	if err := json.Unmarshal(input, &raw); err != nil || len(raw) == 0 || len(raw) > authorOperations {
		return nil, inputError("input", "Use one to 128 operations with explicit string fields.")
	}
	return raw, nil
}

func portalKeys(op map[string]string, keys ...string) bool {
	if len(op) != len(keys)+1 || op["op"] == "" {
		return false
	}
	for _, key := range keys {
		if _, ok := op[key]; !ok {
			return false
		}
	}
	return true
}

func singlePortalOp(input []byte, op, key string) (string, error) {
	edits, err := portalInput(input)
	if err != nil {
		return "", err
	}
	if len(edits) != 1 || edits[0]["op"] != op || !portalKeys(edits[0], key) || strings.TrimSpace(edits[0][key]) == "" {
		return "", inputError("input", "Supply only one "+op+" operation with "+key+".")
	}
	return edits[0][key], nil
}

func decisionDomain() authorDomain {
	return authorDomain{
		Kind: adrKind, Role: docsRole, Paths: decisionPaths, Prepare: prepareDecision, Observe: observeDecision,
		Help: `Use a four-digit ADR ID. Get the exact values and paths with adr show
<ID> --index. Only a Proposed ADR is editable. Use set-field with field,
old and new. The scope target is context, decision, alternatives,
consequences, title, status or date. For status include a plain source
and set Accepted or Rejected only on a complete decision.
Replace only ordinary paragraphs and lists in narrative fields.
Preserve code, tables, headings, links and other structured content.

Include {"op":"catalog","old":"<exact row>"} once if row metadata must
change. Use an empty old for a missing row. Omit catalog when the row
already matches the requested metadata. Repair only outstanding work.
Use link or unlink with relation Extends, Amends or Supersedes and id
of an earlier listed decision. Change each relationship once per batch.
Never combine relationships with a status change. Obtain authorization
for separate requests and reconcile relationships first. Do not split
a request automatically. Catalog and relationship grants target
the owning ID at the marked catalog path. Include each relation and id
in links. Files publish separately. Reconcile before any repair.`,
		Example: `  faber adr edit 0001 --input - --dry-run --json --scope '{"origin":"request","role":"docs","destination":"docs/internals/adr/0001-time.md","required":[{"op":"set-field","target":"context"}],"exclude":["create"]}'`,
	}
}

func decisionPaths(root *os.Root, id string, _ []byte) ([]string, error) {
	return portal.DecisionPaths(root, id)
}

func decisionInput(input []byte) ([]portal.DecisionChange, error) {
	ops, err := portalInput(input)
	if err != nil {
		return nil, err
	}
	var edits []portal.DecisionChange
	for _, op := range ops {
		accepted := false
		switch op["op"] {
		case setADRField:
			keys := []string{portalFieldKey, portalOldKey, portalNewKey}
			if op[portalFieldKey] == statusField {
				keys = append(keys, portalSourceKey)
			}
			accepted = portalKeys(op, keys...)
		case catalogOp:
			accepted = portalKeys(op, portalOldKey)
		case linkOp, unlinkOp:
			accepted = portalKeys(op, "relation", "id")
		}
		if !accepted {
			return nil, inputError("input", "Supply the exact fields of set-field, catalog, link or unlink.")
		}
		edits = append(edits, portal.DecisionChange{Op: op["op"], Field: op[portalFieldKey], Old: op[portalOldKey], New: op[portalNewKey], Source: op[portalSourceKey], Relation: op["relation"], ID: op["id"]})
	}
	return edits, nil
}

func prepareDecision(snapshot map[string]string, id string, input []byte) (authorPlan, error) {
	var plan authorPlan
	edits, err := decisionInput(input)
	if err != nil {
		return plan, err
	}
	base, err := portal.InspectDecision(snapshot, id)
	if err != nil {
		return plan, err
	}
	next, after, err := base.EditDecision(snapshot, edits)
	if err != nil {
		return plan, err
	}
	for _, name := range []string{base.Path, base.Catalog} {
		if snapshot[name] != next[name] {
			plan.Files = append(plan.Files, authorFile{Path: name, Before: snapshot[name], After: next[name]})
		}
	}
	for _, edit := range edits {
		effect := authorEffect{Op: edit.Op, ID: id, Path: base.Catalog, Target: id, Details: edit}
		switch edit.Op {
		case setADRField:
			effect.Path, effect.Target = base.Path, edit.Field
		case catalogOp:
			effect.Details = base.CatalogChange(after)
		case linkOp, unlinkOp:
			effect.Links = []authorLink{{Relation: edit.Relation, ID: edit.ID}}
		}
		plan.Effects = append(plan.Effects, effect)
	}
	plan.Check = after.Check
	return plan, nil
}

func (e authorEffect) changesCatalogField(field string) bool {
	change, ok := e.Details.(portal.CatalogChange)
	return ok && change.Changes(field)
}

var errMovedDecision = errors.New("the current ADR directory or filename differs from the reviewed destination")

func reviewedDecision(snapshot map[string]string, p authorProposal, now portal.DecisionIndex) (portal.DecisionIndex, error) {
	expected := maps.Clone(snapshot)
	for _, f := range p.Files {
		if f.Path != now.Path && f.Path != now.Catalog {
			return portal.DecisionIndex{}, errMovedDecision
		}
		expected[f.Path] = f.After
	}
	return portal.InspectDecision(expected, p.ID)
}

func observeDecision(snapshot map[string]string, p authorProposal) (authorObservation, error) {
	now, err := portal.InspectDecision(snapshot, p.ID)
	if err != nil {
		return authorObservation{}, err
	}
	reviewed, err := reviewedDecision(snapshot, p, now)
	if err != nil {
		return authorObservation{}, err
	}
	out := authorObservation{Check: now.Check, OK: now.Matches && now.Check.Valid()}
	for _, e := range p.Effects {
		item := authorObservedEffect{Status: authorMismatch}
		switch e.Op {
		case setADRField:
			field := now.Fields[e.Target]
			item.Details = field
			if e.Path == now.Path && field.Text == reviewed.Fields[e.Target].Text {
				item.Status = authorMatches
			}
		case catalogOp:
			item.Details = now.Row
			if !now.Listed {
				item.Status = authorMissing
			} else if e.Path == now.Catalog && now.SameEntry(reviewed) {
				item.Status = authorMatches
			}
		case linkOp, unlinkOp:
			item.Status = observeRelation(now, e)
			item.Links = []string{item.Status}
		}
		out.Effects = append(out.Effects, item)
	}
	return out, nil
}

func observeRelation(now portal.DecisionIndex, e authorEffect) string {
	if e.Path != now.Catalog || len(e.Links) != 1 || !now.Listed {
		return authorUnknown
	}
	found, err := now.HasRelation(e.Links[0].Relation, e.Links[0].ID)
	if err != nil {
		return authorUnknown
	}
	if found == (e.Op == linkOp) {
		return authorMatches
	}
	if !found {
		return authorMissing
	}
	return authorMismatch
}

func showDecisionIndex(cmd *cobra.Command, root *os.Root, id string) error {
	paths, err := portal.DecisionPaths(root, id)
	if err != nil {
		return err
	}
	snapshot, err := captureAuthorSnapshot(root, paths)
	if err != nil {
		return err
	}
	current, err := portal.InspectDecision(snapshot.source, id)
	if err != nil {
		return err
	}
	if err := snapshot.verify(root); err != nil {
		return err
	}
	if asJSON(cmd) {
		return writeJSON(cmd.OutOrStdout(), current)
	}
	out := cmd.OutOrStdout()
	printTitle(out, commandName(cmd), id)
	rows := [][]string{{"Document", current.Path}, {"Catalog", current.Catalog}, {"Row", terminalText(current.Row)}}
	for _, name := range []string{portalTitleKey, statusField, dateField, "context", "decision", "alternatives", "consequences"} {
		rows = append(rows, []string{name, terminalText(current.Fields[name].Text)})
	}
	printRows(out, rowIndent, rows)
	return nil
}
