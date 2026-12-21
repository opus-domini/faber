package cli

import (
	"encoding/json"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

const (
	researchDraftFile = workflowDir + "research.md"
	planDraftFile     = workflowDir + "plan.md"
	sourceFields      = `"source":"Timers manual","revision":"2026-12-04","claim":"One deadline per order.","limitation":"No offline clocks."`
	sourceValue       = "**Source** Timers manual · **Revision** 2026-12-04 · **Claim** One deadline per order. · **Limitation** No offline clocks."
	fillResearch      = `[{"op":"set-section","field":"question","old":"","new":"Which clock?"},{"op":"complete","id":"REF-01","old":"...",` + sourceFields + `},{"op":"set-section","field":"comparison","old":"","new":"One shared deadline."},{"op":"set-section","field":"recommendation","old":"","new":"Use the server clock."}]`
	fillResearchGrant = `{"op":"set-section","target":"question"},{"op":"complete","target":"REF-01"},{"op":"set-section","target":"comparison"},{"op":"set-section","target":"recommendation"}`
	removeSource      = `[{"op":"remove","id":"REF-01","old":"` + sourceValue + `"}]`
	removeSourceGrant = `{"op":"remove","target":"REF-01"},{"op":"retire","target":"REF-01"}`
)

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

func TestResearchRetirementSpacing(t *testing.T) {
	for _, test := range []struct{ name, between, eol string }{
		{"compact list", "\n", "\n"},
		{"blank separator", "\n\n", "\n"},
		{"CRLF", "\n\n", "\r\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			draftProject(t, completeDraft)
			cliResult(t, 0, "research", "new", workflowID)
			publishDraftEdit(t, "research", fillResearch, fillResearchGrant, true)
			body := readFile(t, researchDraftFile)
			first := "- REF-01: " + sourceValue
			base := strings.Replace(body, "One shared deadline.", "Confirme [REF-01](research.md).\n\n\nOutro parágrafo.", 1)
			second := "- REF-02: " + sourceValue
			input := strings.Replace(base, first, first+test.between+second, 1)
			want := strings.Replace(base, "## 1.", "- Retired: REF-02\n\n## 1.", 1)
			putFile(t, researchDraftFile, strings.ReplaceAll(input, "\n", test.eol))
			publishDraftEdit(t, "research", strings.ReplaceAll(removeSource, "REF-01", "REF-02"),
				strings.ReplaceAll(removeSourceGrant, "REF-01", "REF-02"), true)
			assertFile(t, researchDraftFile, strings.ReplaceAll(want, "\n", test.eol))
		})
	}
}

