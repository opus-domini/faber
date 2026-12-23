package cli

import (
	"encoding/json"
	"maps"
	"os"
	"os/exec"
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
	plan := approveFixture(t, "plan")
	const file = workflowDir + "execution.md"
	requirements := cliResult(t, 0, "requirements", "show", workflowID)
	cliResult(t, 0, "execution", "new", workflowID)
	read := func() string { return cliResult(t, 0, "execution", "show", workflowID) }
	initial := read()
	if !strings.Contains(initial, "requirements.md "+digest(requirements)) || !strings.Contains(initial, "plan.md "+digest(plan)) {
		t.Fatal(initial)
	}
	event := func(code int, op, proof, id string, findings ...string) string {
		t.Helper()
		before := read()
		input := entryInput(t, op, proof, []string{id}, findings...)
		if code == 0 {
			recordInput(t, 0, input, "--dry-run")
			assertFile(t, file, before)
		}
		recordInput(t, code, input)
		if code != 0 {
			assertFile(t, file, before)
		}
		return read()
	}
	for _, invisible := range []string{"\u3164", "\u200b", "\ufe0f", "\u3164\n\n\u200b"} {
		event(1, "pass", invisible, "M01.VAL01")
	}
	event(0, "pass", "The first boundary check passed.", "M01.VAL01")
	cliResult(t, 0, "review", "new", workflowID)
	review, _, _ := applyReview(t, "EVAL-001", initialReview, initialReviewGrant)
	event(1, "reopen", "Unknown reference.", "M01.VAL01", "REV-002")
	event(0, "reopen", "Review reproduced the missed boundary.", "M01.VAL01", "REV-001")
	event(0, "pass", "The repaired clock test passed.", "M01.VAL01", "REV-001")
	recordInput(t, 0, `[{"op":"title","text":"The hour was wrong"},{"op":"correct","entries":["EV-003"],"findings":["REV-001"],"text":"The test ran at noon, not midnight."}]`)
	const observed = "The test preserved the joined sequence 👩\u200d💻."
	final := event(0, "observe", observed, "M01")
	assertFile(t, scopeFile, requirements)
	assertFile(t, workflowDir+"plan.md", plan)
	assertFile(t, reviewFile, review.Proposal.Files[0].After)
	var report spec.Report
	if err := json.Unmarshal([]byte(cliResult(t, 0, "status", workflowID, "--json")), &report); err != nil {
		t.Fatal(err)
	}
	events := report.Records[spec.Execution].Evidence
	want := []string{"Passed", "Reopened", "Passed", "Corrects", "Observed"}
	if len(events) != len(want) || !slices.Equal(events[2].Repairs, []string{"EV-002"}) || !slices.Equal(events[3].Outcomes[0].Entries, []string{"EV-003"}) || events[4].Outcomes[0].Text != observed {
		t.Fatal(events)
	}
	for i, e := range events {
		if len(e.Outcomes) != 1 || e.Outcomes[0].Word != want[i] || i > 0 && e.Line <= events[i-1].Line || i > 0 && i < 4 && !slices.Equal(e.Findings(), []string{"REV-001"}) {
			t.Fatal(events)
		}
	}
	if strings.Count(final, "- [x] ") != 1 || !strings.Contains(final, "- [x] M01.VAL01 ") || !slices.Equal(report.Records[spec.Review].Evaluations[0].Open, []string{"REV-001"}) {
		t.Fatal(final)
	}
	for _, path := range []string{scopeFile, workflowDir + "plan.md"} {
		if err := os.Link(path, "peer"); err != nil {
			t.Fatal(err)
		}
		recordInput(t, 1, entryInput(t, "observe", "A duplicate input name.", []string{"M01"}), "--dry-run")
		event(1, "observe", "A duplicate input name.", "M01")
		if err := os.Remove("peer"); err != nil {
			t.Fatal(err)
		}
		base := plan
		if path == scopeFile {
			base = requirements
		}
		putFile(t, path, base+"\nA changed input.\n")
		event(1, "observe", "A pin changed.", "M01")
		putFile(t, path, base)
	}
	// A removed event leaves a gap even if the current checkboxes still agree.
	start, end := strings.Index(final, "### EV-001"), strings.Index(final, "### EV-002")
	if start < 0 || end <= start {
		t.Fatal(final)
	}
	putFile(t, file, final[:start]+final[end:])
	event(1, "observe", "Cannot erase the first completion.", "M01")
	putFile(t, file, final)
	if err := os.Link(file, "evidence-copy"); err != nil {
		t.Fatal(err)
	}
	recordInput(t, 1, entryInput(t, "observe", "Do not replace an alias.", []string{"M01"}), "--dry-run")
	event(1, "observe", "Do not replace an alias.", "M01")
	assertFile(t, "evidence-copy", final)
}

// recordInput adds an entry to the execution of the workflow, from stdin.
func recordInput(t *testing.T, code int, input string, args ...string) {
	t.Helper()
	callEdit(t, code, input, append([]string{"execution", "record", workflowID, "--expect", digest(readFile(t, workflowDir+"execution.md")), "--input", "-", "--json"}, args...)...)
}

// recordEntry adds an entry with one operation.
func recordEntry(t *testing.T, code int, op, text string, ids ...string) {
	t.Helper()
	recordInput(t, code, entryInput(t, op, text, ids))
}

