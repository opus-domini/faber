package cli

import (
	"strings"
	"testing"
)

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
	const first = "- FINAL01: Verify all criteria against the final revision"
	const path = workflowDir + "plan.md"
	putFile(t, path, strings.Replace(plan, first, "<div hidden>\n\n"+first+"\n\n</div>", 1))
	if out := cliResult(t, 1, "plan", "check", workflowID); !strings.Contains(out, "FINAL01") {
		t.Fatal(out)
	}
	// A mark left open would hide what the evidence copies after the title.
	putFile(t, path, strings.Replace(plan, first, first+" <span hidden>", 1))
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
