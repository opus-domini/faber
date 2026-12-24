package cli

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestAuthorBoundary(t *testing.T) {
	t.Run("only a typed receipt proves delivery", testReceiptIdentity)
	t.Run("new catalog dependency", testCatalogMembership)
	t.Run("earlier catalog after sidebar redirect", testCatalogRedirect)
	t.Run("recognize only reviewed ADR targets", testRecoveryDestinations)
	t.Run("changed output permissions", testAuthorRecoveredMode)
}

func testCatalogRedirect(t *testing.T) {
	portalProject(t)
	row := decisionValues(t, "0001").Row
	input := `[{"op":"set-field","field":"title","old":"A clock","new":"A second clock"},{"op":"catalog","old":"` + row + `"}]`
	p := portalPreview(t, "adr", "0001", input, portalScope("docs", testADR, testFieldGrant+","+testCatalogGrant))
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
	guideProject(t)
	if err := os.Chmod(testSidebar, 0o640); err != nil {
		t.Fatal(err)
	}
	p := previewGuide(t)
	receipt := callEdit(t, 0, p.raw, publishArgs(p.Review)...)
	confirm := func(exit int) authorReconciliation {
		return p.outcome(t, exit, "--writer-status", "0", "--receipt", receipt)
	}
	confirm(0)
	for _, mode := range []os.FileMode{0o400, 0o644, 0o600} {
		if err := os.Chmod(testSidebar, mode); err != nil {
			t.Fatal(err)
		}
		r := confirm(1)
		if r.Files[0].Digest != p.Proposal.Files[0].AfterDigest || r.Files[0].PermissionsMatch || r.Files[0].MatchesReviewed || r.Effects[0].Status != authorMatches || !r.CheckOK || r.Receipt != authorMatches {
			t.Fatal("confused observed content with preserved permissions", r)
		}
	}
	if err := os.Chmod(testSidebar, 0o640); err != nil {
		t.Fatal(err)
	}
	if r := confirm(0); !r.Files[0].PermissionsMatch {
		t.Fatal("could not confirm the reviewed mode after restoration", r)
	}
}

func testReceiptIdentity(t *testing.T) {
	guideProject(t)
	p := previewGuide(t)
	raw := callEdit(t, 0, p.raw, publishArgs(p.Review)...)
	var receipt map[string]any
	if err := json.Unmarshal([]byte(raw), &receipt); err != nil || receipt["type"] != "receipt" || receipt["review"] != p.Review {
		t.Fatal(raw, err)
	}
	confirmed := p.outcome(t, 0, "--writer-status", "0", "--receipt", raw)
	if confirmed.Receipt != authorMatches {
		t.Fatal(confirmed)
	}
	delete(receipt, "type")
	incomplete, err := json.Marshal(receipt)
	if err != nil {
		t.Fatal(err)
	}
	unconfirmed := p.outcome(t, 1, "--writer-status", "0", "--receipt", string(incomplete))
	if unconfirmed.Receipt != "mismatch" || !unconfirmed.Files[0].MatchesReviewed {
		t.Fatal(unconfirmed)
	}
}

func testCatalogMembership(t *testing.T) {
	portalProject(t)
	const request = `[{"op":"set-field","field":"context","old":"","new":"We need a local clock."},{"op":"set-field","field":"decision","old":"","new":"Use UTC."},{"op":"set-field","field":"alternatives","old":"","new":"Keep local time."}]`
	const grant = `{"op":"set-field","target":"context"},{"op":"set-field","target":"decision"},{"op":"set-field","target":"alternatives"}`
	p := portalPreview(t, "adr", "0001", request, portalScope("docs", testADR, grant))
	receipt := p.apply(t)
	p.reconcile(t, 0, "0", receipt)
	const extra = "docs/internals/adr/0002-second-clock.md"
	putFile(t, extra, strings.ReplaceAll(readFile(t, testADR), "0001", "0002"))
	result := p.reconcile(t, 1, "0", receipt)
	if !slices.Equal(result.Changed, []string{extra}) || !result.Files[0].MatchesReviewed || result.Receipt != authorMatches {
		t.Fatal(result)
	}
}