func entryInput(t *testing.T, op, text string, ids []string, findings ...string) string {
	t.Helper()
	line := map[string]any{"op": op, "ids": ids, "text": text}
	if len(findings) > 0 {
		line["findings"] = findings
	}
	data, err := json.Marshal([]map[string]any{{"op": "title", "text": "One result"}, line})
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestExecutionRequiresVisibleEntries(t *testing.T) {
	prepareWorkflow(t, false)
	approveFixture(t, "plan")
	cliResult(t, 0, "execution", "new", workflowID)
	const path = workflowDir + "execution.md"
	const proof = "The boundary check failed."
	recordEntry(t, 0, "observe", proof, "M01.TASK01")
	body := readFile(t, path)
	cliResult(t, 0, "review", "new", workflowID)
	request := strings.Replace(initialReview, `"evidence":"The request passed at noon."`,
		`"evidence":"The request passed at noon.","sources":["EV-001"]`, 1)
	grant := strings.Replace(initialReviewGrant, "set-result AC-01", "set-result AC-01 Cites=EV-001", 1)
	applyReview(t, "EVAL-001", request, grant)
	cliResult(t, 0, "review", "check", workflowID)

	for _, field := range []string{"One result", proof} {
		for _, hidden := range []string{"**...**", "<span hidden>Missing</span>", "<template>Missing</template>"} {
			bad := strings.Replace(body, field, hidden, 1)
			putFile(t, path, bad)
			cliResult(t, 1, "execution", "check", workflowID)
			cliResult(t, 1, "review", "check", workflowID)
			recordEntry(t, 1, "observe", "Later check.", "M01")
			assertFile(t, path, bad)
		}
	}
	putFile(t, path, body)
	recordEntry(t, 1, "observe", "<span hidden>Missing</span>", "M01")
	assertFile(t, path, body)
	recordEntry(t, 0, "observe", "`<span hidden>` stays visible in code.", "M01")
	cliResult(t, 0, "review", "check", workflowID)
}

// A request that is not the one Faber documents never reaches the record.
func TestExecutionInputIsStrict(t *testing.T) {
	prepareWorkflow(t, false)
	approveFixture(t, "plan")
	cliResult(t, 0, "execution", "new", workflowID)
	const path = workflowDir + "execution.md"
	before := readFile(t, path)
	for _, input := range []string{
		"", "[]", "{}", "null", `[{"op":"title"}]`, `[{"op":"title","text":"A"},{"op":"pass","ids":"M01.VAL01","text":"Ran."}]`,
		`[{"op":"title","text":"A"},{"op":"pass","ids":["M01.VAL01"],"evidence":"Ran."}]`,
		`[{"op":"title","text":"A"},{"op":"pass","ids":["M01.VAL01"],"text":"Ran.","text":"Ran twice."}]`,
		`[{"op":"title","text":"A"},{"op":"complete","ids":["M01.VAL01"],"text":"Ran."}]`,
		`[{"op":"pass","ids":["M01.VAL01"],"text":"Ran."}]`,
	} {
		recordInput(t, 64, input)
		assertFile(t, path, before)
	}
	cliResult(t, 64, "execution", "record", workflowID, "--expect", digest(before))
	cliResult(t, 64, "execution", "record", workflowID, "--expect", digest(before), "--input", "entry.json")
	callEdit(t, 64, `[{"op":"title","text":"A"},{"op":"observe","ids":["M01"],"text":"Ran."}]`, "execution", "record", workflowID, "--input", "-", "--json")
	assertFile(t, path, before)
}

// The revision comes from Git and says when the project holds more than the commit.
func TestExecutionNamesTheRevision(t *testing.T) {
	prepareWorkflow(t, false)
	approveFixture(t, "plan")
	cliResult(t, 0, "execution", "new", workflowID)
	revision := func() string {
		t.Helper()
		recordEntry(t, 0, "observe", "Ran.", "M01")
		var report spec.Report
		if err := json.Unmarshal([]byte(cliResult(t, 0, "status", workflowID, "--json")), &report); err != nil {
			t.Fatal(err)
		}
		entries := report.Records[spec.Execution].Evidence
		return entries[len(entries)-1].Revision
	}
	if got := revision(); got != "" {
		t.Fatalf("a project without Git recorded %q", got)
	}
	gitRun(t, "init", "-q")
	commitAll(t)
	out, err := exec.CommandContext(t.Context(), "git", "rev-parse", "--short", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	head := strings.TrimSpace(string(out))
	// The entry above already changed a record, which is no change of the project.
	if got := revision(); got != head {
		t.Fatalf("want %s, got %q", head, got)
	}
	putFile(t, "new.txt", "A change.\n")
	if got := revision(); got != head+", uncommitted" {
		t.Fatalf("want %s and the change, got %q", head, got)
	}
}

func testAuthorEventAlias(t *testing.T) {
	prepareWorkflow(t, false)
	approveFixture(t, "plan")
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
	want := map[string]bool{"title": true, "text": true, "done": true, "pass": true, "fail": true, "reopen": true, "observe": true, "limit": true, "lift": true, "correct": true}
	complete, reassess := false, false
	for _, capability := range version.Authoring.Operations {
		switch capability.Command {
		case "execution record":
			if capability.Role != "execution" || !want[capability.Action] || !capability.Default || capability.Phase != "execution" || len(capability.Fields) == 0 {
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
