package cli

import (
	"encoding/json"
	"maps"
	"os/exec"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/spec"
)

const (
	reviewFile       = workflowDir + "review.md"
	requestedChanges = `[{"op":"title","text":"The deadline itself is accepted"},{"op":"verdict","text":"CHANGES_REQUESTED"},
{"op":"limit","text":"One time zone."},
{"op":"finding","ids":["REV-001"],"severity":"MAJOR","title":"Deadline accepted","where":"expiry.sh:3","text":"The request passed at noon.","fix":"Compare the hour."},
{"op":"fail","ids":["AC-01"],"findings":["REV-001"],"text":"The request at noon was accepted."},
{"op":"pass","ids":["AC-02"],"text":"The late request was refused."},
{"op":"checks","text":"I asked at noon."}]`
	approvedRepair = `[{"op":"title","text":"The deadline itself is refused"},{"op":"verdict","text":"APPROVED"},
{"op":"resolve","ids":["REV-001"],"text":"The request at noon is refused."},
{"op":"pass","ids":["AC-01"],"text":"Three requests around noon."},
{"op":"carry","ids":["AC-02"],"text":"The day comparison did not change."},
{"op":"checks","text":"I asked at noon again."}]`
)

// startReading returns what a reviewer keeps before reading anything else.
func startReading(t *testing.T) string {
	t.Helper()
	var s sessionReport
	raw := cliResult(t, 0, "status", workflowID, "--summary", "--json")
	if err := json.Unmarshal([]byte(raw), &s); err != nil || s.Project == "" {
		t.Fatal(err, raw)
	}
	return s.Project
}

// evaluate records an evaluation of the project as it is. Nothing but
// review.md may change, and only on success.
func evaluate(t *testing.T, code int, input string, args ...string) spec.Edit {
	t.Helper()
	return evaluateFrom(t, code, startReading(t), input, args...)
}

func evaluateFrom(t *testing.T, code int, project, input string, args ...string) spec.Edit {
	t.Helper()
	before := projectTree(t)
	body := readFile(t, reviewFile)
	raw := callEdit(t, code, input, append([]string{"review", "record", workflowID, "--expect", digest(body), "--read", project, "--input", "-", "--json"}, args...)...)
	var edit spec.Edit
	if code == 0 {
		if err := json.Unmarshal([]byte(raw), &edit); err != nil || edit.Path != reviewFile || edit.Before != digest(body) {
			t.Fatal(err, raw)
		}
	}
	after := projectTree(t)
	if code != 0 || edit.DryRun {
		if !maps.Equal(before, after) {
			t.Fatal("a refusal or a dry run changed the project")
		}
		return edit
	}
	got := readFile(t, reviewFile)
	_, old, _ := strings.Cut(body, "\n## 2. ")
	if edit.After != digest(got) || !strings.HasSuffix(got, edit.Appended) || !strings.Contains(got, "\n## 2. "+old) {
		t.Fatal("the evaluation changed an earlier one", got)
	}
	for path := range before {
		if before[path] != after[path] && !strings.HasSuffix(path, "/review.md") {
			t.Fatal("changed", path)
		}
	}
	return edit
}

