package cli

import "github.com/opus-domini/faber/internal/spec"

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

func reviewTransitions() []authorCapability {
	read := func(action string, selector ...string) authorCapability {
		return authorCapability{
			Role: spec.Review, Command: "review show", Subject: evaluationSubject, Action: action, Phase: "inspection",
			Selector: selector, Refusal: "Require a recognized or partial review. Choose the index or an existing evaluation with at most one unambiguous field.", Default: true,
		}
	}
	return []authorCapability{
		{Role: spec.Review, Command: "review new", Subject: evaluationSubject, Action: "new", Phase: "absent", Refusal: "Requires checked requirements and no existing review.", Default: true},
		{Role: spec.Review, Command: "review reassess", Subject: evaluationSubject, Action: "reassess", Phase: "complete", Fields: []string{"expect", phaseField, revisionField}, Refusal: "Requires an unchanged complete review and a distinct phase and revision pair.", Default: true},
		{Role: spec.Review, Command: "review index", Subject: evaluationSubject, Action: "index", Phase: "existing", Fields: []string{"expect"}, Refusal: "Requires an unchanged digest and a structurally readable review.", Default: true},
		read("index", "index"),
		read("round", "round"),
		read("item", "round", "item"),
	}
}
