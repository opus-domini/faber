package cli

import "github.com/opus-domini/faber/internal/spec"

// These established transitions have their own guards. They do not consume
// an edit proposal or confer the authority to approve or resolve a finding.
func executionCapabilities() []authorCapability {
	record := func(subject, action, guard string) authorCapability {
		return authorCapability{
			Role: spec.Execution, Command: "execution record", Subject: subject, Action: action, Phase: "execution",
			Fields: []string{action, "expect", phaseField, revisionField, "evidence", "finding?"}, Selector: []string{action},
			Refusal: "Requires an unchanged execution digest, pinned inputs and valid history. " + guard, Default: true,
		}
	}
	return []authorCapability{
		record("item", "done", "Select open items within one group."),
		record("item", "reopen", "Select completed items within one group."),
		record("group", "observe", "Select existing milestones or FINAL."),
		record("EV", "correct", "Cite one existing event and preserve its evidence."),
	}
}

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
