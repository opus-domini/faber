package cli

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/spec"
)

func researchLinkProject(t *testing.T) {
	t.Helper()
	draftProject(t, completeDraft)
	cliResult(t, 0, "research", "new", workflowID)
	publishDraftEdit(t, "research", fillResearch, fillResearchGrant, true)
}

func TestResearchLinkProtection(t *testing.T) {
	researchLinkProject(t)
	for _, tc := range []struct {
		name, text, definitions string
		lines                   []int
	}{
		{"titled", `Follow [REF-01](research.md "source").`, "", []int{0}},
		{"relative", "Follow [REF-01](./research.md#details).", "", []int{0}},
		{"same spec", "Follow [REF-01](../05-" + workflowSlug + "/research.md).", "", []int{0}},
		{"same spec definition", "Follow [REF-01][r].", "\n[r]: ../../" + workflowID + "/research.md?raw=1#intro\n", []int{0}},
		{"another spec", "See [REF-01](../01-other/research.md).", "", nil},
		{"another month", "See [REF-01](../../2025-01/05-" + workflowSlug + "/research.md).", "", nil},
		{"domain", "See [REF-01](//example.org/research.md).", "", nil},
		{"root relative", "See [REF-01](/research.md).", "", nil},
		{"directory", "See [REF-01](research.md/).", "", nil},
		{"angle brackets", "Follow [REF-01](<research.md>).", "", []int{0}},
		{"later definition", "Follow [REF-01][r].", "\n[r]: research.md\n", []int{0}},
		{"shortcut", "Follow [REF-01].", "\n[REF-01]: ./research.md\n", []int{0}},
		{"multiple lines", "See [REF-01](research.md).\n  Also [REF-01][r] and [REF-01](research.md).", "\n[r]: research.md\n", []int{0, 1, 1}},
		{"code", "Example `[REF-01](research.md)`.", "", nil},
		{"comment", "Safe. <!-- [REF-01](research.md) -->", "", nil},
		{"image", "See ![REF-01](research.md).", "", nil},
		{"escaped", `See \[REF-01](research.md).`, "", nil},
		{"unresolved", "See [REF-01][r].", "", nil},
		{"external", "See [REF-01](https://example.org/research.md).", "", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := strings.Replace(completeDraft, "Show the deadline.", tc.text, 1) + tc.definitions
			putFile(t, scopeFile, source)
			cliResult(t, 0, "requirements", "check", workflowID)
			var f spec.RequirementsFocus
			if err := json.Unmarshal([]byte(cliResult(t, 0, "requirements", "show", workflowID, "--item", "FR-02", "--json")), &f); err != nil || f.Item == nil {
				t.Fatal(f, err)
			}
			in := readDraftFocus(t, "research", "--item", "REF-01").Item.Incoming
			if in == nil || len(in) != len(tc.lines) || len(f.Item.Links) != len(tc.lines) {
				t.Fatalf("inbound %v and outbound %v, expected offsets %v", in, f.Item.Links, tc.lines)
			}
			for i, offset := range tc.lines {
				line := f.Item.Line + offset
				if in[i].Line != line || in[i].ID != scopeFile || f.Item.Links[i].ID != "REF-01" || f.Item.Links[i].Line != line {
					t.Fatal(in, f.Item.Links)
				}
			}
			if len(tc.lines) == 0 {
				inspectDraftEdit(t, "research", removeSource, removeSourceGrant, 0)
				return
			}
			blocked := inspectDraftEdit(t, "research", removeSource, removeSourceGrant, 1)
			if !strings.Contains(blocked, fmt.Sprintf("%s L%d", scopeFile, in[len(in)-1].Line)) {
				t.Fatal(blocked)
			}
			putFile(t, scopeFile, strings.ReplaceAll(source, "REF-01", "REF-99"))
			if problem := cliResult(t, 1, "requirements", "check", workflowID, "--json"); !strings.Contains(problem, "Unknown research source REF-99") {
				t.Fatal(problem)
			}
		})
	}
}

const (
	grantSource     = `{"relation":"Cites","id":"REF-01"}`
	dropSource      = `{"relation":"Uncites","id":"REF-01"}`
	laterDefinition = "\n[r]: ./research.md \"source\"\n"
)

