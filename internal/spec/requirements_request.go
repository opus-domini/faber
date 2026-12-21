package spec

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/opus-domini/faber/internal/markdown"
)

// RequirementOperation is one typed operation. As and references beginning
// with @ exist only during this request.
type RequirementOperation struct {
	Op, Kind, As, Text, Title, Body    string
	Goals, Covers, Sources, Targets    []string
	Area, Target, Field, Before, After string
	Scenario, Keyword                  string
	Prior, Values                      map[string]string
	Choice                             *ChoiceEdit
	ID, Old, New, Column, Outline      string
	Where                              *CellKey
}

// CellKey selects a different column in the same row, independently of Old.
type CellKey struct {
	Column string `json:"column"`
	Value  string `json:"value"`
}

const (
	citesReference   = "Cites"
	sectionField     = "section"
	uncitesReference = "Uncites"
	goalsField       = "goals"

	addOperation    = "add"
	impactKind      = "IMP"
	impactSource    = "Sourced from"
	invalidInput    = "invalid_input"
	lockedDraft     = "draft_locked"
	unknownID       = "unknown_id"
	wrongFamily     = "wrong_family"
	duplicateTarget = "duplicate_target"
	replaceCell     = "replace-cell"
	replaceText     = "replace-text"
	acceptance      = "AC"
	functional      = "FR"
	nonfunctional   = "NFR"
	nonGoal         = "NG"
)

var (
	itemID    = regexp.MustCompile(`^(G|NG|N?FR|AC|RISK|IMP)-[0-9]{2,}$`)
	aliasName = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
)

func (op RequirementOperation) failure(i int, reason, field, detail string) *RequirementError {
	return &RequirementError{Reason: reason, Index: &i, Field: field, ID: op.ID, Detail: detail}
}

// Validate checks decoded fields without resolving any names against disk.
func (op RequirementOperation) Validate(i int) error {
	if op.Op == addOperation {
		return op.validateAdd(i)
	}
	if op.Op != replaceText && op.Op != replaceCell {
		return op.validateTransition(i)
	}
	if !itemID.MatchString(op.ID) {
		return op.failure(i, invalidInput, "id", "Supply an existing G, NG, FR, NFR, AC, IMP or RISK identifier.")
	}
	if !singleLine(op.Old) {
		return op.failure(i, invalidInput, "old", "Supply the exact single-line value.")
	}
	if !singleLine(op.New) || op.Old == op.New {
		return op.failure(i, invalidInput, "new", "Supply a different single-line value.")
	}
	if op.Op == replaceText {
		return nil
	}
	return op.validateCell(i)
}

func (op RequirementOperation) validateAdd(i int) error {
	if op.As != "" && !aliasName.MatchString(op.As) {
		return op.failure(i, invalidInput, "as", "Use a lowercase alias without @.")
	}
	switch op.Kind {
	case acceptance:
		if !singleLine(op.Title) {
			return op.failure(i, invalidInput, "title", "Use one nonempty line.")
		}
		if len(op.Covers) == 0 {
			return op.failure(i, invalidInput, "covers", "Name at least one rule.")
		}
		if strings.TrimSpace(op.Body) == "" || strings.IndexFunc(op.Body, func(c rune) bool { return c != '\n' && c != '\t' && unicode.IsControl(c) }) >= 0 {
			return op.failure(i, invalidInput, "body", "Supply relative Markdown with LF line endings.")
		}
	case "G", nonGoal, functional, nonfunctional, riskKind, impactKind:
		if op.Kind == impactKind && !op.validAreaInput() {
			return op.failure(i, invalidInput, "area", "Supply the area separately from the impact text.")
		}
		if !singleLine(op.Text) || markdown.EmptyInline(op.Text) {
			return op.failure(i, invalidInput, "text", "Supply one visible line.")
		}
	default:
		return op.failure(i, invalidInput, "kind", "Choose G, NG, FR, NFR, AC, IMP or RISK.")
	}
	return nil
}

func (op RequirementOperation) validAreaInput() bool {
	return (op.Area == "" || singleLine(op.Area)) && !impactArea.MatchString(op.Text) && !markdown.HasComment(op.Area)
}

func (op RequirementOperation) validateCell(i int) error {
	if !strings.HasPrefix(op.ID, "AC-") {
		return op.failure(i, wrongFamily, "id", "Only an AC can contain example rows.")
	}
	if !singleLine(op.Outline) {
		return op.failure(i, invalidInput, "outline", "Supply the parsed outline title.")
	}
	if !parameterName.MatchString(op.Column) {
		return op.failure(i, invalidInput, "column", "Name one example column.")
	}
	if w := op.Where; w != nil && (!parameterName.MatchString(w.Column) || w.Column == op.Column || !plainCell(w.Value)) {
		return op.failure(i, invalidInput, "where", "Name one other column with its complete value.")
	}
	if !plainCell(op.Old) {
		return op.failure(i, invalidInput, "old", "Supply plain cell content.")
	}
	if !plainCell(op.New) {
		return op.failure(i, invalidInput, "new", "Supply plain cell content.")
	}
	return nil
}

func plainCell(s string) bool {
	return singleLine(s) && !strings.Contains(s, "|") && !strings.Contains(s, "<!--") && markdown.LiteralCell(s)
}
