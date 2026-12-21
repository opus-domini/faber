package cli

import (
	"strings"
	"testing"
)

// Later edits in the same batch can change the prefix on the edited line.
// Moving a literal and changing a link are independent effects.
func TestRequirementsReconcileBatchProse(t *testing.T) {
	const change = `{"op":"replace-text","id":"IMP-01","old":"checks","new":"guide"}`
	const grant = `{"op":"replace-text","target":"IMP-01","exact":"guide"}`
	for _, tc := range []struct{ op, scope string }{
		{`{"op":"set-area","id":"IMP-01","old":"Área legal","new":"Financeiro e Jurídico"}`, `{"op":"set-area","target":"IMP-01"}`},
		{`{"op":"link","id":"IMP-01","target":"FR-01"}`, `{"op":"link","target":"IMP-01","links":[{"relation":"Sourced from","id":"FR-01"}]}`},
	} {
		for _, text := range []string{"[guide] and checks", "guide and [checks]"} {
			t.Run(tc.op+" "+text, func(t *testing.T) {
				base := strings.Replace(completeDraft, "- No impacts: Compare the clock.", "- IMP-01: **Área legal** — Àçúcar ágil "+text+".", 1)
				base = strings.ReplaceAll(base, "\n", "\r\n")
				draftProject(t, base)
				e := previewDraft(t, base, "["+change+","+tc.op+"]", grant+","+tc.scope)
				receipt := callEdit(t, 0, e.Raw, publishArgs(e.Review)...)
				saved := readFile(t, scopeFile)
				putFile(t, scopeFile, saved+"\r\n[other]: docs.md\r\n")
				observeEdit(t, e, "0", receipt, 1, "matches", "matches")
				putFile(t, scopeFile, saved+"\r\n[guide]: docs.md\r\n")
				want := "matches"
				if strings.Contains(text, "[checks]") {
					want = "different"
				}
				observeEdit(t, e, "0", receipt, 1, want, "matches")
			})
		}
	}
}

func TestRequirementsReconcileLiteralContext(t *testing.T) {
	const (
		prose = `[{"op":"replace-text","id":"FR-03","old":"checks","new":"[guide]"}]`
		row   = `[{"op":"replace-example","id":"AC-10","outline":"Reject an invalid edit","where":{"edit":"NG-1"},"old":{"edit":"NG-1","reason":"malformed ID"},"new":{"edit":"NG-1","reason":"[guide]"}}]`
		grant = `{"op":"replace-example","target":"AC-10","selector":{"outline":"Reject an invalid edit","key":"edit","value":"NG-1"}}`
	)
	cell := strings.Replace(keyCell, "malformed identifier", "[guide]", 1)
	unkeyed := strings.Replace(completeDraft, "NG-10a | malformed ID", "NG-10a | wrong prefix", 1)
	unkeyedGrant := strings.Replace(cellGrant, `,"key":"edit","value":"NG-1"`, "", 1)
	unkeyedRequest := "[" + strings.Replace(cell, `"where":{"edit":"NG-1"},`, "", 1) + "]"
	for _, tc := range []struct{ name, base, request, scope, status string }{
		{"prose", completeDraft, prose, `{"op":"replace-text","target":"FR-03","exact":"[guide]"}`, "different"},
		{"repeated word", strings.Replace(completeDraft, "behavior checks.", "[checks] and guide.", 1),
			strings.Replace(prose, "[guide]", "guide", 1), `{"op":"replace-text","target":"FR-03","exact":"guide"}`, "different"},
		{"same word in a separate link", strings.Replace(completeDraft, "behavior checks.", "behavior checks and [guide].", 1),
			strings.Replace(prose, "[guide]", "guide", 1), `{"op":"replace-text","target":"FR-03","exact":"guide"}`, "matches"},
		{"same word before the edit", strings.Replace(completeDraft, "behavior checks.", "behavior [guide] and checks.", 1),
			strings.Replace(prose, "[guide]", "guide", 1), `{"op":"replace-text","target":"FR-03","exact":"guide"}`, "matches"},
		{"row", completeDraft, row, grant, "different"},
		{"keyed cell", completeDraft, "[" + cell + "]", cellGrant, "different"},
		{"key cell", strings.Replace(completeDraft, "NG-1 |", "[guide] |", 1),
			"[" + strings.Replace(keyCell, "NG-1", "[guide]", 1) + "]", strings.Replace(cellGrant, "NG-1", "[guide]", 1), "different"},
		{"unkeyed cell", unkeyed, unkeyedRequest, unkeyedGrant, "different"},
		{"unselected cell", strings.Replace(unkeyed, "NG-1 |", "[guide] |", 1),
			strings.Replace(unkeyedRequest, "[guide]", "invalid ID", 1), unkeyedGrant, "matches"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			draftProject(t, tc.base)
			e := previewDraft(t, tc.base, tc.request, tc.scope)
			receipt := callEdit(t, 0, e.Raw, publishArgs(e.Review)...)
			observeEdit(t, e, "0", receipt, 0, "matches")
			shifted := strings.Replace(readFile(t, scopeFile), "## 1.", "\n## 1.", 1)
			shifted = strings.Replace(shifted, "Verify behavior ", "Verify\n  behavior ", 1)
			putFile(t, scopeFile, shifted+"\n[other]: docs.md\n")
			observeEdit(t, e, "0", receipt, 1, "matches")
			putFile(t, scopeFile, shifted+"\n[guide]: docs.md\n")
			if got := observeEdit(t, e, "0", receipt, 1, tc.status); !got.CheckOK {
				t.Fatal(got.Check)
			}
		})
	}
}