func TestResearchLinkEffects(t *testing.T) {
	t.Run("requirements with later definition", func(t *testing.T) {
		researchLinkProject(t)
		putFile(t, scopeFile, completeDraft+laterDefinition)
		const input = `[{"op":"set-section","field":"scope","old":"","new":"Read [REF-01][r] or [REF-01](research.md)."}]`
		const grant = `{"op":"set-section","target":"scope","links":[` + grantSource
		inspectDraftEdit(t, "requirements", input, grant+`]}`, 64)
		p, raw, receipt := publishDraftEdit(t, "requirements", input, grant+","+grantSource+`]}`, true)
		var f spec.RequirementsFocus
		if err := json.Unmarshal([]byte(cliResult(t, 0, "requirements", "show", workflowID, "--section", "scope", "--json")), &f); err != nil || f.Section == nil || len(f.Section.Links) != 2 {
			t.Fatal(f, err)
		}
		body := readFile(t, scopeFile)
		putFile(t, scopeFile, strings.TrimSuffix(body, laterDefinition))
		observation := reconcileDraftEdit(t, "requirements", raw, p.Review, receipt, 1)
		if !slices.Equal(observation.Effects[0].Links, []authorLinkResult{{Relation: "Cites", ID: "REF-01", Status: "matches"}, {Relation: "Cites", ID: "REF-01", Status: "missing"}}) {
			t.Fatal(observation.Effects)
		}
		putFile(t, scopeFile, body)
		const replace = `[{"op":"set-section","field":"scope","old":"Read [REF-01][r] or [REF-01](research.md).","new":"Read [REF-01](research.md)."}]`
		inspectDraftEdit(t, "requirements", replace, `{"op":"set-section","target":"scope"}`, 64)
		publishDraftEdit(t, "requirements", replace, `{"op":"set-section","target":"scope","links":[`+dropSource+`]}`, true)
	})
	t.Run("plan with later definition", func(t *testing.T) {
		researchLinkProject(t)
		approveFixture(t, workflowID, "requirements")
		cliResult(t, 0, "plan", "new", workflowID)
		putFile(t, planDraftFile, readFile(t, planDraftFile)+laterDefinition)
		const input = `[{"op":"complete","id":"M01.TASK01","old":"...","text":"Use [REF-01][r] and [REF-01](research.md)."}]`
		const grant = `{"op":"complete","target":"M01.TASK01","links":[` + grantSource
		inspectDraftEdit(t, "plan", input, grant+`]}`, 64)
		p, raw, receipt := publishDraftEdit(t, "plan", input, grant+","+grantSource+`]}`, false)
		item := readDraftFocus(t, "plan", "--item", "M01.TASK01").Item
		in := readDraftFocus(t, "research", "--item", "REF-01").Item.Incoming
		if len(item.Links) != 2 || len(in) != 2 || in[0].ID != planDraftFile || in[0].Line != item.Line {
			t.Fatal(item.Links, in)
		}
		inspectDraftEdit(t, "research", removeSource, removeSourceGrant, 1)
		putFile(t, planDraftFile, strings.TrimSuffix(readFile(t, planDraftFile), laterDefinition))
		observation := reconcileDraftEdit(t, "plan", raw, p.Review, receipt, 1)
		if !slices.Equal(observation.Effects[0].Links, []authorLinkResult{{Relation: "Cites", ID: "REF-01", Status: "matches"}, {Relation: "Cites", ID: "REF-01", Status: "missing"}}) {
			t.Fatal(observation.Effects)
		}
	})
}

