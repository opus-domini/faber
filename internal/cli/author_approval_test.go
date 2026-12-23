package cli

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/spec"
)

// approval is the complete call that records a decision on the current text.
func approval(t *testing.T, kind, by, source string) []string {
	t.Helper()
	call := []string{"approve", workflowID, "--expect", digest(readFile(t, workflowDir+kind+".md")), "--by", by, "--source", source}
	if kind == spec.Plan {
		call = append(call, "--requirements", digest(readFile(t, scopeFile)))
	}
	return call
}

// approveFixture records a decision for a test about something else.
func approveFixture(t *testing.T, kind string) string {
	t.Helper()
	path := workflowDir + kind + ".md"
	cliResult(t, 0, approval(t, kind, "Project owner", "Planning session")...)
	body := readFile(t, path)
	if !strings.Contains(strings.ReplaceAll(body, "\r\n", "\n"), "- **Status** approved\n- **Decided by** Project owner\n") {
		t.Fatalf("the decision was not the one on %s\n%s", path, body)
	}
	return body
}

const (
	amendRuleInput   = `[{"op":"amend","actor":"Engineer","source":"Planning session","date":"2026-12-19","title":"Preserve earlier checkouts","changes":["FR-01"],"before":"Reject late payments.","after":"Reject payments at or after noon.","why":"The cutoff includes noon.","impact":"Repeat the boundary test."}]`
	amendRuleGrant   = `{"op":"amend","target":"AMD","links":[{"relation":"Changes","id":"FR-01"}]}`
	renewRuleGrant   = amendRuleGrant + `,{"op":"invalidate","target":"requirements"},{"op":"invalidate","target":"plan"}`
	confirmRule      = `{"op":"confirm","id":"AMD-01","actor":"Owner","date":"2026-12-19","source":"Recorded confirmation"}`
	ruleChange       = `{"op":"replace-text","id":"FR-01","old":"Reject late payments.","new":"Reject payments at or after noon."}`
	confirmRuleGrant = `{"op":"confirm","target":"AMD-01"},{"op":"replace-text","target":"FR-01","exact":"Reject payments at or after noon."}`
)

