package cli

import (
	"encoding/json"
	"maps"
	"os"
	"strings"
	"testing"
)

const (
	testMockup     = ".work/tmp/previews/dates/view.html"
	mockupInput    = `[{"op":"create","source":"` + scopeFile + `"}]`
	mockupGrant    = `{"op":"create","target":"mockup","links":[{"relation":"Source","id":"` + scopeFile + `"}]}`
	challengeInput = `[{"op":"handoff","summary":"Keep one local clock.\r\nCheck changes around midnight."}]`
)

func TestAuthorBoundaries(t *testing.T) {
	t.Run("prepare and verify disposable copy", testDisposableShell)
	t.Run("reconcile the preview source independently", testPreviewSourceRecovery)
	t.Run("protected paths and symlinks", testUnsafePreview)
	t.Run("read only challenge and authority", testChallengeHandoff)
	t.Run("reject lossy field reads", testUnreadableFields)
	t.Run("existing plan field", testPlanHandoff)
}

func testUnreadableFields(t *testing.T) {
	portalProject(t)
	for _, tc := range []struct{ path, field, text string }{
		{testADR, "consequences", "Team notes stay here."},
		{testCatalog, "consequences", "Team footer."},
		{scopeFile, "scope", "## 1. Scope"},
	} {
		body := readFile(t, tc.path)
		for _, bad := range []string{"\xff", "\x00"} {
			putFile(t, tc.path, strings.Replace(body, tc.text, tc.text+"\n\nBroken "+bad+" text.", 1))
			before := projectTree(t)
			target := tc.path
			if tc.path == testADR || tc.path == testCatalog {
				cliResult(t, 1, "adr", "show", "0001", "--index", "--json")
				target = testADR
			}
			callEdit(t, 1, challengeInput, "challenge", "handoff", target, "--field", tc.field, "--input", "-", "--json")
			if !maps.Equal(before, projectTree(t)) {
				t.Fatal("failed inspection changed the project", tc.path)
			}
		}
		putFile(t, tc.path, body)
	}
}