func TestResearchLinkNestedEffects(t *testing.T) {
	for _, tc := range []struct {
		name, input, grant, effect string
	}{
		{"step",
			`[{"op":"replace-step","id":"AC-10","scenario":"Reject an invalid edit","keyword":"When","old":"I submit <edit>","new":"I submit <edit> per [REF-01][r]"}]`,
			`{"op":"replace-step","target":"AC-10","selector":{"scenario":"Reject an invalid edit","keyword":"When","text":"I submit <edit>"}}`, grantSource},
		{"scenario",
			`[{"op":"replace-scenario","id":"AC-10","old":"Reject an invalid edit","new":"Reject an invalid edit per [REF-01][r]"}]`,
			`{"op":"replace-scenario","target":"AC-10","selector":{"scenario":"Reject an invalid edit"}}`, grantSource},
		{"replace response",
			`[{"op":"replace-response","id":"RISK-01","kind":"Mitigation","old":"Review [REF-01][r].","new":"Review twice."}]`,
			`{"op":"replace-response","target":"RISK-01","selector":{"kind":"Mitigation","text":"Review [REF-01][r]."}}`, dropSource},
		{"remove response",
			`[{"op":"remove-response","id":"RISK-01","kind":"Mitigation","old":"Review [REF-01][r]."}]`,
			`{"op":"remove-response","target":"RISK-01","selector":{"kind":"Mitigation","text":"Review [REF-01][r]."}}`, dropSource},
		{"add response",
			`[{"op":"add-response","id":"RISK-01","kind":"Mitigation","text":"Adopt [REF-01][r]."}]`,
			`{"op":"add-response","target":"RISK-01","selector":{"kind":"Mitigation"}}`, grantSource},
	} {
		t.Run(tc.name, func(t *testing.T) {
			researchLinkProject(t)
			const risk = "\n- RISK-01: Clock drift.\n  - Mitigation: Review [REF-01][r].\n  - Mitigation: Keep [REF-01][r].\n"
			putFile(t, scopeFile, completeDraft+risk+laterDefinition)
			inspectDraftEdit(t, "requirements", tc.input, tc.grant, 64)
			grant := strings.TrimSuffix(tc.grant, "}") + `,"links":[` + tc.effect + `]}`
			publishDraftEdit(t, "requirements", tc.input, grant, true)
		})
	}
}

func TestResearchLinkChoices(t *testing.T) {
	researchLinkProject(t)
	body := strings.TrimSpace(completeDraft) + " Prior [REF-01](research.md)."
	putFile(t, scopeFile, body)
	publishDraftEdit(t, "requirements", amendRuleInput, amendRuleGrant, true)
	putFile(t, scopeFile, completeDraft+laterDefinition)
	input := strings.Replace(amendRuleInput, "Planning session", "Planning session [REF-01][r]", 1)
	inspectDraftEdit(t, "requirements", input, amendRuleGrant, 64)
	grant := strings.TrimSuffix(amendRuleGrant, "]}") + "," + grantSource + "]}"
	publishDraftEdit(t, "requirements", input, grant, true)
	confirm := "[" + strings.Replace(confirmRule, "Recorded confirmation", "Recorded confirmation [REF-01][r]", 1) + "]"
	inspectDraftEdit(t, "requirements", confirm, `{"op":"confirm","target":"AMD-01"}`, 64)
	p, raw, receipt := publishDraftEdit(t, "requirements", confirm, `{"op":"confirm","target":"AMD-01","links":[`+grantSource+`]}`, true)
	putFile(t, scopeFile, strings.Replace(readFile(t, scopeFile), "Recorded confirmation [REF-01][r]", "Recorded confirmation", 1))
	observation := reconcileDraftEdit(t, "requirements", raw, p.Review, receipt, 1)
	if !slices.Equal(observation.Effects[0].Links, []authorLinkResult{{Relation: "Cites", ID: "REF-01", Status: "missing"}}) {
		t.Fatal(observation.Effects)
	}
}

func TestResearchLinkAmendment(t *testing.T) {
	researchLinkProject(t)
	putFile(t, scopeFile, completeDraft+laterDefinition)
	approveFixture(t, workflowID, "requirements")
	amend := func(s string) string {
		return strings.Replace(s, "Reject payments at or after noon.", "Reject payments at or after noon [REF-01][r].", 1)
	}
	const invalidate = `,{"op":"invalidate","target":"requirements"}`
	inspectDraftEdit(t, "requirements", amend(amendRuleInput), amendRuleGrant+invalidate, 64)
	grant := strings.TrimSuffix(amendRuleGrant, "]}") + "," + grantSource + "]}" + invalidate
	proposal := previewDraft(t, readFile(t, scopeFile), amend(amendRuleInput), grant)
	checkAmendmentLines(t, proposal)
	publishDraftEdit(t, "requirements", amend(amendRuleInput), grant, true)
	input := "[" + confirmRule + "," + amend(ruleChange) + "]"
	withLink := strings.TrimSuffix(confirmRuleGrant, "}") + `,"links":[` + grantSource + `]}`
	inspectDraftEdit(t, "requirements", input, amend(confirmRuleGrant), 64)
	inspectDraftEdit(t, "requirements", input, withLink, 64)
	publishDraftEdit(t, "requirements", input, amend(withLink), true)
}

