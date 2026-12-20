package cli

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/spec"
)

func TestAuthorRequirements(t *testing.T) {
	t.Run("impact area and text are independent", testImpactFields)
	for _, shape := range []string{"compact", "full"} {
		t.Run(shape, func(t *testing.T) { authorAliases(t, shape == "compact") })
	}
	t.Run("prose in Portuguese", authorNarrative)
	t.Run("distinct slugs and incomplete items", authorIdentity)
	t.Run("named example, duplicate values", authorNamedExample)
	t.Run("removal needs the unlink and retirement", authorRemoval)
	t.Run("an open question protects the other end of a link", authorProtectedTarget)
	t.Run("question, decision and confirmation", authorChoice)
}

func submitRequirements(t *testing.T, request, grant string) string {
	t.Helper()
	e := previewDraft(t, readFile(t, scopeFile), request, grant)
	receipt := callEdit(t, 0, e.Raw, publishArgs(e.Review)...)
	assertFile(t, scopeFile, e.Proposal.Files[0].After)
	states := make([]string, len(e.Proposal.Effects))
	for i := range states {
		states[i] = "matches"
	}
	code := 0
	if e.State != "recognized" {
		code = 1
	}
	o := observeEdit(t, e, "0", receipt, code, states...)
	for _, effect := range o.Effects {
		for _, link := range effect.Links {
			if link.Status != "matches" {
				t.Fatal(o)
			}
		}
	}
	return readFile(t, scopeFile)
}

func authorAliases(t *testing.T, compact bool) {
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init", "--lang", "en")
	args := []string{"spec", "new", workflowSlug, "--date", "2026-01-05"}
	if compact {
		args = append(args, "--compact")
	}
	cliResult(t, 0, args...)
	missing, available := "scope", "problem"
	if compact {
		missing, available = available, missing
	}
	reply := cliResult(t, 1, "requirements", "show", workflowID, "--section", missing, "--json")
	var refused struct {
		Error struct{ Reason, Message string }
	}
	if err := json.Unmarshal([]byte(reply), &refused); err != nil || refused.Error.Reason != "unknown_id" ||
		!strings.Contains(refused.Error.Message, available) || strings.Contains(refused.Error.Message, missing) {
		t.Fatal("expected fields from the actual draft", reply)
	}
	req := `[{"op":"add","kind":"G","text":"Use one ledger.","as":"ledger"},{"op":"add","kind":"FR","goals":["@ledger"],"text":"Read the balance.","as":"balance"},{"op":"add","kind":"AC","covers":["@balance"],"title":"One value","body":"- Constraint: Read once."},{"op":"add","kind":"IMP","sources":["@balance"],"area":"CLI","text":"The output keeps its name."}]`
	grant := goalGrant + `,{"op":"add","target":"FR","links":[{"relation":"Supports","id":"@ledger"}]},{"op":"add","target":"AC","links":[{"relation":"Covers","id":"@balance"}]},{"op":"add","target":"IMP","links":[{"relation":"Sourced from","id":"@balance"}]}`
	invalid := strings.Replace(req, `"sources":["@balance"]`, `"sources":["@none"]`, 1)
	refusedEdit(t, 64, "unknown_alias", invalid, previewArgs(grant, "--save", archiveFile)...)
	assertMissing(t, archiveFile)
	result := submitRequirements(t, req, grant)
	for _, text := range []string{"- G-01: Use one ledger.", "- FR-01 (G-01): Read the balance.", "- AC-01 (FR-01): One value", "- IMP-01 (FR-01): **CLI** — The output keeps its name."} {
		if strings.Count(result, text) != 1 {
			t.Fatal(result)
		}
	}
	if compact && strings.Index(result, "- IMP-01") > strings.Index(result, "### Questions") {
		t.Fatal(result)
	}
	for _, id := range []string{"FR-01", "IMP-01"} {
		var f spec.RequirementsFocus
		if err := json.Unmarshal([]byte(cliResult(t, 0, "requirements", "show", workflowID, "--item", id, "--json")), &f); err != nil || f.Digest != digest(result) || f.Item.Line <= 0 || !f.Item.Complete {
			t.Fatal(f, err)
		}
		if id == "FR-01" && len(f.Item.Incoming) != 2 || id == "IMP-01" && (len(f.Item.Links) != 1 || f.Item.Links[0].ID != "FR-01") {
			t.Fatal(f.Item)
		}
	}
}