func TestReviewRecord(t *testing.T) {
	prepareWorkflow(t, false)
	cliResult(t, 0, "review", "new", workflowID)
	cliResult(t, 1, "review", "check", workflowID)
	if first, second := evaluate(t, 0, requestedChanges, "--dry-run"), evaluate(t, 0, requestedChanges); first.After != second.After || first.Appended != second.Appended {
		t.Fatal("the preview is not what was recorded", first, second)
	}
	cliResult(t, 0, "review", "check", workflowID)
	evaluate(t, 1, strings.Replace(approvedRepair, `"APPROVED"`, `"BLOCKED"`, 1))
	evaluate(t, 1, strings.Replace(approvedRepair, `{"op":"resolve","ids":["REV-001"],"text":"The request at noon is refused."},`, "", 1))
	evaluate(t, 0, approvedRepair)
	var f spec.ReviewFocus
	if err := json.Unmarshal([]byte(cliResult(t, 0, "review", "show", workflowID, "--index", "--json")), &f); err != nil ||
		len(f.Evaluations) != 2 || f.Evaluations[1].Verdict != "APPROVED" || f.NextFinding != "REV-002" || f.Criteria[1].Evaluation != "EVAL-001" {
		t.Fatalf("%+v %v", f, err)
	}
	// A person reads the same in columns.
	index := cliResult(t, 0, "review", "show", workflowID, "--index")
	for _, want := range []string{
		"Faber review show · " + workflowID + "\n  " + reviewFile + "  recognized  sha256:",
		"EVAL-001  " + today() + "  CHANGES_REQUESTED  The deadline itself is accepted\n",
		"REV-001  MAJOR  Resolved  EVAL-002  Deadline accepted\n",
		"AC-02  Passed  EVAL-001\n", "  Next finding  REV-002\n",
	} {
		if !strings.Contains(index, want) {
			t.Errorf("no %q in\n%s", want, index)
		}
	}
	item := cliResult(t, 0, "review", "show", workflowID, "--item", "REV-001")
	for _, want := range []string{"##### REV-001\n", "The request passed at noon.\n", "EVAL-001  Failed    The request at noon was accepted.\n", "EVAL-002  Resolved  The request at noon is refused.\n"} {
		if !strings.Contains(item, want) {
			t.Errorf("no %q in\n%s", want, item)
		}
	}
	if out := cliResult(t, 0, "review", "show", workflowID, "--item", "AC-02"); !strings.Contains(out, "EVAL-002  Carried from EVAL-001  ") {
		t.Fatal(out)
	}
	for _, args := range [][]string{{"--index", "--item", "AC-01"}, {"--item", "AC-09"}, {"--item", ""}, {"--round", "EVAL-001"}} {
		cliResult(t, 64, append([]string{"review", "show", workflowID}, args...)...)
	}
}

// A request that is not the one Faber documents never reaches the record.
func TestReviewInputIsStrict(t *testing.T) {
	prepareWorkflow(t, false)
	cliResult(t, 0, "review", "new", workflowID)
	for _, input := range []string{
		"", "[]", "{}", "null", strings.Replace(requestedChanges, `"where"`, `"location"`, 1), strings.Replace(requestedChanges, `["AC-02"]`, `"AC-02"`, 1),
		strings.Replace(requestedChanges, `"fix":"Compare the hour."`, `"fix":"Compare the hour.","fix":"Compare."`, 1),
		strings.Replace(requestedChanges, `"limit"`, `"note"`, 1),
	} {
		evaluate(t, 64, input)
	}
	for _, project := range []string{"", "main", "37a1ee3 after EV-1"} {
		evaluateFrom(t, 64, project, requestedChanges)
	}
	evaluateFrom(t, 64, "no commit after EV-001", requestedChanges)
	body := readFile(t, reviewFile)
	callEdit(t, 64, requestedChanges, "review", "record", workflowID, "--read", "no commit", "--input", "-", "--json")
	callEdit(t, 64, requestedChanges, "review", "record", workflowID, "--expect", digest(body), "--input", "-", "--json")
	callEdit(t, 64, requestedChanges, "review", "record", workflowID, "--expect", digest(body), "--read", "no commit", "--json")
	callEdit(t, 1, requestedChanges, "review", "record", workflowID, "--expect", digest("other"), "--read", "no commit", "--input", "-", "--json")
	assertFile(t, reviewFile, body)
}