func TestAuthorResearch(t *testing.T) {
	t.Run("racing citations", authorCitationRace)
	t.Run("WithExecution", authorResearchWithExecution)
	t.Run("CitationActions", authorResearchCitationActions)
	t.Run("research first", func(t *testing.T) {
		t.Chdir(t.TempDir())
		cliResult(t, 0, "init", "--specs-lang", "pt-BR")
		cliResult(t, 0, "spec", "new", workflowSlug, "--date", "2026-01-05")
		requirements := readFile(t, scopeFile)
		cliResult(t, 0, "research", "new", workflowID)
		putFile(t, researchDraftFile, strings.ReplaceAll(readFile(t, researchDraftFile), "\n", "\r\n"))
		putFile(t, ".work/refs/timers/notes.txt", "Observed at noon.\n")
		index := readDraftFocus(t, "research", "--index")
		if !index.Eligible || index.Items == nil || len(*index.Items) != 4 || (*index.Items)[1].ID != "REF-01" || (*index.Items)[1].Complete {
			t.Fatal(index)
		}
		publishDraftEdit(t, "research", fillResearch, fillResearchGrant, true)
		source := readDraftFocus(t, "research", "--item", "REF-01").Item
		if !source.Complete || source.Text != sourceValue || source.Block != "- REF-01: "+sourceValue || source.Line != source.EndLine {
			t.Fatal(source)
		}
		publishDraftEdit(t, "research", `[{"op":"set-section","field":"challenge","old":"","new":"Check retry expiry."}]`, `{"op":"set-section","target":"challenge"}`, true)
		challenge := readDraftFocus(t, "research", "--section", "challenge")
		got := readFile(t, researchDraftFile)
		if challenge.Item.Text != "Check retry expiry." || !strings.Contains(got, "### Resumo do consenso adversarial") || strings.Contains(strings.ReplaceAll(got, "\r\n", ""), "\n") {
			t.Fatal(got, challenge)
		}
		assertFile(t, scopeFile, requirements)
		assertFile(t, ".work/refs/timers/notes.txt", "Observed at noon.\n")
	})

	t.Run("cited by requirements and plan", func(t *testing.T) {
		draftProject(t, completeDraft)
		cliResult(t, 0, "research", "new", workflowID)
		publishDraftEdit(t, "research", fillResearch, fillResearchGrant, true)
		requirements := strings.Replace(completeDraft, "Show the deadline.", "Show the deadline [REF-01](research.md#source).", 1)
		putFile(t, scopeFile, requirements)
		requirements = approveFixture(t, workflowID, "requirements")
		cliResult(t, 0, "plan", "new", workflowID)
		plan := strings.Replace(readFile(t, planDraftFile), "M01.TASK01: ...", "M01.TASK01: Use [REF-01](research.md).", 1)
		putFile(t, planDraftFile, plan)
		first := readFile(t, researchDraftFile)
		publishDraftEdit(t, "research", `[{"op":"set-section","field":"comparison","old":"One shared deadline.","new":"The server is authoritative."}]`,
			`{"op":"set-section","target":"comparison"}`, true)
		assertFile(t, researchDraftFile, strings.Replace(first, "One shared deadline.", "The server is authoritative.", 1))
		assertFile(t, scopeFile, requirements)
		assertFile(t, planDraftFile, plan)
		incoming := readDraftFocus(t, "research", "--item", "REF-01").Item.Incoming
		if len(incoming) != 2 || incoming[0].ID != scopeFile || incoming[1].ID != planDraftFile {
			t.Fatal(incoming)
		}
		blocked := inspectDraftEdit(t, "research", removeSource, removeSourceGrant, 1)
		if !strings.Contains(blocked, scopeFile) || !strings.Contains(blocked, planDraftFile) {
			t.Fatal(blocked)
		}
		putFile(t, scopeFile, completeDraft)
		if only := inspectDraftEdit(t, "research", removeSource, removeSourceGrant, 1); !strings.Contains(only, planDraftFile) {
			t.Fatal(only)
		}
		putFile(t, planDraftFile, "unreadable grammar")
		unknown := readDraftFocus(t, "research", "--item", "REF-01")
		if unknown.Eligible || unknown.Item.Incoming != nil || !strings.Contains(inspectDraftEdit(t, "research", removeSource, removeSourceGrant, 1), "unknown") {
			t.Fatal(unknown)
		}
	})

	t.Run("retire and allocate", func(t *testing.T) {
		draftProject(t, completeDraft)
		cliResult(t, 0, "research", "new", workflowID)
		if err := os.Remove(scopeFile); err != nil {
			t.Fatal(err)
		}
		publishDraftEdit(t, "research", fillResearch, fillResearchGrant, true)
		inspectDraftEdit(t, "research", removeSource, `{"op":"remove","target":"REF-01"}`, 64)
		publishDraftEdit(t, "research", removeSource, removeSourceGrant, false)
		if f := readDraftFocus(t, "research", "--item", "REF-01"); !f.Item.Retired || f.Eligible {
			t.Fatal(f)
		}
		v, _, _ := publishDraftEdit(t, "research", `[{"op":"add","kind":"REF",`+sourceFields+`}]`, `{"op":"add","target":"REF"}`, true)
		if v.Proposal.Effects[0].ID != "REF-02" || !strings.Contains(readFile(t, researchDraftFile), "- Retired: REF-01") {
			t.Fatal(v)
		}
		assertMissing(t, scopeFile)
	})

	t.Run("exact fields and no partial publication", func(t *testing.T) {
		draftProject(t, completeDraft)
		cliResult(t, 0, "research", "new", workflowID)
		for _, test := range []struct {
			request string
			code    int
		}{
			{strings.Replace(fillResearch, `"old":"",`, "", 1), 64},
			{strings.Replace(fillResearch, `"revision"`, `"date"`, 1), 64},
			{strings.Replace(fillResearch, `"source"`, `"parent":"M01","source"`, 1), 64},
			{strings.Replace(fillResearch, "No offline clocks.", "...", 1), 1},
			{strings.Replace(fillResearch, `"complete"`, `"replace"`, 1), 1},
			{strings.Replace(fillResearch, "Use the server clock.", "## 1. Injection", 1), 1},
			{strings.Replace(fillResearch, "One shared deadline.", "A\n\n- REF-02: injected", 1), 64},
			{strings.Replace(fillResearch, `"old":"..."`, `"old":"Stale"`, 1), 1},
		} {
			inspectDraftEdit(t, "research", test.request, fillResearchGrant, test.code)
		}
		cliResult(t, 1, "research", "show", workflowID, "--item", "comparison", "--json")
		cliResult(t, 64, "research", "show", workflowID, "--section", "question", "--index", "--json")
		if text := cliResult(t, 0, "research", "show", workflowID, "--index"); !strings.Contains(text, "REF-01") || !strings.Contains(text, "incomplete") {
			t.Fatal(text)
		}
		for _, command := range []string{"research", "plan"} {
			if !slices.Contains(strings.Fields(cliResult(t, 0, command, "edit", "--help")), "complete") {
				t.Fatal(command)
			}
		}
	})
}

