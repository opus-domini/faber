package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestReviewVisibleNarrative(t *testing.T) {
	prepareWorkflow(t, false)
	cliResult(t, 0, "review", "new", workflowID)
	const hidden = "<div hidden>\n\nChecked the boundary.\n\n</div>"
	const round = "EVAL-001"
	empty := []string{hidden, "~~~\nChecked the boundary.\n~~~", "<div>Checked the boundary.</div>", "# Heading alone",
		"> # Quoted title", "- # Listed title", "> Quoted title\n> ==="}
	for _, only := range empty {
		encoded, err := json.Marshal(only)
		if err != nil {
			t.Fatal(err)
		}
		for _, text := range []string{
			strings.Replace(initialReview, `"Checked the exact boundary."`, string(encoded), 1),
			strings.Replace(initialReview, `"severity":"MAJOR","evidence":"The request passed at noon."`, `"severity":"MAJOR","evidence":`+string(encoded), 1),
		} {
			if out := reviewPreview(t, 64, text, reviewGrant(t, round, initialReviewGrant)); !strings.Contains(out, "visible prose") {
				t.Fatal(out)
			}
		}
	}

	v, _, _ := applyReview(t, round, initialReviewDraft+"]", initialReviewFields+",index EVAL-001")
	draft := v.Proposal.Files[0].After
	const complete = `[{"op":"complete","round":"EVAL-001","old":"","verdict":"CHANGES_REQUESTED"}]`
	grant := reviewGrant(t, round, "complete EVAL-001,index EVAL-001")
	for _, only := range empty {
		putFile(t, reviewFile, strings.Replace(draft, "Checked the exact boundary.", only, 1))
		f := selectedReview(t, "--round", round, "--item", "verification")
		if f.Pending == nil || f.Pending.Fields[0].Complete || f.Latest != nil {
			t.Errorf("accepted %q as verification: %+v", only, f.Pending)
		}
		reviewPreview(t, 1, complete, grant)
		putFile(t, reviewFile, strings.Replace(readFile(t, reviewFile), "**Verdict** PENDING", "**Verdict** CHANGES_REQUESTED", 1))
		if f = selectedReview(t, "--index"); f.Pending == nil || f.Latest != nil {
			t.Errorf("a handwritten verdict promoted %q: %+v", only, f)
		}
	}
	putFile(t, reviewFile, strings.Replace(draft, "Checked the exact boundary.", hidden+"\n\n<!-- note -->\n\n> # Output\n>\n> The command printed `<div hidden>`.", 1))
	applyReview(t, round, complete, "complete EVAL-001,index EVAL-001")
	cliResult(t, 0, "review", "check", workflowID)
}

func TestReviewVisibleMetadata(t *testing.T) {
	prepareWorkflow(t, false)
	cliResult(t, 0, "review", "new", workflowID)
	v, _, _ := applyReview(t, "EVAL-001", initialReview, initialReviewGrant)
	body := v.Proposal.Files[0].After
	for label, value := range map[string]string{"- **Revision** ": "diff A", "- **Verdict** ": "CHANGES_REQUESTED"} {
		for _, hidden := range []string{
			label + "<span hidden>" + value + "</span>",
			label + "<!-- " + value + " -->",
			"<!-- " + label + value + " -->",
		} {
			putFile(t, reviewFile, strings.Replace(body, label+value, hidden, 1))
			if out := cliResult(t, 1, "review", "check", workflowID); strings.Contains(out, "Unknown verdict") {
				continue
			}
			if f := selectedReview(t, "--index"); f.Latest != nil || f.Pending == nil {
				t.Errorf("hidden %q completed the review: %+v", hidden, f)
			}
		}
		putFile(t, reviewFile, strings.Replace(body, label+value, "\n<div hidden>\n\n"+label+value+"\n\n</div>\n", 1))
		if out := cliResult(t, 1, "review", "check", workflowID); !strings.Contains(out, "at the top, with the other fields") {
			t.Fatal(out)
		}
	}
	for _, heading := range []string{"## EVAL-001", "### 2. Verification by Axis", "#### REV-001: Deadline accepted [MAJOR]"} {
		putFile(t, reviewFile, strings.Replace(body, heading, "<div hidden>\n\n"+heading+"\n\n</div>", 1))
		cliResult(t, 1, "review", "check", workflowID)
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
	cliResult(t, 0, "execution", "record", workflowID, "--expect", digest(readFile(t, execution)),
		"--phase", "local", "--revision", "diff A", "--done", "FINAL01", "--evidence", proof)
	body := readFile(t, execution)
	putFile(t, execution, strings.Replace(body, proof, "<span hidden>First\n\n"+proof+"\n\nLast</span>", 1))
	cliResult(t, 1, "execution", "check", workflowID)
	putFile(t, execution, body)
	cliResult(t, 0, "execution", "check", workflowID)
}

func TestReviewKeepsNextRoundVisible(t *testing.T) {
	prepareWorkflow(t, false)
	cliResult(t, 0, "review", "new", workflowID)
	const round = "EVAL-001"
	grant := reviewGrant(t, round, initialReviewGrant)
	for _, open := range []string{`Fix the boundary. <span hidden>`, `Fix the boundary.\n\n~~~\nChecked.`} {
		reviewPreview(t, 64, strings.Replace(initialReview, "Fix the boundary.", open, 1), grant)
	}
	// The same boundary matters when a reviewer typed the last section
	// before asking for an otherwise valid completion.
	v, _, _ := applyReview(t, round, initialReviewDraft+"]", initialReviewFields+",index EVAL-001")
	const complete = `[{"op":"complete","round":"EVAL-001","old":"","verdict":"CHANGES_REQUESTED"}]`
	const finish = "complete EVAL-001,index EVAL-001"
	for _, open := range []string{"<span hidden>", "~~~\nCommands ran.", "<!-- a note"} {
		putFile(t, reviewFile, v.Proposal.Files[0].After+"\n"+open+"\n")
		if f := selectedReview(t, "--round", round, "--item", "next"); f.Pending == nil || f.Pending.Fields[0].Complete {
			t.Errorf("open markup in %q was reported complete: %+v", open, f)
		}
		reviewPreview(t, 1, complete, reviewGrant(t, round, finish))
	}
	putFile(t, reviewFile, v.Proposal.Files[0].After+"\n~~~\n<span hidden>\n~~~\n\n<!-- note -->\n")
	result, _, _ := applyReview(t, round, complete, finish)
	body := result.Proposal.Files[0].After
	cliResult(t, 0, "review", "reassess", workflowID, "--phase", "local", "--revision", "diff B", "--expect", digest(body))
	f := selectedReview(t, "--index")
	if f.Latest == nil || f.Latest.ID != round || f.Pending == nil || f.Pending.ID != "EVAL-002" {
		t.Fatal(f)
	}
}
