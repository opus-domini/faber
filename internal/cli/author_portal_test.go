package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/opus-domini/faber/internal/portal"
)

const (
	testADR          = "docs/internals/adr/0001-name-time.md"
	testCatalog      = "docs/internals/adr/README.md"
	testSidebar      = "docs/_sidebar.md"
	testCatalogGrant = `{"op":"catalog","target":"0001","path":"` + testCatalog + `"}`
	testFieldGrant   = `{"op":"set-field","target":"title"}`
)

func portalProject(t *testing.T) {
	t.Helper()
	draftProject(t, completeDraft)
	cliResult(t, 0, "docs", "init")
	cliResult(t, 0, "adr", "new", "name-time", "--title", "A clock")
	putFile(t, testCatalog, readFile(t, testCatalog)+"\nTeam footer. [Another link](0001-name-time.md)\n")
	putFile(t, testADR, readFile(t, testADR)+"\nTeam notes stay here.\n\n### Another section\n\n[Team link](README.md)\n")
}

func decisionValues(t *testing.T, id string) portal.DecisionIndex {
	t.Helper()
	raw := cliResult(t, 0, "adr", "show", id, "--index", "--json")
	var d portal.DecisionIndex
	if err := json.Unmarshal([]byte(raw), &d); err != nil || d.ID != id {
		t.Fatal(err, raw)
	}
	return d
}

func portalScope(role, path, grants string) string {
	return `{"origin":"team request","role":"` + role + `","destination":"` + path + `","required":[` + grants + `],"exclude":[]}`
}

type portalProposal struct {
	authorPreview
	raw, kind, verb, id string
}

func portalPreview(t *testing.T, kind, verb, id, input, scope string) portalProposal {
	t.Helper()
	before := projectTree(t)
	raw := callEdit(t, 0, input, kind, verb, id, "--input", "-", "--scope", scope, "--dry-run", "--json")
	p := portalProposal{raw: raw, kind: kind, verb: verb, id: id}
	if err := json.Unmarshal([]byte(raw), &p.authorPreview); err != nil || p.Review == "" || p.Proposal.ID != id || !maps.Equal(before, projectTree(t)) {
		t.Fatal(err, raw)
	}
	return p
}

func (p portalProposal) apply(t *testing.T) string {
	t.Helper()
	raw := callEdit(t, 0, p.raw, p.kind, p.verb, p.id, "--from", "-", "--review", p.Review, "--json")
	var r authorReceipt
	if err := json.Unmarshal([]byte(raw), &r); err != nil || !r.OK || r.Review != p.Review || len(r.Files) != len(p.Proposal.Files) {
		t.Fatal(err, raw)
	}
	for i, file := range p.Proposal.Files {
		if r.Files[i].Path != file.Path || r.Files[i].Status != "saved" {
			t.Fatal(raw)
		}
		assertFile(t, file.Path, file.After)
	}
	return raw
}

func (p portalProposal) reconcile(t *testing.T, code int, status, receipt string) authorReconciliation {
	t.Helper()
	before := projectTree(t)
	raw := callEdit(t, code, p.raw, p.kind, "reconcile", p.id, "--from", "-", "--review", p.Review, "--writer-status", status, "--receipt", receipt, "--json")
	var r authorReconciliation
	if err := json.Unmarshal([]byte(raw), &r); err != nil || r.OK != (code == 0) || !maps.Equal(before, projectTree(t)) {
		t.Fatal(err, raw)
	}
	return r
}

func TestAuthorPortal(t *testing.T) {
	t.Run("catalog changes after the decision is published", testCatalogInterrupted)
	t.Run("recover a created but unlisted document", testUnlistedDecision)
	t.Run("exclude generated catalog metadata", testCatalogMetadataScope)
	t.Run("the reviewed catalog entry survives independently of the document", testCatalogEntryRecovery)
	t.Run("exact relationships", testDecisionRelations)
	t.Run("grouped catalog relationships", testDecisionGroups)
	t.Run("complete a decision before recording its status", testDecisionCompletion)
	t.Run("visible narrative and decision source", testDecisionVisibleContent)
	t.Run("named navigation", testNavigationChange)
	t.Run("real navigation links and independent recovery", testNavigationLinks)
	t.Run("navigation groups and prose", testNavigationGroups)
	t.Run("navigation resources", testNavigationResources)
	t.Run("protect metadata and preflight every path", testDecisionGuard)
	t.Run("catalog group before the first publication", testCatalogGroup)
}

