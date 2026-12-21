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

func TestResearchVisibilityBoundaries(t *testing.T) {
	researchLinkProject(t)
	const (
		question = `[{"op":"set-section","field":"question","old":"Which clock?","new":"Review it. <span hidden>"}]`
		grant    = `{"op":"set-section","target":"question"}`
		add      = `[{"op":"add","kind":"REF",` + sourceFields + `}]`
	)
	// A valid source line may still hide the remaining fields or sections.
	inspectDraftEdit(t, "research", question, grant, 1)
	for _, token := range []string{"Timers manual", "2026-12-04", "One deadline per order.", "No offline clocks."} {
		bad := strings.Replace(add, token, token+" <span hidden>", 1)
		inspectDraftEdit(t, "research", bad, `{"op":"add","target":"REF"}`, 1)
	}
	wrapped := strings.NewReplacer("Timers manual", "Timers manual <span hidden>", "No offline clocks.", "No offline clocks.</span>").Replace(add)
	inspectDraftEdit(t, "research", wrapped, `{"op":"add","target":"REF"}`, 1)

	literal := strings.Replace(question, "<span hidden>", "`<span hidden>`", 1)
	publishDraftEdit(t, "research", literal, grant, true)
	if item := readDraftFocus(t, "research", "--item", "REF-01").Item; !item.Complete || item.Text != sourceValue {
		t.Fatal("the source after the question must remain visible", item)
	}
}

func TestRequirementsVisibilityBoundaries(t *testing.T) {
	draftProject(t, completeDraft+"\n- RISK-01: Clock drift.\n  - Mitigation: Test twice.\n")
	for _, tc := range []struct{ input, grant string }{
		{`[{"op":"set-section","field":"challenge","old":"","new":"Think again. <span hidden>"}]`,
			`{"op":"set-section","target":"challenge"}`},
		{`[{"op":"add","kind":"RISK","text":"Clock error. <span hidden>"}]`,
			`{"op":"add","target":"RISK"}`},
		{`[{"op":"add-response","id":"RISK-01","kind":"Mitigation","text":"Compare. <span hidden>"}]`,
			`{"op":"add-response","target":"RISK-01","selector":{"kind":"Mitigation"}}`},
		{`[{"op":"replace-response","id":"RISK-01","kind":"Mitigation","old":"Test twice.","new":"Compare. <span hidden>"}]`,
			`{"op":"replace-response","target":"RISK-01","selector":{"kind":"Mitigation","text":"Test twice."}}`},
		{`[{"op":"add","kind":"AC","title":"Clock","covers":["FR-01"],"body":"- When I submit <span hidden>\n- Then I see a deadline.</span>"}]`,
			`{"op":"add","target":"AC","links":[{"relation":"Covers","id":"FR-01"}]}`},
	} {
		inspectDraftEdit(t, "requirements", tc.input, tc.grant, 64)
	}
	ask := `[{"op":"ask","title":"Which clock?","actor":"Author","for":"Owner","impact":"One deadline. <span hidden>","date":"2026-12-18","source":"Meeting"}]`
	inspectDraftEdit(t, "requirements", ask, `{"op":"ask","target":"Q"}`, 1)
}

func TestRequirementsFieldVisibility(t *testing.T) {
	draftProject(t, completeDraft)
	const (
		scope  = `{"op":"set-section","field":"scope","old":"","new":"Use one clock."}`
		reason = `{"op":"set-no-impacts","old":"Compare the clock.","new":"No interface changes."}`
		first  = `{"op":"set-section","target":"scope"}`
		second = `{"op":"set-no-impacts","target":"no-impacts"}`
	)
	e := previewDraft(t, completeDraft, "["+scope+","+reason+"]", first+","+second)
	receipt := callEdit(t, 0, e.Raw, publishArgs(e.Review)...)
	observeEdit(t, e, "0", receipt, 0, "matches", "matches")
	body := readFile(t, scopeFile)

	// Identical bytes can become invisible even in a recognized record.
	hidden := strings.NewReplacer("## 1.", "Prefix <span hidden>\n\n## 1.", "- G-01", "</span>\n\n- G-01")
	putFile(t, scopeFile, hidden.Replace(body))
	if got := observeEdit(t, e, "0", receipt, 1, "different", "matches"); !got.CheckOK {
		t.Fatal(got.Check)
	}
	putFile(t, scopeFile, hidden.Replace(completeDraft))
	inspectDraftEdit(t, "requirements", "["+scope+"]", first, 64)

	hidden = strings.NewReplacer("- No impacts:", "Prefix <span hidden>\n\n- No impacts:")
	putFile(t, scopeFile, hidden.Replace(body)+"\n</span>\n")
	observeEdit(t, e, "0", receipt, 1, "matches", "different")
	putFile(t, scopeFile, hidden.Replace(completeDraft)+"\n</span>\n")
	inspectDraftEdit(t, "requirements", "["+reason+"]", second, 64)
}

func TestRequirementsTrackVisibility(t *testing.T) {
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init", "--lang", "en")
	cliResult(t, 0, "spec", "new", workflowSlug, "--date", "2026-01-05")
	body := completeScope(readFile(t, scopeFile), false)
	putFile(t, scopeFile, body)
	e := previewDraft(t, body, `[{"op":"set-track","old":"standard","new":"architectural"}]`, `{"op":"set-track","target":"track"}`)
	receipt := callEdit(t, 0, e.Raw, publishArgs(e.Review)...)
	observeEdit(t, e, "0", receipt, 0, "matches")
	putFile(t, scopeFile, strings.Replace(readFile(t, scopeFile), "> Track: architectural", "> Example <!--\n> Track: architectural\n> end -->", 1))
	observeEdit(t, e, "0", receipt, 1, "different")
}
