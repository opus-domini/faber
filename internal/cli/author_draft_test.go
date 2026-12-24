package cli

import (
	"encoding/json"
	"maps"
	"testing"
)

const planDraftFile = workflowDir + "plan.md"

func inspectDraftEdit(t *testing.T, kind, input, grants string, code int) string {
	t.Helper()
	before := projectTree(t)
	scope := `{"origin":"approved change","role":"` + kind + `","destination":"` + workflowDir + kind + `.md","required":[` + grants + `],"exclude":["create"]}`
	out := callEdit(t, code, input, kind, "edit", workflowID, "--input", "-", "--scope", scope, "--dry-run", "--json")
	if !maps.Equal(before, projectTree(t)) {
		t.Fatal("preview changed the project", out)
	}
	return out
}

func publishDraftEdit(t *testing.T, kind, input, grants string, complete bool) (authorPreview, string, string) {
	t.Helper()
	raw := inspectDraftEdit(t, kind, input, grants, 0)
	var preview authorPreview
	if err := json.Unmarshal([]byte(raw), &preview); err != nil || preview.Review == "" || len(preview.Proposal.Files) != 1 {
		t.Fatal(raw, err)
	}
	file := preview.Proposal.Files[0]
	if file.Before != readFile(t, file.Path) || file.AfterDigest != digest(file.After) || file.Before == file.After {
		t.Fatal(file)
	}
	receipt := callEdit(t, 0, raw, kind, "edit", workflowID, "--from", "-", "--review", preview.Review, "--json")
	assertFile(t, file.Path, file.After)
	code := 1
	if complete {
		code = 0
	}
	result := reconcileDraftEdit(t, kind, raw, preview.Review, receipt, code)
	if !result.allEffectsMatch() || result.CheckOK != complete || result.OK != complete {
		t.Fatal(result)
	}
	return preview, raw, receipt
}

func reconcileDraftEdit(t *testing.T, kind, raw, review, receipt string, code int) authorReconciliation {
	t.Helper()
	before := projectTree(t)
	out := callEdit(t, code, raw, kind, "reconcile", workflowID, "--from", "-", "--review", review, "--writer-status", "0", "--receipt", receipt, "--json")
	var result authorReconciliation
	if err := json.Unmarshal([]byte(out), &result); err != nil || !maps.Equal(before, projectTree(t)) {
		t.Fatal(err, out)
	}
	return result
}

func readDraftFocus(t *testing.T, kind string, args ...string) draftFocus {
	t.Helper()
	text := cliResult(t, 0, append([]string{kind, "show", workflowID, "--json"}, args...)...)
	var f draftFocus
	if err := json.Unmarshal([]byte(text), &f); err != nil || f.ID != workflowID || f.Path != workflowDir+kind+".md" || f.Digest != digest(readFile(t, f.Path)) {
		t.Fatal(text, err)
	}
	return f
}