func testCatalogGroup(t *testing.T) {
	groups, err := os.Getgroups()
	if err != nil {
		t.Fatal(err)
	}
	other := -1
	for _, group := range groups {
		if group != os.Getegid() {
			other = group
			break
		}
	}
	if os.Geteuid() == 0 {
		other = 65534
	}
	if other < 0 {
		t.Skip("requires a supplementary group or permission to chown")
	}
	for name, mode := range map[string]os.FileMode{"ordinary": 0o755, "setgid": os.ModeSetgid | 0o755} {
		t.Run(name, func(t *testing.T) {
			portalProject(t)
			dir := filepath.Dir(testCatalog)
			if err := os.Chown(dir, -1, other); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(dir, mode); err != nil {
				t.Fatal(err)
			}
			// Create a sibling during setup to observe the actual group assigned
			// by this filesystem, independently of the preflight implementation.
			sibling := filepath.Join(dir, "sibling")
			putFile(t, sibling, "group")
			info, err := os.Stat(sibling)
			if err != nil {
				t.Fatal(err)
			}
			group := int(info.Sys().(*syscall.Stat_t).Gid)
			wrong := other
			if group == other {
				wrong = os.Getegid()
			}
			if err := os.Chown(testADR, -1, group); err != nil {
				t.Fatal(err)
			}
			if err := os.Chown(testCatalog, -1, wrong); err != nil {
				t.Fatal(err)
			}
			d := decisionValues(t, "0001")
			scope := portalScope("docs", testADR, testFieldGrant+","+testCatalogGrant)
			input := `[{"op":"set-field","field":"title","old":"A clock","new":"New title"},{"op":"catalog","old":"` + d.Row + `"}]`
			before := projectTree(t)
			for _, output := range []string{
				callEdit(t, 1, input, "adr", "edit", "0001", "--input", "-", "--scope", scope, "--dry-run", "--json"),
				callEdit(t, 1, input, "adr", "edit", "0001", "--input", "-", "--scope", scope, "--save", archiveFile, "--json"),
				cliResult(t, 1, "adr", "new", "next-clock", "--dry-run", "--json"),
				cliResult(t, 1, "adr", "new", "next-clock", "--json"),
			} {
				if !strings.Contains(output, "cannot preserve group of "+testCatalog) {
					t.Fatal(output)
				}
			}
			if !maps.Equal(before, projectTree(t)) {
				t.Fatal("publication started before the catalog group was checked")
			}
			if err := os.Chown(testCatalog, -1, group); err != nil {
				t.Fatal(err)
			}
			p := portalPreview(t, "adr", "edit", "0001", input, scope)
			p.apply(t)
			cliResult(t, 0, "adr", "new", "next-clock", "--json")
			for _, path := range []string{testADR, testCatalog} {
				if got, err := os.Stat(path); err != nil || int(got.Sys().(*syscall.Stat_t).Gid) != group {
					t.Fatal("group not preserved", path, got, err)
				}
			}
		})
	}
}

func testCatalogMetadataScope(t *testing.T) {
	portalProject(t)
	d := decisionValues(t, "0001")
	catalog := readFile(t, testCatalog)
	date := "2020-10-10"
	if date == d.Date {
		date = "2020-10-11"
	}
	scope := portalScope("docs", testADR, testFieldGrant+","+testCatalogGrant)
	for field, row := range map[string]string{
		"date":   strings.Replace(d.Row, d.Date, date, 1),
		"status": strings.Replace(d.Row, "Proposed", "Rejected", 1),
	} {
		putFile(t, testCatalog, strings.Replace(catalog, d.Row, row, 1))
		before := projectTree(t)
		input := `[{"op":"set-field","field":"title","old":"A clock","new":"A second clock"},{"op":"catalog","old":"` + row + `"}]`
		denied := strings.Replace(scope, `"exclude":[]`, `"exclude":["`+field+`"]`, 1)
		callEdit(t, 64, input, "adr", "edit", "0001", "--input", "-", "--scope", denied, "--dry-run", "--json")
		if !maps.Equal(before, projectTree(t)) {
			t.Fatal("an excluded catalog correction changed the project", field)
		}
	}
	putFile(t, testCatalog, catalog)
	input := `[{"op":"set-field","field":"title","old":"A clock","new":"A second clock"},{"op":"catalog","old":"` + d.Row + `"}]`
	p := portalPreview(t, "adr", "edit", "0001", input, strings.Replace(scope, `"exclude":[]`, `"exclude":["date","status"]`, 1))
	p.apply(t)
	assertFile(t, testCatalog, strings.Replace(catalog, "[A clock]", "[A second clock]", 1))
}

func testCatalogEntryRecovery(t *testing.T) {
	portalProject(t)
	d := decisionValues(t, "0001")
	catalog := readFile(t, testCatalog)
	putFile(t, testCatalog, strings.Replace(catalog, d.Row+"\n", "", 1))
	p := portalPreview(t, "adr", "edit", "0001", `[{"op":"catalog","old":""}]`, portalScope("docs", testCatalog, testCatalogGrant))
	receipt := p.apply(t)
	putFile(t, testADR, strings.Replace(readFile(t, testADR), "A clock", "A different clock", 1))
	r := p.reconcile(t, 1, "0", receipt)
	if !r.Files[0].MatchesReviewed || r.Effects[0].Status != "matches" || r.CheckOK {
		t.Fatal("an edit to the document changed the observed catalog effect", r)
	}
	putFile(t, testCatalog, strings.Replace(catalog, "[A clock]", "[A different clock]", 1))
	r = p.reconcile(t, 1, "0", receipt)
	if r.Files[0].MatchesReviewed || r.Effects[0].Status != "mismatch" || r.Receipt != "matches" {
		t.Fatal("a later catalog correction replaced the reviewed entry", r)
	}
}

