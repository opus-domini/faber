package cli

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/spec"
)

const editDir = ".work/tmp/saved-edit"
const linkedEdit = `[{"op":"add","kind":"G","as":"limit","text":"Protect the deadline."},{"op":"add","kind":"FR","goals":["@limit"],"text":"Stop at noon."}]`

func savePreview(t *testing.T, source, request string) spec.RequirementsEdit {
	t.Helper()
	putFile(t, editDir+"/base.md", source)
	putFile(t, editDir+"/request.json", request)
	text := callEdit(t, 0, request, editArgs(source, "--dry-run")...)
	putFile(t, editDir+"/preview.json", text)
	var preview spec.RequirementsEdit
	if err := json.Unmarshal([]byte(text), &preview); err != nil {
		t.Fatal(err)
	}
	return preview
}

func observeEdit(t *testing.T, code int, statuses ...string) reconciliation {
	t.Helper()
	before := projectTree(t)
	raw := callEdit(t, code, "", "requirements", "reconcile", workflowID, "--from", editDir, "--json")
	var result reconciliation
	if err := json.Unmarshal([]byte(raw), &result); err != nil || result.ID != workflowID || result.Report.Path != scopeFile || result.OK != (code == 0) {
		t.Fatal(raw, err)
	}
	var states []string
	for _, e := range result.Effects {
		states = append(states, e.Status)
	}
	if !slices.Equal(states, statuses) || !reflect.DeepEqual(before, projectTree(t)) {
		t.Fatal(raw)
	}
	var check struct {
		OK     bool          `json:"ok"`
		Record spec.Document `json:"record"`
	}
	checkExit := 1
	if result.CheckOK {
		checkExit = 0
	}
	out := cliResult(t, checkExit, "requirements", "check", workflowID, "--json")
	if err := json.Unmarshal([]byte(out), &check); err != nil || result.CheckOK != check.OK || !reflect.DeepEqual(result.Report, check.Record.Report) {
		t.Fatal(raw, out, err)
	}
	return result
}