func testPreviewSourceRecovery(t *testing.T) {
	portalProject(t)
	p := portalPreview(t, "preview", "prepare", testMockup, mockupInput, portalScope("preview", testMockup, mockupGrant))
	receipt := p.apply(t)
	body := readFile(t, testMockup)
	if err := os.Chmod(testMockup, 0o600); err != nil {
		t.Fatal(err)
	}
	if r := p.reconcile(t, 1, "0", receipt); r.Files[0].PermissionsMatch || r.Files[0].MatchesReviewed || r.Effects[0].Status != authorMatches {
		t.Fatal("restoring the content does not restore the reviewed permissions", r)
	}
	if err := os.Chmod(testMockup, 0o644); err != nil {
		t.Fatal(err)
	}
	if r := p.reconcile(t, 0, "0", receipt); !r.Files[0].PermissionsMatch {
		t.Fatal("could not confirm creation permissions", r)
	}
	putFile(t, testMockup, body+"\n")
	r := p.reconcile(t, 1, "0", receipt)
	if r.Effects[0].Status != "mismatch" || r.Effects[0].Links[0].Status != "matches" || r.Files[0].MatchesReviewed {
		t.Fatal("an unrelated edit hid the surviving source link", r)
	}
	putFile(t, testMockup, strings.Replace(body, scopeFile, workflowDir+"plan.md", 1))
	r = p.reconcile(t, 1, "0", receipt)
	if r.Effects[0].Status != "mismatch" || r.Effects[0].Links[0].Status != "mismatch" {
		t.Fatal("a different source was reported as the reviewed link", r)
	}
	for _, duplicate := range []string{scopeFile + " `" + scopeFile + "`", scopeFile + " " + workflowDir + "<strong>requirements.md</strong>"} {
		putFile(t, testMockup, strings.Replace(body, scopeFile, duplicate, 1))
		cliResult(t, 1, "preview", "check", testMockup, "--json")
		r = p.reconcile(t, 1, "0", receipt)
		if r.CheckOK || r.Effects[0].Links[0].Status != authorUnknown {
			t.Fatal("two visible paths certified a single source", r)
		}
	}
	for _, notice := range []string{
		"<span popover>Non-Authoritative Preview</span>",
		"<details><summary>Title</summary><summary>Non-Authoritative Preview</summary></details>",
	} {
		putFile(t, testMockup, strings.Replace(body, "Non-Authoritative Preview", notice, 1))
		cliResult(t, 1, "preview", "check", testMockup, "--json")
		r = p.reconcile(t, 1, "0", receipt)
		if r.CheckOK || r.Effects[0].Status != "mismatch" || r.Effects[0].Links[0].Status != "unknown" {
			t.Fatal("a hidden preview notice certified the source", r)
		}
	}
	putFile(t, testMockup, body)
	// The shell still names a valid source, but that source has changed.
	putFile(t, scopeFile, strings.Replace(completeDraft, "Show the deadline.", "Show the cutoff.", 1))
	r = p.reconcile(t, 1, "0", receipt)
	if !r.CheckOK || r.Receipt != authorMatches || !r.Files[0].MatchesReviewed ||
		r.Effects[0].Links[0].Status != authorMatches || len(r.Changed) != 1 || r.Changed[0] != scopeFile {
		t.Fatal("customization must stop even when the shell and link still match", r)
	}
	putFile(t, scopeFile, "<!-- faber:requirements v5 -->\n")
	r = p.reconcile(t, 1, "0", receipt)
	if r.CheckOK || r.Effects[0].Status != "matches" || r.Effects[0].Links[0].Status != "matches" {
		t.Fatal("an unsupported record changed the link or passed the source check", r)
	}
	if err := os.Remove(scopeFile); err != nil {
		t.Fatal(err)
	}
	r = p.reconcile(t, 1, "0", receipt)
	check, ok := r.Check.(map[string]any)
	if !ok || check["source_state"] != "absent" || check["matches_checked_shell"] != true ||
		r.Unavailable != "" || r.CheckOK || r.Receipt != "matches" || len(r.Files) != 1 || !r.Files[0].MatchesReviewed ||
		r.Effects[0].Status != "matches" || r.Effects[0].Links[0].Status != "missing" {
		t.Fatal("a missing source hid the surviving shell", r)
	}
	const next = ".work/tmp/previews/dates/next.html"
	before := projectTree(t)
	callEdit(t, 64, mockupInput, "preview", "prepare", next, "--input", "-", "--scope", portalScope("preview", next, mockupGrant), "--dry-run", "--json")
	if !maps.Equal(before, projectTree(t)) {
		t.Fatal("preparing a preview of a missing source changed the project")
	}
}

