package cli

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/spec"
)

func TestSessionStatus(t *testing.T) {
	prepareWorkflow(t, false)
	cliResult(t, 64, "status", "--summary", "--json")
	cliResult(t, 64, "status", workflowID, "--summary")
	read := func() sessionReport {
		t.Helper()
		raw := cliResult(t, 0, "status", workflowSlug, "--summary", "--json")
		var got sessionReport
		if err := json.Unmarshal([]byte(raw), &got); err != nil || got.ID != workflowID || len(got.Records) != 5 ||
			strings.Contains(raw, `"results"`) || strings.Contains(raw, `"events"`) || strings.Contains(raw, `"declarations"`) {
			t.Fatalf("unexpected summary %s, %v", raw, err)
		}
		return got
	}
	if s := read(); s.Latest != nil || s.NextFinding != "" || s.Project != "no commit" || !slices.Contains(s.OpenItems, "M01.TASK01") || !slices.Contains(s.OpenItems, "FINAL01") {
		t.Fatal(s)
	}
	approveFixture(t, "plan")
	cliResult(t, 0, "execution", "new", workflowID)
	recordEntry(t, 0, "done", "Verified fixture", "M01.TASK01")
	cliResult(t, 0, "review", "new", workflowID)
	if s := read(); s.Latest != nil || s.NextFinding != "REV-001" || s.Project != "no commit after EV-001" {
		t.Fatal(s)
	}
	evaluate(t, 0, requestedChanges)
	got := read()
	if got.Latest == nil || got.Latest.Verdict != "CHANGES_REQUESTED" || got.Latest.ID != "EVAL-001" || !slices.Equal(got.Latest.Open, []string{"REV-001"}) || got.NextFinding != "REV-002" ||
		got.Records[spec.Review].Digest != digest(cliResult(t, 0, "review", "show", workflowID)) ||
		slices.Contains(got.OpenItems, "M01.TASK01") || !slices.Contains(got.OpenItems, "M01.VAL01") {
		t.Fatal(got)
	}
	putFile(t, workflowDir+"execution.md", "unknown")
	if s := read(); s.OpenItems != nil || len(s.Records[spec.Execution].Issues) == 0 {
		t.Fatal("invalid execution reported progress", s)
	}
}

func TestUncoveredRequirements(t *testing.T) {
	draftProject(t, completeDraft)
	for _, args := range [][]string{{"status", workflowID}, {"requirements", "check", workflowID}} {
		text := cliResult(t, 0, args...)
		if strings.Count(text, "No declared AC link") != 2 || !strings.Contains(text, "FR-02") || !strings.Contains(text, "FR-03") {
			t.Fatal(text)
		}
	}
	var result struct{ Record spec.Document }
	raw := cliResult(t, 0, "requirements", "check", workflowID, "--json")
	want := []spec.RuleLocation{{ID: "FR-02", Line: 14}, {ID: "FR-03", Line: 15}}
	if err := json.Unmarshal([]byte(raw), &result); err != nil || !slices.Equal(result.Record.UncoveredRules, want) {
		t.Fatal(raw, err)
	}
	putFile(t, scopeFile, strings.Replace(completeDraft, "FR-01, NFR-01", "FR-07", 1))
	if raw := cliResult(t, 1, "requirements", "check", workflowID, "--json"); strings.Contains(raw, "uncovered_rules") {
		t.Fatal("invalid requirements reported coverage")
	}
}
