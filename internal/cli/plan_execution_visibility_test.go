package cli

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestPlanLinkDraftPlaceholder(t *testing.T) {
	planAuthorProject(t, "")
	const input = `[{"op":"link","id":"M01.TASK01","target":"IMP-01"}]`
	const grant = `{"op":"link","target":"M01.TASK01","links":[{"relation":"Addresses","id":"IMP-01"}]}`
	publishDraftEdit(t, "plan", input, grant, false)
	task := readDraftFocus(t, "plan", "--item", "M01.TASK01").Item
	if task.Complete || task.Text != "..." || len(task.Links) != 1 || task.Links[0].ID != "IMP-01" {
		t.Fatal(task)
	}
}

func TestPlanDescriptionVisibility(t *testing.T) {
	planAuthorProject(t, "")
	publishDraftEdit(t, "plan", planSummary, summaryGrant, false)
	publishDraftEdit(t, "plan", planFill, planFillGrant, true)
	base := readFile(t, planDraftFile)
	defineImage := func(plan string) string {
		return strings.Replace(plan, "Use one deadline.", "Use one deadline.\n\n[image]: clock.png", 1)
	}
	for _, id := range []string{"M01", "M01.TASK01", "M01.VAL01", "M01.CLOSE01", "FINAL01"} {
		t.Run(id, func(t *testing.T) {
			putFile(t, planDraftFile, base)
			old := readDraftFocus(t, "plan", "--item", id).Item.Text
			input := fmt.Sprintf(`[{"op":"replace","id":%q,"old":%q,"text":"![clock][image]"}]`, id, old)
			grant := fmt.Sprintf(`{"op":"replace","target":%q}`, id)
			p, raw, receipt := publishDraftEdit(t, "plan", input, grant, true)
			putFile(t, planDraftFile, defineImage(readFile(t, planDraftFile)))
			r := reconcileDraftEdit(t, "plan", raw, p.Review, receipt, 1)
			if r.CheckOK || r.Effects[0].Status != draftDifferent {
				t.Errorf("lost the description of %s, got %s", id, r.Effects[0].Status)
			}
			putFile(t, planDraftFile, defineImage(base))
			inspectDraftEdit(t, "plan", input, grant, 1)
			publishDraftEdit(t, "plan", strings.Replace(input, "![clock]", "Check the time. ![clock]", 1), grant, true)
		})
	}
}

func TestDraftSectionVisibility(t *testing.T) {
	for _, tc := range []struct{ kind, field, text string }{
		{"plan", "summary", "Use one deadline."},
		{"research", "question", "Which clock?"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			if tc.kind == "plan" {
				planAuthorProject(t, "")
				publishDraftEdit(t, "plan", planSummary, summaryGrant, false)
				publishDraftEdit(t, "plan", planFill, planFillGrant, true)
			} else {
				researchLinkProject(t)
			}
			const value = "Confirm the deadline."
			input := fmt.Sprintf(`[{"op":"set-section","field":%q,"old":%q,"new":%q}]`, tc.field, tc.text, value)
			grant := fmt.Sprintf(`{"op":"set-section","target":%q}`, tc.field)
			preview, raw, receipt := publishDraftEdit(t, tc.kind, input, grant, true)
			file := preview.Proposal.Files[0]
			for _, hidden := range []string{"**...**", "<span hidden>Draft</span>", "&#x3164;"} {
				putFile(t, file.Path, strings.Replace(file.After, value, hidden, 1))
				f := readDraftFocus(t, tc.kind, "--section", tc.field)
				if f.State != "partial" || f.Item.Text != hidden || f.Item.Complete {
					t.Errorf("unexpected section for %q: %+v", hidden, f.Item)
				}
			}

			// A peer can hide a passage without changing its selected bytes.
			body := strings.NewReplacer("## 1.", "<div hidden>\n\n## 1.", "## 2.", "</div>\n\n## 2.").Replace(file.After)
			putFile(t, file.Path, body)
			index := readDraftFocus(t, tc.kind, "--index")
			if !slices.ContainsFunc(*index.Items, func(item draftSummary) bool { return item.ID == tc.field && !item.Complete }) {
				t.Fatal(index)
			}
			result := reconcileDraftEdit(t, tc.kind, raw, preview.Review, receipt, 1)
			if result.Effects[0].Status != draftDifferent {
				t.Fatal(result.Effects)
			}
			change := fmt.Sprintf(`[{"op":"set-section","field":%q,"old":%q,"new":"Test the deadline."}]`, tc.field, value)
			inspectDraftEdit(t, tc.kind, change, grant, 1)
		})
	}
}