func TestRequirementsReconcile(t *testing.T) {
	draftProject(t, completeDraft)
	t.Setenv("PATH", t.TempDir())
	if !strings.Contains(cliResult(t, 0, "version", "--json"), `"requirements reconcile"`) {
		t.Fatal("missing capability")
	}
	p := savePreview(t, completeDraft, linkedEdit)
	base := observeEdit(t, 1, "missing_from_index", "missing_from_index")
	if base.Receipt != "missing" || !base.MatchesBase || base.MatchesReviewedResult || base.Digest != p.Before || base.Difference == nil {
		t.Fatal(base)
	}
	receipt := callEdit(t, 0, linkedEdit, editArgs(completeDraft, "--expect-after", p.After)...)
	lost := observeEdit(t, 1, "matches", "matches")
	if !lost.MatchesReviewedResult || lost.Digest != p.After || lost.Difference != nil || lost.Receipt != "missing" {
		t.Fatal(lost)
	}
	putFile(t, editDir+"/receipt.json", "")
	if empty := observeEdit(t, 1, "matches", "matches"); !reflect.DeepEqual(empty, lost) {
		t.Fatal(empty)
	}
	for _, data := range []string{" \n", receipt[:len(receipt)/2]} {
		putFile(t, editDir+"/receipt.json", data)
		if damaged := observeEdit(t, 1, "matches", "matches"); damaged.Receipt != "mismatch" || !damaged.MatchesReviewedResult {
			t.Fatal(damaged)
		}
	}
	putFile(t, editDir+"/receipt.json", strings.Replace(receipt, workflowID, "2026-12/01-other-draft", 1))
	if other := observeEdit(t, 1, "matches", "matches"); other.Receipt != "mismatch" || !other.MatchesReviewedResult || !other.CheckOK {
		t.Fatal(other)
	}
	putFile(t, editDir+"/receipt.json", receipt)
	saved := observeEdit(t, 0, "matches", "matches")
	fr := saved.Effects[1].Item
	if saved.Receipt != "matches" || saved.MatchesBase || !saved.CheckOK || fr == nil || fr.ID != "FR-04" || len(fr.Links) != 1 || fr.Links[0].ID != "G-02" || fr.Links[0].Relation != "Supports" {
		t.Fatal(saved, fr)
	}
	body := cliResult(t, 0, "requirements", "show", workflowID)
	peer := strings.Replace(body, "Compare the clock.", "Peer update.", 1)
	putFile(t, scopeFile, peer)
	moved := observeEdit(t, 1, "matches", "matches")
	if moved.MatchesReviewedResult || moved.MatchesBase || moved.Difference == nil || moved.Difference.Current != "Peer update.\n" || moved.Difference.Reviewed != "Compare the clock.\n" {
		t.Fatal(moved)
	}
	putFile(t, scopeFile, strings.Replace(peer, "FR-04 (G-02)", "FR-04 (G-01)", 1))
	changed := observeEdit(t, 1, "matches", "different")
	if !changed.CheckOK || changed.Effects[1].Item.Links[0].ID != "G-01" {
		t.Fatal(changed)
	}
	putFile(t, scopeFile, strings.Replace(body, "FR-04 (G-02)", "FR-04", 1))
	unlinked := observeEdit(t, 1, "matches", "different")
	if !unlinked.CheckOK || unlinked.Receipt != "matches" || unlinked.MatchesReviewedResult || len(unlinked.Effects[1].Item.Links) != 0 {
		t.Fatal(unlinked)
	}
	putFile(t, editDir+"/receipt.json", "")
	unlinked.Receipt = "missing"
	lostLink := observeEdit(t, 1, "matches", "different")
	if !reflect.DeepEqual(lostLink, unlinked) || !strings.Contains(lostLink.EvidenceLimit, "complete atomic write") {
		t.Fatal(lostLink)
	}
	// The writer did publish the entire batch. Losing the reply and a later
	// edit to one link leave no proof of a partial write in the draft.
	current := cliResult(t, 1, "requirements", "reconcile", workflowID, "--from", editDir)
	if !strings.Contains(current, lostLink.EvidenceLimit) || !strings.Contains(current, "different") {
		t.Fatal(current)
	}
	putFile(t, editDir+"/receipt.json", receipt)
	putFile(t, scopeFile, strings.Replace(peer, "- FR-04 (G-02): Stop at noon.\n", "", 1))
	if removed := observeEdit(t, 1, "matches", "missing_from_index"); !removed.CheckOK || removed.MatchesReviewedResult {
		t.Fatal(removed)
	}
	putFile(t, scopeFile, strings.Replace(peer, "FR-04 (G-02)", "FR-05 (G-02)", 1))
	renamed := observeEdit(t, 1, "matches", "missing_from_index")
	if !renamed.CheckOK || renamed.Receipt != "matches" || !strings.Contains(renamed.Difference.Current, "FR-05") {
		t.Fatal(renamed)
	}
	text := cliResult(t, 1, "requirements", "reconcile", workflowID, "--from", editDir)
	for _, want := range []string{"FR-04", "missing_from_index", "FR-05", "Peer update.", "G-02", "Do not replay"} {
		if !strings.Contains(text, want) {
			t.Fatal(text)
		}
	}
}

func TestRequirementsReconcileSelector(t *testing.T) {
	// Both requests change exactly the same bytes. Only one retains the row
	// the author selected, which must survive both preview and publication.
	body := strings.Replace(completeDraft, "NG-10a | malformed ID", "NG-10a | wrong family", 1)
	draftProject(t, body)
	keyed := "[" + keyCell + "]"
	value := strings.Replace(keyed, `"where":{"edit":"NG-1"},`, "", 1)
	p := savePreview(t, body, keyed)
	other := previewDraft(t, body, value)
	if p.After != other.After {
		t.Fatal("the control must have identical result bytes")
	}
	putFile(t, editDir+"/request.json", value)
	if raw := callEdit(t, 64, "", "requirements", "reconcile", workflowID, "--from", editDir, "--json"); !strings.Contains(raw, "preview.json") {
		t.Fatal(raw)
	}
	putFile(t, editDir+"/request.json", keyed)
	receipt := callEdit(t, 0, value, editArgs(body, "--expect-after", p.After)...)
	putFile(t, editDir+"/receipt.json", receipt)
	review := observeEdit(t, 1, "matches")
	if review.Receipt != "mismatch" || !review.MatchesReviewedResult || !review.CheckOK {
		t.Fatal(review)
	}
}

func TestRequirementsReconcilePartialDraft(t *testing.T) {
	draftProject(t, completeDraft)
	body := strings.Replace(completeDraft, "Compare the clock.", "", 1)
	putFile(t, scopeFile, body)
	p := savePreview(t, body, linkedEdit)
	receipt := callEdit(t, 0, linkedEdit, editArgs(body, "--expect-after", p.After)...)
	putFile(t, editDir+"/receipt.json", receipt)
	partial := observeEdit(t, 1, "matches", "matches")
	if !partial.MatchesReviewedResult || partial.CheckOK || partial.State != "partial" || len(partial.Issues) == 0 {
		t.Fatal(partial)
	}
}