func testDecisionVisibleContent(t *testing.T) {
	portalProject(t)
	d := decisionValues(t, "0001")
	before := projectTree(t)
	const grant = `{"op":"set-field","target":"context"}`
	for _, value := range []string{"\u200b", "\u3164", "&nbsp;", "**&#8203;**", "- \u200b", "A rule.\r## 2. Another heading"} {
		input, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		raw := `[{"op":"set-field","field":"context","old":"","new":` + string(input) + `}]`
		callEdit(t, 1, raw, "adr", "edit", "0001", "--input", "-", "--scope", portalScope("docs", testADR, grant), "--dry-run", "--json")
	}
	for _, title := range []string{"\u200b", "###", "A clock ###"} {
		cliResult(t, 64, "adr", "new", "blank-title", "--title", title, "--json")
	}
	cliResult(t, 0, "adr", "new", "plain-title", "--title", "Support C#", "--dry-run", "--json")
	if !maps.Equal(before, projectTree(t)) {
		t.Fatal("invisible text changed a protected path")
	}
	const input = `[{"op":"set-field","field":"status","old":"Proposed","new":"Accepted","source":"Owner"},{"op":"catalog","old":"`
	raw := input + d.Row + `"}]`
	scope := portalScope("docs", testADR, `{"op":"set-field","target":"status"},`+testCatalogGrant)
	body := readFile(t, testADR)
	for _, heading := range []string{"## 1. Context", "## 2. Decision", "## 3. Alternatives considered"} {
		body = strings.Replace(body, heading, heading+"\n\nVisible text.", 1)
	}
	for _, content := range []string{"\u200b", "<div hidden>Invisible.</div>", "<script>text</script>", "<template>text</template>", "<style>p { color: red }</style>"} {
		putFile(t, testADR, strings.Replace(body, "Visible text.", content, 1))
		cliResult(t, 1, "adr", "check", "0001", "--json")
		callEdit(t, 1, raw, "adr", "edit", "0001", "--input", "-", "--scope", scope, "--dry-run", "--json")
	}
	putFile(t, testADR, body)
	cliResult(t, 0, "adr", "check", "0001", "--json")
	catalog := readFile(t, testCatalog)
	for _, old := range []string{"A clock", "Proposed"} {
		putFile(t, testADR, strings.Replace(body, old, "\u200b", 1))
		putFile(t, testCatalog, strings.Replace(catalog, d.Row, strings.Replace(d.Row, old, "\u200b", 1), 1))
		cliResult(t, 1, "adr", "check", "0001", "--json")
	}
	putFile(t, testADR, body)
	putFile(t, testCatalog, catalog)
	for _, source := range []string{"\u200b", "\u3164", "..."} {
		callEdit(t, 1, strings.Replace(raw, "Owner", source, 1), "adr", "edit", "0001", "--input", "-", "--scope", scope, "--dry-run", "--json")
	}
	p := portalPreview(t, "adr", "edit", "0001", raw, scope)
	p.apply(t)
	if current := decisionValues(t, "0001"); current.Status != "Accepted" || !current.Matches {
		t.Fatal(current)
	}
}

