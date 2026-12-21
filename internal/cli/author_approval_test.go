package cli

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/spec"
)

func approvalInput(kind, body, scope string) string {
	return approvalOn(kind, body, scope, "2026-12-19")
}

func approvalOn(kind, body, scope, date string) string {
	request := `[{"op":"approve","digest":"` + digest(body) + `","actor":"Project owner","date":"` + date + `","source":"Planning session"`
	if kind == spec.Plan {
		request += `,"requirements":"` + digest(scope) + `"`
	}
	return request + `}]`
}

// Advance a fixture only via a separately inspected and approved proposal.
func approveFixture(t *testing.T, id, kind string) string {
	t.Helper()
	dir := "specs/" + id + "/"
	path := dir + kind + ".md"
	read := func(path string) string { t.Helper(); return readFile(t, path) }
	input := approvalInput(kind, read(path), read(dir+"requirements.md"))
	scope := `{"origin":"Owner authorized this revision","role":"` + kind + `","destination":"` + path + `","required":[{"op":"approve","target":"` + kind + `"}],"exclude":["create"]}`
	raw := callEdit(t, 0, input, kind, "edit", id, "--scope", scope, "--input", "-", "--dry-run", "--json")
	var preview authorPreview
	if err := json.Unmarshal([]byte(raw), &preview); err != nil || preview.Review == "" || len(preview.Proposal.Files) != 1 || preview.Proposal.Files[0].Before != read(path) {
		t.Fatal(raw, err)
	}
	receipt := callEdit(t, 0, raw, kind, "edit", id, "--from", "-", "--review", preview.Review, "--json")
	callEdit(t, 0, raw, kind, "reconcile", id, "--from", "-", "--review", preview.Review, "--writer-status", "0", "--receipt", receipt, "--json")
	if read(path) != preview.Proposal.Files[0].After {
		t.Fatal("wrong authorization output")
	}
	return read(path)
}

const (
	amendRuleInput   = `[{"op":"amend","actor":"Engineer","source":"Planning session","date":"2026-12-19","title":"Preserve earlier checkouts","changes":["FR-01"],"before":"Reject late payments.","after":"Reject payments at or after noon.","why":"The cutoff includes noon.","impact":"Repeat the boundary test."}]`
	amendRuleGrant   = `{"op":"amend","target":"AMD","links":[{"relation":"Changes","id":"FR-01"}]}`
	renewRuleGrant   = amendRuleGrant + `,{"op":"invalidate","target":"requirements"},{"op":"invalidate","target":"plan"}`
	confirmRule      = `{"op":"confirm","id":"AMD-01","actor":"Owner","date":"2026-12-19","source":"Recorded confirmation"}`
	ruleChange       = `{"op":"replace-text","id":"FR-01","old":"Reject late payments.","new":"Reject payments at or after noon."}`
	confirmRuleGrant = `{"op":"confirm","target":"AMD-01"},{"op":"replace-text","target":"FR-01","exact":"Reject payments at or after noon."}`
	approvePlanGrant = `{"op":"approve","target":"plan"}`
	approveReqGrant  = `{"op":"approve","target":"requirements"}`
)

