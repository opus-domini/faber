package cli

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"slices"
	"strings"
	"unicode"

	"github.com/opus-domini/faber/internal/spec"
)

const (
	addResponseOp    = "add-response"
	amendOp          = "amend"
	moveOp           = "move"
	affectsRelation  = "Affects"
	correctionFields = "id old new"

	badInput      = "invalid_input"
	cellOperation = "replace-cell"
	textOperation = "replace-text"
)

func inputError(field, why string) *spec.RequirementError {
	return &spec.RequirementError{Reason: badInput, Field: field, Detail: why}
}

func decodeRequirementsInput(data []byte) ([]spec.RequirementOperation, error) {
	if err := validateAuthorJSON(data, "input", '['); err != nil {
		return nil, err
	}
	var requests []jsontext.Value
	if err := json.Unmarshal(data, &requests); err != nil {
		return nil, inputError("input", "Expected a nonempty operation array.")
	}
	ops := make([]spec.RequirementOperation, len(requests))
	for i, raw := range requests {
		op, problem := decodeRequirement(raw)
		if problem != nil {
			problem.Index = &i
			problem.ID = op.ID
			return nil, problem
		}
		if err := op.Validate(i); err != nil {
			return nil, err
		}
		ops[i] = op
	}
	return ops, nil
}

func decodeRequirement(raw jsontext.Value) (spec.RequirementOperation, *spec.RequirementError) {
	var fields map[string]jsontext.Value
	var op spec.RequirementOperation
	if err := json.Unmarshal(raw, &fields); err != nil {
		return op, inputError("input", "Supply one operation per object.")
	}
	if err := json.Unmarshal(fields["op"], &op.Op); err != nil || op.Op == "" {
		return op, inputError("op", "Name a supported operation from version --json.")
	}
	if slices.Contains(choiceActions, op.Op) {
		op.Choice = &spec.ChoiceEdit{}
		if err := json.Unmarshal(raw, op.Choice, json.RejectUnknownMembers(true)); err != nil {
			return op, inputError("input", "Check the names and types of the choice fields.")
		}
		op.ID = op.Choice.ID
		for name, v := range fields {
			if string(v) == `""` {
				return op, inputError(name, "Omit unused fields.")
			}
		}
		return op, nil
	}
	if value, ok := fields["kind"]; ok {
		if err := json.Unmarshal(value, &op.Kind); err != nil {
			return op, inputError("kind", "Name a supported family.")
		}
	}
	schema := operationFields(op)
	if schema == "" {
		return op, inputError("op", "Choose one of the available requirements operations in version --json.")
	}
	return decodeRequirementFields(op, fields, strings.Fields(schema))
}

func decodeRequirementFields(op spec.RequirementOperation, fields map[string]jsontext.Value, schema []string) (spec.RequirementOperation, *spec.RequirementError) {
	dest := requirementDestinations(&op)
	for name, v := range fields {
		if !slices.Contains(schema, name) && !slices.Contains(schema, name+"?") {
			return op, inputError(name, "Field is not valid for this operation and family.")
		}
		if name == "where" {
			op.Where = decodeRequirementKey(v)
			if op.Where == nil {
				return op, inputError(name, "Name one key column with its complete value.")
			}
			continue
		}
		if dest[name] == nil || json.Unmarshal(v, dest[name]) != nil || string(v) == `""` && name != oldField && name != "scenario" {
			return op, inputError(name, "Check the field type and value in requirements edit --help.")
		}
	}
	for _, name := range schema {
		if !strings.HasSuffix(name, "?") && fields[name] == nil {
			return op, inputError(name, "Supply the required field explicitly.")
		}
	}
	return op, nil
}

func requirementDestinations(op *spec.RequirementOperation) map[string]any {
	fields := map[string]any{
		"op": &op.Op, "id": &op.ID, "kind": &op.Kind, "as": &op.As, "text": &op.Text, "title": &op.Title,
		"body": &op.Body, oldField: &op.Old, newField: &op.New, "outline": &op.Outline, "column": &op.Column,
		"scenario": &op.Scenario, "keyword": &op.Keyword, "goals": &op.Goals, "covers": &op.Covers,
		"sources": &op.Sources, "area": &op.Area, "target": &op.Target, "targets": &op.Targets, "field": &op.Field,
		"before": &op.Before, "after": &op.After,
	}
	if op.Op == "replace-example" {
		fields[oldField] = &op.Prior
		fields["new"] = &op.Values
	}
	return fields
}

// A question mark marks an optional field. The catalog and decoder consume
// the same field lists so that an installed skill can check before writing.
var editFields = map[string]string{
	textOperation: correctionFields, cellOperation: "id outline column where? old new",
	"replace-scenario": correctionFields, "replace-step": "id scenario keyword old new", "replace-example": "id outline where old new",
	"set-section": "field old new", "clear-section": "field old", "set-track": "old new",
	"set-no-impacts": "old new", "clear-no-impacts": oldField,
	"set-area": correctionFields, "clear-area": "id old", moveOp: "id before? after?",
	"link": "id target", "unlink": "id target", "remove": "id old", "complete": correctionFields,
	addResponseOp: "id kind text targets?", replaceResponseOp: "id kind old new",
	removeResponseOp: "id kind old", "link-response": "id kind old target", "unlink-response": "id kind old target",
}

func operationFields(op spec.RequirementOperation) string {
	if op.Op == "add" {
		switch op.Kind {
		case "FR", nonFunctional:
			return "op kind text goals? as?"
		case "AC":
			return "op kind title covers body as?"
		case "IMP":
			return "op kind text area? sources? as?"
		default:
			return "op kind text as?"
		}
	}
	if s := editFields[op.Op]; s != "" {
		return "op " + s
	}
	return ""
}

// Never reflect an arbitrary payload as a field name or identifier.
func diagnosticLabel(s string) string {
	if len(s) > 512 || strings.IndexFunc(s, unicode.IsControl) >= 0 || strings.ContainsFunc(s, func(r rune) bool { return unicode.In(r, unicode.Bidi_Control) }) {
		return "[omitted]"
	}
	return s
}

func decodeRequirementKey(v jsontext.Value) *spec.CellKey {
	var row map[string]string
	if err := json.Unmarshal(v, &row); err != nil || len(row) != 1 {
		return nil
	}
	for col, value := range row {
		return &spec.CellKey{Column: col, Value: value}
	}
	return nil
}
