package cli

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const linkedEdit = `[{"op":"add","kind":"G","as":"limit","text":"Protect the deadline."},{"op":"add","kind":"FR","goals":["@limit"],"text":"Stop at noon."}]`

func observeEdit(t *testing.T, e draftPreview, status, receipt string, code int, statuses ...string) authorReconciliation {
	t.Helper()
	before := projectTree(t)
	args := []string{"requirements", "reconcile", workflowID, "--from", "-", "--review", e.Review, "--writer-status", status, "--json"}
	if receipt != "" {
		args = append(args, "--receipt", receipt)
	}
	raw := callEdit(t, code, e.Raw, args...)
	var result authorReconciliation
	if err := json.Unmarshal([]byte(raw), &result); err != nil || result.Review != e.Review || result.ID != workflowID || result.OK != (code == 0) || result.WriterStatus != status || result.MayStillWrite != (status == "unknown") {
		t.Fatal(raw, err)
	}
	var states []string
	for _, item := range result.Effects {
		states = append(states, item.Status)
	}
	if !slices.Equal(states, statuses) || !reflect.DeepEqual(before, projectTree(t)) {
		t.Fatal(raw)
	}
	if len(result.Files) != 1 || result.Files[0].Digest != digest(readFile(t, scopeFile)) {
		t.Fatal(raw)
	}
	exit := 1
	if result.CheckOK {
		exit = 0
	}
	check := cliResult(t, exit, "requirements", "check", workflowID, "--json")
	if !strings.Contains(check, result.Files[0].Digest) {
		t.Fatal(raw, check)
	}
	return result
}

func TestRequirementsReconcile(t *testing.T) {
	draftProject(t, completeDraft)
	e := previewDraft(t, completeDraft, linkedEdit, linkedGrant)
	base := observeEdit(t, e, "unknown", "", 1, "missing", "missing")
	if !base.Files[0].MatchesBase || base.Files[0].MatchesReviewed || base.Receipt != "missing" {
		t.Fatal(base)
	}
	receipt := callEdit(t, 0, e.Raw, publishArgs(e.Review)...)
	saved := observeEdit(t, e, "0", receipt, 0, "matches", "matches")
	if saved.Files[0].MatchesBase || !saved.Files[0].MatchesReviewed || saved.Receipt != "matches" || len(saved.Effects[1].Links) != 1 || saved.Effects[1].Links[0].Status != "matches" {
		t.Fatal(saved)
	}
	for _, raw := range []string{"", receipt[:len(receipt)/2], receipt + receipt, strings.ReplaceAll(receipt, workflowID, workflowSlug), strings.ReplaceAll(receipt, e.Review, "unrelated")} {
		got := observeEdit(t, e, "1", raw, 1, "matches", "matches")
		if got.Receipt == "matches" || !got.Files[0].MatchesReviewed {
			t.Fatal(got)
		}
	}
	body := readFile(t, scopeFile)
	putFile(t, scopeFile, strings.Replace(body, "Compare the clock.", "Peer update.", 1))
	moved := observeEdit(t, e, "0", receipt, 1, "matches", "matches")
	if moved.Files[0].MatchesReviewed || moved.Files[0].MatchesBase {
		t.Fatal(moved)
	}
	putFile(t, scopeFile, strings.Replace(body, "(G-02)", "(G-01)", 1))
	different := observeEdit(t, e, "0", receipt, 1, "matches", "different")
	if different.Effects[1].Links[0].Status != "missing" {
		t.Fatal(different)
	}
	putFile(t, scopeFile, strings.Replace(body, "Stop at noon.", "Stop tomorrow.", 1))
	approveFixture(t, workflowID, "requirements")
	cliResult(t, 0, "plan", "new", workflowID)
	later := observeEdit(t, e, "unknown", receipt, 1, "matches", "different")
	if later.Effects[1].Links[0].Status != "matches" || !slices.Contains(later.Changed, workflowDir+"plan.md") {
		t.Fatal(later)
	}
}

func TestRequirementsReconcileSelector(t *testing.T) {
	source := strings.Replace(completeDraft, "NG-10a | malformed ID", "NG-10a | wrong type", 1)
	draftProject(t, source)
	first := previewDraft(t, source, "["+keyCell+"]", cellGrant)
	value := strings.Replace(keyCell, `"where":{"edit":"NG-1"},`, "", 1)
	grant := strings.Replace(cellGrant, `,"key":"edit","value":"NG-1"`, "", 1)
	second := previewDraft(t, source, "["+value+"]", grant)
	if first.After != second.After || first.Review == second.Review {
		t.Fatal("selector was not bound to review")
	}
	refusedEdit(t, 64, "invalid_input", second.Raw, publishArgs(first.Review)...)
	receipt := callEdit(t, 0, second.Raw, publishArgs(second.Review)...)
	got := observeEdit(t, first, "0", receipt, 1, "matches")
	if got.Receipt != "mismatch" || got.Effects[0].Selector["value"] != "NG-1" {
		t.Fatal(got)
	}
}

func TestRequirementsReconcilePartialDraft(t *testing.T) {
	body := strings.Replace(completeDraft, "- No impacts: Compare the clock.", "", 1)
	draftProject(t, body)
	e := previewDraft(t, body, linkedEdit, linkedGrant)
	receipt := callEdit(t, 0, e.Raw, publishArgs(e.Review)...)
	observed := observeEdit(t, e, "0", receipt, 1, "matches", "matches")
	if observed.CheckOK || !observed.Files[0].MatchesReviewed || observed.Receipt != "matches" {
		t.Fatal(observed)
	}
}

func TestRequirementsReconcileRejectsMixedEvidence(t *testing.T) {
	draftProject(t, completeDraft)
	request := "[" + keyCell + "]"
	raw := callEdit(t, 0, request, previewArgs(cellGrant, "--save", archiveFile)...)
	var e authorPreview
	if err := json.Unmarshal([]byte(raw), &e); err != nil || e.Archive != archiveFile {
		t.Fatal(raw, err)
	}
	assertFile(t, archiveFile, raw)
	assertFile(t, scopeFile, completeDraft)
	for _, bad := range []string{
		strings.Replace(raw, "NG-1", "NG-2", 1),
		strings.Replace(raw, e.Proposal.Files[0].BeforeDigest, e.Proposal.Files[0].AfterDigest, 1),
		strings.Replace(raw, workflowID, "2026-01/05-another", 1),
		strings.Replace(raw, "{", `{"review":"other",`, 1),
		raw + "{}", strings.Repeat("x", authorProposalLimit+1),
	} {
		if bad == raw {
			t.Fatal("bad fixture")
		}
		putFile(t, archiveFile, bad)
		code := 64
		if len(bad) > authorProposalLimit {
			code = 1
		}
		for _, cmd := range []string{"edit", "reconcile"} {
			before := projectTree(t)
			out := cliResult(t, code, "requirements", cmd, workflowID, "--from", archiveFile, "--review", e.Review, "--json")
			if !reflect.DeepEqual(before, projectTree(t)) || strings.Contains(out, "Protect the customer.") {
				t.Fatal(out)
			}
		}
	}
	if err := os.Rename(archiveFile, archiveFile+".peer"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("proposal.json.peer", archiveFile); err != nil {
		t.Fatal(err)
	}
	cliResult(t, 1, "requirements", "edit", workflowID, "--from", archiveFile, "--review", e.Review, "--json")
	assertFile(t, scopeFile, completeDraft)
}
