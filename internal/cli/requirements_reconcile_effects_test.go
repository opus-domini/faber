package cli

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const twoImpacts = `- IMP-01 (FR-01): **CLI** — Display the deadline.
- IMP-02 (FR-01, FR-02): Show a reminder.`

func TestRequirementsReconcileIndependentEffects(t *testing.T) {
	t.Run("invalidate only the reviewed plan", reconcilePlanInvalidation)
	t.Run("area, text, position and source on one impact", reconcileImpact)
	t.Run("removal, outgoing links and reservation", reconcileRetirement)
	t.Run("same target under separate mitigations", reconcileResponse)
	t.Run("changed response with independent link", reconcileResponseLink)
	t.Run("nested content and criterion links", reconcileCriterion)
	t.Run("new risk and its responses", reconcileAddedRisk)
	t.Run("field and citation counts", reconcileFieldCitations)
	t.Run("focused section after publication, clearing and a competing edit", reconcileSection)
	t.Run("reordered rows and ambiguous keys", reconcileRowKeys)
	t.Run("unkeyed example and repeated step", reconcileSameValue)
	t.Run("a later operation moved the clause", reconcileShiftedNote)
}

func reconcilePlanInvalidation(t *testing.T) {
	scope := planAuthorProject(t, "")
	publishDraftEdit(t, "plan", planSummary, summaryGrant, false)
	publishDraftEdit(t, "plan", planFill, planFillGrant, true)
	draft := readFile(t, planDraftFile)
	approval, input, proof := publishDraftEdit(t, "plan", approvalInput("plan", draft, scope), approvePlanGrant, true)
	approved := approval.Proposal.Files[0].After

	// A second design was approved for the same scope. Both approvals
	// become stale after the amendment, but only one was reviewed here.
	putFile(t, planDraftFile, strings.Replace(draft, "Use one deadline.", "Use a single clock.", 1))
	other := approveFixture(t, workflowID, "plan")
	replaced := reconcileDraftEdit(t, "plan", input, approval.Review, proof, 1)
	if !replaced.CheckOK || len(replaced.Effects) != 1 || replaced.Effects[0].Status != "different" {
		t.Fatal(replaced)
	}
	putFile(t, planDraftFile, approved)
	v, raw, receipt := publishDraftEdit(t, "requirements", amendRuleInput, renewRuleGrant, true)
	stale := reconcileDraftEdit(t, "plan", input, approval.Review, proof, 1)
	if stale.CheckOK || !slices.Equal(stale.Changed, []string{scopeFile}) || len(stale.Effects) != 1 || stale.Effects[0].Status != "different" {
		t.Fatal(stale)
	}
	for _, changed := range []string{other, approved + "\n", draft} {
		putFile(t, planDraftFile, changed)
		got := reconcileDraftEdit(t, "requirements", raw, v.Review, receipt, 1)
		if !slices.Equal(got.Changed, []string{planDraftFile}) || !got.CheckOK || len(got.Effects) != 3 ||
			got.Effects[0].Status != "matches" || got.Effects[1].Status != "matches" ||
			got.Effects[2].Target != "plan" || got.Effects[2].Status != "different" {
			t.Fatal(got)
		}
	}
}

func reconcileImpact(t *testing.T) {
	src := strings.Replace(completeDraft, "- No impacts: Compare the clock.", twoImpacts, 1)
	draftProject(t, src)
	const request = `[{"op":"set-area","id":"IMP-01","old":"CLI","new":"API"},
{"op":"link","id":"IMP-01","target":"FR-02"},
{"op":"replace-text","id":"IMP-01","old":"Display","new":"Return"},
{"op":"move","id":"IMP-01","after":"IMP-02"}]`
	const scope = `{"op":"set-area","target":"IMP-01"},
{"op":"link","target":"IMP-01","links":[{"relation":"Sourced from","id":"FR-02"}]},
{"op":"replace-text","target":"IMP-01","exact":"Return"},
{"op":"move","target":"IMP-01","selector":{"after":"IMP-02"}}`
	e := previewDraft(t, src, request, scope)
	receipt := callEdit(t, 0, e.Raw, publishArgs(e.Review)...)
	body := readFile(t, scopeFile)
	observeEdit(t, e, "0", receipt, 0, "matches", "matches", "matches", "matches")
	for _, tc := range []struct {
		from, to string
		statuses []string
	}{
		{"IMP-01 (FR-01, FR-02)", "IMP-01 (FR-01)", []string{"matches", "missing", "matches", "matches"}},
		{"**API**", "**UI**", []string{"different", "matches", "matches", "matches"}},
		{"Return the deadline.", "Return tomorrow.", []string{"matches", "matches", "different", "matches"}},
		{"- IMP-01", "- IMP-03: Another change.\n- IMP-01", []string{"matches", "matches", "matches", "different"}},
		{"**API**", " **API**", []string{"matches", "matches", "matches", "matches"}},
	} {
		putFile(t, scopeFile, strings.Replace(body, tc.from, tc.to, 1))
		report := observeEdit(t, e, "0", receipt, 1, tc.statuses...)
		if report.Files[0].MatchesReviewed || !report.CheckOK || report.Effects[1].Links[0].Status != tc.statuses[1] {
			t.Fatal(report)
		}
	}
}