func testCatalogInterrupted(t *testing.T) {
	portalProject(t)
	first := decisionValues(t, "0001")
	if !first.Matches || first.Fields["consequences"].Text != "Team notes stay here." {
		t.Fatal(first)
	}
	oldDocument := readFile(t, testADR)
	original := readFile(t, testCatalog)
	teamEdit := original + "\nAnother person added this.\n"
	grant := portalScope("docs", testADR, testFieldGrant+","+testCatalogGrant)
	row := `{"op":"catalog","old":"` + first.Row + `"}`
	input := `[{"op":"set-field","field":"title","old":"A clock","new":"A shared clock"},` + row + "]"
	p := portalPreview(t, "adr", "edit", "0001", input, grant)
	if len(p.Proposal.Files) != 2 || p.Proposal.Files[0].Path != testADR || p.Proposal.Files[1].Path != testCatalog {
		t.Fatal(p.Proposal.Files)
	}
	before := projectTree(t)
	tamper := strings.Replace(p.raw, "team request", "other request", 1)
	callEdit(t, 64, tamper, "adr", "edit", "0001", "--from", "-", "--review", p.Review, "--json")
	if !maps.Equal(before, projectTree(t)) {
		t.Fatal("substituted scope changed the project")
	}
	// Leave the real transport and domain intact. Inject an outside writer
	// when the post-stage guard first sees the new ADR on disk.
	d := decisionDomain()
	paths := d.Paths
	d.Paths = func(root *os.Root, id string, b []byte) ([]string, error) {
		if readFile(t, testADR) != oldDocument {
			putFile(t, testCatalog, teamEdit)
		}
		return paths(root, id, b)
	}
	cmd := newAuthorEditCmd(d)
	cmd.PersistentFlags().String("dir", ".", "")
	cmd.PersistentFlags().Bool("json", true, "")
	var reply bytes.Buffer
	cmd.SetIn(strings.NewReader(p.raw))
	cmd.SetOut(&reply)
	cmd.SetErr(io.Discard)
	cmd.SetArgs([]string{"0001", "--from", "-", "--review", p.Review})
	cmd.SilenceUsage = true
	if err := cmd.ExecuteContext(t.Context()); ExitCode(err) != 1 {
		t.Fatal(err, reply.String())
	}
	var receipt authorReceipt
	if err := json.Unmarshal(reply.Bytes(), &receipt); err != nil || receipt.OK || len(receipt.Files) != 2 || receipt.Files[0].Status != "saved" || receipt.Files[1].Status != "stale" {
		t.Fatal(err, reply.String())
	}
	r := p.reconcile(t, 1, "1", reply.String())
	requireEvidence(t, r, "Partial receipt", "unconfirmed", "Preserve", "decision")
	if r.Receipt != "partial" || !r.Files[0].MatchesReviewed || r.Files[1].MatchesBase || r.Files[1].MatchesReviewed || r.Effects[0].Status != "matches" || r.Effects[1].Status != "mismatch" || r.CheckOK {
		t.Fatal(r)
	}
	assertFile(t, testCatalog, teamEdit)
	second := decisionValues(t, "0001")
	if second.Matches || second.Title != "A shared clock" || second.Row != first.Row {
		t.Fatal(second)
	}
	repair := portalPreview(t, "adr", "edit", "0001", "["+row+"]", portalScope("docs", testCatalog, testCatalogGrant))
	if len(repair.Proposal.Files) != 1 || repair.Proposal.Files[0].Path != testCatalog {
		t.Fatal("repair would rewrite the ADR")
	}
	repair.apply(t)
	assertFile(t, testCatalog, strings.Replace(teamEdit, "[A clock]", "[A shared clock]", 1))
	assertFile(t, testADR, strings.Replace(oldDocument, "A clock", "A shared clock", 1))
	if !decisionValues(t, "0001").Matches {
		t.Fatal("repaired row still differs")
	}
	after := projectTree(t)
	for _, path := range []string{testADR, testCatalog} {
		delete(before, path)
		delete(after, path)
	}
	if !maps.Equal(before, after) {
		t.Fatal("interruption or repair modified unrelated paths")
	}
}

func testUnlistedDecision(t *testing.T) {
	portalProject(t)
	before := decisionValues(t, "0001")
	raw := readFile(t, testCatalog)
	putFile(t, testCatalog, strings.Replace(raw, before.Row+"\n", "", 1))
	created := readFile(t, testADR)
	if err := cliError(t, "adr", "new", "another-decision"); !strings.Contains(err, "adr show 0001 --index") || !strings.Contains(err, "adr edit 0001") {
		t.Fatal(err)
	}
	missing := decisionValues(t, "0001")
	if missing.Listed || missing.Row != "" || missing.Path != before.Path {
		t.Fatal(missing)
	}
	p := portalPreview(t, "adr", "edit", "0001", `[{"op":"catalog","old":""}]`, portalScope("docs", testCatalog, testCatalogGrant))
	p.apply(t)
	assertFile(t, testCatalog, raw)
	assertFile(t, testADR, created)
	if next := cliResult(t, 0, "adr", "new", "another-decision", "--dry-run"); !strings.Contains(next, "0002") {
		t.Fatal(next)
	}
}

func testDecisionRelations(t *testing.T) {
	portalProject(t)
	cliResult(t, 0, "adr", "new", "use-time")
	const grant = `{"op":"link","target":"0002","links":[{"relation":"Extends","id":"0001"}]}`
	const input = `[{"op":"link","relation":"Extends","id":"0001"}]`
	scope := portalScope("docs", testCatalog, grant)
	catalog := readFile(t, testCatalog)
	callEdit(t, 64, input, "adr", "edit", "0002", "--input", "-", "--scope", strings.Replace(scope, "Extends", "Amends", 1), "--dry-run", "--json")
	for _, bad := range []string{"DEC-01", "0002", "0003", "0001](evil)"} {
		callEdit(t, 1, strings.Replace(input, "0001", bad, 1), "adr", "edit", "0002", "--input", "-", "--scope", scope, "--dry-run", "--json")
	}
	p := portalPreview(t, "adr", "edit", "0002", input, scope)
	raw := p.apply(t)
	if !strings.Contains(decisionValues(t, "0002").Row, "Extends [0001](0001-name-time.md)") {
		t.Fatal("missing directed relationship")
	}
	r := p.reconcile(t, 1, "0", raw)
	if r.Effects[0].Links[0].Status != "matches" || r.CheckOK {
		t.Fatal("the requested link is present but the owning draft is incomplete", r)
	}
	unlink := portalPreview(t, "adr", "edit", "0002", strings.Replace(input, "link", "unlink", 1), strings.Replace(scope, "link", "unlink", 1))
	unlink.apply(t)
	assertFile(t, testCatalog, catalog)
	if p.reconcile(t, 1, "0", raw).Effects[0].Links[0].Status != "missing" {
		t.Fatal("removed link appeared present")
	}
}