// A file that Git cannot read leaves a finished audit without a digest, not
// without a record.
func TestReviewOfAProjectThatGitCannotRead(t *testing.T) {
	prepareWorkflow(t, false)
	cliResult(t, 0, "review", "new", workflowID)
	gitRun(t, "init", "-q")
	putFile(t, "expiry.sh", "one\n")
	commitAll(t)
	gitRun(t, "init", "-q", "nested")
	putFile(t, "nested/a.sh", "one\n")
	var s sessionReport
	raw := cliResult(t, 0, "status", workflowID, "--summary", "--json")
	const reason = "Git cannot read every file of the project, so a later change goes unnoticed: "
	if err := json.Unmarshal([]byte(raw), &s); err != nil || strings.Contains(s.Project, "sha256:") || !strings.HasSuffix(s.Project, ", uncommitted") || !strings.HasPrefix(s.Unread, reason) {
		t.Fatal(err, raw)
	}
	edit := evaluateFrom(t, 0, s.Project, requestedChanges)
	if len(edit.Warnings) != 2 || edit.Warnings[0] != "Faber cannot tell whether the project changed after you started to read. This evaluation covers "+s.Project[:7]+", uncommitted" || !strings.HasPrefix(edit.Warnings[1], reason) {
		t.Fatal(edit.Warnings)
	}
}

// The evaluation says what the reviewer read. It never claims a change that
// someone made meanwhile, and the reply names it.
func TestReviewCoversWhatWasRead(t *testing.T) {
	prepareWorkflow(t, false)
	approveFixture(t, "plan")
	cliResult(t, 0, "execution", "new", workflowID)
	cliResult(t, 0, "review", "new", workflowID)
	gitRun(t, "init", "-q")
	putFile(t, "expiry.sh", "one\n")
	commitAll(t)
	out, err := exec.CommandContext(t.Context(), "git", "rev-parse", "--short", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	head := strings.TrimSpace(string(out))
	project := startReading(t)
	if !strings.HasPrefix(project, head+" sha256:") {
		t.Fatal(project)
	}
	// Evidence is part of what is read, although it is no change of the project.
	recordEntry(t, 0, "done", "Ready.", "M01.TASK01")
	if got := startReading(t); got != project+" after EV-001" {
		t.Fatal(got)
	}
	putFile(t, "expiry.sh", "two\n")
	moved := startReading(t)
	if !strings.HasPrefix(moved, head+", uncommitted sha256:") || moved == project {
		t.Fatal(moved)
	}
	edit := evaluateFrom(t, 0, project, requestedChanges)
	if len(edit.Warnings) != 2 || !strings.Contains(edit.Warnings[0], "is now at "+head+", uncommitted. This evaluation covers "+head+" and not") || !strings.Contains(edit.Warnings[1], "EV-001 is newer") {
		t.Fatal(edit.Warnings)
	}
	if _, content, _ := strings.Cut(project, " "); !strings.Contains(edit.Appended, "- **Reviewed** "+today()+" on "+head+"\n") || !strings.Contains(edit.Appended, "<!-- faber:reviewed content "+content+" -->") {
		t.Fatal(edit.Appended)
	}
	if edit := evaluate(t, 0, approvedRepair); len(edit.Warnings) != 0 || !strings.Contains(edit.Appended, " on "+head+", uncommitted\n") {
		t.Fatal(edit)
	}
	body := readFile(t, reviewFile)
	text := callEdit(t, 0, strings.Replace(approvedRepair, `{"op":"resolve","ids":["REV-001"],"text":"The request at noon is refused."},`, "", 1),
		"review", "record", workflowID, "--expect", digest(body), "--read", project, "--input", "-", "--dry-run")
	for _, want := range []string{"Faber review record · " + workflowID + "\n  Would update  review.md\n", "\n    +  ### EVAL-003\n", "\n  Warning  The project changed after you started to read, and is now at "} {
		if !strings.Contains(text, want) {
			t.Errorf("no %q in\n%s", want, text)
		}
	}
	if !strings.HasSuffix(text, dryRunResult+"\n") {
		t.Fatal(text)
	}
}