func TestPartialResearchReference(t *testing.T) {
	draftProject(t, completeDraft)
	cliResult(t, 0, "research", "new", workflowID)
	const input = `[{"op":"set-section","field":"comparison","old":"","new":"Compare [REF-01](research.md)."}]`
	const grant = `{"op":"set-section","target":"comparison","links":[{"relation":"Cites","id":"REF-01"}]}`
	publishDraftEdit(t, "research", input, grant, false)
	source := readDraftFocus(t, "research", "--item", "REF-01").Item
	if source.Complete || len(source.Incoming) != 1 || source.Incoming[0].Relation != "Cited by" {
		t.Fatalf("local reference must leave the source incomplete: %+v", source)
	}
	cliResult(t, 1, "research", "check", workflowID)
}

func authorResearchCitationActions(t *testing.T) {
	draftProject(t, completeDraft)
	cliResult(t, 0, "research", "new", workflowID)
	publishDraftEdit(t, "research", fillResearch, fillResearchGrant, true)
	const cite = `[{"op":"set-section","field":"comparison","old":"One shared deadline.","new":"See [REF-01](research.md)."}]`
	const citeGrant = `{"op":"set-section","target":"comparison","links":[{"relation":"Cites","id":"REF-01"}]}`
	publishDraftEdit(t, "research", cite, citeGrant, true)
	if f := readDraftFocus(t, "research", "--item", "REF-01"); len(f.Restrictions) == 0 || len(f.Item.Incoming) != 1 {
		t.Fatal(f)
	}
	inspectDraftEdit(t, "research", removeSource, removeSourceGrant, 1)
	const clear = `[{"op":"clear-section","field":"comparison","old":"See [REF-01](research.md)."}]`
	const clearGrant = `{"op":"clear-section","target":"comparison","links":[{"relation":"Uncites","id":"REF-01"}]}`
	inspectDraftEdit(t, "research", clear, strings.Replace(clearGrant, "Uncites", "Cites", 1), 64)
	publishDraftEdit(t, "research", clear, clearGrant, false)
	v, raw, receipt := publishDraftEdit(t, "research", removeSource, removeSourceGrant, false)
	putFile(t, researchDraftFile, strings.Replace(v.Proposal.Files[0].After, "- Retired: REF-01", "", 1))
	now := reconcileDraftEdit(t, "research", raw, v.Review, receipt, 1)
	if len(now.Effects) != 2 || now.Effects[0].Status != "matches" || now.Effects[1].Status != "missing" {
		t.Fatal(now.Effects)
	}
	putFile(t, researchDraftFile, strings.Replace(v.Proposal.Files[0].Before, "REF-01", "REF-001", 1))
	now = reconcileDraftEdit(t, "research", raw, v.Review, receipt, 1)
	if now.Effects[0].Status != "unknown" || now.Effects[1].Status != "unknown" {
		t.Fatal(now.Effects)
	}
}

func authorResearchWithExecution(t *testing.T) {
	draftProject(t, completeDraft)
	cliResult(t, 0, "research", "new", workflowID)
	publishDraftEdit(t, "research", fillResearch, fillResearchGrant, true)
	putFile(t, scopeFile, strings.Replace(completeDraft, "Show the deadline.", "Show the deadline [REF-01](research.md).", 1))
	approveFixture(t, workflowID, "requirements")
	cliResult(t, 0, "plan", "new", workflowID)
	plan := filled(readFile(t, planDraftFile))
	putFile(t, planDraftFile, plan)
	plan = approveFixture(t, workflowID, "plan")
	cliResult(t, 0, "execution", "new", workflowID)
	execution := readFile(t, workflowDir+"execution.md")
	publishDraftEdit(t, "research", `[{"op":"set-section","field":"comparison","old":"One shared deadline.","new":"A shared public deadline."}]`,
		`{"op":"set-section","target":"comparison"}`, true)
	if msg := inspectDraftEdit(t, "research", removeSource, removeSourceGrant, 1); !strings.Contains(msg, scopeFile) {
		t.Fatal(msg)
	}
	assertFile(t, workflowDir+"execution.md", execution)
	assertFile(t, planDraftFile, plan)
}