func groupRequest(t *testing.T, op string, targets ...authorLink) (string, string) {
	t.Helper()
	var changes []portal.DecisionChange
	scope := authorScope{Origin: "team request", Role: "docs", Destination: testCatalog, Exclude: []string{}}
	for _, target := range targets {
		changes = append(changes, portal.DecisionChange{Op: op, Relation: target.Relation, ID: target.ID})
		scope.Required = append(scope.Required, authorPermission{Op: op, Target: "0006", Links: []authorLink{target}})
	}
	input, err := json.Marshal(changes)
	if err != nil {
		t.Fatal(err)
	}
	grant, err := json.Marshal(scope)
	if err != nil {
		t.Fatal(err)
	}
	return string(input), string(grant)
}

func testDecisionGroups(t *testing.T) {
	portalProject(t)
	for _, slug := range []string{"use-time", "read-clock", "set-clock", "check-clock", "check-skew"} {
		cliResult(t, 0, "adr", "new", slug)
	}
	const one = "[0001](0001-name-time.md)"
	const two = "[0002](0002-use-time.md)"
	const three = "[0003](0003-read-clock.md)"
	const four = "[0004](0004-set-clock.md)"
	const five = "[0005](0005-check-clock.md)"
	owner := decisionValues(t, "0006")
	body := readFile(t, owner.Path)
	for _, heading := range []string{"## 1. Context", "## 2. Decision", "## 3. Alternatives considered", "## 4. Consequences"} {
		body = strings.Replace(body, heading, heading+"\n\nAn observed clock drift.", 1)
	}
	putFile(t, owner.Path, body)
	catalog := strings.ReplaceAll(readFile(t, testCatalog), "\n", "\r\n")
	withCell := func(cell string) string {
		return strings.Replace(catalog, owner.Row, strings.Replace(owner.Row, " | — |", " | "+cell+" |", 1), 1)
	}
	putFile(t, testCatalog, catalog)
	apply := func(want, op string, targets ...authorLink) (portalProposal, string) {
		t.Helper()
		input, grant := groupRequest(t, op, targets...)
		p := portalPreview(t, "adr", "edit", "0006", input, grant)
		receipt := p.apply(t)
		assertFile(t, testCatalog, withCell(want))
		r := p.reconcile(t, 0, "0", receipt)
		if len(r.Effects) != len(targets) || !r.CheckOK {
			t.Fatal("complete decision with matching relationship effects expected", r)
		}
		for i, effect := range r.Effects {
			if effect.Status != "matches" || len(effect.Links) != 1 || effect.Links[0].Status != "matches" ||
				effect.Links[0].Relation != targets[i].Relation || effect.Links[0].ID != targets[i].ID {
				t.Fatal("wrong relationship evidence", effect)
			}
		}
		return p, receipt
	}
	a, b := authorLink{"Amends", "0001"}, authorLink{"Extends", "0002"}
	c, d, e := authorLink{"Extends", "0003"}, authorLink{"Extends", "0004"}, authorLink{"Supersedes", "0005"}
	apply("Amends "+one+", extends "+two, "link", a, b)
	apply("Amends "+one+", extends "+two+" and "+three, "link", c)
	for _, op := range []string{"link", "unlink"} {
		input, grant := groupRequest(t, op, authorLink{"Amends", "0003"})
		callEdit(t, 1, input, "adr", "edit", "0006", "--input", "-", "--scope", grant, "--dry-run", "--json")
	}
	assertFile(t, testCatalog, withCell("Amends "+one+", extends "+two+" and "+three))
	apply("Amends "+one+", extends "+two+", "+three+" and "+four+", supersedes "+five, "link", e, d)
	removed, receipt := apply("Amends "+one+", extends "+two+" and "+four+", supersedes "+five, "unlink", c)
	apply("Extends "+two+" and "+four, "unlink", a, e)
	apply("Extends "+four, "unlink", b)
	apply("—", "unlink", d)

	for _, ambiguous := range []string{
		"Amends " + one + " and " + one,
		"Amends " + one + ", extends " + one,
		"Extends " + two + "; Extends " + four,
		"Extends " + two + ", extends " + four,
		"Extends [0002](0001-name-time.md)",
		"Extends " + two + " and [0004](0004-wrong.md)",
		"Extends " + two + " and [team note](0003-read-clock.md)",
		"See also " + one,
	} {
		putFile(t, testCatalog, withCell(ambiguous))
		before := projectTree(t)
		for _, op := range []string{"link", "unlink"} {
			input, grant := groupRequest(t, op, b)
			callEdit(t, 1, input, "adr", "edit", "0006", "--input", "-", "--scope", grant, "--dry-run", "--json")
		}
		r := removed.reconcile(t, 1, "0", receipt)
		if r.Effects[0].Status != "unknown" || r.Effects[0].Links[0].Status != "unknown" || !maps.Equal(before, projectTree(t)) {
			t.Fatal("unsupported cell was treated as evidence for a removal", ambiguous, r)
		}
	}
	assertFile(t, owner.Path, body)
}

