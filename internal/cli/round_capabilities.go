package cli

import (
	"slices"

	"github.com/opus-domini/faber/internal/spec"
)

// Recording has its own guards. It does not consume an edit proposal or confer
// the authority to approve or resolve a finding.
func executionCapabilities() []authorCapability {
	record := func(subject, action, guard string, fields ...string) authorCapability {
		return authorCapability{
			Role: spec.Execution, Command: "execution record", Subject: subject, Action: action, Phase: "execution",
			Fields: fields, Refusal: "Requires an unchanged execution digest, pinned inputs and valid history. " + guard, Default: true,
		}
	}
	return []authorCapability{
		record(entrySubject, "title", "Supply one title of up to 100 characters.", textField),
		record(entrySubject, textField, "Open with a sentence. Use paragraphs, lists, tables and code.", textField),
		record("item", "done", "Select open tasks.", idsField, optionalFindings, "text?"),
		record("item", "pass", "Select checks. A closure needs every task and validation of its milestone.", idsField, optionalFindings, textField),
		record("item", "fail", "Select open checks.", idsField, optionalFindings, textField),
		record("item", "reopen", "Select marked items.", idsField, optionalFindings, textField),
		record("group", "observe", "Select items, milestones or FINAL.", idsField, optionalFindings, textField),
		record("item", "limit", "Select items of the plan.", idsField, textField),
		record("item", "lift", "Name one entry and items that its limit still covers.", "entries", idsField, textField),
		record(entrySubject, "correct", "Name earlier entries. Their text stays.", "entries", optionalFindings, textField),
	}
}

const (
	entrySubject     = "EV"
	idsField         = "ids"
	textField        = "text"
	optionalFindings = "findings?"
)

const evaluationSubject = "EVAL"

// The refusal of each operation of review record, next to the digest and the
// state of the project that all of them need.
var reviewGuards = map[string]string{
	portalTitleKey: "Supply one title of up to 100 characters.",
	"verdict":      "Choose APPROVED, CHANGES_REQUESTED or BLOCKED. The open findings and the results must allow it.",
	"limit":        "Write one line for each thing that nobody checked.",
	textField:      "Open with a sentence. Use paragraphs, lists, tables and code.",
	"finding":      "Give the next number, a severity, a location, the proof and a fix.",
	"resolve":      "Select open findings.",
	"partial":      "Select open findings.",
	"open":         "Select open findings.",
	"pass":         "Select criteria that were checked in this evaluation.",
	"carry":        "Select criteria that passed. No check of them failed or was reopened since.",
	"fail":         "Select criteria and name an open BLOCKER or MAJOR finding.",
	"missing":      "Select criteria and name an open BLOCKER or MAJOR finding.",
	"defer":        "Select criteria. Name the later phase and its condition.",
	"checks":       "Open with a sentence. Use paragraphs, lists, tables and code.",
}

func reviewCapabilities() []authorCapability {
	read := func(action string) authorCapability {
		return authorCapability{
			Role: spec.Review, Command: "review show", Subject: evaluationSubject, Action: action, Phase: "inspection",
			Selector: []string{action}, Refusal: "Require a recognized or partial review, and an evaluation, finding or criterion that it has.", Default: true,
		}
	}
	ops := []authorCapability{
		{Role: spec.Review, Command: "review new", Subject: spec.Review, Action: createRecordAction, Phase: absentPhase, Refusal: "Requires checked requirements and no existing review.", Default: true},
		read(indexAction),
		read("item"),
	}
	for _, op := range spec.ReviewOps {
		subject := evaluationSubject
		switch {
		case slices.Contains([]string{"finding", "resolve", "partial", "open"}, op.Name):
			subject = findingSubject
		case slices.Contains(op.Fields, idsField):
			subject = "AC"
		}
		ops = append(ops, authorCapability{
			Role: spec.Review, Command: "review record", Subject: subject, Action: op.Name, Phase: "evaluation", Fields: op.Fields,
			Refusal: "Only the independent reviewer may record. Requires an unchanged review digest and the state of the project that the reviewer read. " + reviewGuards[op.Name],
			Default: true,
		})
	}
	return ops
}
