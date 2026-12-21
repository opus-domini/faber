package cli

import (
	"encoding/json"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/spec"
)

// Verify the installed execution verbs separately from review authority.
// A repair is evidence for a reviewer, never a resolution by the executor.
func TestAuthorExecution(t *testing.T) {
	t.Run("capabilities before project access", testRoundCapabilities)
	t.Run("aliases in other records", testAuthorEventAlias)
	prepareWorkflow(t, false)
	plan := approveFixture(t, workflowID, "plan")
	const file = workflowDir + "execution.md"
	requirements := cliResult(t, 0, "requirements", "show", workflowID)
	cliResult(t, 0, "execution", "new", workflowID)
	read := func() string { return cliResult(t, 0, "execution", "show", workflowID) }
	initial := read()
	if !strings.Contains(initial, "requirements.md "+digest(requirements)) || !strings.Contains(initial, "plan.md "+digest(plan)) {
		t.Fatal(initial)
	}
	event := func(code int, proof string, args ...string) string {
		t.Helper()
		before := read()
		call := append([]string{"execution", "record", workflowID, "--expect", digest(before), "--phase", "local", "--revision", "checked diff", "--evidence", proof, "--json"}, args...)
		if code == 0 {
			cliResult(t, 0, append(call, "--dry-run")...)
			assertFile(t, file, before)
		}
		cliResult(t, code, call...)
		if code != 0 {
			assertFile(t, file, before)
		}
		return read()
	}
	for _, invisible := range []string{"\u3164", "\u200b", "\ufe0f", "\u3164\n\n\u200b"} {
		event(64, invisible, "--done", "M01.VAL01")
	}
	event(0, "The first boundary check passed.", "--done", "M01.VAL01")
	cliResult(t, 0, "review", "new", workflowID)
	review, _, _ := applyReview(t, "EVAL-001", initialReview, initialReviewGrant)
	event(1, "Unknown reference.", "--reopen", "M01.VAL01", "--finding", "REV-002")
	event(0, "Review reproduced the missed boundary.", "--reopen", "M01.VAL01", "--finding", "REV-001")
	event(0, "The repaired clock test passed.", "--done", "M01.VAL01", "--finding", "REV-001")
	event(0, "The test ran at noon, not midnight.", "--correct", "EV-003", "--finding", "REV-001")
	const observed = "The test preserved the joined sequence 👩\u200d💻."
	final := event(0, observed, "--observe", "M01")
	assertFile(t, scopeFile, requirements)
	assertFile(t, workflowDir+"plan.md", plan)
	assertFile(t, reviewFile, review.Proposal.Files[0].After)
	var report spec.Report
	if err := json.Unmarshal([]byte(cliResult(t, 0, "status", workflowID, "--json")), &report); err != nil {
		t.Fatal(err)
	}
	events := report.Records[spec.Execution].Evidence
	want := []string{"Completed", "Reopened", "Completed", "Corrected", "Observed"}
	if len(events) != len(want) || events[3].Corrects != "EV-003" || events[0].Text != "The first boundary check passed." || events[2].Text != "The repaired clock test passed." || events[4].Text != observed {
		t.Fatal(events)
	}
	for i, e := range events {
		if e.Group != "M01" || e.Action != want[i] || i > 0 && e.Line <= events[i-1].Line ||
			i > 0 && i < 4 && !slices.Equal(e.Findings, []string{"REV-001"}) {
			t.Fatal(events)
		}
	}
	if strings.Count(final, "- [x] ") != 1 || !strings.Contains(final, "- [x] [M01.VAL01]") || !slices.Equal(report.Records[spec.Review].Evaluations[0].Open, []string{"REV-001"}) {
		t.Fatal(final)
	}
	for _, path := range []string{scopeFile, workflowDir + "plan.md"} {
		if err := os.Link(path, "peer"); err != nil {
			t.Fatal(err)
		}
		event(1, "A duplicate input name.", "--observe", "M01", "--dry-run")
		event(1, "A duplicate input name.", "--observe", "M01")
		if err := os.Remove("peer"); err != nil {
			t.Fatal(err)
		}
		base := plan
		if path == scopeFile {
			base = requirements
		}
		putFile(t, path, base+"\nA changed input.\n")
		event(1, "A pin changed.", "--observe", "M01")
		putFile(t, path, base)
	}
	// A removed event leaves a gap even if the current checkboxes still agree.
	start, end := strings.Index(final, "#### EV-001"), strings.Index(final, "#### EV-002")
	if start < 0 || end <= start {
		t.Fatal(final)
	}
	putFile(t, file, final[:start]+final[end:])
	event(1, "Cannot erase the first completion.", "--observe", "M01")
	putFile(t, file, final)
	if err := os.Link(file, "evidence-copy"); err != nil {
		t.Fatal(err)
	}
	event(1, "Do not replace an alias.", "--observe", "M01", "--dry-run")
	event(1, "Do not replace an alias.", "--observe", "M01")
	assertFile(t, "evidence-copy", final)
}

