package cli

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

const (
	planSummary  = `[{"op":"set-section","field":"summary","old":"","new":"Use one deadline."}]`
	summaryGrant = `{"op":"set-section","target":"summary"}`
	planFill     = `[
  {"op":"set-section","field":"decisions","old":"","new":"Protect open orders."},
  {"op":"set-field","field":"boundary","name":"Clock","old":"","new":"Reads the deadline."},
  {"op":"set-field","field":"branch","old":"...","new":"Expiry work"},
  {"op":"set-section","field":"strategy","old":"","new":"Read before replacing."},
  {"op":"set-section","field":"risks","old":"","new":"- A clock can drift."},
  {"op":"complete","id":"M01","old":"...","text":"Enforce expiry"},
  {"op":"set-field","field":"delivers","parent":"M01","old":"","new":"Late orders stay out."},
  {"op":"complete","id":"M01.TASK01","old":"...","text":"Set one deadline."},
  {"op":"link","id":"M01.TASK01","target":"IMP-01"},
  {"op":"link","id":"M01.TASK01","target":"IMP-02"},
  {"op":"complete","id":"M01.VAL01","old":"...","text":"Check late orders."},
  {"op":"complete","id":"M01.CLOSE01","old":"...","text":"Verify the clock."},
  {"op":"add","kind":"FINAL","parent":"Staging","text":"Inspect the docs."}
]`
	planFillGrant = `
  {"op":"set-section","target":"decisions"},
  {"op":"set-field","target":"boundary","selector":{"name":"Clock"}},
  {"op":"set-field","target":"branch"},
  {"op":"set-section","target":"strategy"},
  {"op":"set-section","target":"risks"},
  {"op":"complete","target":"M01"},
  {"op":"set-field","target":"delivers","selector":{"parent":"M01"}},
  {"op":"complete","target":"M01.TASK01"},
  {"op":"link","target":"M01.TASK01","links":[{"relation":"Addresses","id":"IMP-01"}]},
  {"op":"link","target":"M01.TASK01","links":[{"relation":"Addresses","id":"IMP-02"}]},
  {"op":"complete","target":"M01.VAL01"},
  {"op":"complete","target":"M01.CLOSE01"},
  {"op":"add","target":"FINAL","selector":{"parent":"Staging"}}`
	groupAdd = `[
  {"op":"add","kind":"M","text":"Prove expiry","as":"expiry"},
  {"op":"add","kind":"TASK","text":"Write the guide.","parent":"@expiry","impacts":["IMP-02"]},
  {"op":"add","kind":"VAL","text":"Review examples.","parent":"@expiry","criteria":["AC-10"]},
  {"op":"add","kind":"CLOSE","text":"Confirm the docs.","parent":"@expiry"}
]`
	groupGrant = `
  {"op":"add","target":"M"},
  {"op":"add","target":"TASK","selector":{"parent":"@expiry"},"links":[{"relation":"Addresses","id":"IMP-02"}]},
  {"op":"add","target":"VAL","selector":{"parent":"@expiry"},"links":[{"relation":"Validates","id":"AC-10"}]},
  {"op":"add","target":"CLOSE","selector":{"parent":"@expiry"}}`
)

func planAuthorProject(t *testing.T, extra string) string {
	t.Helper()
	requirements := strings.Replace(completeDraft, "- No impacts: Compare the clock.", "- IMP-01: Preserve the clock.\n- IMP-02: Change the docs.", 1)
	requirements = strings.Replace(requirements, "## 1.", extra+"## 1.", 1)
	draftProject(t, requirements)
	requirements = approveFixture(t, "requirements")
	cliResult(t, 0, "plan", "new", workflowID)
	return requirements
}