func testDisposableShell(t *testing.T) {
	portalProject(t)
	before := projectTree(t)
	scope := portalScope("preview", testMockup, mockupGrant)
	p := portalPreview(t, "preview", "prepare", testMockup, mockupInput, scope)
	if len(p.Proposal.Files) != 1 || !p.Proposal.Files[0].Create {
		t.Fatal(p.Proposal.Files)
	}
	receipt := p.apply(t)
	r := p.reconcile(t, 0, "0", receipt)
	if r.Effects[0].Links[0].Status != "matches" {
		t.Fatal(r)
	}
	shell := readFile(t, testMockup)
	for _, text := range []string{`data-faber-preview="non-authoritative"`, "Non-Authoritative Preview", "<code>" + scopeFile + "</code>"} {
		if !strings.Contains(shell, text) {
			t.Fatal("missing notice or source", text)
		}
	}
	if strings.Contains(shell, "{YYYY-MM}") || strings.Contains(shell, "Protect the customer.") {
		t.Fatal("placeholder or private source text in generated HTML")
	}
	cliResult(t, 0, "preview", "check", testMockup, "--json")
	callEdit(t, 1, p.raw, "preview", "prepare", testMockup, "--from", "-", "--review", p.Review, "--json")
	callEdit(t, 64, mockupInput, "preview", "prepare", testMockup, "--input", "-", "--scope", scope, "--dry-run", "--json")
	assertFile(t, testMockup, shell)
	for _, changed := range []string{
		strings.Replace(shell, `data-faber-preview="non-authoritative"`, "", 1),
		strings.Replace(shell, scopeFile, "specs/2026-01/05-does-not-exist/plan.md", 1),
		strings.Replace(shell, "Non-Authoritative Preview", "", 1),
		strings.Replace(shell, "Non-Authoritative Preview", "<!-- Non-Authoritative Preview -->", 1),
		strings.Replace(shell, "Non-Authoritative Preview", "<script>Non-Authoritative Preview</script>", 1),
		strings.Replace(shell, "Non-Authoritative Preview", `<span style="display: none">Non-Authoritative Preview</span>`, 1),
		strings.Replace(shell, "Non-Authoritative Preview", `<span aria-hidden="true">Non-Authoritative Preview</span>`, 1),
		strings.Replace(shell, "<code>"+scopeFile, "<code hidden>"+scopeFile, 1),
		strings.Replace(shell, "</body>", `<img src="https://example.invalid/remote.png"></body>`, 1),
	} {
		putFile(t, testMockup, changed)
		cliResult(t, 1, "preview", "check", testMockup, "--json")
	}
	if p.reconcile(t, 1, "0", receipt).Effects[0].Status != "mismatch" {
		t.Fatal("a modified mockup appeared to match the checked shell")
	}
	after := projectTree(t)
	for _, file := range []string{testMockup, ".work/tmp/previews/dates", ".work/tmp/previews"} {
		delete(after, file)
		delete(before, file)
	}
	if !maps.Equal(before, after) {
		t.Fatal("preview modified a protected path")
	}
}

func testUnsafePreview(t *testing.T) {
	portalProject(t)
	before := projectTree(t)
	reject := func(code int, role, name, input, grant string) {
		t.Helper()
		scope := portalScope(role, name, grant)
		callEdit(t, code, input, "preview", "prepare", name, "--input", "-", "--scope", scope, "--dry-run", "--json")
	}
	for _, name := range []string{"docs/test/view.html", "specs/demo.html", ".work/tmp/view.html", ".work/tmp/previews/test/view.md", ".work/tmp/previews/test/other/view.html"} {
		reject(1, "preview", name, mockupInput, mockupGrant)
	}
	reject(64, "preview", ".work/tmp/previews/../view.html", mockupInput, mockupGrant)
	reject(64, "docs", testMockup, mockupInput, mockupGrant)
	reject(64, "preview", testMockup, strings.Replace(mockupInput, "create", `create","html":"bad`, 1), mockupGrant)
	reject(64, "preview", testMockup, mockupInput, strings.Replace(mockupGrant, scopeFile, testADR, 1))
	reject(64, "preview", testMockup, strings.Replace(mockupInput, scopeFile, testADR, 1), mockupGrant)
	if !maps.Equal(before, projectTree(t)) {
		t.Fatal("refused preview changed a file")
	}
	p := portalPreview(t, "preview", "prepare", testMockup, mockupInput, portalScope("preview", testMockup, mockupGrant))
	if err := os.MkdirAll(".work/tmp/previews", 0750); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../../../docs", ".work/tmp/previews/dates"); err != nil {
		t.Fatal(err)
	}
	before = projectTree(t)
	reject(1, "preview", testMockup, mockupInput, mockupGrant)
	callEdit(t, 1, p.raw, "preview", "prepare", testMockup, "--from", "-", "--review", p.Review, "--json")
	cliResult(t, 1, "preview", "check", testMockup, "--json")
	if !maps.Equal(before, projectTree(t)) {
		t.Fatal("symlink escaped preview confinement")
	}
}