func reconcileRetirement(t *testing.T) {
	src := strings.Replace(completeDraft, "- No impacts: Compare the clock.", twoImpacts, 1)
	draftProject(t, src)
	const request = `[{"op":"remove","id":"IMP-02","old":"Show a reminder."}]`
	const scope = `{"op":"remove","target":"IMP-02","links":[{"relation":"Sourced from","id":"FR-01"},{"relation":"Sourced from","id":"FR-02"}]},
{"op":"retire","target":"IMP-02"}`
	e := previewDraft(t, src, request, scope)
	receipt := callEdit(t, 0, e.Raw, publishArgs(e.Review)...)
	body := readFile(t, scopeFile)
	observeEdit(t, e, "0", receipt, 0, "matches", "matches")
	putFile(t, scopeFile, strings.Replace(body, "- Retired: IMP-02\n", "", 1))
	report := observeEdit(t, e, "0", receipt, 1, "matches", "missing")
	if !report.CheckOK || !slices.Equal(report.Effects[0].Links, []authorLinkResult{
		{Relation: "Sourced from", ID: "FR-01", Status: "matches"},
		{Relation: "Sourced from", ID: "FR-02", Status: "matches"},
	}) {
		t.Fatal(report)
	}
	putFile(t, scopeFile, strings.Replace(src, "IMP-02 (FR-01, FR-02)", "IMP-02 (FR-02)", 1))
	report = observeEdit(t, e, "0", receipt, 1, "different", "different")
	if report.Effects[0].Links[0].Status != "matches" || report.Effects[0].Links[1].Status != "different" {
		t.Fatal(report)
	}
	putFile(t, scopeFile, strings.Replace(src, "IMP-02", "IMP-002", 1))
	report = observeEdit(t, e, "0", receipt, 1, "unknown", "unknown")
	if !report.CheckOK || report.Effects[0].Links[0].Status != "unknown" {
		t.Fatal(report)
	}
}

func reconcileResponse(t *testing.T) {
	src := completeDraft + "\n- RISK-01: A missed deadline.\n  - Mitigation (FR-02): Explain the deadline.\n"
	draftProject(t, src)
	const request = `[{"op":"add-response","id":"RISK-01","kind":"Mitigation","text":"Check the notice.","targets":["FR-02"]}]`
	const scope = `{"op":"add-response","target":"RISK-01","selector":{"kind":"Mitigation"},"links":[{"relation":"Mitigation","id":"FR-02"}]}`
	e := previewDraft(t, src, request, scope)
	receipt := callEdit(t, 0, e.Raw, publishArgs(e.Review)...)
	body := readFile(t, scopeFile)
	putFile(t, scopeFile, strings.Replace(body, " (FR-02): Check", ": Check", 1))
	report := observeEdit(t, e, "0", receipt, 1, "different")
	if report.Effects[0].Links[0].Status != "missing" {
		t.Fatal(report)
	}
	putFile(t, scopeFile, strings.Replace(body, "Explain the deadline.", "Explain the rules.", 1))
	observeEdit(t, e, "0", receipt, 1, "matches")
	putFile(t, scopeFile, body+"  - Mitigation: Check the notice.\n")
	ambiguous := observeEdit(t, e, "unknown", "", 1, "unknown")
	if ambiguous.Effects[0].Links[0].Status != "unknown" {
		t.Fatal(ambiguous)
	}
}

