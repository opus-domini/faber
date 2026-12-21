package cli

import (
	"slices"
	"strings"
	"testing"
)

func TestReferenceScopeMove(t *testing.T) {
	researchLinkProject(t)
	const (
		first = "- IMP-01: First [source][r].\n\n  [r]: research.md\n  [s]: other.md"
		move  = `[{"op":"move","id":"IMP-01","after":"IMP-02"}]`
		grant = `{"op":"move","target":"IMP-01","selector":{"after":"IMP-02"}}`
	)
	for _, tc := range []struct{ name, user, second string }{
		{"equal citation counts", "Use [REF-01][r] and [REF-01][s].", "[r]: other.md\n  [s]: research.md"},
		{"ordinary link", "Use [instructions][s].", "[s]: new.md"},
		{"image", "View ![guide][s].", "[s]: next.png"},
		{"title", "Use [instructions][s].", `[s]: other.md "Changed"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := strings.NewReplacer("Show the deadline.", tc.user, "- No impacts: Compare the clock.",
				first+"\n\n- IMP-02: Second.\n\n  "+tc.second).Replace(completeDraft)
			putFile(t, scopeFile, body)
			cliResult(t, 0, "requirements", "check", workflowID)
			out := inspectDraftEdit(t, "requirements", move, grant, 64)
			if !strings.Contains(out, "outside its permitted scope") {
				t.Fatal(out)
			}
		})
	}
	// A different block length or a shifted definition alone is harmless.
	const second = "- IMP-02: Also see [REF-01][r]."
	for _, eol := range []string{"\n", "\r\n"} {
		body := strings.NewReplacer("Show the deadline.", "Use [REF-01][r].", "- No impacts: Compare the clock.",
			first+"\n\n"+second).Replace(completeDraft)
		putFile(t, scopeFile, strings.ReplaceAll(body, "\n", eol))
		publishDraftEdit(t, "requirements", move, grant, true)
		want := strings.Replace(body, first+"\n\n"+second, second+"\n\n"+first, 1)
		assertFile(t, scopeFile, strings.ReplaceAll(want, "\n", eol))
	}
}

func TestReferenceScopeRemoval(t *testing.T) {
	draftProject(t, completeDraft)
	const (
		block = "- FR-03: Verify behavior checks.\n\n  [r]: guide.md"
		input = `[{"op":"remove","id":"FR-03","old":"- FR-03: Verify behavior checks.\n\n  [r]: guide.md"}]`
		grant = `{"op":"remove","target":"FR-03"},{"op":"retire","target":"FR-03"}`
	)
	body := strings.NewReplacer("Show the deadline.", "Use [the guide][r].", "- FR-03: Verify behavior checks.", block).Replace(completeDraft)
	for _, tail := range []string{"", "\n[r]: another.md\n"} {
		putFile(t, scopeFile, body+tail)
		reply := inspectDraftEdit(t, "requirements", input, grant, 64)
		if !strings.Contains(reply, "outside its permitted scope") {
			t.Fatal(reply)
		}
	}
	putFile(t, scopeFile, body+"\n[r]: guide.md\n")
	publishDraftEdit(t, "requirements", input, grant, true)
}

func TestReferenceScopeReconcile(t *testing.T) {
	const citation = "[REF-01](research.md)"
	for _, tc := range []struct{ kind, file, input, grant, visible, end string }{
		{"research", researchDraftFile,
			`[{"op":"add","kind":"REF","source":"Schedule","revision":"v1","claim":"See [REF-01](research.md).","limitation":"Except holidays."}]`,
			`{"op":"add","target":"REF","links":[` + grantSource + `]}`, "See " + citation + ".", "Except holidays."},
		{"plan", planDraftFile,
			`[{"op":"complete","id":"M01.TASK01","old":"...","text":"Use [REF-01](research.md)."}]`,
			`{"op":"complete","target":"M01.TASK01","links":[` + grantSource + `]}`, "Use " + citation + ".", "Use " + citation + "."},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			researchLinkProject(t)
			if tc.kind == "plan" {
				approveFixture(t, workflowID, "requirements")
				cliResult(t, 0, "plan", "new", workflowID)
			}
			p, raw, receipt := publishDraftEdit(t, tc.kind, tc.input, tc.grant, tc.kind == "research")
			body := strings.Replace(readFile(t, tc.file), "## 1.", "\n## 1.", 1)
			check := func(body, status string) {
				t.Helper()
				putFile(t, tc.file, body)
				got := reconcileDraftEdit(t, tc.kind, raw, p.Review, receipt, 1)
				if !slices.Equal(got.Effects[0].Links, []authorLinkResult{{Relation: "Cites", ID: "REF-01", Status: status}}) {
					t.Fatal(got.Effects)
				}
			}
			check(body, "matches")
			note := strings.Replace(body, tc.end, tc.end+"\n\n  - Other note "+citation+".", 1)
			check(note, "matches")
			check(strings.Replace(note, tc.visible, "New wording.", 1), "missing")
		})
	}
}

func TestReferenceScopeUncite(t *testing.T) {
	researchLinkProject(t)
	const (
		text  = "Refer [REF-01](research.md)."
		note  = "\n\n  Note [REF-01](research.md)."
		input = `[{"op":"replace","id":"REF-02","old":"` + text + `",` + sourceFields + `}]`
		grant = `{"op":"replace","target":"REF-02","links":[` + dropSource + `]}`
	)
	body := strings.Replace(readFile(t, researchDraftFile), sourceValue, sourceValue+"\n- REF-02: "+text+note, 1)
	putFile(t, researchDraftFile, body)
	p, raw, receipt := publishDraftEdit(t, "research", input, grant, true)
	// The old citation returned to the source. Losing a note with the
	// same citation cannot prove the requested removal from that source.
	putFile(t, researchDraftFile, strings.Replace(body, note, "", 1))
	got := reconcileDraftEdit(t, "research", raw, p.Review, receipt, 1)
	if !got.CheckOK || !slices.Equal(got.Effects[0].Links, []authorLinkResult{{Relation: "Uncites", ID: "REF-01", Status: "different"}}) {
		t.Fatal(got.Effects)
	}
}

func TestReferenceScopeRequirement(t *testing.T) {
	for _, kind := range []string{"FR", "NFR", "IMP"} {
		t.Run(kind, func(t *testing.T) {
			researchLinkProject(t)
			if kind == "IMP" {
				putFile(t, scopeFile, strings.Replace(completeDraft, "- No impacts: Compare the clock.", "- IMP-01: Compare the clock.", 1))
			}
			const value = "Use [REF-01](research.md)."
			input := `[{"op":"add","kind":"` + kind + `","text":"` + value + `"}]`
			grant := `{"op":"add","target":"` + kind + `","links":[` + grantSource + `]}`
			p, raw, receipt := publishDraftEdit(t, "requirements", input, grant, true)
			putFile(t, scopeFile, strings.Replace(readFile(t, scopeFile), value, "Changed.\n\n  Note: "+value, 1))
			got := reconcileDraftEdit(t, "requirements", raw, p.Review, receipt, 1)
			if !got.CheckOK || got.Effects[0].Links[0].Status != "missing" {
				t.Fatal(got.Effects)
			}
		})
	}
}

func TestReferenceScopeConfirmation(t *testing.T) {
	researchLinkProject(t)
	const citation = " [REF-01](research.md)"
	amend := strings.Replace(amendRuleInput, "Planning session", "Planning session"+citation, 1)
	grants := strings.TrimSuffix(amendRuleGrant, "]}") + "," + grantSource + "]}"
	publishDraftEdit(t, "requirements", amend, grants, true)
	confirm := "[" + strings.Replace(confirmRule, "Recorded confirmation", "Recorded confirmation"+citation, 1) + "]"
	grant := `{"op":"confirm","target":"AMD-01","links":[` + grantSource + `]}`
	p, raw, receipt := publishDraftEdit(t, "requirements", confirm, grant, true)
	body := readFile(t, scopeFile)
	check := func(source, status string) {
		t.Helper()
		putFile(t, scopeFile, source)
		got := reconcileDraftEdit(t, "requirements", raw, p.Review, receipt, 1)
		if !got.CheckOK || got.Effects[0].Links[0].Status != status {
			t.Fatal(got.Effects)
		}
	}
	check(strings.Replace(body, "Planning session"+citation, "Planning session", 1), "matches")
	peer := strings.Replace(body, "Recorded confirmation"+citation, "Recorded confirmation", 1)
	check(strings.Replace(peer, "Repeat the boundary test.", "Repeat the boundary test."+citation, 1), "missing")
}