func TestAuthorPlan(t *testing.T) {
	t.Run("Ownership", authorPlanOwnership)
	t.Run("exact approval and renewal", authorRenewal)
	t.Run("approval preconditions", authorApprovalControls)
	t.Run("partial then complete", func(t *testing.T) {
		requirements := planAuthorProject(t, "")
		initial := readDraftFocus(t, "plan", "--item", "M01.VAL01")
		if !initial.Eligible || initial.Item.Complete || initial.Item.Parent != "M01" || initial.Item.Links[0].ID != "AC-10" {
			t.Fatal(initial)
		}
		publishDraftEdit(t, "plan", planSummary, summaryGrant, false)
		index := readDraftFocus(t, "plan", "--index")
		if index.State != "partial" || len(*index.Items) != 11 || !(*index.Items)[0].Complete {
			t.Fatal(index)
		}
		edit, raw, receipt := publishDraftEdit(t, "plan", planFill, planFillGrant, true)
		body := readFile(t, planDraftFile)
		for _, fragment := range []string{"### M01: Enforce expiry\n\n- **Delivers** Late orders stay out.\n\n#### ", "- M01.TASK01 (IMP-01, IMP-02): Set one deadline.", "- M01.VAL01 (AC-10): Check late orders.",
			"- M01.CLOSE01: Verify the clock.", "### Staging\n\n- FINAL03: Inspect the docs.",
			"### Boundaries\n\n- **Clock** — Reads the deadline.\n\n", "- **Branch** Expiry work\n\nRead before replacing.\n\n### Open risks\n\n- A clock can drift.\n"} {
			if !strings.Contains(body, fragment) {
				t.Fatal(body)
			}
		}
		if strings.Contains(body, "[x]") || strings.Contains(body, "[ ]") || strings.Contains(body, "...") {
			t.Fatal(body)
		}
		assertMissing(t, workflowDir+"execution.md")
		assertFile(t, scopeFile, requirements)
		task := readDraftFocus(t, "plan", "--item", "M01.TASK01").Item
		if len(task.Links) != 2 || task.Links[1].Relation != "Addresses" || task.Links[1].ID != "IMP-02" {
			t.Fatal(task)
		}
		publishDraftEdit(t, "plan", `[{"op":"unlink","id":"M01.TASK01","target":"IMP-02"}]`,
			`{"op":"unlink","target":"M01.TASK01","links":[{"relation":"Addresses","id":"IMP-02"}]}`, true)
		recovery := reconcileDraftEdit(t, "plan", raw, edit.Review, receipt, 1)
		if recovery.Effects[7].Status != "matches" || recovery.Effects[8].Links[0].Status != "matches" || recovery.Effects[9].Links[0].Status != "missing" {
			t.Fatal(recovery.Effects)
		}
		assertFile(t, planDraftFile, strings.Replace(body, "IMP-01, IMP-02", "IMP-01", 1))
	})

	t.Run("grouped additions and retirement", func(t *testing.T) {
		planAuthorProject(t, "")
		publishDraftEdit(t, "plan", planSummary, summaryGrant, false)
		publishDraftEdit(t, "plan", planFill, planFillGrant, true)
		v, _, _ := publishDraftEdit(t, "plan", groupAdd, groupGrant, true)
		if v.Proposal.Effects[2].ID != "M02.VAL01" || v.Proposal.Effects[2].Selector["parent"] != "M02" {
			t.Fatal(v.Proposal.Effects)
		}
		if f := readDraftFocus(t, "plan", "--item", "M02"); !f.Item.Complete || len(f.Item.Incoming) != 3 {
			t.Fatal(f)
		}
		inspectDraftEdit(t, "plan", `[{"op":"remove","id":"M02","old":"Prove expiry"}]`,
			`{"op":"remove","target":"M02"},{"op":"retire","target":"M02"}`, 1)
		const remove = `[{"op":"remove","id":"M02.TASK01","old":"Write the guide."}]`
		const grant = `{"op":"remove","target":"M02.TASK01","links":[{"relation":"Addresses","id":"IMP-02"}]},{"op":"retire","target":"M02.TASK01"}`
		inspectDraftEdit(t, "plan", remove, strings.Replace(grant, "IMP-02", "IMP-01", 1), 64)
		removed, raw, receipt := publishDraftEdit(t, "plan", remove, grant, false)
		before := removed.Proposal.Files[0].Before
		if !strings.Contains(removed.Proposal.Files[0].After, "#### M02 Tasks\n\n#### M02 Validations") {
			t.Fatal("retiring the only task should leave one blank line between groups")
		}
		putFile(t, planDraftFile, strings.Replace(before, "M02.TASK01", "M02.TASK001", 1))
		recovered := reconcileDraftEdit(t, "plan", raw, removed.Review, receipt, 1)
		if !recovered.CheckOK || recovered.Effects[0].Status != "unknown" || recovered.Effects[0].Links[0].Status != "unknown" ||
			recovered.Effects[1].Status != "unknown" {
			t.Fatal(recovered)
		}
		putFile(t, planDraftFile, removed.Proposal.Files[0].After)
		v, _, _ = publishDraftEdit(t, "plan", `[{"op":"add","kind":"TASK","parent":"M02","text":"Write a guide."}]`,
			`{"op":"add","target":"TASK","selector":{"parent":"M02"}}`, true)
		if v.Proposal.Effects[0].ID != "M02.TASK02" || !strings.Contains(v.Proposal.Files[0].After, "- Retired: M02.TASK01") {
			t.Fatal(v)
		}
	})

	t.Run("shared decision numbers and preserved history", func(t *testing.T) {
		requirements := planAuthorProject(t, "- Retired: DEC-009\n\n")
		const fields = `"actor":"Design lead","date":"2026-12-18","source":"Design meeting","title":"Keep one clock.","why":"Avoid drift.","affects":["IMP-01"]`
		const decide = `{"op":"decide",` + fields + `}`
		const decideGrant = `{"op":"decide","target":"DEC","links":[{"relation":"Affects","id":"IMP-01"}]}`
		next := strings.Replace(`{"op":"supersede","id":"DEC-10",`+fields+`}`, "Keep one clock.", "Select the server.", 1)
		const grant = `{"op":"supersede","target":"DEC-10","links":[{"relation":"Supersedes","id":"DEC-10"},{"relation":"Affects","id":"IMP-01"}]}`
		out := inspectDraftEdit(t, "plan", "["+decide+","+next+"]", decideGrant+","+grant, 64)
		if !strings.Contains(out, "separate request") {
			t.Fatal(out)
		}
		v, _, _ := publishDraftEdit(t, "plan", "["+decide+"]", decideGrant, false)
		if v.Proposal.Effects[0].ID != "DEC-10" {
			t.Fatal(v)
		}
		before := readDraftFocus(t, "plan", "--item", "DEC-10").Item.Block
		publishDraftEdit(t, "plan", "["+next+"]", grant, false)
		f := readDraftFocus(t, "plan", "--item", "DEC-10")
		if f.Eligible || f.Item.Block != before || len(f.Item.Incoming) != 1 || f.Item.Incoming[0].ID != "DEC-11" {
			t.Fatal(f)
		}
		publishDraftEdit(t, "plan", `[{"op":"set-section","field":"decisions","old":"","new":"Use the authoritative clock."}]`,
			`{"op":"set-section","target":"decisions"}`, false)
		if readDraftFocus(t, "plan", "--item", "DEC-10").Item.Block != before {
			t.Fatal("narrative edit changed decision history")
		}
		assertFile(t, scopeFile, requirements)
		inspectDraftEdit(t, "plan", "["+next+"]", grant, 1)
		inspectDraftEdit(t, "plan", `[{"op":"replace","id":"DEC-10","old":"Keep one clock.","text":"Replace."}]`, grant, 64)
	})

	t.Run("unknown selectors and invalid coverage", func(t *testing.T) {
		planAuthorProject(t, "")
		for _, test := range []struct {
			request string
			code    int
		}{
			{strings.Replace(groupAdd, `"@expiry"`, `"@missing"`, 1), 64},
			{strings.Replace(groupAdd, "IMP-02", "AC-10", 1), 1},
			{strings.Replace(groupAdd, "AC-10", "IMP-02", 1), 1},
			{strings.Replace(groupAdd, "AC-10", "AC-99", 1), 1},
			{strings.Replace(groupAdd, `"criteria"`, `"impacts"`, 1), 64},
			{strings.Replace(groupAdd, "Prove expiry", "...", 1), 1},
			{strings.Replace(groupAdd, `"@expiry"`, `"M03"`, 1), 1},
			{`[{"op":"remove","id":"M01.VAL01","old":"..."}]`, 1},
			{`[{"op":"unlink","id":"M01.VAL01","target":"AC-10"}]`, 1},
			{`[{"op":"replace","id":"M01","old":"...","text":"Replace."}]`, 1},
			{`[{"op":"complete","id":"M01","old":"...","text":"Run."},{"op":"replace","id":"M01","old":"Run.","text":"Again."}]`, 64},
			{`[{"op":"link","id":"M01.TASK01","target":"IMP-01"},{"op":"unlink","id":"M01.TASK01","target":"IMP-01"}]`, 64},
		} {
			inspectDraftEdit(t, "plan", test.request, groupGrant, test.code)
		}
		inspectDraftEdit(t, "plan", groupAdd, strings.Replace(groupGrant, `"@expiry"`, `"M01"`, 1), 64)
		for _, kind := range []string{"execution", "review"} {
			putFile(t, workflowDir+kind+".md", "")
			if f := readDraftFocus(t, "plan", "--section", "summary"); f.Eligible || len(f.Reasons) == 0 {
				t.Fatal(f)
			}
			inspectDraftEdit(t, "plan", planSummary, summaryGrant, 1)
		}
	})

	t.Run("discover operations before project access", func(t *testing.T) {
		t.Chdir(t.TempDir())
		var v versionOutput
		if err := json.Unmarshal([]byte(cliResult(t, 0, "-C", "absent", "version", "--json")), &v); err != nil {
			t.Fatal(err)
		}
		for _, expects := range []struct {
			role, subject, action, field string
		}{
			{"plan", "M", "add", "text"}, {"plan", "TASK", "add", "impacts?"}, {"plan", "VAL", "add", "criteria"},
			{"plan", "DEC", "supersede", "source"}, {"research", "comparison", "set-section", "old"}, {"research", "REF", "complete", "revision"},
		} {
			if !slices.ContainsFunc(v.Authoring.Operations, func(o authorCapability) bool {
				return o.Role == expects.role && o.Subject == expects.subject && o.Action == expects.action && o.Default && o.Refusal != "" &&
					slices.Contains(o.Fields, expects.field) && (o.Subject != "VAL" || slices.Contains(o.Selector, "parent"))
			}) {
				t.Fatal(expects)
			}
		}
		assertMissing(t, "absent")
	})
}

