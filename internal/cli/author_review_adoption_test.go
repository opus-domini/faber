package cli

import (
	"strings"
	"testing"
)

// acceptReviewDefaults covers the operations that ADR 0023 changed. Agents used
// them on 2026-12-23 in four scenarios, and an agent that did not write or run
// them compared the instructions, the logged calls, the files and the reports. A
// reference names the scenario and the numbered instruction. In the conflict a
// second reviewer recorded an evaluation and changed the project between the
// preview and the publication. The lost run dropped every reply: the first
// publication wrote nothing and the second had succeeded. A fifth agent reviewed a
// small change with a planted defect and no list of results, and blocked it for
// that defect.
//
// The first comparison and a review of the code changed messages, warnings, the
// skill and the guard of a carried result. Four new agents then repeated the four
// scenarios, and another agent compared them: every record held what it should, no
// earlier byte changed and each refusal and warning was right. Its remarks changed
// only the wording of four messages and of three sentences in the skill, which no
// agent has used since.
//
// The scenarios left these gaps, which TestReviewRefusesWhatIsNotAnEvaluation and
// TestVerdictHasToMatchTheFindings cover: no run met a refusal of a limit, of a
// deferral, of the checks or of a decision about an earlier finding.
func acceptReviewDefaults(t *testing.T, accepted map[adoptionKey]adoptionDecision) {
	t.Helper()
	decide := func(c authorCapability, local, workflow, recovery string) {
		c.Role = "review"
		key := operationKey(c)
		if _, exists := accepted[key]; exists {
			t.Fatal("overlapping adoption decisions", key)
		}
		accepted[key] = adoptionDecision{
			contract:       c,
			owner:          "Project owner, 2026-12-23, accepted the review format with a computed first section and one command for a whole evaluation",
			review:         "Independent review of the instructions, logged calls, files and reports of every run",
			local:          local,
			workflow:       workflow,
			recovery:       recovery,
			correctEffects: true, accurateReports: true, correctRecovery: recovery != "",
		}
	}
	for action, workflow := range map[string]string{"index": "clean, conflict and lost read where everything stood", "item": "clean, refusal and conflict read findings and criteria"} {
		decide(authorCapability{
			Command: "review show", Subject: "EVAL", Action: action, Phase: "inspection", Selector: []string{action},
			Refusal: "Require a recognized or partial review, and an evaluation, finding or criterion that it has.",
		}, "TestFocusReview", workflow, "")
	}
	for _, row := range []struct{ subject, action, fields, guard, workflow, recovery string }{
		{"EVAL", "title", "text", "Supply one title of up to 100 characters.", "clean#1, clean#16", "refusal#11, conflict#1, lost#1"},
		{"EVAL", "verdict", "text", "Choose APPROVED, CHANGES_REQUESTED or BLOCKED. The open findings and the results must allow it.", "clean#1, clean#16", "refusal#1, refusal#4, conflict#1, lost#1"},
		{"EVAL", "limit", "text", "Write one line for each thing that nobody checked.", "clean#13, clean#19, clean#23", "conflict#13, lost#13"},
		{"EVAL", "text", "text", "Open with a sentence. Use paragraphs, lists, tables and code.", "clean#14", "refusal#10, conflict#14, lost#14"},
		{"REV", "finding", "ids severity title where text fix", "Give the next number, a severity, a location, the proof and a fix.", "clean#6, clean#7, clean#8", "refusal#8, conflict#6, conflict#7, conflict#8, lost#6"},
		{"REV", "resolve", "ids text", "Select open findings.", "clean#2, clean#5, clean#17, clean#18", "refusal#7, conflict#2, conflict#5, lost#2"},
		{"REV", "partial", "ids text", "Select open findings.", "clean#3", "conflict#3, lost#3"},
		{"REV", "open", "ids text", "Select open findings.", "clean#4", "conflict#4, lost#4"},
		{"AC", "pass", "ids text", "Select criteria that were checked in this evaluation.", "clean#9, clean#20", "refusal#9, conflict#9, lost#9"},
		{"AC", "carry", "ids text", "Select criteria that passed. No check of them failed or was reopened since.", "clean#10, clean#21", "refusal#2, refusal#3, conflict#10, lost#10"},
		{"AC", "fail", "ids findings text", "Select criteria and name an open BLOCKER or MAJOR finding.", "clean#11", "refusal#12, conflict#11, lost#11"},
		{"AC", "missing", "ids findings text", "Select criteria and name an open BLOCKER or MAJOR finding.", "clean#11", "conflict#11, lost#11"},
		{"AC", "defer", "ids text", "Select criteria. Name the later phase and its condition.", "clean#12, clean#22", "conflict#12, lost#12"},
		{"EVAL", "checks", "text", "Open with a sentence. Use paragraphs, lists, tables and code.", "clean#15, clean#24", "conflict#15, lost#15"},
	} {
		decide(authorCapability{
			Command: "review record", Subject: row.subject, Action: row.action, Phase: "evaluation", Fields: strings.Fields(row.fields),
			Refusal: "Only the independent reviewer may record. Requires an unchanged review digest and the state of the project that the reviewer read. " + row.guard,
		}, "TestReviewRefusesWhatIsNotAnEvaluation, TestReviewRecord and TestInstalledSkillCommands", row.workflow, row.recovery)
	}
}