func testNavigationChange(t *testing.T) {
	portalProject(t)
	const input = `[{"op":"set-link","name":"Guide","old":"","new":"/guide.md"}]`
	const grant = `{"op":"set-link","target":"Guide","links":[{"relation":"Links","id":"/guide.md"}]}`
	scope := portalScope("docs", testSidebar, grant)
	putFile(t, "docs/guide.md", "# Guide\n")
	original := readFile(t, testSidebar) + "\n- Team\n  - [Home page](/README.md)\n"
	putFile(t, testSidebar, original)
	before := projectTree(t)
	callEdit(t, 64, input, "docs", "edit", testSidebar, "--input", "-", "--scope", strings.Replace(scope, "Guide", "Team", 1), "--dry-run", "--json")
	callEdit(t, 1, input, "docs", "edit", testCatalog, "--input", "-", "--scope", scope, "--dry-run", "--json")
	p := portalPreview(t, "docs", "edit", testSidebar, input, scope)
	receipt := p.apply(t)
	p.reconcile(t, 0, "0", receipt)
	assertFile(t, testSidebar, original+"- [Guide](/guide.md)\n")
	cliResult(t, 0, "docs", "check")
	after := projectTree(t)
	delete(before, testSidebar)
	delete(after, testSidebar)
	if !maps.Equal(before, after) {
		t.Fatal("navigation changed unrelated files")
	}
}

func testNavigationLinks(t *testing.T) {
	portalProject(t)
	putFile(t, "docs/guide.md", "# Guide\n")
	original := readFile(t, testSidebar)
	listed := original + "- [Guide](/guide.md)\n"
	const remove = `[{"op":"set-link","name":"Guide","old":"/guide.md","new":""}]`
	const unlink = `{"op":"set-link","target":"Guide","links":[{"relation":"Unlinks","id":"/guide.md"}]}`
	for _, sample := range []string{
		"<!-- [Another](/guide.md) -->",
		"<!--\n- [Another](/guide.md)\n-->",
		"- <span hidden>[Another](/guide.md)</span>",
		"- [\u200b](/guide.md)",
		"        [Another](/guide.md)",
		"~~~md\n- [Another](/guide.md)\n~~~",
	} {
		putFile(t, testSidebar, listed+"\n"+sample+"\n")
		before := projectTree(t)
		callEdit(t, 1, remove, "docs", "edit", testSidebar, "--input", "-", "--scope", portalScope("docs", testSidebar, unlink), "--dry-run", "--json")
		if !maps.Equal(before, projectTree(t)) {
			t.Fatal("an example permitted removal of the only live link", sample)
		}
	}

	putFile(t, testSidebar, listed)
	const operations = `[{"op":"set-link","name":"Guide","old":"/guide.md","new":"/_404.md"},{"op":"set-link","name":"Getting started","old":"","new":"/guide.md"}]`
	const grants = `{"op":"set-link","target":"Guide","links":[{"relation":"Unlinks","id":"/guide.md"},{"relation":"Links","id":"/_404.md"}]},` +
		`{"op":"set-link","target":"Getting started","links":[{"relation":"Links","id":"/guide.md"}]}`
	for _, other := range []string{"- [**Guide**](/README.md)", "- [Guide][example]\n\n[example]: /README.md"} {
		putFile(t, testSidebar, listed+other+"\n")
		before := projectTree(t)
		callEdit(t, 1, operations, "docs", "edit", testSidebar, "--input", "-", "--scope", portalScope("docs", testSidebar, grants), "--dry-run", "--json")
		if !maps.Equal(before, projectTree(t)) {
			t.Fatal("an ambiguous rendered label changed navigation", other)
		}
	}
	putFile(t, testSidebar, listed)
	p := portalPreview(t, "docs", "edit", testSidebar, operations, portalScope("docs", testSidebar, grants))
	receipt := p.apply(t)
	got := readFile(t, testSidebar)
	putFile(t, testSidebar, got+"- [Guide](/README.md)\n")
	r := p.reconcile(t, 1, "0", receipt)
	if r.Effects[0].Status != "unknown" || r.Effects[1].Status != "matches" || r.Effects[1].Links[0].Status != "matches" {
		t.Fatal("an ambiguous label hid another surviving link", r)
	}
	putFile(t, testSidebar, strings.TrimSuffix(got, "- [Getting started](/guide.md)\n"))
	r = p.reconcile(t, 1, "0", receipt)
	if r.Effects[0].Status != "matches" || r.Effects[1].Status != "missing" || r.Effects[1].Links[0].Status != "missing" || r.CheckOK {
		t.Fatal("a missing label was not distinguished from a changed target", r)
	}
}