func TestPlanKeepsExecutionVisible(t *testing.T) {
	planAuthorProject(t, "")
	publishDraftEdit(t, "plan", planSummary, summaryGrant, false)
	publishDraftEdit(t, "plan", planFill, planFillGrant, true)
	const replace = `[{"op":"replace","id":"FINAL03","old":"Inspect the docs.","text":"Inspect the docs. <span hidden>"}]`
	const grant = `{"op":"replace","target":"FINAL03"}`
	inspectDraftEdit(t, "plan", replace, grant, 1)

	// The last title is copied into execution.md immediately before
	// evidence. It must leave the next event visible even in a manual plan.
	body := strings.Replace(readFile(t, planDraftFile), "- **Delivers** Late orders stay out.\n\n", "", 1)
	for _, tc := range []struct{ id, title string }{
		{"M01", "Enforce expiry"}, {"M01.TASK01", "Set one deadline."}, {"FINAL03", "Inspect the docs."},
	} {
		putFile(t, planDraftFile, body)
		field := readDraftFocus(t, "plan", "--item", tc.id).Item
		putFile(t, planDraftFile, strings.Replace(body, field.Block, "<div hidden>\n\n"+field.Block+"\n\n</div>", 1))
		input := fmt.Sprintf(`[{"op":"replace","id":%q,"old":%q,"text":"Test the examples."}]`, tc.id, tc.title)
		out := inspectDraftEdit(t, "plan", input, strings.Replace(grant, "FINAL03", tc.id, 1), 1)
		if !strings.Contains(out, "not visible") {
			t.Fatal(out)
		}
	}
	putFile(t, planDraftFile, strings.Replace(body, "Inspect the docs.", "Inspect the docs. <span hidden>", 1))
	if out := cliResult(t, 1, "plan", "check", workflowID); !strings.Contains(out, "FINAL03") {
		t.Fatal(out)
	}
	putFile(t, planDraftFile, body)
	publishDraftEdit(t, "plan", strings.Replace(replace, "<span hidden>", "<span hidden>note</span>", 1), grant, true)
	approveFixture(t, "plan")
	cliResult(t, 0, "execution", "new", workflowID)
	recordEntry(t, 0, "pass", "The examples ran.", "FINAL03")
	cliResult(t, 0, "execution", "check", workflowID)
}

func TestExecutionKeepsEventsVisible(t *testing.T) {
	prepareWorkflow(t, false)
	approveFixture(t, "plan")
	cliResult(t, 0, "execution", "new", workflowID)
	const file = workflowDir + "execution.md"
	const first, last = "The examples ran.", "The test passed."
	recordEntry(t, 0, "observe", first, "FINAL")
	recordEntry(t, 0, "pass", last, "FINAL01")
	body := readFile(t, file)
	for _, broken := range []string{
		strings.NewReplacer("# Execution —", "# Execution — <span hidden>", first, "</span> "+first).Replace(body),
		strings.NewReplacer(first, first+" <span hidden>", last, "</span> "+last).Replace(body),
		strings.Replace(body, last, last+" <span hidden>", 1),
	} {
		putFile(t, file, broken)
		cliResult(t, 1, "execution", "check", workflowID)
		if out := cliResult(t, 0, "status", workflowID, "--summary", "--json"); !strings.Contains(out, `"open_items": null`) {
			t.Fatal(out)
		}
		recordEntry(t, 1, "observe", "Later check.", "FINAL")
		assertFile(t, file, broken)
	}
}

// The fields that point to another record take one value. Any other would send
// a reader to a file that this one does not follow.
func TestRecordLinks(t *testing.T) {
	prepareWorkflow(t, false)
	approveFixture(t, "plan")
	cliResult(t, 0, "execution", "new", workflowID)
	cliResult(t, 0, "review", "new", workflowID)
	for kind, names := range map[string][]string{"plan": {"requirements"}, "execution": {"plan", "requirements"}, "review": {"requirements"}} {
		path := workflowDir + kind + ".md"
		body := readFile(t, path)
		for _, name := range names {
			field := "- **" + strings.ToUpper(name[:1]) + name[1:] + "** "
			link := "[" + name + ".md](" + name + ".md)"
			for _, other := range []string{name + ".md", "[" + name + ".md](../01-other/" + name + ".md)", "[Read it](" + name + ".md)", link + " and more"} {
				replaceOnce(t, path, field+link+"\n", field+other+"\n")
				if out := cliResult(t, 1, kind, "check", workflowID); !strings.Contains(out, "Expected "+field+link) {
					t.Errorf("%s accepted %q\n%s", kind, other, out)
				}
				putFile(t, path, body)
			}
		}
	}
}

func TestVisibleFinalChecksAndEvidence(t *testing.T) {
	plan := prepareWorkflow(t, false)
	const first = "- FINAL01: Verify all criteria against the final revision."
	const path = workflowDir + "plan.md"
	putFile(t, path, strings.Replace(plan, first, "<div hidden>\n\n"+first+"\n\n</div>", 1))
	if out := cliResult(t, 1, "plan", "check", workflowID); !strings.Contains(out, "FINAL01") {
		t.Fatal(out)
	}
	putFile(t, path, plan)
	approveFixture(t, "plan")
	cliResult(t, 0, "execution", "new", workflowID)
	const execution = workflowDir + "execution.md"
	const proof = "The request was rejected."
	recordEntry(t, 0, "pass", proof, "FINAL01")
	body := readFile(t, execution)
	putFile(t, execution, strings.Replace(body, proof, "<span hidden>First\n\n"+proof+"\n\nLast</span>", 1))
	cliResult(t, 1, "execution", "check", workflowID)
	putFile(t, execution, body)
	cliResult(t, 0, "execution", "check", workflowID)
}