func authorNarrative(t *testing.T) {
	const old = "Negar cobranças repetidas."
	const changed = "Recusar cobranças.\n\nExplicar o motivo."
	base := strings.Replace(completeDraft, "- G-01:", "Negar cobranças repetidas.\n\n~~~md\nNegar cobranças repetidas.\n~~~\n\n- G-01:", 1)
	base = strings.ReplaceAll(strings.Replace(base, "1. Scope", "1. Escopo", 1), "\n", "\r\n")
	draftProject(t, base)
	read := func() spec.RequirementField {
		var f spec.RequirementsFocus
		text := cliResult(t, 0, "requirements", "show", workflowID, "--section", "scope", "--json")
		if err := json.Unmarshal([]byte(text), &f); err != nil || f.Section == nil || f.Section.Line < 1 {
			t.Fatal(text, err)
		}
		return *f.Section
	}
	if f := read(); f.Value != old {
		t.Fatal(f)
	}
	request := `[{"op":"set-section","field":"scope","old":"Negar cobranças repetidas.","new":"Recusar cobranças.\n\nExplicar o motivo."}]`
	const grant = `{"op":"set-section","target":"scope"}`
	for _, value := range []string{`Outra seção.\n\n## 4. Oculta`, `- FR-29: escondido.`, `> Decision: APPROVED`, `Título\n---`, `<!-- nota -->`} {
		v := strings.Replace(request, `Recusar cobranças.\n\nExplicar o motivo.`, value, 1)
		refusedEdit(t, 64, "invalid_input", v, previewArgs(grant, "--dry-run")...)
	}
	after := submitRequirements(t, request, grant)
	want := strings.ReplaceAll(changed, "\n", "\r\n")
	if after != strings.Replace(base, old, want, 1) || read().Value != want {
		t.Fatal(after)
	}
	refusedEdit(t, 64, "invalid_input", request, previewArgs(grant, "--dry-run")...)
}

func TestRequirementsAbsentDraft(t *testing.T) {
	draftProject(t, completeDraft)
	cliResult(t, 0, "research", "new", workflowID)
	if err := os.Remove(scopeFile); err != nil {
		t.Fatal(err)
	}

	for _, flags := range [][]string{{"--index"}, {"--section", "title"}, {"--item", "G-01"}} {
		args := append([]string{"requirements", "show", workflowID, "--json"}, flags...)
		got := refusedEdit(t, 1, "record_absent", "", args...)
		if !strings.Contains(got.Message, "requirements.md is absent") || strings.Contains(got.Message, "UTF-8") {
			t.Fatal(got.Message)
		}
	}
	refusedEdit(t, 1, "record_absent", `[{"op":"add","kind":"G","text":"Protect the customer."}]`, previewArgs(goalGrant, "--dry-run")...)

	// An existing file in an unsupported format must not be mistaken for a free destination.
	putFile(t, scopeFile, strings.Replace(completeDraft, "requirements v6", "requirements v5", 1))
	refusedEdit(t, 1, "draft_locked", "", "requirements", "show", workflowID, "--index", "--json")
}