func TestRequirementsReconcileRejectsMixedEvidence(t *testing.T) {
	draftProject(t, completeDraft)
	request := "[" + keyCell + "]"
	p := savePreview(t, completeDraft, request)
	full := cliResult(t, 0, "requirements", "show", workflowID)
	preview, err := os.ReadFile(editDir + "/preview.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ file, content string }{
		{"base.md", full + "\n"},
		{"request.json", linkedEdit},
		{"request.json", request + request},
		{"preview.json", strings.Replace(string(preview), "NG-1\"", "NG-10a\"", 1)},
		{"preview.json", strings.Replace(string(preview), p.Before, p.After, 1)},
		{"preview.json", strings.Replace(string(preview), workflowID, "2026-01/05-another-project-file", 1)},
		{"preview.json", strings.Replace(string(preview), `"dry_run": true`, `"dry_run": false`, 1)},
		{"preview.json", strings.Replace(string(preview), "{", `{"dry_run":true,`, 1)},
		{"preview.json", string(preview) + "{}"},
		{"preview.json", strings.Repeat("x", requirementsOutputLimit+1)},
	} {
		savePreview(t, completeDraft, request)
		putFile(t, editDir+"/"+tc.file, tc.content)
		before := projectTree(t)
		raw := callEdit(t, 64, "", "requirements", "reconcile", workflowID, "--from", editDir, "--json")
		if !strings.Contains(raw, `"reason": "invalid_input"`) || strings.Contains(raw, "effects") || !reflect.DeepEqual(before, projectTree(t)) {
			t.Fatal(raw)
		}
	}
	savePreview(t, completeDraft, request)
	for _, dir := range []string{"", "../escape", "/outside", ".work/../elsewhere"} {
		callEdit(t, 64, "", "requirements", "reconcile", workflowID, "--from", dir, "--json")
	}
	callEdit(t, 64, "", "requirements", "reconcile", workflowSlug, "--from", editDir, "--json")
	if err := os.Symlink("preview.json", editDir+"/receipt.json"); err != nil {
		t.Fatal(err)
	}
	if raw := callEdit(t, 1, "", "requirements", "reconcile", workflowID, "--from", editDir, "--json"); !strings.Contains(raw, "symlink") || strings.Contains(raw, "effects") {
		t.Fatal(raw)
	}
}

func assertRecoverableEdit(t *testing.T, base, request string) {
	t.Helper()
	p := savePreview(t, base, request)
	receipt := callEdit(t, 0, request, editArgs(base, "--expect-after", p.After)...)
	lost := observeEdit(t, 1, "matches")
	if lost.Receipt != "missing" || !lost.MatchesReviewedResult || !lost.CheckOK {
		t.Fatal("lost receipt hid a successful change")
	}
	putFile(t, editDir+"/receipt.json", receipt)
	if got := observeEdit(t, 0, "matches"); got.Digest != p.After || got.Receipt != "matches" {
		t.Fatal("could not reconcile an accepted publication")
	}
}

func TestRequirementsBaseLimit(t *testing.T) {
	for _, delta := range []int{-1, 0, 1} {
		base := completeDraft + strings.Repeat("x", requirementsOutputLimit-len(completeDraft)+delta)
		draftProject(t, base)
		request := "[" + addGoal + "]"
		if delta <= 0 {
			assertRecoverableEdit(t, base, request)
			continue
		}
		after := strings.Replace(base, "Protect the customer.", "Protect the customer.\n- G-02: A goal.", 1)
		for _, view := range [][]string{{"--index"}, {"--item", "FR-01"}} {
			raw := cliResult(t, 0, append([]string{"requirements", "show", workflowID, "--json"}, view...)...)
			var focus spec.RequirementsFocus
			if err := json.Unmarshal([]byte(raw), &focus); err != nil || focus.Eligible || !strings.Contains(strings.Join(focus.Reasons, " "), "4 MiB") {
				t.Errorf("Oversized draft in %v: %s", view, raw)
			}
		}
		for _, mode := range [][]string{{"--dry-run"}, {"--expect-after", digest(after)}} {
			if got := refusedEdit(t, 64, "invalid_input", request, editArgs(base, mode...)...); got.Field != "base.md" {
				t.Fatal(got)
			}
		}
	}
}
