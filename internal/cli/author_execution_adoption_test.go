package cli

import (
	"strings"
	"testing"
)

// acceptExecutionDefaults covers the operations that ADR 0022 changed. Agents
// used them on 2026-12-23 in four scenarios, and an agent that did not write or
// run them compared the instructions, the logged calls, the files and the
// reports. A reference names the scenario and the numbered instruction. The
// conflict was the entry of a peer between the preview and the publication. The
// lost run dropped every reply: the first publication wrote nothing and the
// others had succeeded.
//
// The first conflict run recorded instructions 1 to 5 and stopped before 6 to
// 8, because the skill forbade a fresh digest without saying when. The skill
// now separates a stale digest from a lost reply, and a second run recorded all
// eight. The messages changed after the review, so the clean, refusal and lost
// scenarios ran again on the final build and were compared the same way. The
// conflict did not run again.
//
// The review left these gaps, which TestExecutionRefusesWhatTheHistoryDoesNotAllow
// covers: no run met a refusal of a text, an observation or a limit, and none
// marked a check as done or let a task pass.
func acceptExecutionDefaults(t *testing.T, accepted map[adoptionKey]adoptionDecision) {
	t.Helper()
	for _, row := range []struct{ subject, action, fields, guard, workflow, recovery string }{
		{"EV", "title", "text", "Supply one title of up to 100 characters.", "clean#1", "refusal#11, conflict#2, lost#1"},
		{"EV", "text", "text", "Open with a sentence. Use paragraphs, lists, tables and code.", "clean#11", "conflict#5, lost#5"},
		{"item", "done", "ids findings? text?", "Select open tasks.", "clean#1, clean#6", "refusal#9, refusal#10, conflict#1, lost#1"},
		{"item", "pass", "ids findings? text", "Select checks. A closure needs every task and validation of its milestone.", "clean#2, clean#3, clean#7, clean#8", "refusal#1, refusal#2, conflict#2, lost#2"},
		{"item", "fail", "ids findings? text", "Select open checks.", "clean#4", "refusal#3, refusal#13, conflict#8, lost#8"},
		{"item", "reopen", "ids findings? text", "Select marked items.", "clean#5, refusal#13", "refusal#4, refusal#5, conflict#3, lost#3"},
		{"group", "observe", "ids findings? text", "Select items, milestones or FINAL.", "clean#10", "conflict#4, lost#4"},
		{"item", "limit", "ids text", "Select items of the plan.", "clean#2", "conflict#2, lost#2"},
		{"item", "lift", "entries ids text", "Name one entry and items that its limit still covers.", "clean#8", "refusal#6, conflict#6, lost#6"},
		{"EV", "correct", "entries findings? text", "Name earlier entries. Their text stays.", "clean#9", "refusal#7, conflict#7, lost#7"},
	} {
		c := authorCapability{
			Role: "execution", Command: "execution record", Subject: row.subject, Action: row.action, Phase: "execution",
			Fields: strings.Fields(row.fields), Refusal: "Requires an unchanged execution digest, pinned inputs and valid history. " + row.guard,
		}
		key := operationKey(c)
		if _, exists := accepted[key]; exists {
			t.Fatal("overlapping adoption decisions", key)
		}
		accepted[key] = adoptionDecision{
			contract:       c,
			owner:          "Project owner, 2026-12-23, accepted the execution format with a computed progress and one line per outcome",
			review:         "Independent review of the instructions, logged calls, files and reports of every run",
			local:          "TestExecutionRefusesWhatTheHistoryDoesNotAllow, TestDocumentedWorkflow and TestInstalledSkillCommands",
			workflow:       row.workflow,
			recovery:       row.recovery,
			correctEffects: true, accurateReports: true, correctRecovery: true,
		}
	}
}