func authorIdentity(t *testing.T) {
	base := strings.Replace(completeDraft, "- No impacts: Compare the clock.", "A consequence will follow.", 1)
	base = strings.TrimSuffix(base, "\n")
	draftProject(t, base)
	cliResult(t, 0, "spec", "new", workflowSlug, "--compact", "--date", "2026-01-06")
	cliResult(t, 1, "requirements", "show", workflowSlug, "--item", "IMP-01", "--json")
	cliResult(t, 1, "requirements", "show", workflowID, "--item", "IMP-01", "--json")
	body := submitRequirements(t, `[{"op":"add","kind":"IMP","text":"Keep one clock."}]`, `{"op":"add","target":"IMP"}`)
	if body != base+"\n\n- IMP-01: Keep one clock." {
		t.Fatal(body)
	}
	putFile(t, scopeFile, strings.Replace(body, "IMP-01: Keep one clock.", "IMP-01: ...", 1))
	var f spec.RequirementsFocus
	if err := json.Unmarshal([]byte(cliResult(t, 0, "requirements", "show", workflowID, "--item", "IMP-01", "--json")), &f); err != nil || f.Item == nil || f.Item.Complete {
		t.Fatal(f, err)
	}
	if got := submitRequirements(t, `[{"op":"complete","id":"IMP-01","old":"...","new":"Keep one clock."}]`, `{"op":"complete","target":"IMP-01"}`); got != body {
		t.Fatal(got)
	}
	other, err := os.ReadFile("specs/2026-01/06-" + workflowSlug + "/requirements.md")
	if err != nil || strings.Contains(string(other), "IMP-01") {
		t.Fatal(err, string(other))
	}
}

func authorNamedExample(t *testing.T) {
	src := strings.Replace(completeDraft, "  #### Scenario Outline:", "  #### Scenario: Independent example\n\n  - When I pay\n  - Then I see malformed ID\n\n  #### Scenario Outline:", 1)
	draftProject(t, src)
	one := "[" + keyCell + "]"
	got := submitRequirements(t, one, cellGrant)
	if got != strings.Replace(src, "NG-1 |  malformed ID", "NG-1 |  malformed identifier", 1) {
		t.Fatal(got)
	}
	putFile(t, scopeFile, strings.Replace(src, "NG-10a", "NG-1", 1))
	refusedEdit(t, 1, "ambiguous_passage", one, previewArgs(cellGrant, "--dry-run")...)
	putFile(t, scopeFile, src)
	refusedEdit(t, 64, "duplicate_target", "["+keyCell+","+keyCell+"]", previewArgs(cellGrant+","+cellGrant, "--dry-run")...)
	refusedEdit(t, 64, "invalid_input", strings.Replace(one, `"id":"AC-10",`, "", 1), previewArgs(cellGrant, "--dry-run")...)
}

func authorRemoval(t *testing.T) {
	src := strings.Replace(completeDraft, "- No impacts: Compare the clock.", "- IMP-02 (FR-02): **UI** — Show one deadline.", 1)
	draftProject(t, src)
	const remove = `{"op":"remove","id":"FR-02","old":"Show the deadline."}`
	const grant = `{"op":"unlink","target":"IMP-02","links":[{"relation":"Sourced from","id":"FR-02"}]},{"op":"remove","target":"FR-02"},{"op":"retire","target":"FR-02"}`
	req := `[{"op":"unlink","id":"IMP-02","target":"FR-02"},` + remove + "]"
	refusedEdit(t, 1, "draft_locked", "["+remove+"]", previewArgs(grant, "--save", archiveFile)...)
	refusedEdit(t, 64, "invalid_input", req, previewArgs(strings.Split(grant, `,{"op":"retire"`)[0], "--dry-run")...)
	got := submitRequirements(t, req, grant)
	want := strings.NewReplacer("## 1.", "- Retired: FR-02\n\n## 1.", "- FR-02: Show the deadline.\n", "", "IMP-02 (FR-02):", "IMP-02:").Replace(src)
	if got != want {
		t.Fatal(got)
	}
}

func authorProtectedTarget(t *testing.T) {
	const link = `"links":[{"relation":"Sourced from","id":"FR-02"}]`
	base := strings.Replace(completeDraft, "- No impacts: Compare the clock.", "- IMP-01 (FR-02): Keep the deadline.\n- IMP-02: Keep the name.", 1)
	draftProject(t, base)
	ask := `{"op":"ask","title":"Which clock?","for":"Owner","actor":"Author","impact":"One deadline.","affects":["FR-02"],"date":"2026-12-18","source":"Interview"}`
	const question = `{"op":"ask","target":"Q","links":[{"relation":"Affects","id":"FR-02"}]}`
	const remove = `{"op":"remove","id":"IMP-01","old":"Keep the deadline."}`
	const retirement = `{"op":"remove","target":"IMP-01",` + link + `},{"op":"retire","target":"IMP-01"}`
	refusedEdit(t, 1, "draft_locked", "["+ask+","+remove+"]", previewArgs(question+","+retirement, "--save", archiveFile)...)
	submitRequirements(t, "["+ask+"]", question)
	refusedEdit(t, 1, "draft_locked", "["+remove+"]", previewArgs(retirement, "--save", archiveFile)...)
	refusedEdit(t, 1, "draft_locked", `[{"op":"add","kind":"IMP","text":"One more consequence.","sources":["FR-02"]}]`,
		previewArgs(`{"op":"add","target":"IMP",`+link+`}`, "--save", archiveFile)...)
	assertMissing(t, archiveFile)
}

