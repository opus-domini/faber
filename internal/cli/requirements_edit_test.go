package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/spec"
)

const scopeFile = workflowDir + "requirements.md"
const completeDraft = `<!-- faber:requirements v5 -->
# Date limits

> Track: standard (compact)
> Decision: PENDING

## 1. Scope

- G-01: Protect the customer.

## 2. Requirements

- FR-01 (G-01): Reject late payments.
- FR-02: Show the deadline.
- FR-03: Verify behavior checks.
- NFR-01: Keep one clock.

## 3. Criteria

- AC-10 (FR-01, NFR-01): Reject invalid changes

  #### Scenario Outline: Reject an invalid edit

  - When I submit <edit>
  - Then I see <reason>

  ##### Examples:

  | edit | reason |
  | --- | --- |
  | NG-10a | malformed ID |
  | NG-1 |  malformed ID  |

## 4. Risks

Compare the clock.
`

func draftProject(t *testing.T, body string) {
	t.Helper()
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init", "--lang", "en")
	cliResult(t, 0, "spec", "new", workflowSlug, "--date", "2026-01-05", "--compact")
	putFile(t, scopeFile, body)
	if err := os.Chmod(scopeFile, 0600); err != nil {
		t.Fatal(err)
	}
}

func projectTree(t *testing.T) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		files[path] = info.Mode().String()
		if info.Mode().IsRegular() {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			files[path] += digest(string(data))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func editArgs(source string, mode ...string) []string {
	return append([]string{"requirements", "edit", workflowID, "--input", "-", "--expect", digest(source), "--json"}, mode...)
}

func callEdit(t *testing.T, code int, input string, args ...string) string {
	t.Helper()
	var out, stderr bytes.Buffer
	rc := execute(t.Context(), strings.NewReader(input), &out, &stderr, args, defaultDeps())
	if rc != code || stderr.Len() != 0 || strings.Contains(out.String(), "\x1b") || slices.Contains(args, "--json") && !json.Valid(out.Bytes()) {
		t.Fatalf("%v: got %d want %d %.1200s %s", args, rc, code, out.String(), stderr.String())
	}
	return out.String()
}

func previewDraft(t *testing.T, source, request string) spec.RequirementsEdit {
	t.Helper()
	before := projectTree(t)
	text := callEdit(t, 0, request, editArgs(source, "--dry-run")...)
	var edit spec.RequirementsEdit
	if err := json.Unmarshal([]byte(text), &edit); err != nil || !edit.DryRun || edit.ID != workflowID || edit.Path != scopeFile || edit.Before != digest(source) || !reflect.DeepEqual(before, projectTree(t)) {
		t.Fatal(text, err)
	}
	return edit
}

func TestRequirementsEdit(t *testing.T) {
	version := cliResult(t, 0, "version", "--json")
	if !strings.Contains(version, `"requirements edit"`) {
		t.Fatal(version)
	}
	help := cliResult(t, 0, "requirements", "edit", "--help")
	var examples []string
	for line := range strings.SplitSeq(help, "\n") {
		if v := strings.TrimSpace(line); strings.HasPrefix(v, "[{") {
			examples = append(examples, v)
		}
	}
	if len(examples) != 5 {
		t.Fatal(help)
	}
	valueDraft := strings.NewReplacer("AC-10", "AC-01", "Reject an invalid edit", "Check the example before and after an error", "<edit>", "<error>", "<reason>", "the report", "edit | reason", "error", "--- | ---", "---", "NG-10a | malformed ID", "an unknown reference suffix", "NG-1 |  malformed ID", " an unknown reference").Replace(completeDraft)
	viewport := strings.NewReplacer("AC-01", "AC-17", "Check the example before and after an error", "Inspect a reopened validation", "error", "viewport", "an unknown reference", "1117 × 1279").Replace(valueDraft)
	_, tail, _ := strings.Cut(viewport, "  #### Scenario")
	rest, _, _ := strings.Cut(tail, "## 4.")
	viewport = strings.Replace(viewport, "## 4.", "  #### Scenario"+strings.Replace(rest, "Inspect a reopened validation", "Arrange the plan", 1)+"## 4.", 1)
	missing := strings.Replace(completeDraft, completeDraft[strings.Index(completeDraft, "- AC-10"):strings.Index(completeDraft, "## 4.")], "", 1)
	ac := `[{"op":"add","kind":"AC","covers":["FR-01","NFR-01"],"title":"Clock","body":"- Constraint: Keep it."}]`
	for _, tc := range []struct{ name, source, request, old, next string }{
		{"single", completeDraft, examples[0], "Protect the customer.", "Protect the customer.\n- G-02: Use one deadline."},
		{"prose", completeDraft, examples[2], "behavior checks", "behavioral checks"},
		{"key", completeDraft, examples[3], "NG-1 |  malformed ID", "NG-1 |  malformed identifier"},
		{"literal", strings.ReplaceAll(valueDraft, "\n", "\r\n"), examples[4], " an unknown reference  |", " an unknown criterion reference  |"},
		{"viewport", viewport, `[{"op":"replace-cell","id":"AC-17","outline":"Inspect a reopened validation","column":"viewport","old":"1117 × 1279","new":"1117 × 1280"}]`, "1117 × 1279  |", "1117 × 1280  |"},
		{"complete", missing, ac, "## 3. Criteria", "## 3. Criteria\n\n- AC-01 (FR-01, NFR-01): Clock\n  - Constraint: Keep it."},
		{"linked", strings.Replace(missing, "- NFR-01: Keep one clock.", "", 1), examples[1], "", ""},
		{"shift", completeDraft, "[" + addGoal + "," + keyCell + "]", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			draftProject(t, tc.source)
			e := previewDraft(t, tc.source, tc.request)
			expected := strings.Replace(tc.source, tc.old, tc.next, 1)
			switch tc.name {
			case "key":
				args := slices.Delete(editArgs(tc.source, "--dry-run"), 7, 8)
				out := callEdit(t, 0, tc.request, args...)
				for _, v := range []string{e.Before, e.After, "NG-1", "malformed ID", "malformed identifier", "reason", "Reject an invalid edit", "Where edit"} {
					if !strings.Contains(out, v) {
						t.Fatal(v, out)
					}
				}
			case "linked":
				expected = strings.NewReplacer("Verify behavior checks.", "Verify behavior checks.\n- FR-04 (G-01): Reject expired bookings.", "## 3. Criteria", "## 3. Criteria\n\n- AC-01 (FR-04): Deadline\n  - When I pay after expiry\n  - Then payment is refused").Replace(tc.source)
				if e.Aliases["expiry"] != "FR-04" || e.State != "partial" || len(e.Changes) != 2 ||
					len(e.Changes[0].Links) != 1 || e.Changes[0].Links[0].ID != "G-01" ||
					len(e.Changes[1].Links) != 1 || e.Changes[1].Links[0].ID != "FR-04" {
					t.Fatal(e)
				}
			case "shift":
				expected = strings.NewReplacer("Protect the customer.", "Protect the customer.\n- G-02: A goal.", "NG-1 |  malformed ID", "NG-1 |  malformed identifier").Replace(tc.source)
				cell := e.Changes[1]
				// The earlier goal shifts AC-10 and the second example by one line.
				if cell.Line != 21 || cell.EditLine != 33 || cell.Offset != strings.LastIndex(tc.source, "malformed ID") {
					t.Fatal(cell)
				}
				args := slices.Delete(editArgs(tc.source, "--dry-run"), 7, 8)
				text := callEdit(t, 0, tc.request, args...)
				if !strings.Contains(text, "result L21–") || !strings.Contains(text, "edit L33  base byte") {
					t.Fatal(text)
				}
			}
			if e.After != digest(expected) {
				t.Fatal(e, expected)
			}
			info, err := os.Stat(scopeFile)
			if err != nil {
				t.Fatal(err)
			}
			out := callEdit(t, 0, tc.request, editArgs(tc.source, "--expect-after", e.After)...)
			var result spec.RequirementsEdit
			e.DryRun = false
			if err := json.Unmarshal([]byte(out), &result); err != nil || !reflect.DeepEqual(e, result) {
				t.Fatal(out, err)
			}
			current, err := os.Stat(scopeFile)
			if err != nil || os.SameFile(info, current) || current.Mode() != 0600 {
				t.Fatal(current, err)
			}
			assertFile(t, scopeFile, expected)
			rc := 0
			if tc.name == "linked" {
				rc = 1
			}
			check := cliResult(t, rc, "requirements", "check", workflowID, "--json")
			if !strings.Contains(check, e.After) || !strings.Contains(check, e.State) {
				t.Fatal(check)
			}
			for _, c := range e.Changes {
				item := cliResult(t, 0, "requirements", "show", workflowID, "--item", c.ID, "--json")
				var f spec.RequirementsFocus
				if err := json.Unmarshal([]byte(item), &f); err != nil || f.Digest != e.After || f.Item.Line != c.Line || !reflect.DeepEqual(f.Item.Links, c.Links) {
					t.Fatal(item)
				}
			}
		})
	}
}