func checkAmendmentLines(t *testing.T, proposal draftPreview) {
	t.Helper()
	lines := strings.Split(proposal.Proposal.Files[0].After, "\n")
	change := proposal.Changes[0]
	if len(change.Effects) != 2 {
		t.Fatal("expected both the changed rule and the citation", change)
	}
	for _, link := range change.Effects {
		if !slices.Contains(change.Links, link) || link.Line < change.Line || link.Line > change.EndLine ||
			!strings.Contains(lines[link.Line-1], link.ID) {
			t.Errorf("effect %+v must identify its line in the proposed amendment, links %+v", link, change.Links)
		}
	}
}

func TestResearchLinkBatchLines(t *testing.T) {
	researchLinkProject(t)
	body := completeDraft + "\n- RISK-01: Clock drift.\n  - Mitigation: Check.\n  - Mitigation: Keep.\n" + laterDefinition
	putFile(t, scopeFile, body)
	amend := strings.Replace(amendRuleInput, "Planning session", "Meeting [REF-01][r]", 1)
	grant := strings.TrimSuffix(amendRuleGrant, "]}") + "," + grantSource + "]}"
	input := strings.TrimSuffix(amend, "]") + `,
		{"op":"replace-response","id":"RISK-01","kind":"Mitigation","old":"Keep.","new":"Keep [REF-01][r]."},
		{"op":"remove-response","id":"RISK-01","kind":"Mitigation","old":"Check."},
		{"op":"set-section","field":"scope","old":"","new":"Read the scope."}]`
	grant += `,{"op":"replace-response","target":"RISK-01","selector":{"kind":"Mitigation","text":"Keep."},"links":[` + grantSource + `]},
		{"op":"remove-response","target":"RISK-01","selector":{"kind":"Mitigation","text":"Check."}},
		{"op":"set-section","target":"scope"}`
	proposal := previewDraft(t, body, input, grant)
	checkAmendmentLines(t, proposal)
	response := proposal.Changes[1]
	lines := strings.Split(proposal.Proposal.Files[0].After, "\n")
	if len(response.Effects) != 1 || response.Effects[0].Line != response.EditLine ||
		!strings.Contains(lines[response.EditLine-1], "Keep [REF-01][r].") {
		t.Fatal("the second response moved within its risk", response)
	}
	revised := proposal.Proposal.Files[0].After
	putFile(t, scopeFile, revised)
	const remove = `[{"op":"clear-section","field":"scope","old":"Read the scope."},
		{"op":"remove-response","id":"RISK-01","kind":"Mitigation","old":"Keep [REF-01][r]."}]`
	const removal = `{"op":"clear-section","target":"scope"},
		{"op":"remove-response","target":"RISK-01","selector":{"kind":"Mitigation","text":"Keep [REF-01][r]."},"links":[` + dropSource + `]}`
	removed := previewDraft(t, revised, remove, removal).Changes[1]
	if len(removed.Effects) != 1 || removed.Effects[0].Line != response.EditLine || removed.EditLine != response.EditLine {
		t.Fatal("the citation belongs to the original response", removed)
	}
}

func TestResearchLinkSectionLines(t *testing.T) {
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init", "--lang", "en")
	cliResult(t, 0, "spec", "new", workflowSlug, "--date", "2026-01-05")
	cliResult(t, 0, "research", "new", workflowID)
	publishDraftEdit(t, "research", fillResearch, fillResearchGrant, true)
	const input = `[{"op":"set-section","field":"context","old":"","new":"See [REF-01](research.md)."},
		{"op":"set-section","field":"problem","old":"","new":"Orders survive the deadline."}]`
	const grant = `{"op":"set-section","target":"context","links":[` + grantSource + `]},
		{"op":"set-section","target":"problem"}`
	proposal := previewDraft(t, readFile(t, scopeFile), input, grant)
	lines := strings.Split(proposal.Proposal.Files[0].After, "\n")
	field := proposal.Changes[0]
	if len(field.Effects) != 1 || field.Effects[0].Line != field.Line || !strings.Contains(lines[field.Line-1], "REF-01") {
		t.Fatal("the earlier section moved the citation", field)
	}
	body := proposal.Proposal.Files[0].After
	putFile(t, scopeFile, body)
	const remove = `[{"op":"clear-section","field":"problem","old":"Orders survive the deadline."},
		{"op":"clear-section","field":"context","old":"See [REF-01](research.md)."}]`
	const removal = `{"op":"clear-section","target":"problem"},
		{"op":"clear-section","target":"context","links":[` + dropSource + `]}`
	cleared := previewDraft(t, body, remove, removal).Changes[1]
	if len(cleared.Effects) != 1 || cleared.Effects[0].Line != field.Line || !slices.Equal(cleared.PriorCitations, field.Links) {
		t.Fatal("removed citations must locate the original passage", cleared)
	}
}

