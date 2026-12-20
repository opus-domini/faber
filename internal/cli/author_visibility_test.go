package cli

import (
	"strings"
	"testing"
)

func TestDraftChoiceLocks(t *testing.T) {
	const ask = `[{"op":"ask","title":"Which clock?","actor":"Author","for":"Owner","impact":"One deadline.","date":"2026-12-18","source":"Interview"}]`
	const grant = `{"op":"ask","target":"Q"}`
	for name, metadata := range map[string]string{
		"contradictory": "> Decision: PENDING\n>\n> **Decision:** Approved",
		"hidden":        "> <!--\n> Decision: PENDING\n> -->\n> **Decision:** Approved",
		"existing plan": "> Decision: PENDING",
	} {
		t.Run(name, func(t *testing.T) {
			draftProject(t, strings.Replace(completeDraft, "> Decision: PENDING", metadata, 1))
			if name == "existing plan" {
				putFile(t, planDraftFile, "## Unknown\n")
			}
			if index := cliResult(t, 0, "requirements", "show", workflowID, "--index", "--json"); !strings.Contains(index, `"eligible": false`) {
				t.Fatal(index)
			}
			refusedEdit(t, 1, "draft_locked", ask, previewArgs(grant, "--dry-run")...)
			refusedEdit(t, 1, "draft_locked", amendRuleInput, previewArgs(amendRuleGrant, "--dry-run")...)
		})
	}
}

func TestDraftAmendmentWithPartialPlan(t *testing.T) {
	planAuthorProject(t, "")
	before := readFile(t, planDraftFile)
	grant := amendRuleGrant + `,{"op":"invalidate","target":"requirements"}`
	inspectDraftEdit(t, "requirements", strings.Replace(amendRuleInput, "Reject payments at or after noon.", "&#8203;", 1), grant, 1)
	publishDraftEdit(t, "requirements", amendRuleInput, grant, true)
	publishDraftEdit(t, "requirements", "["+confirmRule+","+ruleChange+"]", confirmRuleGrant, true)
	assertFile(t, planDraftFile, before)
	cliResult(t, 1, "execution", "new", workflowID, "--dry-run")
	approveFixture(t, workflowID, "requirements")
	assertFile(t, planDraftFile, before)
	publishDraftEdit(t, "plan", planSummary, summaryGrant, false)
	publishDraftEdit(t, "plan", planFill, planFillGrant, true)
	cliResult(t, 1, "execution", "new", workflowID, "--dry-run")
	approveFixture(t, workflowID, "plan")
	cliResult(t, 0, "execution", "new", workflowID, "--dry-run")
}

func TestDraftVisibility(t *testing.T) {
	t.Run("area requires its own operation", func(t *testing.T) {
		draftProject(t, strings.Replace(completeDraft, "- No impacts: Compare the clock.", "- IMP-01: ...", 1))
		inspectDraftEdit(t, "requirements", `[{"op":"complete","id":"IMP-01","old":"...","new":"**CLI** — Public output changes."}]`, `{"op":"complete","target":"IMP-01"}`, 64)
		publishDraftEdit(t, "requirements", `[{"op":"complete","id":"IMP-01","old":"...","new":"Public output changes."}]`, `{"op":"complete","target":"IMP-01"}`, true)
	})
	t.Run("empty absence", func(t *testing.T) {
		draftProject(t, completeDraft)
		inspectDraftEdit(t, "requirements", `[{"op":"set-no-impacts","old":"Compare the clock.","new":"<span></span>"}]`, `{"op":"set-no-impacts","target":"no-impacts"}`, 64)
	})
	t.Run("plan item", func(t *testing.T) {
		planAuthorProject(t, "")
		for _, text := range []string{"**...**", "&#8203;", "<span></span>", "[]()"} {
			inspectDraftEdit(t, "plan", `[{"op":"complete","id":"M01.TASK01","old":"...","text":"`+text+`"}]`, `{"op":"complete","target":"M01.TASK01"}`, 1)
		}
	})
	t.Run("amended rule", func(t *testing.T) {
		draftProject(t, completeDraft)
		approveFixture(t, workflowID, "requirements")
		grant := amendRuleGrant + `,{"op":"invalidate","target":"requirements"}`
		inspectDraftEdit(t, "requirements", strings.Replace(amendRuleInput, "Reject payments at or after noon.", "&#8203;", 1), grant, 1)
	})
	t.Run("prose", func(t *testing.T) {
		planAuthorProject(t, "")
		inspectDraftEdit(t, "plan", `[{"op":"set-section","field":"summary","old":"","new":"&#8203;"}]`, summaryGrant, 1)
	})
}
