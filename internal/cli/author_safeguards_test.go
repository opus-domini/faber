package cli

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestAuthorBoundary(t *testing.T) {
	t.Run("unwritable draft directory", testUnwritableDraft)
	t.Run("alias in another record", testAuthorInputAlias)
	t.Run("no second scope, destination or evidence source", testSingleValue)
	t.Run("excluded selectors", testExcludedSelectors)
	t.Run("only a typed receipt proves delivery", testReceiptIdentity)
	t.Run("new catalog dependency", testCatalogMembership)
	t.Run("earlier catalog after sidebar redirect", testCatalogRedirect)
	t.Run("recognize only reviewed ADR targets", testRecoveryDestinations)
	t.Run("changed output permissions", testAuthorRecoveredMode)
	t.Run("terminal field names", func(t *testing.T) {
		draftProject(t, completeDraft)
		before := projectTree(t)
		var out, stderr bytes.Buffer
		args := []string{"requirements", "edit", workflowID, "--input", "-", "--scope", goalScope, "--dry-run"}
		body := `[{"op":"add","kind":"G","text":"A goal.","\u202ehidden":true}]`
		code := execute(t.Context(), strings.NewReader(body), &out, &stderr, args, defaultDeps())
		if code != 64 || !strings.Contains(stderr.String(), "[omitted]") || strings.Contains(stderr.String(), "\u202e") || !maps.Equal(before, projectTree(t)) {
			t.Fatal(code, out.String(), stderr.String())
		}
	})
}

func testAuthorInputAlias(t *testing.T) {
	draftProject(t, completeDraft)
	cliResult(t, 0, "research", "new", workflowID)
	if err := os.Link(workflowDir+"research.md", "peer"); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"--index"}, {"--item", "FR-01"}} {
		f := readDraftFocus(t, "requirements", args...)
		if f.Eligible || !strings.Contains(strings.Join(f.Reasons, " "), "hard link") {
			t.Error("unsafe dependency offered as editable", args, f.Reasons)
		}
	}
	if got := inspectDraftEdit(t, "requirements", "["+addGoal+"]", goalGrant, 1); !strings.Contains(got, "hard link") {
		t.Fatal(got)
	}
}

func testUnwritableDraft(t *testing.T) {
	for _, tc := range []struct {
		record, item, request, grants string
	}{
		{"requirements", "G-01", "[" + addGoal + "]", goalGrant},
		{"research", "REF-01", fillResearch, fillResearchGrant},
		{"plan", "M01", planSummary, summaryGrant},
	} {
		t.Run(tc.record, func(t *testing.T) {
			if tc.record == "plan" {
				planAuthorProject(t, "")
			} else {
				draftProject(t, completeDraft)
				if tc.record == "research" {
					cliResult(t, 0, "research", "new", workflowID)
				}
			}
			if err := os.Chmod(workflowDir, 0o555); err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := os.Chmod(workflowDir, 0o755); err != nil {
					t.Error(err)
				}
			}()
			for _, args := range [][]string{{"--index"}, {"--item", tc.item}} {
				f := readDraftFocus(t, tc.record, args...)
				if f.Eligible || !strings.Contains(strings.Join(f.Reasons, " "), "cannot write") {
					t.Error("read offered an edit in a read-only directory", args, f.Reasons)
				}
			}
			if got := inspectDraftEdit(t, tc.record, tc.request, tc.grants, 1); !strings.Contains(got, "cannot write") {
				t.Fatal(got)
			}
		})
	}
}

