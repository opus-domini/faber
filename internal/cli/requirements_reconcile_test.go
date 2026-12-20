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

func requireEvidence(t *testing.T, r authorReconciliation, facts ...string) {
	t.Helper()
	for _, fact := range facts {
		if !strings.Contains(r.EvidenceLimit, fact) {
			t.Errorf("missing %q in %q", fact, r.EvidenceLimit)
		}
	}
}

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
	requireEvidence(t, base, "may still publish", "Wait", "No receipt supplied", "match the base", "Do not replay")
	if !base.Files[0].MatchesBase || base.Files[0].MatchesReviewed || base.Receipt != "missing" {
		t.Fatal(base)
	}
	receipt := callEdit(t, 0, e.Raw, publishArgs(e.Review)...)
	saved := observeEdit(t, e, "0", receipt, 0, "matches", "matches")
	requireEvidence(t, saved, "Caller reported writer exit 0", "Receipt matches", "reviewed result", "Structural check passed")
	if strings.Contains(saved.EvidenceLimit, "Wait") || strings.Contains(saved.EvidenceLimit, "decision") {
		t.Error("a confirmed write needs no intervention", saved.EvidenceLimit)
	}
	lost := observeEdit(t, e, "terminated", "", 1, "matches", "matches")
	requireEvidence(t, lost, "exit code unknown", "No receipt supplied", "effects and links match", "authorship", "Do not replay")
	if strings.Contains(lost.EvidenceLimit, "Wait") || strings.Contains(lost.EvidenceLimit, "Receipt matches") {
		t.Error("a lost reply cannot confirm a writer or imply it is still running", lost.EvidenceLimit)
	}
	if saved.Files[0].MatchesBase || !saved.Files[0].MatchesReviewed || saved.Receipt != "matches" || len(saved.Effects[1].Links) != 1 || saved.Effects[1].Links[0].Status != "matches" {
		t.Fatal(saved)
	}
	for _, raw := range []string{"", receipt[:len(receipt)/2], receipt + receipt, strings.ReplaceAll(receipt, workflowID, workflowSlug), strings.ReplaceAll(receipt, e.Review, "unrelated")} {
		got := observeEdit(t, e, "1", raw, 1, "matches", "matches")
		requireEvidence(t, got, "Caller reported writer exit 1.", "effects and links match", "Do not replay")
		if raw != "" {
			requireEvidence(t, got, "Receipt does not match", "decision")
		}
		if got.Receipt == "matches" || !got.Files[0].MatchesReviewed {
			t.Fatal(got)
		}
	}
	body := readFile(t, scopeFile)
	putFile(t, scopeFile, strings.Replace(body, "Compare the clock.", "Peer update.", 1))
	moved := observeEdit(t, e, "0", receipt, 1, "matches", "matches")
	requireEvidence(t, moved, "differ", "effects and links match", "Preserve", "decision")
	if moved.Files[0].MatchesReviewed || moved.Files[0].MatchesBase {
		t.Fatal(moved)
	}
	putFile(t, scopeFile, strings.Replace(body, "(G-02)", "(G-01)", 1))
	different := observeEdit(t, e, "0", receipt, 1, "matches", "different")
	requireEvidence(t, different, "unconfirmed", "decision")
	if different.Effects[1].Links[0].Status != "missing" {
		t.Fatal(different)
	}
	putFile(t, scopeFile, strings.Replace(body, "Stop at noon.", "Stop tomorrow.", 1))
	approveFixture(t, workflowID, "requirements")
	cliResult(t, 0, "plan", "new", workflowID)
	later := observeEdit(t, e, "unknown", receipt, 1, "matches", "different")
	requireEvidence(t, later, "Dependencies changed", "Wait", "Do not replay")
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
	requireEvidence(t, observed, "Receipt matches", "effects and links match", "Structural check failed", "record is partial", "Do not replay")
	text := callEdit(t, 1, e.Raw, "requirements", "reconcile", workflowID, "--from", "-", "--review", e.Review, "--writer-status", "0", "--receipt", receipt)
	if !strings.Contains(text, observed.EvidenceLimit+"\n") || !strings.Contains(text, "Writer status (caller)") {
		t.Error("the text report should explain the same observations as JSON", text)
	}
	if observed.CheckOK || !observed.Files[0].MatchesReviewed || observed.Receipt != "matches" {
		t.Fatal(observed)
	}
	// The same partial file can survive all three outcomes. Only the caller
	// can distinguish an outstanding writer from a lost reply after exit.
	waiting := observeEdit(t, e, "unknown", "", 1, "matches", "matches")
	lost := observeEdit(t, e, "terminated", "", 1, "matches", "matches")
	requireEvidence(t, waiting, "Writer termination unknown", "may still publish", "No receipt supplied", "record is partial")
	requireEvidence(t, lost, "Caller confirmed writer termination", "exit code unknown", "No receipt supplied", "record is partial")
	for _, r := range []authorReconciliation{waiting, lost} {
		if r.Receipt != "missing" || r.CheckOK || !reflect.DeepEqual(r.Check, observed.Check) ||
			!reflect.DeepEqual(r.Files, observed.Files) || !reflect.DeepEqual(r.Effects, observed.Effects) {
			t.Fatal("caller status or receipt changed the observed draft", r)
		}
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
	// A shell status printed after the JSON must never be treated as part of a proposal.
	mixed := refusedEdit(t, 64, "invalid_input", raw+"exit=0\n", publishArgs(e.Review)...)
	if mixed.Field != "from" || !strings.Contains(mixed.Message, "exit codes") || !strings.Contains(mixed.Message, "did not publish") {
		t.Error("missing guidance on separating the proposal from the shell status", mixed)
	}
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