// A peer can restore the old value and use the proposed wording elsewhere.
// Even a valid record and a matching receipt cannot identify that other edit
// as the requested one.
func TestRequirementsReconcileContext(t *testing.T) {
	const (
		rename      = `[{"op":"replace-scenario","id":"AC-10","old":"Reject an invalid edit","new":"Refuse an invalid edit"}]`
		renameGrant = `{"op":"replace-scenario","target":"AC-10","selector":{"scenario":"Reject an invalid edit"}}`
		extra       = "  #### Scenario: Refuse an invalid edit\n\n  - When I open the page\n  - Then I see a warning\n\n"
		paired      = "  - Then I see <reason>\n  - When I close the page\n  - Then the session ends"
		step        = `[{"op":"replace-step","id":"AC-10","scenario":"Reject an invalid edit","keyword":"Then","old":"the session ends","new":"the user is notified"}]`
		note        = `[{"op":"replace-text","id":"AC-10","old":"local time","new":"UTC"}]`
		noteGrant   = `{"op":"replace-text","target":"AC-10","exact":"UTC"}`
		stepGrant   = `{"op":"replace-step","target":"AC-10","selector":{"scenario":"Reject an invalid edit","keyword":"Then","text":"the session ends"}}`
	)
	twoSteps := strings.Replace(completeDraft, "  - Then I see <reason>", paired, 1)
	threeSteps := strings.Replace(twoSteps, paired, paired+"\n  - When I open the page\n  - Then I see a warning", 1)
	restored := strings.Replace(twoSteps, paired, "  - Then I see <reason>\n  - When I open the page\n  - Then the user is notified\n  - When I close the page\n  - Then the session ends", 1)
	withNotes := strings.Replace(completeDraft, "## 4.", "  - Note: Use local time.\n  - Note: Use a timezone.\n\n## 4.", 1)
	unkeyed := strings.Replace(completeDraft, "NG-10a | malformed ID", "NG-10a | wrong item", 1)
	for _, tc := range []struct {
		name, base, request, grant, peer, status string
	}{
		{"competing scenario", completeDraft, rename, renameGrant,
			strings.Replace(completeDraft, "## 4.", extra+"## 4.", 1), "unknown"},
		{"scenario instead of outline", completeDraft, rename, renameGrant,
			strings.Split(completeDraft, "  #### Scenario Outline")[0] + extra + "## 4. Risks\n\n- No impacts: Compare the clock.\n", "different"},
		{"same step on another action", twoSteps, step, stepGrant, restored, "unknown"},
		{"reordered action and restored step", threeSteps, step, stepGrant, restored, "unknown"},
		{"same text in another note", withNotes, note, noteGrant, strings.Replace(withNotes, "a timezone.", "UTC.", 1), "different"},
		{"reordered and restored note", withNotes, note, noteGrant,
			strings.NewReplacer("local time.", "UTC.", "a timezone.", "local time.").Replace(withNotes), "unknown"},
		{"ambiguous unkeyed row", unkeyed, `[{"op":"replace-cell","id":"AC-10","outline":"Reject an invalid edit","column":"reason","old":"malformed ID","new":"wrong prefix"}]`,
			`{"op":"replace-cell","target":"AC-10","selector":{"outline":"Reject an invalid edit","column":"reason"}}`,
			strings.Replace(unkeyed, "  | NG-1 |  malformed ID  |", "  | NG-1 |  malformed ID  |\n  | NG-1 | wrong prefix |", 1), "unknown"},
		{"conflicting spelling", completeDraft, `[{"op":"replace-text","id":"FR-03","old":"checks","new":"tests"}]`,
			`{"op":"replace-text","target":"FR-03","exact":"tests"}`, strings.Replace(completeDraft, "FR-03", "FR-003", 1), "unknown"},
		{"ambiguous field", completeDraft, `[{"op":"set-section","field":"challenge","old":"","new":"Confirm owner."}]`,
			`{"op":"set-section","target":"challenge"}`, completeDraft + "\n### Adversarial Consensus Summary\n\nConfirm owner.\n\n### Adversarial Consensus Summary\n\nDisagreement.\n", "unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			draftProject(t, tc.base)
			e := previewDraft(t, tc.base, tc.request, tc.grant)
			receipt := callEdit(t, 0, e.Raw, publishArgs(e.Review)...)
			observeEdit(t, e, "0", receipt, 0, "matches")
			// An unrelated insertion shifts source lines without changing the selector.
			putFile(t, scopeFile, strings.Replace(readFile(t, scopeFile), "## 1.", "\n## 1.", 1))
			observeEdit(t, e, "0", receipt, 1, "matches")
			putFile(t, scopeFile, tc.peer)
			if got := observeEdit(t, e, "0", receipt, 1, tc.status); !got.CheckOK {
				t.Fatal(got.Check)
			}
		})
	}
}