func testNavigationGroups(t *testing.T) {
	portalProject(t)
	const remove = `[{"op":"set-link","name":"Guide","old":"/README.md","new":""}]`
	const unlink = `{"op":"set-link","target":"Guide","links":[{"relation":"Unlinks","id":"/README.md"}]}`
	scope := portalScope("docs", testSidebar, unlink)
	original := readFile(t, testSidebar) + "- [Previous](/README.md)\n"
	for _, item := range []string{
		"- [Guide](/README.md)\n  - [Child](/_404.md)\n",
		"- [Guide](/README.md)\n\t- [Child](/_404.md)\n",
		"- Group\n  - [Guide](/README.md)\n\n    - [Child](/_404.md)\n",
		"- [Guide](/README.md)\nTeam explanation.\n",
		"- [Guide](/README.md)\n\nSee [Guide](/_404.md).\n",
	} {
		putFile(t, testSidebar, original+item)
		before := projectTree(t)
		callEdit(t, 1, remove, "docs", "edit", testSidebar, "--input", "-", "--scope", scope, "--dry-run", "--json")
		if !maps.Equal(before, projectTree(t)) {
			t.Fatal("a parent or ambiguous removal disturbed navigation", item)
		}
	}
	const parent = "- [Guide](/README.md)\n  - [Child](/_404.md)\n"
	const replace = `[{"op":"set-link","name":"Guide","old":"/README.md","new":"/_404.md"}]`
	const relink = `{"op":"set-link","target":"Guide","links":[{"relation":"Unlinks","id":"/README.md"},{"relation":"Links","id":"/_404.md"}]}`
	putFile(t, testSidebar, original+parent)
	move := portalPreview(t, "docs", "edit", testSidebar, replace, portalScope("docs", testSidebar, relink))
	move.apply(t)
	assertFile(t, testSidebar, original+"- [Guide](/_404.md)\n  - [Child](/_404.md)\n")

	const sibling = "  - [Sibling](/README.md)\n"
	putFile(t, testSidebar, original+"  - [Guide](/README.md)\n"+sibling)
	p := portalPreview(t, "docs", "edit", testSidebar, remove, scope)
	receipt := p.apply(t)
	assertFile(t, testSidebar, original+sibling)
	p.reconcile(t, 0, "0", receipt)
	putFile(t, testSidebar, original+sibling+"\n[Guide](/README.md)\n")
	r := p.reconcile(t, 1, "0", receipt)
	if !r.CheckOK || r.Effects[0].Status != "unknown" || r.Effects[0].Links[0].Status != "unknown" {
		t.Fatal("a link restored as prose was reported as removed", r)
	}

	const add = `[{"op":"set-link","name":"Guide","old":"","new":"/README.md"}]`
	const link = `{"op":"set-link","target":"Guide","links":[{"relation":"Links","id":"/README.md"}]}`
	for _, suffix := range []string{"\n[Guide](/README.md)\n", "\n~~~md\n", "\n<!--\n"} {
		putFile(t, testSidebar, original+suffix)
		callEdit(t, 1, add, "docs", "edit", testSidebar, "--input", "-", "--scope", portalScope("docs", testSidebar, link), "--dry-run", "--json")
		assertFile(t, testSidebar, original+suffix)
	}
}

func testNavigationResources(t *testing.T) {
	portalProject(t)
	const (
		input = `[{"op":"set-link","name":"Timers","old":"","new":"/timers/"}]`
		grant = `{"op":"set-link","target":"Timers","links":[{"relation":"Links","id":"/timers/"}]}`
		photo = "docs/assets/photo.png"
	)
	putFile(t, photo, "photo")
	if err := os.Truncate(photo, authorProposalLimit+1); err != nil {
		t.Fatal(err)
	}
	putFile(t, "docs/chart.svg", "chart")
	putFile(t, "docs/assets/timer.png", "dial")
	putFile(t, "docs/assets/unlinked.png", "unrelated")
	putFile(t, testSidebar, readFile(t, testSidebar)+"- [Chart](/chart.svg)\n")
	putFile(t, testCatalog, readFile(t, testCatalog)+"\n[Photo](/assets/photo.png#zoom)\n")
	cliResult(t, 0, "docs", "check")
	putFile(t, "docs/timers/README.md", "# Timers\n\n[Dial](../assets/timer.png)\n")
	scope := portalScope("docs", testSidebar, grant)
	p := portalPreview(t, "docs", "edit", testSidebar, input, scope)
	want := map[string]bool{photo: true, "docs/chart.svg": true, "docs/assets/timer.png": true}
	for _, dep := range p.Proposal.Dependencies {
		if dep.Path == "docs/assets/unlinked.png" {
			t.Fatal("unrelated file in navigation proposal")
		}
		if want[dep.Path] {
			if dep.Absent || dep.Identity == "" || dep.Permissions == "" || dep.Digest != "" {
				t.Fatal("expected the resource's identity without reading its contents", dep)
			}
			delete(want, dep.Path)
		}
	}
	if len(want) != 0 {
		t.Fatal("missing navigation dependencies", want)
	}
	if err := os.Remove(photo); err != nil {
		t.Fatal(err)
	}
	before := projectTree(t)
	callEdit(t, 1, p.raw, "docs", "edit", testSidebar, "--from", "-", "--review", p.Review, "--json")
	if !maps.Equal(before, projectTree(t)) {
		t.Fatal("a stale resource allowed publication")
	}
	for _, alias := range []struct {
		create func(string, string) error
		target string
	}{
		{os.Symlink, "unlinked.png"},
		{os.Link, "docs/assets/unlinked.png"},
	} {
		if err := alias.create(alias.target, photo); err != nil {
			t.Fatal(err)
		}
		before = projectTree(t)
		callEdit(t, 1, input, "docs", "edit", testSidebar, "--input", "-", "--scope", scope, "--dry-run", "--json")
		if !maps.Equal(before, projectTree(t)) {
			t.Fatal("a resource alias changed navigation")
		}
		if err := os.Remove(photo); err != nil {
			t.Fatal(err)
		}
	}
	putFile(t, photo, "replacement")
	p = portalPreview(t, "docs", "edit", testSidebar, input, scope)
	receipt := p.apply(t)
	cliResult(t, 0, "docs", "check")
	p.reconcile(t, 0, "0", receipt)
	if err := os.Remove(photo); err != nil {
		t.Fatal(err)
	}
	cliResult(t, 1, "docs", "check")
	r := p.reconcile(t, 1, "0", receipt)
	if r.CheckOK || r.Effects[0].Status != "matches" || len(r.Changed) != 1 || r.Changed[0] != photo {
		t.Fatal("lost resource must fail navigation independently of the saved link", r)
	}
}