func testCatalogRedirect(t *testing.T) {
	portalProject(t)
	row := decisionValues(t, "0001").Row
	input := `[{"op":"set-field","field":"title","old":"A clock","new":"A second clock"},{"op":"catalog","old":"` + row + `"}]`
	p := portalPreview(t, "adr", "edit", "0001", input, portalScope("docs", testADR, testFieldGrant+","+testCatalogGrant))
	receipt := p.apply(t)
	for _, path := range []string{testADR, testCatalog} {
		putFile(t, strings.Replace(path, "internals/adr", "other/records", 1), readFile(t, path))
	}
	original := readFile(t, testSidebar)
	alternate := strings.Replace(original, "internals/adr/", "other/records/", 1)
	if alternate == original {
		t.Fatal("missing portal link")
	}
	putFile(t, testSidebar, alternate)
	if d := decisionValues(t, "0001"); d.Path == testADR || !d.Matches {
		t.Fatal(d)
	}
	r := p.reconcile(t, 1, "0", receipt)
	if len(r.Files) != 2 || r.Unavailable == "" || r.CheckOK || !slices.Contains(r.Changed, testSidebar) {
		t.Fatal("used the newly selected catalog to verify a different decision", r)
	}
	for i, f := range r.Files {
		if f.Absent || !f.MatchesReviewed || f.Digest != digest(readFile(t, f.Path)) || r.Effects[i].Status != authorUnknown {
			t.Fatal("lost the observed files at the original locations", r)
		}
	}
	if err := os.Remove(testADR); err != nil {
		t.Fatal(err)
	}
	r = p.reconcile(t, 1, "0", receipt)
	if len(r.Files) != 2 || !r.Files[0].Absent || r.Files[1].Absent || !r.Files[1].MatchesReviewed {
		t.Fatal("failed to distinguish missing and unselected files", r)
	}
	if err := os.Symlink("../../other/records/0001-name-time.md", testADR); err != nil {
		t.Fatal(err)
	}
	r = p.reconcile(t, 1, "0", receipt)
	if r.Unavailable == "" || len(r.Files) != 0 || r.CheckOK {
		t.Fatal("inspected a symlink at a previous location", r)
	}
}

func testRecoveryDestinations(t *testing.T) {
	portalProject(t)
	root, err := os.OpenRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	d := decisionDomain()
	for _, target := range []string{
		"docs/../.faber.json", "docs/other/../../README.md", "docs/README.md",
		"docs/private/log.txt", "docs/assets/README.md", "docs/former/0002-name-time.md",
		"docs/former/0001-bad name.md", "docs/former/0001-another.md",
	} {
		p := authorProposal{ID: "0001", Files: []authorFile{{Path: target}}}
		if target != "docs/former/0001-another.md" {
			p.Dependencies = []authorDependency{{Path: target}}
		}
		if _, err := d.recoveryPaths(root, p); err == nil {
			t.Errorf("accepted an unrelated path %s", target)
		}
	}
}

func testAuthorRecoveredMode(t *testing.T) {
	draftProject(t, completeDraft)
	if err := os.Chmod(scopeFile, 0o640); err != nil {
		t.Fatal(err)
	}
	p := previewDraft(t, completeDraft, "["+addGoal+"]", goalGrant)
	receipt := callEdit(t, 0, p.Raw, publishArgs(p.Review)...)
	confirm := func(exit int) authorReconciliation {
		return readAuthorOutcome(t, p, exit, "--writer-status", "0", "--receipt", receipt)
	}
	confirm(0)
	for _, mode := range []os.FileMode{0o400, 0o644, 0o600} {
		if err := os.Chmod(scopeFile, mode); err != nil {
			t.Fatal(err)
		}
		r := confirm(1)
		if r.Files[0].Digest != p.After || r.Files[0].PermissionsMatch || r.Files[0].MatchesReviewed || r.Effects[0].Status != authorMatches || !r.CheckOK || r.Receipt != authorMatches {
			t.Fatal("confused observed content with preserved permissions", r)
		}
	}
	if err := os.Chmod(scopeFile, 0o640); err != nil {
		t.Fatal(err)
	}
	if r := confirm(0); !r.Files[0].PermissionsMatch {
		t.Fatal("could not confirm the reviewed mode after restoration", r)
	}
}

func testSingleValue(t *testing.T) {
	draftProject(t, completeDraft)
	p := previewDraft(t, completeDraft, "["+addGoal+"]", goalGrant)
	before := projectTree(t)
	preview := previewArgs(goalGrant, "--dry-run")
	publish := publishArgs(p.Review)
	recoverArgs := []string{"requirements", "reconcile", workflowID, "--from", "-", "--review", p.Review, "--json"}
	const secret = "sensitive prior evidence"
	for _, args := range [][]string{
		append(slices.Clone(preview), "--scope="+secret),
		append(slices.Clone(preview), "--input=-"),
		append(slices.Clone(preview), "--dry-run=false"),
		append(slices.Clone(publish), "--review", secret),
		append(slices.Clone(publish), "--from=-"),
		append(slices.Clone(publish), "-C", secret, "--dir=."),
		append(slices.Clone(recoverArgs), "--writer-status=unknown", "--writer-status", "0"),
		append(slices.Clone(recoverArgs), "--receipt", secret, "--receipt", "{}"),
		{"spec", "new", "duplicate-dry-run", "--dry-run", "--dry-run=false", "--json"},
		{"execution", "record", workflowID, "--expect", secret, "--expect", p.Review, "--json"},
		{"execution", "record", workflowID, "--phase", "local", "--phase", "ci", "--json"},
		{"execution", "record", workflowID, "--evidence", secret, "--evidence", "Other evidence", "--json"},
	} {
		raw := callEdit(t, 64, p.Raw, args...)
		if strings.Contains(raw, secret) || !strings.Contains(raw, "only once") || !maps.Equal(before, projectTree(t)) {
			t.Fatal(args, raw)
		}
	}
}