// Removing a reference definition can change another declaration even when
// its Markdown bytes stay identical.
func TestResearchLinkDefinitionScope(t *testing.T) {
	researchLinkProject(t)
	for _, tc := range []struct{ name, first, second string }{
		{"drop definition", "  [r]: research.md", ""},
		{"swap definitions", "  [r]: research.md\n  [s]: other.md", "\n[r]: other.md\n[s]: research.md\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := strings.NewReplacer("Show the deadline.", "Use [REF-01][r].", "Keep one clock.", "Keep [REF-01][s].",
				"Verify behavior checks.", "Verify behavior checks.\n\n"+tc.first).Replace(completeDraft) + tc.second
			putFile(t, scopeFile, body)
			in := readDraftFocus(t, "research", "--item", "REF-01").Item.Incoming
			if len(in) != 1 || in[0].ID != scopeFile {
				t.Fatal(in)
			}
			var f spec.RequirementsFocus
			if err := json.Unmarshal([]byte(cliResult(t, 0, "requirements", "show", workflowID, "--item", "FR-03", "--json")), &f); err != nil || f.Item == nil || !strings.Contains(f.Item.Block, "[r]: research.md") {
				t.Fatal(f, err)
			}
			input := fmt.Sprintf(`[{"op":"remove","id":"FR-03","old":%q}]`, f.Item.Block)
			grant := `{"op":"remove","target":"FR-03"},{"op":"retire","target":"FR-03"}`
			reply := inspectDraftEdit(t, "requirements", input, grant, 64)
			if !strings.Contains(reply, "outside its permitted scope") {
				t.Fatal(reply)
			}
		})
	}
}

func TestResearchLinkRemovalBoundaries(t *testing.T) {
	for _, kind := range []string{"research", "plan"} {
		t.Run(kind, func(t *testing.T) {
			researchLinkProject(t)
			const first = "\n\n  [r]: research.md\n  [s]: other.md"
			const second = "\n[r]: other.md\n[s]: research.md\n"
			file, id := researchDraftFile, "REF-02"
			body := strings.NewReplacer(sourceValue, sourceValue+"\n- REF-02: Other."+first, "One shared deadline.", "Compare [REF-01][r].", "Use the server clock.", "Keep [REF-01][s].").Replace(readFile(t, file))
			if kind == "plan" {
				approveFixture(t, workflowID, "requirements")
				cliResult(t, 0, "plan", "new", workflowID)
				file, id = planDraftFile, "M01.TASK01"
				body = strings.NewReplacer("M01.TASK01: ...", "M01.TASK01: Other."+first, "M01.VAL01 (AC-10): ...", "M01.VAL01 (AC-10): Compare [REF-01][r].", "M01.CLOSE01: ...", "M01.CLOSE01: Keep [REF-01][s].").Replace(readFile(t, file))
			}
			putFile(t, file, body+second)
			in := readDraftFocus(t, "research", "--item", "REF-01").Item.Incoming
			if len(in) != 1 || in[0].ID != file {
				t.Fatal(in)
			}
			input := fmt.Sprintf(`[{"op":"remove","id":%q,"old":"Other."}]`, id)
			grant := fmt.Sprintf(`{"op":"remove","target":%q},{"op":"retire","target":%q}`, id, id)
			reply := inspectDraftEdit(t, kind, input, grant, 1)
			if !strings.Contains(reply, "outside the selected text") {
				t.Fatal(reply)
			}
			putFile(t, file, strings.Replace(body, first, "", 1)+second)
			inspectDraftEdit(t, kind, input, grant, 0)
		})
	}
}