func reconcileResponseLink(t *testing.T) {
	src := completeDraft + "\n- RISK-01: Clock drift.\n  - Mitigation (FR-02): Sample twice.\n  - Mitigation (FR-02): Sample once.\n"
	draftProject(t, src)
	const request = `[{"op":"replace-response","id":"RISK-01","kind":"Mitigation","old":"Sample twice.","new":"Sample again."},
{"op":"unlink-response","id":"RISK-01","kind":"Mitigation","old":"Sample twice.","target":"FR-02"},
{"op":"remove-response","id":"RISK-01","kind":"Mitigation","old":"Sample once."}]`
	const scope = `{"op":"replace-response","target":"RISK-01","selector":{"kind":"Mitigation","text":"Sample twice."}},
{"op":"unlink-response","target":"RISK-01","selector":{"kind":"Mitigation","text":"Sample twice."},"links":[{"relation":"Mitigation","id":"FR-02"}]},
{"op":"remove-response","target":"RISK-01","selector":{"kind":"Mitigation","text":"Sample once."},"links":[{"relation":"Mitigation","id":"FR-02"}]}`
	e := previewDraft(t, src, request, scope)
	receipt := callEdit(t, 0, e.Raw, publishArgs(e.Review)...)
	body := readFile(t, scopeFile)
	putFile(t, scopeFile, strings.Replace(body, "Mitigation: Sample again.", "Mitigation (FR-02): Sample again.", 1))
	report := observeEdit(t, e, "0", receipt, 1, "matches", "different", "matches")
	if report.Effects[1].Links[0].Status != "different" || report.Effects[2].Links[0].Status != "matches" {
		t.Fatal(report)
	}
	putFile(t, scopeFile, strings.Replace(body, "Sample again.", "Sample twice.", 1))
	observeEdit(t, e, "0", receipt, 1, "different", "matches", "matches")
}

func reconcileCriterion(t *testing.T) {
	const link = `{"op":"link","id":"AC-10","target":"FR-02"},{"op":"set-section","field":"scope","old":"","new":"Use one deadline."}`
	const grant = `{"op":"link","target":"AC-10","links":[{"relation":"Covers","id":"FR-02"}]},{"op":"set-section","target":"scope"}`
	for _, tc := range []struct {
		request, scope, old, new string
	}{
		{keyCell, cellGrant, "NG-1 |  malformed identifier", "NG-1 |  wrong syntax"},
		{`{"op":"replace-example","id":"AC-10","outline":"Reject an invalid edit","where":{"edit":"NG-1"},"old":{"edit":"NG-1","reason":"malformed ID"},"new":{"edit":"NG-1","reason":"invalid ID"}}`,
			`{"op":"replace-example","target":"AC-10","selector":{"outline":"Reject an invalid edit","key":"edit","value":"NG-1"}}`, "NG-1 |  invalid ID", "NG-1 |  wrong syntax"},
		{`{"op":"replace-step","id":"AC-10","scenario":"Reject an invalid edit","keyword":"When","old":"I submit <edit>","new":"I send <edit>"}`,
			`{"op":"replace-step","target":"AC-10","selector":{"scenario":"Reject an invalid edit","keyword":"When","text":"I submit <edit>"}}`, "I send <edit>", "I select <edit>"},
		{`{"op":"replace-scenario","id":"AC-10","old":"Reject an invalid edit","new":"Refuse an invalid edit"}`,
			`{"op":"replace-scenario","target":"AC-10","selector":{"scenario":"Reject an invalid edit"}}`, "Refuse an invalid edit", "Reject an invalid edit"},
		{`{"op":"replace-text","id":"AC-10","old":"I submit","new":"I enter"}`,
			`{"op":"replace-text","target":"AC-10","exact":"I enter"}`, "I enter <edit>", "I send <edit>"},
	} {
		t.Run(tc.old, func(t *testing.T) {
			draftProject(t, completeDraft)
			e := previewDraft(t, completeDraft, "["+tc.request+","+link+"]", tc.scope+","+grant)
			receipt := callEdit(t, 0, e.Raw, publishArgs(e.Review)...)
			body := readFile(t, scopeFile)
			putFile(t, scopeFile, strings.Replace(body, "NG-10a | malformed ID", "NG-10a | wrong family", 1))
			observeEdit(t, e, "0", receipt, 1, "matches", "matches", "matches")
			putFile(t, scopeFile, strings.Replace(body, tc.old, tc.new, 1))
			report := observeEdit(t, e, "0", receipt, 1, "different", "matches", "matches")
			if report.Effects[1].Links[0].Status != "matches" {
				t.Fatal(report)
			}
		})
	}
}

