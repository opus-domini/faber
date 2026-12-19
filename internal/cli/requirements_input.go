package cli

import (
	"bytes"
	"encoding/json/jsontext"
	"errors"
	"io"
	"os"
	"slices"
	"strings"
	"unicode"

	"github.com/opus-domini/faber/internal/spec"
)

const (
	requirementsBytes = 1 << 20
	requirementsCount = 128
	badInput          = "invalid_input"
	cellOperation     = "replace-cell"
	textOperation     = "replace-text"
)

func inputError(field, why string) *spec.RequirementError {
	return &spec.RequirementError{Reason: badInput, Field: field, Detail: why}
}

// jsontext checks UTF-8, surrogate pairs and decoded duplicate keys before
// exposing tokens. The grammar descends only into a link list or one key.
func readRequirementsInput(in io.Reader, source string) ([]spec.RequirementOperation, error) {
	if file, ok := in.(*os.File); source != "-" || ok && isCharDevice(file) {
		return nil, inputError("input", "Use --input - with piped JSON.")
	}
	data, err := io.ReadAll(io.LimitReader(in, requirementsBytes+1))
	if err != nil {
		return nil, inputError("input", "Could not read the complete request.")
	}
	if len(data) > requirementsBytes {
		return nil, inputError("input", "Limit the input to 1 MiB.")
	}
	return decodeRequirementsInput(data)
}

func decodeRequirementsInput(data []byte) ([]spec.RequirementOperation, error) {
	dec := jsontext.NewDecoder(bytes.NewReader(data))
	if !take(dec, '[') {
		return nil, inputError("input", "Expected an array of operations.")
	}
	var ops []spec.RequirementOperation
	for dec.PeekKind() != ']' {
		i := len(ops)
		if i == requirementsCount {
			return nil, inputError("input", "Limit the request to 128 operations.")
		}
		op, problem := decodeOperation(dec)
		if problem != nil {
			problem.Index = &i
			problem.ID = op.ID
			return nil, problem
		}
		if err := op.Validate(i); err != nil {
			return nil, err
		}
		ops = append(ops, op)
	}
	if !take(dec, ']') || len(ops) == 0 {
		return nil, inputError("input", "Supply at least one operation.")
	}
	if _, err := dec.ReadToken(); !errors.Is(err, io.EOF) {
		return nil, inputError("input", "Unexpected data after the array.")
	}
	return ops, nil
}

func take(d *jsontext.Decoder, k jsontext.Kind) bool {
	t, err := d.ReadToken()
	return err == nil && t.Kind() == k
}

func inputString(d *jsontext.Decoder) (string, bool) {
	t, err := d.ReadToken()
	if err != nil || t.Kind() != '"' {
		return "", false
	}
	v := t.String()
	return v, v != ""
}

func decodeOperation(d *jsontext.Decoder) (spec.RequirementOperation, *spec.RequirementError) {
	var op spec.RequirementOperation
	if !take(d, '{') {
		return op, inputError("input", "Expected one operation object.")
	}
	var fields []string
	for d.PeekKind() != '}' {
		field, ok := inputString(d)
		if !ok {
			return op, inputError("input", "Expected a unique field name and valid JSON.")
		}
		if !readOperationField(d, &op, field) {
			return op, inputError(field, "Unknown field or invalid value. Inspect requirements edit --help.")
		}
		fields = append(fields, field)
	}
	if !take(d, '}') {
		return op, inputError("input", "Incomplete object.")
	}
	allowed := operationFields(op)
	if allowed == "" {
		return op, inputError("op", "Choose add, replace-text or replace-cell.")
	}
	keys := strings.Fields(allowed)
	for _, field := range fields {
		if !slices.Contains(keys, field) {
			return op, inputError(field, "Field is not valid for this operation and family.")
		}
	}
	return op, nil
}

func operationFields(op spec.RequirementOperation) string {
	switch op.Op {
	case "add":
		switch op.Kind {
		case "FR", "NFR":
			return "op kind as text goals"
		case "AC":
			return "op kind as title covers body"
		default:
			return "op kind as text"
		}
	case textOperation:
		return "op id old new"
	case cellOperation:
		return "op id old new outline column where"
	}
	return ""
}

func readOperationField(d *jsontext.Decoder, op *spec.RequirementOperation, field string) bool {
	switch field {
	case "goals", "covers":
		if !take(d, '[') {
			return false
		}
		ids := []string{}
		for d.PeekKind() != ']' {
			id, ok := inputString(d)
			if !ok {
				return false
			}
			ids = append(ids, id)
		}
		if field == "goals" {
			op.Goals = ids
		} else {
			op.Covers = ids
		}
		return take(d, ']')
	case "where":
		if !take(d, '{') {
			return false
		}
		column, ok := inputString(d)
		if !ok {
			return false
		}
		value, ok := inputString(d)
		op.Where = &spec.CellKey{Column: column, Value: value}
		return ok && take(d, '}')
	default:
		fields := map[string]*string{
			"op": &op.Op, "id": &op.ID, "kind": &op.Kind, "as": &op.As, "text": &op.Text, "title": &op.Title,
			"body": &op.Body, "old": &op.Old, "new": &op.New, "outline": &op.Outline, "column": &op.Column,
		}
		dst := fields[field]
		if dst == nil {
			return false
		}
		v, ok := inputString(d)
		*dst = v
		return ok
	}
}

// Never reflect an arbitrary payload as a field name or identifier.
func diagnosticLabel(s string) string {
	if len(s) > 512 || strings.IndexFunc(s, unicode.IsControl) >= 0 {
		return "[omitted]"
	}
	return s
}
