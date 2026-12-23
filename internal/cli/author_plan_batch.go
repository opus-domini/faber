package cli

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/spec"
)

type draftBatch struct {
	kind    string
	catalog []authorCapability
	aliases map[string]string
	effects []authorEffect
}

var draftName = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

func prepareDraft(kind string, snapshot map[string]string, id string, input []byte, catalog []authorCapability) (authorPlan, error) {
	var ops []jsontext.Value
	if err := json.Unmarshal(input, &ops); err != nil || len(ops) == 0 || len(ops) > authorOperations {
		return authorPlan{}, inputError("input", "Supply a nonempty array of operations within the published limits.")
	}
	batch := draftBatch{kind: kind, catalog: catalog, aliases: map[string]string{}}
	next := maps.Clone(snapshot)
	r := spec.InspectSnapshot(id, next)
	base := r.Records[kind]
	for i, raw := range ops {
		source, err := batch.apply(r, raw)
		if err != nil {
			var problem *spec.RequirementError
			if !errors.As(err, &problem) {
				problem = &spec.RequirementError{Reason: "refused", Detail: err.Error()}
			}
			problem.Index = &i
			return authorPlan{}, problem
		}
		next[base.Path] = source
		r = spec.InspectSnapshot(id, next)
	}
	file := authorFile{Path: base.Path, Before: snapshot[base.Path], After: next[base.Path]}
	check := map[string]any{beforeCheck: base.Report, afterCheck: r.Records[kind].Report}
	return authorPlan{Files: []authorFile{file}, Effects: batch.effects, Check: check}, nil
}

// Select a capability by the actual operation and family. Its published
// field list is also the input allow-list, including required empty old values.
func (batch *draftBatch) operation(raw jsontext.Value) (authorCapability, error) {
	var header struct {
		Op    string `json:"op"`
		ID    string `json:"id"`
		Kind  string `json:"kind"`
		Field string `json:"field"`
	}
	var fields map[string]jsontext.Value
	if json.Unmarshal(raw, &header) != nil || json.Unmarshal(raw, &fields) != nil {
		return authorCapability{}, inputError("input", "Use one object with string selectors per operation.")
	}
	subject := header.Kind
	switch header.Op {
	case setDraftSection, clearDraftSection, setDraftField, clearDraftField:
		subject = header.Field
	case decideOp, answerOp, deferOp, supersedeOp:
		subject = draftDecision
	case completeDraftItem, replaceDraftItem, removeDraftItem, linkDraftItem, unlinkDraftItem:
		_, child, nested := strings.Cut(header.ID, ".")
		if !nested {
			child = header.ID
		}
		subject = strings.TrimRight(child, "0123456789-")
	}
	for _, candidate := range batch.catalog {
		if candidate.Action == header.Op && candidate.Subject == subject {
			return candidate, checkDraftFields(fields, candidate)
		}
	}
	return authorCapability{}, inputError("op", "Choose a supported operation and subject from version --json.")
}

func checkDraftFields(fields map[string]jsontext.Value, capability authorCapability) error {
	delete(fields, "op")
	for _, field := range capability.Fields {
		name, optional := strings.CutSuffix(field, "?")
		v, exists := fields[name]
		if !exists && !optional || exists && name != oldField && string(v) == `""` {
			return inputError(name, "Supply the expected field value.")
		}
		delete(fields, name)
	}
	if len(fields) != 0 {
		return inputError(slices.Sorted(maps.Keys(fields))[0], "Unexpected field for this operation and subject.")
	}
	return nil
}

func (batch *draftBatch) apply(r spec.Report, raw jsontext.Value) (string, error) {
	capability, err := batch.operation(raw)
	if err != nil {
		return "", err
	}
	var change spec.ChoiceChange
	var alias string
	if capability.Subject == draftDecision {
		var choice spec.ChoiceEdit
		if err := json.Unmarshal(raw, &choice, json.RejectUnknownMembers(true)); err != nil {
			return "", inputError("input", "Check all decision fields and their types.")
		}
		if choice.Op == supersedeOp && slices.ContainsFunc(batch.effects, func(e authorEffect) bool { return e.ID == choice.ID }) {
			return "", inputError("id", "Review the new decision before superseding it in a separate request.")
		}
		change, err = r.PrepareChoice(batch.kind, choice)
	} else {
		op, problem := batch.decode(raw)
		if problem != nil {
			return "", problem
		}
		alias = op.As
		change, err = r.PrepareDraft(batch.kind, op)
	}
	if err != nil {
		return "", err
	}
	effect := authorEffect{Op: capability.Action, ID: change.ID, Target: change.Target, Path: r.Records[batch.kind].Path, As: alias, Selector: change.Selector}
	for _, link := range change.Links {
		effect.Links = append(effect.Links, authorLink{Relation: link.Relation, ID: link.ID})
	}
	if slices.ContainsFunc(batch.effects, func(old authorEffect) bool { return overlappingDraft(old, effect) }) {
		return "", inputError("id", "Overlapping edits must not address the same declaration value or link.")
	}
	if alias != "" {
		batch.aliases[alias] = effect.ID
	}
	batch.effects = append(batch.effects, effect)
	if effect.Op == removeDraftItem {
		batch.effects = append(batch.effects, authorEffect{Op: draftRetire, Path: effect.Path, ID: effect.ID, Target: effect.ID})
	}
	return change.Source, nil
}

func (batch *draftBatch) decode(raw jsontext.Value) (spec.DraftEdit, error) {
	var op spec.DraftEdit
	if err := json.Unmarshal(raw, &op, json.RejectUnknownMembers(true)); err != nil {
		return op, inputError("input", "Check all fields and their types.")
	}
	if op.As != "" && (!draftName.MatchString(op.As) || batch.aliases[op.As] != "") {
		return op, inputError("as", "Use each lowercase alias only once, without @.")
	}
	if key, ok := strings.CutPrefix(op.Parent, "@"); ok {
		op.Parent = batch.aliases[key]
		if op.Parent == "" || op.Kind == "FINAL" {
			return op, inputError("parent", "Reference a previously added milestone or name the final phase directly.")
		}
	}
	return op, nil
}

func overlappingDraft(old, next authorEffect) bool {
	if old.ID != next.ID {
		return false
	}
	if old.Op == removeDraftItem || next.Op == removeDraftItem || old.Op == addDraftItem || next.Op == addDraftItem {
		return true
	}
	link := func(e authorEffect) bool { return e.Op == linkDraftItem || e.Op == unlinkDraftItem }
	if !link(old) && !link(next) {
		return true
	}
	return slices.ContainsFunc(old.Links, func(l authorLink) bool { return slices.Contains(next.Links, l) })
}