func TestRequirementsReconcilePassageCitations(t *testing.T) {
	const prior = "  - Then I see <reason> [REF-01](research.md)\n  - When I go back\n  - Then I see an error"
	twoSteps := strings.Replace(completeDraft, "  - Then I see <reason>", prior, 1)
	for _, tc := range []struct {
		name, base, request, grant, peer, linkStatus string
	}{
		{"restored citation on one of two outcomes", twoSteps,
			`[{"op":"replace-step","id":"AC-10","scenario":"Reject an invalid edit","keyword":"Then","old":"I see <reason> [REF-01](research.md)","new":"I receive <reason>"}]`,
			`{"op":"replace-step","target":"AC-10","selector":{"scenario":"Reject an invalid edit","keyword":"Then","text":"I see <reason> [REF-01](research.md)"},"links":[{"relation":"Uncites","id":"REF-01"}]}`,
			twoSteps, "different"},
		{"citation in response instead of risk", completeDraft + "\n- RISK-01: ...\n",
			`[{"op":"complete","id":"RISK-01","old":"...","new":"Cited issue [REF-01](research.md)."}]`,
			`{"op":"complete","target":"RISK-01","links":[{"relation":"Cites","id":"REF-01"}]}`,
			completeDraft + "\n- RISK-01: Unrelated issue.\n  - Mitigation: See [REF-01](research.md).\n", "missing"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			draftProject(t, completeDraft)
			cliResult(t, 0, "research", "new", workflowID)
			publishDraftEdit(t, "research", fillResearch, fillResearchGrant, true)
			putFile(t, scopeFile, tc.base)
			e := previewDraft(t, tc.base, tc.request, tc.grant)
			receipt := callEdit(t, 0, e.Raw, publishArgs(e.Review)...)
			got := observeEdit(t, e, "0", receipt, 0, "matches")
			if got.Effects[0].Links[0].Status != "matches" {
				t.Fatal(got.Effects)
			}
			putFile(t, scopeFile, tc.peer)
			got = observeEdit(t, e, "0", receipt, 1, "different")
			if !got.CheckOK || got.Effects[0].Links[0].Status != tc.linkStatus {
				t.Fatal(got.Effects)
			}
		})
	}
}