func authorRenewal(t *testing.T) {
	scope := planAuthorProject(t, "")
	publishDraftEdit(t, "plan", planSummary, summaryGrant, false)
	cliResult(t, 1, approval(t, "plan", "Project owner", "Planning session")...)
	publishDraftEdit(t, "plan", planFill, planFillGrant, true)
	cliResult(t, 0, "plan", "check", workflowID)
	cliResult(t, 1, "execution", "new", workflowID, "--dry-run")
	design := approveFixture(t, "plan")
	cliResult(t, 0, "execution", "new", workflowID, "--dry-run")
	assertMissing(t, workflowDir+"execution.md")
	inspectDraftEdit(t, "requirements", "["+ruleChange+"]", `{"op":"replace-text","target":"FR-01","exact":"Reject payments at or after noon."}`, 1)
	inspectDraftEdit(t, "plan", groupAdd, groupGrant, 1)
	inspectDraftEdit(t, "requirements", amendRuleInput, amendRuleGrant, 64)
	inspectDraftEdit(t, "requirements", strings.Replace(amendRuleInput, "Reject late", "Reject later", 1), renewRuleGrant, 1)
	publishDraftEdit(t, "requirements", amendRuleInput, renewRuleGrant, true)
	amended := readFile(t, scopeFile)
	if !strings.Contains(amended, "- FR-01 (G-01): Reject late payments.") || !strings.Contains(amended, "- **Status** amendment proposed\n- **Amendment** [AMD-01](#amd-01)\n") || !strings.Contains(amended, "- **Confirmation** Pending") {
		t.Fatal(amended)
	}
	assertFile(t, planDraftFile, design)
	cliResult(t, 1, "execution", "new", workflowID)
	if screen := cliResult(t, 0, "approve", workflowID, "--dry-run"); !strings.Contains(screen, "Amendments without a confirmation\n  AMD-01") {
		t.Fatal(screen)
	}
	for _, other := range []string{"", "," + strings.Replace(ruleChange, "noon", "midnight", 1), "," + strings.Replace(ruleChange, "FR-01", "FR-02", 1)} {
		inspectDraftEdit(t, "requirements", "["+confirmRule+other+"]", confirmRuleGrant, 1)
	}
	inspectDraftEdit(t, "requirements", "["+confirmRule+","+ruleChange+"]", confirmRuleGrant+`,{"op":"invalidate","target":"requirements"}`, 64)
	publishDraftEdit(t, "requirements", "["+confirmRule+","+ruleChange+"]", confirmRuleGrant, true)
	changed := readFile(t, scopeFile)
	if !strings.Contains(changed, "- FR-01 (G-01): Reject payments at or after noon.") || !strings.Contains(changed, "- **Confirmed by** Owner") || !strings.Contains(changed, "**Before** Reject late payments.") || !strings.Contains(changed, "- **Status** renewal required\n- **Amendment** [AMD-01](#amd-01)\n") {
		t.Fatal(changed)
	}
	// Without a current approval there is nothing to amend yet.
	for _, status := range []string{"- **Status** renewal required", "- **Status** unrecorded"} {
		body := changed
		if !strings.Contains(body, status+"\n") {
			from, to := strings.Index(body, "- **Status** "), strings.Index(body, " -->\n\n")+len(" -->")
			body = body[:from] + status + body[to:]
		}
		putFile(t, scopeFile, body)
		if reply := inspectDraftEdit(t, "requirements", amendRuleInput, renewRuleGrant, 1); !strings.Contains(reply, "faber approve "+workflowID) {
			t.Fatal(status, reply)
		}
	}
	putFile(t, scopeFile, changed)
	cliResult(t, 1, "execution", "new", workflowID)
	renewed := approveFixture(t, "requirements")
	cliResult(t, 1, "execution", "new", workflowID)
	if f := readDraftFocus(t, "plan", "--index"); f.Approval == nil || f.Approval.State != "stale" || !f.Eligible {
		t.Fatal(f)
	}
	if out := cliError(t, "approve", workflowID, "--expect", digest(design), "--requirements", digest(scope), "--by", "Owner", "--source", "Meeting"); !strings.Contains(out, digest(renewed)) {
		t.Fatal("a decision on the earlier scope must not reach the new one", out)
	}
	publishDraftEdit(t, "plan", `[{"op":"replace","id":"M01.VAL01","old":"Check late orders.","text":"Check orders at noon."}]`, `{"op":"replace","target":"M01.VAL01"}`, true)
	updated := approveFixture(t, "plan")
	if !strings.Contains(updated, digest(renewed)) || strings.Count(updated, "     earlier sha256:") != 1 {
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
	call := approval(t, "requirements", "Project owner", "Planning session")
	cliResult(t, 64, call[:len(call)-2]...)
	call[3] = strings.Replace(call[3], "sha256:", "sha256:00", 1)
	cliResult(t, 1, call...)
	assertFile(t, scopeFile, completeDraft)
	approved := approveFixture(t, "requirements")
	for _, word := range []string{"Project owner", "Planning session", "Show the deadline."} {
		putFile(t, scopeFile, strings.Replace(approved, word, "Externally changed", 1))
		cliResult(t, 0, "requirements", "check", workflowID)
		cliResult(t, 1, "plan", "new", workflowID)
		assertMissing(t, planDraftFile)
	}
	putFile(t, scopeFile, approved)
	cliResult(t, 0, "plan", "new", workflowID)
	putFile(t, planDraftFile, filled(readFile(t, planDraftFile)))
	design := approveFixture(t, "plan")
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
	for _, gate := range []struct{ kind, next string }{{"requirements", "plan"}, {"plan", "execution"}} {
		if gate.kind == "plan" {
			cliResult(t, 0, "plan", "new", workflowID)
			putFile(t, planDraftFile, filled(readFile(t, planDraftFile)))
		}
		path := workflowDir + gate.kind + ".md"
		draft := readFile(t, path)
		for _, bad := range []string{"PENDING", "**TBD**", "N/A", "N / A", "N&#47;A", "[TBD](one.md)", "[N/A](one.md) / Pending", "**Unrecorded**", "&#80;ending", "P\u200bending", "???", "---", "[pending](session.md)", "[Pending](one.md) / [Unrecorded](two.md)", "[pending][meeting]", "[Decision]()", personPlaceholder, "two\nlines"} {
			for flag, call := range map[string][]string{
				"--by":     approval(t, gate.kind, bad, "Planning session"),
				"--source": approval(t, gate.kind, "Project owner", bad),
			} {
				if out := cliFailure(t, call...); !strings.Contains(out, "pass "+flag) {
					t.Fatalf("unexpected objection to %s %q: %s", flag, bad, out)
				}
			}
		}
		// The register of sources does not list a decision, so it cannot be cited for one.
		cliResult(t, 1, approval(t, gate.kind, "Project owner", "Authority [REF-01](research.md)")...)
		assertFile(t, path, draft)
		cliResult(t, 0, append(approval(t, gate.kind, "NA", "Planning session"), "--dry-run")...)
		cliResult(t, 1, gate.next, "new", workflowID)
		assertMissing(t, workflowDir+gate.next+".md")
		cliResult(t, 0, approval(t, gate.kind, "Project owner", "[Scope meeting](decisions.md)")...)
		approved := readFile(t, path)
		// A later edit voids the approval, while the structure of the record stays valid.
		putFile(t, path, approved+"\n")
		cliResult(t, 0, gate.kind, "check", workflowID)
		if g := readDraftFocus(t, gate.kind, "--index").Approval; g == nil || g.State != spec.GateInvalid {
			t.Fatal(g)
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