func testChallengeHandoff(t *testing.T) {
	portalProject(t)
	before := projectTree(t)
	handoff := func(code int, name, field, payload string) string {
		t.Helper()
		return callEdit(t, code, payload, "challenge", "handoff", name, "--field", field, "--input", "-", "--json")
	}
	raw := handoff(0, testADR, "consequences", challengeInput)
	var h challengeHandoff
	if err := json.Unmarshal([]byte(raw), &h); err != nil || h.Owner != "docs" || h.Role != "challenge" || h.Command != "adr edit 0001" || h.Current != "Team notes stay here." || h.Summary != "Keep one local clock.\r\nCheck changes around midnight." || h.Digest != digest(readFile(t, testADR)) || h.Line == 0 {
		t.Fatal(err, raw)
	}
	handoff(64, testADR, "status", challengeInput)
	handoff(64, workflowDir+"review.md", "verdict", challengeInput)
	handoff(64, testADR, "consequences", `[{"op":"handoff","summary":"x","role":"docs"}]`)
	handoff(0, testADR, "consequences", `[{"op":"handoff","summary":"<!-- note -->\n\nCheck the local clock."}]`)
	for _, invisible := range []string{"\u200b", "\u3164", "&nbsp;", "**&#8203;**", "<!-- private -->", "---", "[note]: README.md", `\u0000`, `\u001b`, `A\u202eB`, `A\rB`} {
		handoff(64, testADR, "consequences", `[{"op":"handoff","summary":"`+invisible+`"}]`)
	}
	handoff(64, testADR, "consequences", `[{"op":"handoff","summary":"x"},{"op":"create"}]`)
	handoff(1, "docs/internals/adr/0042-missing.md", "consequences", challengeInput)
	handoff(1, workflowDir+"plan.md", "summary", challengeInput)
	callEdit(t, 64, "[]", "adr", "edit", "0001", "--input", "-", "--scope", portalScope("challenge", testADR, testFieldGrant), "--dry-run", "--json")
	callEdit(t, 64, "["+addGoal+"]", "requirements", "edit", workflowID, "--input", "-", "--scope", strings.Replace(goalScope, `"role":"requirements"`, `"role":"preview"`, 1), "--dry-run", "--json")
	if !maps.Equal(before, projectTree(t)) {
		t.Fatal("handoff or attempted role escalation changed files")
	}
}

func TestVisibleChallengeDestination(t *testing.T) {
	draftProject(t, completeDraft)
	const heading = "## 1. Scope"
	const group = "### Adversarial Consensus Summary"
	for _, tc := range []struct {
		field, source string
		code          int
	}{
		{"scope", completeDraft, 0},
		{"scope", strings.Replace(completeDraft, heading, "<div hidden>\n\n"+heading+"\n\nOnly draft.\n\n</div>", 1), 1},
		{"challenge", completeDraft + "\n" + group + "\n", 0},
		{"challenge", completeDraft + "\n<div hidden>\n\n" + group + "\n\n</div>\n", 1},
		{"challenge", completeDraft + "\n<div hidden>\n\n" + group + "\n\nOnly draft.\n\n</div>\n", 1},
	} {
		putFile(t, scopeFile, tc.source)
		before := projectTree(t)
		callEdit(t, tc.code, challengeInput, "challenge", "handoff", scopeFile, "--field", tc.field, "--input", "-", "--json")
		if !maps.Equal(before, projectTree(t)) {
			t.Fatal("handoff changed the destination")
		}
	}
}

func testPlanHandoff(t *testing.T) {
	body := prepareWorkflow(t, false)
	before := projectTree(t)
	raw := callEdit(t, 0, challengeInput, "challenge", "handoff", workflowDir+"plan.md", "--field", "summary", "--input", "-", "--json")
	var handoff challengeHandoff
	if err := json.Unmarshal([]byte(raw), &handoff); err != nil || handoff.Owner != "plan" || handoff.Field != "summary" || !strings.Contains(handoff.Current, "fake clock") || handoff.Digest != digest(body) {
		t.Fatal(err, raw)
	}
	if !maps.Equal(before, projectTree(t)) {
		t.Fatal("handoff modified a record")
	}
}
