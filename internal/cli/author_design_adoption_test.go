package cli

import (
	"strings"
	"testing"
)

// acceptPlanDesignDefaults covers the operations that ADR 0021 added or
// changed. Four agents used them on 2026-12-23, each in one scenario, and an
// agent that did not write or run them compared the instructions, the logged
// calls, the files and the reports. A reference names the scenario and the
// numbered instruction. The conflict was the edit of a peer between the
// preview and the publication, and the lost run dropped the reply of a writer
// that had succeeded.
//
// The review left these gaps, which local tests cover: a request the owner had
// not authorized met the judgment of the agent before it reached the CLI, no
// run cited a source, and none superseded an answer or a deferral. The trials
// t043 and t044 superseded both before a decision had the two new fields.
func acceptPlanDesignDefaults(t *testing.T, accepted map[adoptionKey]adoptionDecision) {
	t.Helper()
	accept := func(c authorCapability, workflow, recovery string) {
		key := operationKey(c)
		if _, exists := accepted[key]; exists {
			t.Fatal("overlapping adoption decisions", key)
		}
		accepted[key] = adoptionDecision{
			contract:       c,
			owner:          "Project owner, 2026-12-23, accepted the plan format with one operation per line and the lost option in a decision",
			review:         "Independent review of the instructions, logged calls, files and reports of the four runs",
			local:          "TestPlanFieldsAreEditedAlone, TestDecisionsNameTheAlternativeAndWhenToRevisit and TestInstalledSkillCommands",
			workflow:       workflow,
			recovery:       recovery,
			correctEffects: true, accurateReports: true, correctRecovery: true,
		}
	}

	plan := authorCapability{
		Role: "plan", Command: "plan edit", Phase: "before execution",
		Refusal: "Requires exact scope approval, an unapproved or superseded plan and an exact selector. Preserve decisions, coverage and the execution boundary.",
	}
	for _, row := range []struct{ subject, action, selector, fields, workflow, recovery string }{
		{"risks", "set-section", "", "field old new", "clean#4", "refusal#1"},
		{"risks", "clear-section", "", "field old", "clean#11", "refusal#7, conflict#4, lost#4"},
		{"branch", "set-field", "", "field old new", "clean#1", "refusal#5"},
		{"branch", "clear-field", "", "field old", "clean#8", "conflict#1, lost#1"},
		{"boundary", "set-field", "name", "field name old new", "clean#2, refusal#11", "conflict#2, lost#2"},
		{"boundary", "clear-field", "name", "field name old", "clean#9", "refusal#2, conflict#2, lost#2"},
		{"delivers", "set-field", "parent", "field parent old new", "clean#3", "conflict#3, lost#3"},
		{"delivers", "clear-field", "parent", "field parent old", "clean#10", "refusal#8, conflict#3, lost#3"},
	} {
		c := plan
		c.Subject, c.Action, c.Fields = row.subject, row.action, strings.Fields(row.fields)
		if row.selector != "" {
			c.Selector = strings.Fields(row.selector)
		}
		c.Relations = []string{"Uncites"}
		if strings.HasPrefix(row.action, "set-") {
			c.Relations = append(c.Relations, "Cites")
		}
		accept(c, row.workflow, row.recovery)
	}

	requirements := authorCapability{
		Role: "requirements", Command: "requirements edit", Phase: "before execution",
		Refusal: "Require an explicit instruction and source, a valid predecessor and no execution or review.",
	}
	for _, row := range []struct {
		record                                        authorCapability
		action, fields, relations, workflow, recovery string
	}{
		{requirements, "decide", "title affects? scope? why alternative? revisit_when?", "Affects Cites", "clean#15", "refusal#15, conflict#11, lost#11"},
		{requirements, "answer", "title affects? scope? why alternative? answers revisit_when?", "Answers Affects Cites", "clean#13", "refusal#12, conflict#9, lost#9"},
		{requirements, "defer", "title affects? scope? why alternative? defers revisit_when", "Defers Affects Cites", "clean#14", "refusal#13, conflict#10, lost#10"},
		{requirements, "supersede", "id title affects? scope? why alternative? answers? defers? revisit_when?", "Supersedes Answers Defers Affects Cites", "clean#16", "refusal#14, conflict#12, lost#12"},
		{plan, "decide", "title why alternative? scope? affects? revisit_when?", "Affects Cites", "clean#7", "refusal#10, conflict#7, lost#7"},
		{plan, "answer", "title why alternative? scope? affects? answers revisit_when?", "Answers Affects Cites", "clean#5", "refusal#9, conflict#5, lost#5"},
		{plan, "defer", "title why alternative? scope? affects? defers revisit_when", "Defers Affects Cites", "clean#6", "refusal#3, conflict#6, lost#6"},
		{plan, "supersede", "title why alternative? scope? affects? id answers? defers? revisit_when?", "Supersedes Answers Defers Affects Cites", "clean#12", "refusal#4, conflict#8, lost#8"},
	} {
		c := row.record
		c.Subject, c.Action, c.Relations = "DEC", row.action, strings.Fields(row.relations)
		c.Fields = strings.Fields("actor date source " + row.fields)
		if c.Role == "requirements" && c.Action == "decide" {
			c.Refusal = "Require an explicit instruction and source. Refuse once execution or review begins."
		}
		accept(c, row.workflow, row.recovery)
	}
}