func testDecisionGuard(t *testing.T) {
	portalProject(t)
	d := decisionValues(t, "0001")
	grant := portalScope("docs", testADR, testFieldGrant+","+testCatalogGrant)
	input := `[{"op":"set-field","field":"title","old":"A clock","new":"New title"},{"op":"catalog","old":"` + d.Row + `"}]`
	before := projectTree(t)
	for _, title := range []string{"[override](x)", "A | B", "<img>", "**title**", `\\n# hidden`, "A\u202eB"} {
		callEdit(t, 1, strings.Replace(input, "New title", title, 1), "adr", "edit", "0001", "--input", "-", "--scope", grant, "--dry-run", "--json")
	}
	callEdit(t, 1, strings.Replace(input, "A clock", "Wrong", 1), "adr", "edit", "0001", "--input", "-", "--scope", grant, "--dry-run", "--json")
	callEdit(t, 64, input, "adr", "edit", "0001", "--input", "-", "--scope", portalScope("docs", testADR, testFieldGrant), "--dry-run", "--json")
	if !maps.Equal(before, projectTree(t)) {
		t.Fatal("refused metadata edit changed the repository")
	}
	if err := os.Chmod(testCatalog, 0400); err != nil {
		t.Fatal(err)
	}
	before = projectTree(t)
	callEdit(t, 1, input, "adr", "edit", "0001", "--input", "-", "--scope", grant, "--save", archiveFile, "--json")
	cliResult(t, 1, "adr", "new", "do-not-write", "--json")
	if !maps.Equal(before, projectTree(t)) {
		t.Fatal("wrote before preflighting catalog permissions")
	}
}

func testDecisionCompletion(t *testing.T) {
	portalProject(t)
	original := strings.ReplaceAll(readFile(t, testADR), "\n", "\r\n")
	putFile(t, testADR, original)
	old := decisionValues(t, "0001")
	const fields = `{"op":"set-field","field":"context","old":"","new":"Decisão necessária."},
{"op":"set-field","field":"decision","old":"","new":"Use local time."},
{"op":"set-field","field":"alternatives","old":"","new":"- UTC\n- Local time"}`
	const grant = `{"op":"set-field","target":"context"},{"op":"set-field","target":"decision"},{"op":"set-field","target":"alternatives"}`
	const status = `{"op":"set-field","field":"status","old":"Proposed","new":"Accepted","source":"Team decision 7"}`
	const statusGrant = `{"op":"set-field","target":"status"}`
	row := `{"op":"catalog","old":"` + old.Row + `"}`
	statusScope := portalScope("docs", testADR, statusGrant+","+testCatalogGrant)
	callEdit(t, 1, "["+status+","+row+"]", "adr", "edit", "0001", "--input", "-", "--scope", statusScope, "--dry-run", "--json")
	for _, bad := range []string{`## 2. Inject`, `[unreviewed](evil.md)`, `<script>x</script>`, `- **Status:** Accepted`} {
		callEdit(t, 1, "["+strings.Replace(fields, "Use local time.", bad, 1)+"]", "adr", "edit", "0001", "--input", "-", "--scope", portalScope("docs", testADR, grant), "--dry-run", "--json")
	}
	p := portalPreview(t, "adr", "edit", "0001", "["+fields+","+status+","+row+"]", portalScope("docs", testADR, grant+","+statusGrant+","+testCatalogGrant))
	receipt := p.apply(t)
	p.reconcile(t, 0, "0", receipt)
	cliResult(t, 0, "adr", "check", "0001")
	d := decisionValues(t, "0001")
	if d.Status != "Accepted" || d.Fields["alternatives"].Text != "- UTC\r\n- Local time" || d.Fields["context"].Text != "Decisão necessária." || !d.Matches {
		t.Fatal(d)
	}
	got := readFile(t, testADR)
	if strings.Contains(strings.ReplaceAll(got, "\r\n", ""), "\n") || !strings.HasSuffix(got, strings.SplitN(original, "## 4.", 2)[1]) {
		t.Fatal("changed line endings, unrelated prose or link", got)
	}
	callEdit(t, 1, `[{"op":"set-field","field":"title","old":"A clock","new":"Other"}]`, "adr", "edit", "0001", "--input", "-", "--scope", portalScope("docs", testADR, testFieldGrant), "--dry-run", "--json")
	assertFile(t, testADR, got)
}