func authorChoice(t *testing.T) {
	for _, c := range requirementChoices() {
		needsPrevious := c.Action == "answer" || c.Action == "defer" || c.Action == "supersede"
		if c.Subject != "AMD" && strings.Contains(c.Refusal, "predecessor") != needsPrevious {
			t.Fatal(c)
		}
	}
	draftProject(t, completeDraft)
	ask := `[{"op":"ask","title":"Which clock?","actor":"Author","for":"Owner","impact":"One deadline.","date":"2026-12-18","source":"Interview"}]`
	submitRequirements(t, ask, `{"op":"ask","target":"Q"}`)
	answer := `[{"op":"answer","title":"Read the server clock","actor":"Owner","date":"2026-12-19","source":"Interview","scope":"Time","answers":["Q-01"],"why":"Avoid client drift."}]`
	submitRequirements(t, answer, `{"op":"answer","target":"DEC","links":[{"relation":"Answers","id":"Q-01"}]}`)
	amd := `[{"op":"amend","title":"Move the deadline","actor":"Author","date":"2026-12-19","source":"Request 19","changes":["FR-01"],"before":"Before noon.","after":"At noon.","impact":"Check again.","why":"One deadline."}]`
	submitRequirements(t, amd, `{"op":"amend","target":"AMD","links":[{"relation":"Changes","id":"FR-01"}]}`)
	confirm := `[{"op":"confirm","id":"AMD-01","actor":"Owner","date":"2026-12-19","source":"Decision 20"}]`
	got := submitRequirements(t, confirm, `{"op":"confirm","target":"AMD-01"}`)
	if !strings.Contains(got, "**Confirmed by** Owner") || !strings.Contains(got, "**Proposal source** Request 19") {
		t.Fatal(got)
	}
	if q := cliResult(t, 0, "requirements", "show", workflowID, "--item", "Q-01", "--json"); !strings.Contains(q, "answered") || !strings.Contains(q, "DEC-01") {
		t.Fatal(q)
	}
}