func reconcileAddedRisk(t *testing.T) {
	draftProject(t, completeDraft)
	const request = `[{"op":"add","kind":"RISK","as":"late","text":"A missed deadline."},
{"op":"add-response","id":"@late","kind":"Mitigation","text":"Explain the deadline.","targets":["FR-02"]},
{"op":"add-response","id":"@late","kind":"Check","text":"Check the notice.","targets":["AC-10"]}]`
	const scope = `{"op":"add","target":"RISK"},
{"op":"add-response","target":"@late","selector":{"kind":"Mitigation"},"links":[{"relation":"Mitigation","id":"FR-02"}]},
{"op":"add-response","target":"@late","selector":{"kind":"Check"},"links":[{"relation":"Check","id":"AC-10"}]}`
	e := previewDraft(t, completeDraft, request, scope)
	receipt := callEdit(t, 0, e.Raw, publishArgs(e.Review)...)
	body := readFile(t, scopeFile)
	putFile(t, scopeFile, strings.Replace(body, "  - Mitigation (FR-02): Explain the deadline.\n", "", 1))
	report := observeEdit(t, e, "0", receipt, 1, "matches", "missing", "matches")
	if report.Effects[1].Links[0].Status != "missing" || report.Effects[2].Links[0].Status != "matches" {
		t.Fatal(report)
	}
}

func reconcileSection(t *testing.T) {
	src := strings.ReplaceAll(completeDraft, "\n", "\r\n")
	draftProject(t, src)
	check := func(result authorReconciliation, value string, line, end float64) {
		t.Helper()
		var focus struct {
			Section map[string]any `json:"section"`
		}
		raw := cliResult(t, 0, "requirements", "show", workflowID, "--section", "scope", "--json")
		if err := json.Unmarshal([]byte(raw), &focus); err != nil {
			t.Fatal(err)
		}
		want := focus.Section
		if want["name"] != "scope" || want["value"] != value || want["line"] != line || want["end_line"] != end {
			t.Fatal(want)
		}
		if got := result.Effects[0].Details; !reflect.DeepEqual(got, want) {
			t.Errorf("observed section = %#v, focused section = %#v", got, want)
		}
	}
	const set = `[{"op":"set-section","field":"scope","old":"","new":"São Paulo.\nUse local time."}]`
	edit := previewDraft(t, src, set, `{"op":"set-section","target":"scope"}`)
	receipt := callEdit(t, 0, edit.Raw, publishArgs(edit.Review)...)
	check(observeEdit(t, edit, "terminated", "", 1, "matches"), "São Paulo.\r\nUse local time.", 9, 10)

	const clearText = `[{"op":"clear-section","field":"scope","old":"São Paulo.\r\nUse local time."}]`
	clearEdit := previewDraft(t, readFile(t, scopeFile), clearText, `{"op":"clear-section","target":"scope"}`)
	cleared := callEdit(t, 0, clearEdit.Raw, publishArgs(clearEdit.Review)...)
	check(observeEdit(t, clearEdit, "0", cleared, 0, "matches"), "", 8, 8)
	check(observeEdit(t, edit, "0", receipt, 1, "different"), "", 8, 8)
}

func reconcileFieldCitations(t *testing.T) {
	const old = "Compare [REF-01](research.md) with [REF-01](research.md#results)."
	const newText = "Read [REF-01](research.md)."
	src := strings.Replace(completeDraft, "- G-01", old+"\n\n- G-01", 1)
	draftProject(t, completeDraft)
	cliResult(t, 0, "research", "new", workflowID)
	publishDraftEdit(t, "research", fillResearch, fillResearchGrant, true)
	putFile(t, scopeFile, src)
	const request = `[{"op":"set-section","field":"scope","old":"` + old + `","new":"` + newText + `"},
{"op":"set-no-impacts","old":"Compare the clock.","new":"No interface changes."}]`
	const scope = `{"op":"set-section","target":"scope","links":[{"relation":"Uncites","id":"REF-01"}]},
{"op":"set-no-impacts","target":"no-impacts"}`
	e := previewDraft(t, src, request, scope)
	receipt := callEdit(t, 0, e.Raw, publishArgs(e.Review)...)
	body := readFile(t, scopeFile)
	observeEdit(t, e, "0", receipt, 0, "matches", "matches")
	putFile(t, scopeFile, strings.Replace(body, "Read [REF", "Inspect [REF", 1))
	report := observeEdit(t, e, "0", receipt, 1, "different", "matches")
	if report.Effects[0].Links[0].Status != "matches" {
		t.Fatal(report)
	}
	putFile(t, scopeFile, strings.Replace(body, newText, old, 1))
	report = observeEdit(t, e, "0", receipt, 1, "different", "matches")
	if report.Effects[0].Links[0].Status != "different" {
		t.Fatal(report)
	}
}