func authorRenewal(t *testing.T) {
	scope := planAuthorProject(t, "")
	publishDraftEdit(t, "plan", planSummary, summaryGrant, false)
	inspectDraftEdit(t, "plan", approvalInput("plan", readFile(t, planDraftFile), scope), approvePlanGrant, 1)
	publishDraftEdit(t, "plan", planFill, planFillGrant, true)
	cliResult(t, 0, "plan", "check", workflowID)
	cliResult(t, 1, "execution", "new", workflowID, "--dry-run")
	design := approveFixture(t, workflowID, "plan")
	cliResult(t, 0, "execution", "new", workflowID, "--dry-run")
	assertMissing(t, workflowDir+"execution.md")
	inspectDraftEdit(t, "requirements", "["+ruleChange+"]", `{"op":"replace-text","target":"FR-01","exact":"Reject payments at or after noon."}`, 1)
	inspectDraftEdit(t, "plan", groupAdd, groupGrant, 1)
	inspectDraftEdit(t, "requirements", amendRuleInput, amendRuleGrant, 64)
	inspectDraftEdit(t, "requirements", strings.Replace(amendRuleInput, "Reject late", "Reject later", 1), renewRuleGrant, 1)
	publishDraftEdit(t, "requirements", amendRuleInput, renewRuleGrant, true)
	amended := readFile(t, scopeFile)
	if !strings.Contains(amended, "- FR-01 (G-01): Reject late payments.") || !strings.Contains(amended, "> Gate: proposed AMD-01") || !strings.Contains(amended, "- **Confirmation** Pending") {
		t.Fatal(amended)
	}
	assertFile(t, planDraftFile, design)
	cliResult(t, 1, "execution", "new", workflowID)
	inspectDraftEdit(t, "requirements", approvalInput("requirements", amended, ""), approveReqGrant, 1)
	for _, other := range []string{"", "," + strings.Replace(ruleChange, "noon", "midnight", 1), "," + strings.Replace(ruleChange, "FR-01", "FR-02", 1)} {
		inspectDraftEdit(t, "requirements", "["+confirmRule+other+"]", confirmRuleGrant, 1)
	}
	inspectDraftEdit(t, "requirements", "["+confirmRule+","+ruleChange+"]", confirmRuleGrant+`,{"op":"invalidate","target":"requirements"}`, 64)
	publishDraftEdit(t, "requirements", "["+confirmRule+","+ruleChange+"]", confirmRuleGrant, true)
	changed := readFile(t, scopeFile)
	if !strings.Contains(changed, "- FR-01 (G-01): Reject payments at or after noon.") || !strings.Contains(changed, "- **Confirmed by** Owner") || !strings.Contains(changed, "**Before** Reject late payments.") || !strings.Contains(changed, "> Gate: renewal AMD-01") {
		t.Fatal(changed)
	}
	cliResult(t, 1, "execution", "new", workflowID)
	renewed := approveFixture(t, workflowID, "requirements")
	cliResult(t, 1, "execution", "new", workflowID)
	if f := readDraftFocus(t, "plan", "--index"); f.Approval == nil || f.Approval.State != "stale" || !f.Eligible {
		t.Fatal(f)
	}
	inspectDraftEdit(t, "plan", approvalInput("plan", design, scope), approvePlanGrant, 1)
	publishDraftEdit(t, "plan", `[{"op":"replace","id":"M01.VAL01","old":"Check late orders.","text":"Check orders at noon."}]`, `{"op":"replace","target":"M01.VAL01"}`, true)
	updated := approveFixture(t, workflowID, "plan")
	if !strings.Contains(updated, digest(renewed)) || strings.Count(updated, "> Gate: approved") != 2 {
		t.Fatal(updated)
	}
	cliResult(t, 0, "execution", "new", workflowID)
	frozen := readFile(t, workflowDir+"execution.md")
	if strings.Contains(frozen, "EV-") || !strings.Contains(frozen, digest(renewed)) || !strings.Contains(frozen, digest(updated)) {
		t.Fatal(frozen)
	}
	if reply := inspectDraftEdit(t, "requirements", amendRuleInput, renewRuleGrant, 1); !strings.Contains(reply, "new spec") {
		t.Fatal(reply)
	}
	inspectDraftEdit(t, "plan", groupAdd, groupGrant, 1)
	assertFile(t, scopeFile, renewed)
	assertFile(t, planDraftFile, updated)
	assertFile(t, workflowDir+"execution.md", frozen)
}

func authorApprovalControls(t *testing.T) {
	draftProject(t, completeDraft)
	cliResult(t, 0, "requirements", "check", workflowID)
	cliResult(t, 1, "plan", "new", workflowID)
	input := approvalInput("requirements", completeDraft, "")
	for _, bad := range []string{strings.Replace(input, "Project owner", "Unrecorded", 1), strings.Replace(input, "12-19", "13-19", 1), strings.Replace(input, "sha256:", "sha256:00", 1)} {
		inspectDraftEdit(t, "requirements", bad, approveReqGrant, 1)
	}
	inspectDraftEdit(t, "requirements", strings.Replace(input, `,"source":"Planning session"`, "", 1), approveReqGrant, 64)
	inspectDraftEdit(t, "requirements", strings.Replace(input, `"source"`, `"requirements":"other","source"`, 1), approveReqGrant, 64)
	approved := approveFixture(t, workflowID, "requirements")
	for _, word := range []string{"Project owner", "Planning session", "Show the deadline."} {
		putFile(t, scopeFile, strings.Replace(approved, word, "Externally changed", 1))
		cliResult(t, 0, "requirements", "check", workflowID)
		cliResult(t, 1, "plan", "new", workflowID)
		assertMissing(t, planDraftFile)
	}
	putFile(t, scopeFile, approved)
	cliResult(t, 0, "plan", "new", workflowID)
	putFile(t, planDraftFile, filled(readFile(t, planDraftFile)))
	design := approveFixture(t, workflowID, "plan")
	putFile(t, planDraftFile, design+"\n")
	cliResult(t, 0, "plan", "check", workflowID)
	cliResult(t, 1, "execution", "new", workflowID)
	assertMissing(t, workflowDir+"execution.md")
}