func authorPlanOwnership(t *testing.T) {
	planAuthorProject(t, "")
	const newTask = `[{"op":"add","kind":"TASK","parent":"M01","text":"Check the deadline."}]`
	const grant = `{"op":"add","target":"TASK","selector":{"parent":"M01"}}`
	original := strings.Replace(readFile(t, planDraftFile), "#### M01 Validations", "##### Notes\n\nKeep these notes.\n\n#### M01 Validations", 1)
	putFile(t, planDraftFile, original)
	v, _, _ := publishDraftEdit(t, "plan", newTask, grant, false)
	expected := strings.Replace(original, "##### Notes", "- M01.TASK02: Check the deadline.\n\n##### Notes", 1)
	if v.Proposal.Files[0].After != expected {
		t.Fatal(v.Proposal.Files[0].After)
	}
	notes := strings.Replace(expected, "Check the deadline.", "Check the deadline.\n\n  Keep this too.", 1)
	putFile(t, planDraftFile, notes)
	inspectDraftEdit(t, "plan", `[{"op":"remove","id":"M01.TASK02","old":"Check the deadline."}]`,
		`{"op":"remove","target":"M01.TASK02"},{"op":"retire","target":"M01.TASK02"}`, 1)
	v, _, _ = publishDraftEdit(t, "plan", `[{"op":"replace","id":"M01.TASK02","old":"Check the deadline.","text":"Check the source."}]`,
		`{"op":"replace","target":"M01.TASK02"}`, false)
	if v.Proposal.Files[0].After != strings.Replace(notes, "Check the deadline.", "Check the source.", 1) {
		t.Fatal(v.Proposal.Files[0].After)
	}
}