func reconcileRowKeys(t *testing.T) {
	draftProject(t, completeDraft)
	e := previewDraft(t, completeDraft, "["+keyCell+"]", cellGrant)
	receipt := callEdit(t, 0, e.Raw, publishArgs(e.Review)...)
	body := readFile(t, scopeFile)
	const a = "  | NG-10a | malformed ID |"
	const b = "  | NG-1 |  malformed identifier  |"
	putFile(t, scopeFile, strings.Replace(body, a+"\n"+b, b+"\n"+a, 1))
	observeEdit(t, e, "0", receipt, 1, "matches")
	putFile(t, scopeFile, strings.Replace(body, "NG-10a", "NG-1", 1))
	observeEdit(t, e, "0", receipt, 1, "unknown")
	putFile(t, scopeFile, strings.Replace(body, "NG-1 |", "NG-2 |", 1))
	observeEdit(t, e, "0", receipt, 1, "missing")
	putFile(t, scopeFile, strings.Replace(body, "- FR-02:", "- FR-01:", 1))
	unreadable := observeEdit(t, e, "unknown", "", 1, "unknown")
	if unreadable.CheckOK || !unreadable.MayStillWrite || unreadable.Receipt != "missing" {
		t.Fatal(unreadable)
	}
}

func reconcileShiftedNote(t *testing.T) {
	start, _, _ := strings.Cut(completeDraft, "  #### Scenario Outline")
	_, end, _ := strings.Cut(completeDraft, "## 4.")
	source := start + "  - Constraint: Use UTC time.\n  - Note: Use one clock.\n  - Note: Use local time.\n\n## 4." + end
	draftProject(t, source)
	const request = `[{"op":"replace-text","id":"AC-10","old":"Use local time.","new":"Use UTC time."},{"op":"set-section","field":"scope","old":"","new":"One deadline."}]`
	const grant = `{"op":"replace-text","target":"AC-10","exact":"Use UTC time."},{"op":"set-section","target":"scope"}`
	e := previewDraft(t, source, request, grant)
	receipt := callEdit(t, 0, e.Raw, publishArgs(e.Review)...)
	saved := readFile(t, scopeFile)
	putFile(t, scopeFile, strings.Replace(saved, "Note: Use UTC time.", "Note: Use local time.", 1))
	observeEdit(t, e, "0", receipt, 1, "different", "matches")
}

// A reviewed replacement can yield two identical values. Restoring the
// original leaves one pre-existing occurrence, which cannot prove the edit.
func reconcileSameValue(t *testing.T) {
	const correct = `[{"op":"replace-text","id":"AC-10","old":"Use local time.","new":"Use UTC time."}]`
	const grant = `{"op":"replace-text","target":"AC-10","exact":"Use UTC time."}`
	start, _, _ := strings.Cut(completeDraft, "  #### Scenario Outline")
	_, end, _ := strings.Cut(completeDraft, "## 4.")
	for _, tc := range []struct {
		name, source, input, grant string
	}{
		{"constraint", start + "  - Constraint: Use local time.\n  - Constraint: Use UTC time.\n\n## 4." + end,
			correct, grant},
		{"note", start + "  - Constraint: Use one clock.\n  - Note: Use local time.\n  - Note: Use UTC time.\n\n## 4." + end,
			correct, grant},
		{"cell", strings.Replace(completeDraft, "NG-10a | malformed ID", "NG-1 | fixed", 1),
			`[{"op":"replace-cell","id":"AC-10","outline":"Reject an invalid edit","column":"reason","old":"malformed ID","new":"fixed"}]`,
			`{"op":"replace-cell","target":"AC-10","selector":{"outline":"Reject an invalid edit","column":"reason"}}`},
		{"step", strings.Replace(completeDraft, "  - When I submit", "  - When I send <edit>\n  - Then I see <reason>\n  - When I submit", 1),
			`[{"op":"replace-step","id":"AC-10","scenario":"Reject an invalid edit","keyword":"When","old":"I submit <edit>","new":"I send <edit>"}]`,
			`{"op":"replace-step","target":"AC-10","selector":{"scenario":"Reject an invalid edit","keyword":"When","text":"I submit <edit>"}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			draftProject(t, tc.source)
			e := previewDraft(t, tc.source, tc.input, tc.grant)
			receipt := callEdit(t, 0, e.Raw, publishArgs(e.Review)...)
			observeEdit(t, e, "0", receipt, 0, "matches")
			putFile(t, scopeFile, tc.source)
			observeEdit(t, e, "0", receipt, 1, "different")
		})
	}
}