func testImpactFields(t *testing.T) {
	for _, tc := range []struct{ name, text, grant, input string }{
		{"description becomes an area", "**Navigation** - Open the product.",
			`{"op":"replace-text","target":"IMP-01","exact":"—"}`,
			`[{"op":"replace-text","id":"IMP-01","old":"-","new":"—"}]`},
		{"clearing would expose a second area", "**CLI** — **Navigation** — Open the product.",
			`{"op":"clear-area","target":"IMP-01"}`,
			`[{"op":"clear-area","id":"IMP-01","old":"CLI"}]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			draftProject(t, strings.Replace(completeDraft, "- No impacts: Compare the clock.", "- IMP-01: "+tc.text, 1))
			refusedEdit(t, 64, "invalid_input", tc.input, previewArgs(tc.grant, "--save", archiveFile)...)
			assertMissing(t, archiveFile)
		})
	}
	t.Run("missing space after colon", func(t *testing.T) {
		src := strings.Replace(completeDraft, "- No impacts: Compare the clock.", "- IMP-01:Budget unchanged.", 1)
		draftProject(t, src)
		e := previewDraft(t, src, `[{"op":"set-area","id":"IMP-01","old":"","new":"CLI"}]`, `{"op":"set-area","target":"IMP-01"}`)
		observeEdit(t, e, "unknown", "", 1, "different")
		receipt := callEdit(t, 0, e.Raw, publishArgs(e.Review)...)
		assertFile(t, scopeFile, strings.Replace(src, ":Budget", ": **CLI** — Budget", 1))
		observeEdit(t, e, "0", receipt, 0, "matches")
	})
}

func TestRequirementsReplacementGrant(t *testing.T) {
	const original = "Publish a room directory."
	const literal = "List the touring crew’s rooms in the directory."
	const grant = `{"op":"replace-text","target":"IMP-02","exact":"` + literal + `"}`
	const request = `[{"op":"replace-text","id":"IMP-02","old":"` + original + `","new":"` + literal + `"}]`
	source := strings.Replace(completeDraft, "- No impacts: Compare the clock.", "- IMP-01: Keep one clock.\n- IMP-02: "+original, 1)
	draftProject(t, source)

	// The incorrect apostrophe was already present on stdin, before the first preview.
	changed := strings.Replace(request, "’", "'", 1)
	for _, tc := range []struct{ name, permission, input string }{
		{"unbound", `{"op":"replace-text","target":"IMP-02"}`, changed},
		{"straight quote", grant, changed},
		{"extra space", grant, strings.Replace(request, "the touring", "the  touring", 1)},
		{"normalization", strings.Replace(grant, "rooms", "cafés", 1), strings.Replace(request, "rooms", `cafe\u0301s`, 1)},
		{"unrelated grant", `{"op":"add","target":"G","exact":"New goal."}`, `[{"op":"add","kind":"G","text":"New goal."}]`},
		{"wrong target in batch", grant + `,{"op":"replace-text","target":"IMP-01","exact":"Retain"}`,
			strings.TrimSuffix(strings.Replace(request, literal, "Retain", 1), "]") +
				`,{"op":"replace-text","id":"IMP-01","old":"Keep","new":"` + literal + `"}]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			detail := refusedEdit(t, 64, "invalid_input", tc.input, previewArgs(tc.permission, "--save", archiveFile)...)
			if detail.Field != "scope.exact" {
				t.Fatal(detail)
			}
			assertMissing(t, archiveFile)
		})
	}

	t.Run("optional replacement in a mixed batch", func(t *testing.T) {
		batch := "[" + addGoal + "," + strings.TrimPrefix(request, "[")
		for _, optional := range []string{
			`{"op":"replace-text","target":"IMP-02"}`, strings.Replace(grant, "’", "'", 1),
		} {
			scope := strings.Replace(goalScope, `"exclude"`, `"permitted":[`+optional+`],"exclude"`, 1)
			detail := refusedEdit(t, 64, "invalid_input", batch, "requirements", "edit", workflowID,
				"--input", "-", "--scope", scope, "--save", archiveFile, "--json")
			if detail.Field != "scope.exact" {
				t.Fatal(detail)
			}
			assertMissing(t, archiveFile)
		}
	})

	// Compare decoded bytes. JSON escaping alone is not a difference in wording.
	e := previewDraft(t, source, strings.Replace(request, "’", `\u2019`, 1), grant)
	if e.Proposal.Files[0].After != strings.Replace(source, original, literal, 1) {
		t.Fatal(e.Proposal.Files[0].After)
	}
	tampered := strings.Replace(e.Raw, `"exact":"List the touring crew’s`, `"exact":"List the touring crew's`, 1)
	if tampered == e.Raw {
		t.Fatal("the proposal lost the authorized text")
	}
	refusedEdit(t, 64, "invalid_input", tampered, publishArgs(e.Review)...)
	// A consistent reference does not make a mismatched permission valid.
	var altered authorPreview
	if err := json.Unmarshal([]byte(tampered), &altered); err != nil {
		t.Fatal(err)
	}
	ref, err := altered.reference()
	if err != nil {
		t.Fatal(err)
	}
	altered.Review = ref
	body, err := authorJSON(altered)
	if err != nil {
		t.Fatal(err)
	}
	if detail := refusedEdit(t, 64, "invalid_input", string(body), publishArgs(ref)...); detail.Field != "scope.exact" {
		t.Fatal(detail)
	}
	callEdit(t, 0, e.Raw, publishArgs(e.Review)...)
	assertFile(t, scopeFile, strings.Replace(source, original, literal, 1))
	observeEdit(t, e, "terminated", "", 1, "matches")
}