func TestExecutionRequiresVisibleEventFields(t *testing.T) {
	prepareWorkflow(t, false)
	approveFixture(t, workflowID, "plan")
	cliResult(t, 0, "execution", "new", workflowID)
	const path = workflowDir + "execution.md"
	const proof = "The boundary check failed."
	cliResult(t, 0, "execution", "record", workflowID, "--expect", digest(readFile(t, path)),
		"--phase", "local", "--revision", "diff A", "--done", "M01.TASK01", "--evidence", proof)
	body := readFile(t, path)
	cliResult(t, 0, "review", "new", workflowID)
	request := strings.Replace(initialReview, `"evidence":"The request passed at noon."`,
		`"evidence":"The request passed at noon.","sources":["EV-001"]`, 1)
	grant := strings.Replace(initialReviewGrant, "set-result AC-01", "set-result AC-01 Cites=EV-001", 1)
	applyReview(t, "EVAL-001", request, grant)
	cliResult(t, 0, "review", "check", workflowID)

	for _, field := range []string{"local", "diff A", proof} {
		for _, hidden := range []string{"**...**", "<span hidden>Missing</span>", "<template>Missing</template>"} {
			bad := strings.Replace(body, field, hidden, 1)
			putFile(t, path, bad)
			cliResult(t, 1, "execution", "check", workflowID)
			cliResult(t, 1, "review", "check", workflowID)
			cliResult(t, 1, "execution", "record", workflowID, "--expect", digest(bad),
				"--phase", "local", "--revision", "diff B", "--observe", "M01", "--evidence", "Later check.")
			assertFile(t, path, bad)
		}
	}

	// The CLI escapes literal markup, so those characters remain visible.
	putFile(t, path, body)
	const literal = "<span hidden>Missing</span>"
	cliResult(t, 0, "execution", "record", workflowID, "--expect", digest(body),
		"--phase", "**...**", "--revision", "<!-- diff B -->", "--observe", "M01", "--evidence", literal)
	var report spec.Report
	raw := cliResult(t, 0, "status", workflowID, "--json")
	if err := json.Unmarshal([]byte(raw), &report); err != nil {
		t.Fatal(err)
	}
	events := report.Records[spec.Execution].Evidence
	if len(events) != 2 || events[1].Text != literal || events[1].Phase != "**...**" || events[1].Revision != "<!-- diff B -->" {
		t.Fatal("lost literal execution text", events)
	}
	cliResult(t, 0, "review", "check", workflowID)
}

func testAuthorEventAlias(t *testing.T) {
	prepareWorkflow(t, false)
	approveFixture(t, workflowID, "plan")
	for _, path := range []string{scopeFile, workflowDir + "plan.md", ".faber.json"} {
		if err := os.Link(path, "peer"); err != nil {
			t.Fatal(err)
		}
		before := projectTree(t)
		for _, kind := range []string{"execution", "review"} {
			cliResult(t, 1, kind, "new", workflowID, "--dry-run")
			cliResult(t, 1, kind, "new", workflowID)
		}
		if !maps.Equal(before, projectTree(t)) {
			t.Fatal("aliased input changed the project", path)
		}
		if err := os.Remove("peer"); err != nil {
			t.Fatal(err)
		}
	}
}

func testRoundCapabilities(t *testing.T) {
	t.Chdir(t.TempDir())
	var version versionOutput
	if err := json.Unmarshal([]byte(cliResult(t, 0, "-C", "missing", "version", "--json")), &version); err != nil {
		t.Fatal(err)
	}
	assertMissing(t, "missing")
	for _, command := range []string{"execution record", "review show", "review reassess", "review edit", "review reconcile"} {
		if !slices.Contains(version.Capabilities, command) {
			t.Fatal(command)
		}
	}
	want := map[string]bool{"done": true, "reopen": true, "observe": true, "correct": true}
	complete, reassess := false, false
	for _, capability := range version.Authoring.Operations {
		switch capability.Command {
		case "execution record":
			if capability.Role != "execution" || !want[capability.Action] || !capability.Default || capability.Phase != "execution" || !slices.Contains(capability.Fields, "evidence") || !slices.Contains(capability.Fields, "expect") {
				t.Fatal(capability)
			}
			delete(want, capability.Action)
		case "review reassess":
			reassess = capability.Role == "review" && capability.Phase == "complete" && capability.Default
		case "review edit":
			if capability.Role != "review" || capability.Phase != "pending" || !capability.Default || !slices.Equal(capability.Selector, []string{"round"}) {
				t.Fatal(capability)
			}
			adding := capability.Action == "add-finding"
			if slices.Contains(capability.Fields, "old") == adding {
				t.Fatal(capability)
			}
			if adding && (!slices.Equal(capability.Relations, []string{"Cites"}) || !strings.Contains(capability.Refusal, "Omit old")) {
				t.Fatal(capability)
			}
			complete = complete || capability.Action == "complete" && capability.Subject == "EVAL"
		}
	}
	if !complete || !reassess || len(want) > 0 {
		t.Fatal("missing operations", complete, reassess, want)
	}
}