func TestApprovalAuthority(t *testing.T) {
	t.Run("separate amendment from confirmation grants", testAmendmentGrants)
	draftProject(t, completeDraft)
	cliResult(t, 0, "research", "new", workflowID)
	publishDraftEdit(t, "research", fillResearch, fillResearchGrant, true)
	for _, gate := range []struct{ kind, grant, next string }{
		{"requirements", approveReqGrant, "plan"},
		{"plan", approvePlanGrant, "execution"},
	} {
		if gate.kind == "plan" {
			cliResult(t, 0, "plan", "new", workflowID)
			putFile(t, planDraftFile, filled(readFile(t, planDraftFile)))
		}
		path := workflowDir + gate.kind + ".md"
		input := approvalInput(gate.kind, readFile(t, path), readFile(t, scopeFile))
		for _, field := range []string{"Project owner", "Planning session"} {
			for _, bad := range []string{"PENDING", "**TBD**", "N/A", "N / A", "N&#47;A", "[TBD](one.md)", "[N/A](one.md) / Pending", "**Unrecorded**", "&#80;ending", "P\u200bending", "???", "---", "[pending](session.md)", "[Pending](one.md) / [Unrecorded](two.md)", "[pending][meeting]", "[Decision]()", "Authority [REF-01](research.md)"} {
				out := inspectDraftEdit(t, gate.kind, strings.Replace(input, field, bad, 1), gate.grant, 1)
				if !strings.Contains(out, "approval") {
					t.Fatalf("unexpected objection to %q: %s", bad, out)
				}
			}
		}
		inspectDraftEdit(t, gate.kind, strings.Replace(input, "Project owner", "NA", 1), gate.grant, 0)
		cliResult(t, 1, gate.next, "new", workflowID)
		assertMissing(t, workflowDir+gate.next+".md")
		source := strings.Replace(input, "Planning session", "[Scope meeting](decisions.md)", 1)
		proposal, raw, receipt := publishDraftEdit(t, gate.kind, source, gate.grant, true)
		approved := readFile(t, path)
		putFile(t, path, approved+"\n")
		cliResult(t, 0, gate.kind, "check", workflowID)
		r := reconcileDraftEdit(t, gate.kind, raw, proposal.Review, receipt, 1)
		requireEvidence(t, r, "Structural check passed", "approval is invalid")
		if r.CheckOK || r.OK || strings.Contains(r.EvidenceLimit, "Structural check failed") {
			t.Fatal("stale approval and valid structure must be reported separately", r)
		}
		putFile(t, path, approved)
	}
	cliResult(t, 0, "execution", "new", workflowID, "--dry-run")
}

func testAmendmentGrants(t *testing.T) {
	t.Chdir(t.TempDir())
	var v versionOutput
	if err := json.Unmarshal([]byte(cliResult(t, 0, "version", "--json")), &v); err != nil {
		t.Fatal(err)
	}
	var amend, confirm bool
	for _, op := range v.Authoring.Operations {
		if op.Command != "requirements edit" || op.Subject != "AMD" {
			continue
		}
		switch op.Action {
		case "amend":
			amend = slices.Equal(op.Generated, []string{"invalidate"}) && strings.Contains(op.Refusal, "invalidate")
		case "confirm":
			confirm = len(op.Generated) == 0 && strings.Contains(op.Refusal, "replace-text") && !strings.Contains(op.Refusal, "invalidate")
		}
	}
	if !amend || !confirm {
		t.Fatal("misleading amendment or confirmation scope", amend, confirm)
	}
}