func testExcludedSelectors(t *testing.T) {
	for _, key := range []string{"before", "after", "round", "parent", "item"} {
		e := authorEffect{Target: "summary", Path: scopeFile, Op: "set-field", Selector: map[string]string{key: "EVAL-001"}}
		scope := authorScope{Destination: scopeFile, Required: []authorPermission{{Op: e.Op, Target: e.Target, Selector: e.Selector}}, Exclude: []string{"EVAL-001"}}
		if scope.authorize([]authorFile{{Path: scopeFile}}, []authorEffect{e}) == nil {
			t.Errorf("allowed excluded %s", key)
		}
	}
	body := strings.Replace(completeDraft, "- No impacts: Compare the clock.", "- IMP-01: One.\n- IMP-02: Two.", 1)
	draftProject(t, body)
	before := projectTree(t)
	input := `[{"op":"move","id":"IMP-01","after":"IMP-02"}]`
	grant := `{"op":"move","target":"IMP-01","selector":{"after":"IMP-02"}}`
	proposal := previewDraft(t, body, input, grant)
	if !strings.Contains(proposal.Proposal.Files[0].After, "- IMP-02: Two.\n- IMP-01: One.") {
		t.Fatal(proposal.Proposal.Files[0].After)
	}
	scope := strings.Replace(strings.Replace(goalScope, goalGrant, grant, 1), "create", "IMP-02", 1)
	raw := authorSubmit(t, input, scope, 64, "--save", archiveFile)
	if !strings.Contains(raw, "excluded") || !maps.Equal(before, projectTree(t)) {
		t.Fatal(raw)
	}
}

func testReceiptIdentity(t *testing.T) {
	draftProject(t, completeDraft)
	p := previewDraft(t, completeDraft, "["+addGoal+"]", goalGrant)
	raw := callEdit(t, 0, p.Raw, publishArgs(p.Review)...)
	var receipt map[string]any
	if err := json.Unmarshal([]byte(raw), &receipt); err != nil || receipt["type"] != "receipt" || receipt["review"] != p.Review {
		t.Fatal(raw, err)
	}
	confirmed := readAuthorOutcome(t, p, 0, "--writer-status", "0", "--receipt", raw)
	if confirmed.Receipt != authorMatches {
		t.Fatal(confirmed)
	}
	delete(receipt, "type")
	incomplete, err := json.Marshal(receipt)
	if err != nil {
		t.Fatal(err)
	}
	unconfirmed := readAuthorOutcome(t, p, 1, "--writer-status", "0", "--receipt", string(incomplete))
	if unconfirmed.Receipt != "mismatch" || !unconfirmed.Files[0].MatchesReviewed {
		t.Fatal(unconfirmed)
	}
}

func testCatalogMembership(t *testing.T) {
	portalProject(t)
	const request = `[{"op":"set-field","field":"context","old":"","new":"We need a local clock."},{"op":"set-field","field":"decision","old":"","new":"Use UTC."},{"op":"set-field","field":"alternatives","old":"","new":"Keep local time."}]`
	const grant = `{"op":"set-field","target":"context"},{"op":"set-field","target":"decision"},{"op":"set-field","target":"alternatives"}`
	p := portalPreview(t, "adr", "edit", "0001", request, portalScope("docs", testADR, grant))
	receipt := p.apply(t)
	p.reconcile(t, 0, "0", receipt)
	const extra = "docs/internals/adr/0002-second-clock.md"
	putFile(t, extra, strings.ReplaceAll(readFile(t, testADR), "0001", "0002"))
	result := p.reconcile(t, 1, "0", receipt)
	if !slices.Equal(result.Changed, []string{extra}) || !result.Files[0].MatchesReviewed || result.Receipt != authorMatches {
		t.Fatal(result)
	}
}