func refusedEdit(t *testing.T, rc int, reason, input string, args ...string) cliErrorDetail {
	t.Helper()
	before := projectTree(t)
	out := callEdit(t, rc, input, args...)
	var reply cliErrorEnvelope
	if err := json.Unmarshal([]byte(out), &reply); err != nil || reply.Error.RequirementError == nil || reply.Error.Reason != reason || reply.Error.Hint == "" || reply.Error.ExitCode != rc || reply.OK || !reflect.DeepEqual(projectTree(t), before) {
		t.Fatalf("expected %s, got %.500s (%v)", reason, out, err)
	}
	return reply.Error
}

func TestRequirementsRefusal(t *testing.T) {
	draftProject(t, completeDraft)
	modes := editArgs(completeDraft, "--dry-run")
	one := "[" + addGoal + "]"
	for _, args := range [][]string{editArgs(completeDraft), editArgs(completeDraft, "--dry-run", "--expect-after", digest("wrong")), editArgs(completeDraft, "--oops"), {"requirements", "edit", "--json"}} {
		refusedEdit(t, 64, "invalid_input", one, args...)
	}
	for _, tc := range []struct{ links, reason string }{{`"@missing"`, "unknown_alias"}, {`"@expiry","@expiry"`, "duplicate_target"}, {`"G-01"`, "wrong_family"}} {
		input := `[{"op":"add","kind":"FR","as":"expiry","text":"Rule."},{"op":"add","kind":"AC","title":"Title","covers":[` + tc.links + `],"body":"- Constraint: Refuse."}]`
		p := refusedEdit(t, 64, tc.reason, input, modes...)
		if *p.Index != 1 || p.Field != "covers" {
			t.Fatal(p)
		}
	}
	testCellFailures(t)
	valid := `[{"op":"add","kind":"AC","title":"Title","covers":["FR-01"],"body":"- Constraint: Refuse."}]`
	e := previewDraft(t, completeDraft, valid)
	refusedEdit(t, 1, "result_mismatch", strings.Replace(valid, "FR-01", "FR-02", 1), editArgs(completeDraft, "--expect-after", e.After)...)
	refusedEdit(t, 64, "duplicate_target", "["+keyCell+","+keyCell+"]", modes...)
	refusedEdit(t, 64, "invalid_input", "["+addGoal+",{", modes...)
	refusedEdit(t, 64, "invalid_input", strings.Replace(one, "A goal.", strings.Repeat(">", 800000), 1), modes...)
	for _, other := range []string{"plan", "review", "execution"} {
		path := workflowDir + other + ".md"
		putFile(t, path, "")
		refusedEdit(t, 1, "draft_locked", one, modes...)
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
	for _, src := range []string{completeDraft + "\xff", strings.Replace(completeDraft, "customer", "cus\x00tomer", 1), strings.Replace(completeDraft, "PENDING", "PENDING\n>\n> Decision: Approved", 1), strings.Replace(completeDraft, "PENDING", "PENDING\n>Decision: Approved", 1), strings.Replace(completeDraft, "PENDING", "Approved", 1), strings.Replace(completeDraft, "Reject late payments.", "...", 1)} {
		putFile(t, scopeFile, src)
		refusedEdit(t, 1, "draft_locked", `[{"op":"add","kind":"FR","text":"New."}]`, editArgs(src, "--dry-run")...)
	}
	putFile(t, scopeFile, completeDraft)
	moved := "specs/2026-01/06-" + workflowSlug
	if err := os.Rename(workflowDir, moved); err != nil {
		t.Fatal(err)
	}
	refusedEdit(t, 1, "draft_locked", valid, editArgs(completeDraft, "--expect-after", e.After)...)
	slugArgs := slices.Clone(modes)
	slugArgs[2] = workflowSlug
	refusedEdit(t, 64, "invalid_input", one, slugArgs...)
	if err := os.Rename(moved, workflowDir); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(scopeFile, scopeFile+".copy"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("requirements.md.copy", scopeFile); err != nil {
		t.Fatal(err)
	}
	refusedEdit(t, 1, "draft_locked", valid, editArgs(completeDraft, "--expect-after", e.After)...)
	if err := os.Rename(scopeFile+".copy", scopeFile); err != nil {
		t.Fatal(err)
	}
	putFile(t, ".faber.json", "{}")
	refusedEdit(t, 1, "draft_locked", valid, editArgs(completeDraft, "--expect-after", e.After)...)
	if err := os.Remove(".faber.json"); err != nil {
		t.Fatal(err)
	}
	refusedEdit(t, 1, "draft_locked", valid, append([]string{"-C", "."}, editArgs(completeDraft, "--expect-after", e.After)...)...)
}

func testCellFailures(t *testing.T) {
	t.Helper()
	second := strings.Index(completeDraft, "  #### Scenario")
	rest := strings.Index(completeDraft, "## 4.")
	duplicate := completeDraft[:rest] + strings.Replace(completeDraft[second:rest], "Outline: Reject", "Outline:    Reject", 1) + completeDraft[rest:]
	const selector = `"where":{"edit":"NG-1"},`
	const bare = `"where":{"edit":"NG-1"}`
	for _, tc := range []struct{ base, find, next, reason, field string }{
		{duplicate, "", "", "ambiguous_passage", "outline"},
		{completeDraft, "invalid edit", "missing", "no_match", "outline"},
		{completeDraft, `"reason"`, `"missing"`, "no_match", "column"},
		{completeDraft, `"edit":`, `"unknown":`, "no_match", "where"},
		{completeDraft, "NG-1", "NG-2", "no_match", "where"},
		{strings.Replace(completeDraft, "NG-10a", "NG-1", 1), "", "", "ambiguous_passage", "where"},
		{strings.Replace(completeDraft, "NG-1 |  malformed ID", "NG-1 |  wrong", 1), "", "", "old_mismatch", "old"},
		{completeDraft, selector, "", "ambiguous_passage", "old"},
		{strings.ReplaceAll(completeDraft, "malformed ID", "malformed ID extra"), selector, "", "no_match", "old"},
		{strings.ReplaceAll(completeDraft, "malformed ID", "Malformed ID"), selector, "", "no_match", "old"},
		{completeDraft, bare, `"where":null`, "invalid_input", "where"},
		{completeDraft, bare, `"where":{}`, "invalid_input", "where"},
		{completeDraft, bare, `"where":{"a":"b","c":"d"}`, "invalid_input", "where"},
		{completeDraft, bare, `"where":{"reason":"b"}`, "invalid_input", "where"},
		{completeDraft, "malformed ID", " malformed ID", "invalid_input", "old"},
		{completeDraft, "malformed identifier", "malformed ID", "invalid_input", "new"},
		{completeDraft, "malformed identifier", "stray|pipe", "invalid_input", "new"},
		{completeDraft, "malformed identifier", `stray\nline`, "invalid_input", "new"},
		{completeDraft, "malformed identifier", "padded ", "invalid_input", "new"},
	} {
		putFile(t, scopeFile, tc.base)
		rc := 1
		if tc.reason == "invalid_input" {
			rc = 64
		}
		p := refusedEdit(t, rc, tc.reason, "["+addGoal+","+strings.Replace(keyCell, tc.find, tc.next, 1)+"]", editArgs(tc.base, "--dry-run")...)
		if p.Index == nil || *p.Index != 1 || p.Field != tc.field {
			t.Fatal(tc, p)
		}
	}
}

func TestRequirementsDiagnosticLocation(t *testing.T) {
	draftProject(t, completeDraft)
	const ac = `{"op":"add","kind":"AC","title":"Assess","covers":["FR-01"],"body":"#### Scenario Outline: Bad\n\n- When I pay at <time>\n- Then it works\n\n##### Examples:\n\n| amount |\n| --- |\n| 12 |"}`
	request := "[" + keyCell + "," + ac + "]"
	for _, mode := range [][]string{{"--dry-run"}, {"--expect-after", digest("irrelevant")}} {
		detail := refusedEdit(t, 64, "invalid_input", request, editArgs(completeDraft, mode...)...)
		if detail.Index == nil || *detail.Index != 1 || detail.Field != "body" || detail.ID != "AC-11" || detail.Line != 43 || !strings.Contains(detail.Message, "amount") {
			t.Fatal(detail.Message)
		}
	}
}

func TestRequirementsReceiptLimit(t *testing.T) {
	draftProject(t, completeDraft)
	const text = "A goal."
	request := "[" + addGoal + "]"
	args := editArgs(completeDraft, "--dry-run")
	size := len(callEdit(t, 0, request, args...)) - len(text)
	// Each greater-than sign uses six ASCII bytes in the JSON response.
	makeInput := func(budget int) string {
		n := budget - size
		return strings.Replace(request, text, strings.Repeat(">", n/6)+strings.Repeat("x", n%6), 1)
	}
	for _, delta := range []int{-1, 0, 1} {
		input := makeInput(requirementsOutputLimit - 1 + delta)
		goal := strings.TrimSuffix(strings.TrimPrefix(input, `[{"op":"add","kind":"G","text":"`), `"}]`)
		after := strings.Replace(completeDraft, "Protect the customer.", "Protect the customer.\n- G-02: "+goal, 1)
		for _, mode := range [][]string{args, editArgs(completeDraft, "--expect-after", digest(after))} {
			failure := refusedEdit(t, 64, "invalid_input", input, mode...)
			if failure.Field != "output" {
				t.Fatal(failure)
			}
		}
	}
	// A large but recoverable result still works through the complete sequence.
	assertRecoverableEdit(t, completeDraft, makeInput(requirementsOutputLimit-4096))
}

func TestTextEditReservesJSONReceipt(t *testing.T) {
	// The old cell occurs twice in the receipt. Its JSON escapes exceed the
	// budget even though the text response and the repaired row both fit.
	old := strings.Repeat(">", 360000)
	base := strings.Replace(completeDraft, "NG-1 |  malformed ID", "NG-1 |  "+old, 1)
	input := "[" + strings.Replace(keyCell, "malformed ID", old, 1) + "]"
	after := strings.Replace(base, old, "malformed identifier", 1)
	draftProject(t, base)
	cliResult(t, 0, "requirements", "show", workflowID, "--item", "AC-10", "--json")
	assertOutputRefused(t, base, input, after)
}

func TestRequirementsInterruptedBudget(t *testing.T) {
	// Two small insertions can put a large unchanged paragraph between the
	// first and last differences. Recovery needs both copies before a save.
	base := strings.Replace(completeDraft, "## 2. Requirements\n", "## 2. Requirements\n\n"+strings.Repeat("x", 2_200_000)+"\n", 1)
	draftProject(t, base)
	after := strings.NewReplacer(
		"Protect the customer.", "Protect the customer.\n- G-02: Protect the deadline.",
		"Verify behavior checks.", "Verify behavior checks.\n- FR-04 (G-02): Stop at noon.",
	).Replace(base)
	assertOutputRefused(t, base, linkedEdit, after)

	// A single insertion in the same draft has a small exact difference.
	savePreview(t, base, "["+addGoal+"]")
	before := observeEdit(t, 1, "missing_from_index")
	if !before.MatchesBase || before.Difference == nil || before.Difference.Reviewed != "- G-02: A goal.\n" {
		t.Fatal("lost the exact pre-publication difference")
	}
}

func assertOutputRefused(t *testing.T, base, input, after string) {
	t.Helper()
	for _, mode := range [][]string{{"--dry-run"}, {"--expect-after", digest(after)}} {
		args := editArgs(base, mode...)
		if refusal := refusedEdit(t, 64, "invalid_input", input, args...); refusal.Field != "output" {
			t.Fatal(refusal)
		}
		plain := slices.DeleteFunc(args, func(a string) bool { return a == "--json" })
		var errOut bytes.Buffer
		if rc := execute(t.Context(), strings.NewReader(input), io.Discard, &errOut, plain, defaultDeps()); rc != 64 || !strings.Contains(errOut.String(), "4 MiB") {
			t.Errorf("%v exit %d: %s", plain, rc, errOut.String())
		}
		assertFile(t, scopeFile, base)
	}
}