func TestNoImpactParagraph(t *testing.T) {
	for _, ending := range []string{"\n", "\r\n"} {
		t.Run(fmt.Sprintf("%q", ending), func(t *testing.T) {
			researchLinkProject(t)
			const first = "- No impacts: "
			const next = "\n- RISK-01: A clock could drift.\n"
			text := "Only tests" + ending + "  use this clock [REF-01](research.md)."
			before, _, _ := strings.Cut(completeDraft, first)
			prefix := strings.ReplaceAll(before, "\n", ending)
			tail := strings.ReplaceAll(next, "\n", ending)
			body := prefix + first + text + tail
			putFile(t, scopeFile, body)
			var read spec.RequirementsFocus
			raw := cliResult(t, 0, "requirements", "show", workflowID, "--section", "no-impacts", "--json")
			if err := json.Unmarshal([]byte(raw), &read); err != nil || read.Section == nil {
				t.Fatal(raw, err)
			}
			field := read.Section
			line := strings.Count(prefix, "\n") + 1
			if field.Value != text || field.Line != line || field.EndLine != line+1 || len(field.Links) != 1 || field.Links[0].ID != "REF-01" || field.Links[0].Line != line+1 {
				t.Fatal(field)
			}
			old, err := json.Marshal(field.Value)
			if err != nil {
				t.Fatal(err)
			}
			const grant = `{"op":"clear-no-impacts","target":"no-impacts","links":[` + dropSource + `]}`
			request := `[{"op":"clear-no-impacts","old":` + string(old) + `}]`
			refusedEdit(t, 64, "invalid_input", request, previewArgs(`{"op":"clear-no-impacts","target":"no-impacts"}`, "--dry-run")...)
			updated := submitRequirements(t, request, grant)
			if updated != strings.TrimSuffix(prefix, ending)+tail {
				t.Fatal(updated)
			}
			putFile(t, scopeFile, body)
			result := submitRequirements(t, `[{"op":"set-no-impacts","old":`+string(old)+`,"new":"Only tests change."}]`, strings.Replace(grant, "clear-no-impacts", "set-no-impacts", 1))
			if result != prefix+first+"Only tests change."+tail {
				t.Fatal(result)
			}
			// A second paragraph belongs to the list item, but is not part of its reason.
			putFile(t, scopeFile, prefix+first+text+ending+ending+"  Preserve this note."+tail)
			refusedEdit(t, 64, "invalid_input", request, previewArgs(grant, "--dry-run")...)
		})
	}
}

// A source register under construction can coexist with unrelated questions
// and decisions. Citing one of its sources still requires a checked register.
func TestChoicesWithPartialResearch(t *testing.T) {
	for _, kind := range []string{"requirements", "plan"} {
		t.Run(kind, func(t *testing.T) {
			input := `[{"op":"ask","title":"Which clock?","actor":"Author","for":"Owner","impact":"One deadline.","date":"2026-12-18","source":"Interview"}]`
			grant := `{"op":"ask","target":"Q"}`
			if kind == "plan" {
				planAuthorProject(t, "")
				input = `[{"op":"decide","actor":"Design lead","date":"2026-12-18","source":"Interview","title":"Keep one clock.","why":"Avoid drift.","affects":["IMP-01"]}]`
				grant = `{"op":"decide","target":"DEC","links":[{"relation":"Affects","id":"IMP-01"}]}`
			} else {
				draftProject(t, completeDraft)
			}
			cliResult(t, 0, "research", "new", workflowID)
			research := readFile(t, researchDraftFile)
			cited := strings.Replace(input, "Interview", "[REF-01](research.md)", 1)
			citedGrant := strings.TrimSuffix(grant, "}") + `,"links":[` + grantSource + `]}`
			if kind == "plan" {
				citedGrant = strings.TrimSuffix(grant, "]}") + "," + grantSource + "]}"
			}
			inspectDraftEdit(t, kind, cited, citedGrant, 1)
			putFile(t, researchDraftFile, "Invalid research.\n")
			inspectDraftEdit(t, kind, input, grant, 1)
			putFile(t, researchDraftFile, research)
			publishDraftEdit(t, kind, input, grant, kind == "requirements")
			assertFile(t, researchDraftFile, research)
		})
	}
}
