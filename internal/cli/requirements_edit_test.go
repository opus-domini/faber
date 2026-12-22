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
const completeDraft = `<!-- faber:requirements v7 en -->
# Date limits

- **Track** standard (compact)
- **Status** pending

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

- No impacts: Compare the clock.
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

const (
	goalGrant   = `{"op":"add","target":"G"}`
	cellGrant   = `{"op":"replace-cell","target":"AC-10","selector":{"outline":"Reject an invalid edit","column":"reason","key":"edit","value":"NG-1"}}`
	linkedGrant = goalGrant + `,{"op":"add","target":"FR","links":[{"relation":"Supports","id":"@limit"}]}`
	goalScope   = `{"origin":"ticket 7","role":"requirements","destination":"` + scopeFile + `","required":[` + goalGrant + `],"exclude":["create"]}`
	archiveFile = ".work/tmp/saved-edit/proposal.json"
)

func previewArgs(grant string, mode ...string) []string {
	scope := strings.Replace(goalScope, goalGrant, grant, 1)
	return append([]string{"requirements", "edit", workflowID, "--input", "-", "--scope", scope, "--json"}, mode...)
}

func publishArgs(review string) []string {
	return []string{"requirements", "edit", workflowID, "--from", "-", "--review", review, "--json"}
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

type draftPreview struct {
	authorPreview
	Raw, Before, After, State string
	Changes                   []spec.RequirementChange
}

func previewDraft(t *testing.T, source, request, grant string) draftPreview {
	t.Helper()
	before := projectTree(t)
	text := callEdit(t, 0, request, previewArgs(grant, "--dry-run")...)
	var edit draftPreview
	if err := json.Unmarshal([]byte(text), &edit.authorPreview); err != nil || edit.Review == "" || edit.Proposal.ID != workflowID || len(edit.Proposal.Files) != 1 || !reflect.DeepEqual(before, projectTree(t)) {
		t.Fatal(text, err)
	}
	file := edit.Proposal.Files[0]
	if file.Path != scopeFile || file.Before != source || file.BeforeDigest != digest(source) || file.AfterDigest != digest(file.After) {
		t.Fatal(file)
	}
	edit.Before, edit.After, edit.Raw = file.BeforeDigest, file.AfterDigest, text
	var details struct {
		Proposal struct {
			Check struct {
				After struct {
					State string `json:"state"`
				} `json:"after"`
			} `json:"check"`
			Effects []struct {
				Details spec.RequirementChange `json:"details"`
			} `json:"effects"`
		} `json:"proposal"`
	}
	if err := json.Unmarshal([]byte(text), &details); err != nil {
		t.Fatal(err)
	}
	edit.State = details.Proposal.Check.After.State
	for _, e := range details.Proposal.Effects {
		edit.Changes = append(edit.Changes, e.Details)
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
	const validGrant = `{"op":"add","target":"AC","links":[{"relation":"Covers","id":"FR-01"},{"relation":"Covers","id":"NFR-01"}]}`
	grants := map[string]string{
		"single":   goalGrant,
		"prose":    `{"op":"replace-text","target":"FR-03","exact":"behavioral checks"}`,
		"key":      cellGrant,
		"literal":  `{"op":"replace-cell","target":"AC-01","selector":{"outline":"Check the example before and after an error","column":"error"}}`,
		"viewport": `{"op":"replace-cell","target":"AC-17","selector":{"outline":"Inspect a reopened validation","column":"viewport"}}`,
		"complete": validGrant,
		"linked":   `{"op":"add","target":"FR","links":[{"relation":"Supports","id":"G-01"}]},{"op":"add","target":"AC","links":[{"relation":"Covers","id":"@expiry"}]}`,
		"shift":    goalGrant + "," + cellGrant,
	}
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
			e := previewDraft(t, tc.source, tc.request, grants[tc.name])
			expected := strings.Replace(tc.source, tc.old, tc.next, 1)
			switch tc.name {
			case "key":
				args := slices.Delete(previewArgs(grants[tc.name], "--dry-run"), 7, 8)
				out := callEdit(t, 0, tc.request, args...)
				for _, v := range []string{e.Before, e.After, "NG-1", "malformed ID", "malformed identifier", "reason", "Reject an invalid edit", "edit"} {
					if !strings.Contains(out, v) {
						t.Fatal(v, out)
					}
				}
			case "linked":
				expected = strings.NewReplacer("Verify behavior checks.", "Verify behavior checks.\n- FR-04 (G-01): Reject expired bookings.", "## 3. Criteria", "## 3. Criteria\n\n- AC-01 (FR-04): Deadline\n  - When I pay after expiry\n  - Then payment is refused").Replace(tc.source)
				if e.Proposal.Effects[0].As != "expiry" || e.Proposal.Effects[0].ID != "FR-04" || e.State != "partial" || len(e.Changes) != 2 ||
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
				args := slices.Delete(previewArgs(grants[tc.name], "--dry-run"), 7, 8)
				text := callEdit(t, 0, tc.request, args...)
				if !strings.Contains(text, "NG-1") || !strings.Contains(text, "malformed identifier") {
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
			out := callEdit(t, 0, e.Raw, publishArgs(e.Review)...)
			var result authorReceipt
			if err := json.Unmarshal([]byte(out), &result); err != nil || !result.OK || result.Review != e.Review || len(result.Files) != 1 || result.Files[0].After != e.After {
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
	modes := previewArgs(goalGrant, "--dry-run")
	one := "[" + addGoal + "]"
	for _, args := range [][]string{previewArgs(goalGrant), previewArgs(goalGrant, "--dry-run", "--from", "-"), previewArgs(goalGrant, "--oops"), {"requirements", "edit", "--json"}} {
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
	e := previewDraft(t, completeDraft, valid, `{"op":"add","target":"AC","links":[{"relation":"Covers","id":"FR-01"}]}`)
	refusedEdit(t, 64, "invalid_input", strings.ReplaceAll(e.Raw, "FR-01", "FR-02"), publishArgs(e.Review)...)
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
	for _, src := range []string{completeDraft + "\xff", strings.Replace(completeDraft, "customer", "cus\x00tomer", 1), strings.Replace(completeDraft, "** pending", "** pending\n- **Status** approved", 1), strings.Replace(completeDraft, "** pending", "** pending\n\n- **Decided by** Ana", 1), strings.Replace(completeDraft, "** pending", "** Approved", 1), strings.Replace(completeDraft, "Reject late payments.", "...", 1)} {
		putFile(t, scopeFile, src)
		refusedEdit(t, 1, "draft_locked", `[{"op":"add","kind":"FR","text":"New."}]`, previewArgs(goalGrant, "--dry-run")...)
	}
	putFile(t, scopeFile, completeDraft)
	moved := "specs/2026-01/06-" + workflowSlug
	if err := os.Rename(workflowDir, moved); err != nil {
		t.Fatal(err)
	}
	refusedEdit(t, 1, "stale_dependency", e.Raw, publishArgs(e.Review)...)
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
	refusedEdit(t, 1, "draft_locked", e.Raw, publishArgs(e.Review)...)
	if err := os.Rename(scopeFile+".copy", scopeFile); err != nil {
		t.Fatal(err)
	}
	putFile(t, ".faber.json", "{}")
	refusedEdit(t, 1, "stale_dependency", e.Raw, publishArgs(e.Review)...)
	if err := os.Remove(".faber.json"); err != nil {
		t.Fatal(err)
	}
	refusedEdit(t, 1, "stale_dependency", e.Raw, append([]string{"-C", "."}, publishArgs(e.Review)...)...)
}

func testCellFailures(t *testing.T) {
	refusedEdit(t, 64, "invalid_input", "["+strings.Replace(keyCell, `"where":{"edit":"NG-1"}`, `"where":null`, 1)+"]", previewArgs(cellGrant, "--dry-run")...)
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
		p := refusedEdit(t, rc, tc.reason, "["+addGoal+","+strings.Replace(keyCell, tc.find, tc.next, 1)+"]", previewArgs(goalGrant, "--dry-run")...)
		if p.Index == nil || *p.Index != 1 || p.Field != tc.field {
			t.Fatal(tc, p)
		}
	}
}

func TestOutlineParametersAreNotHTML(t *testing.T) {
	for _, name := range []string{"template", "style", "script", "noscript", "payload"} {
		t.Run(name, func(t *testing.T) {
			source := strings.NewReplacer("<edit>", "<"+name+">", "| edit |", "| "+name+" |").Replace(completeDraft)
			source = strings.ReplaceAll(source, "\n", "\r\n")
			draftProject(t, source)
			cliResult(t, 0, "requirements", "check", workflowID)
			assertFile(t, scopeFile, source)
			const grants = `{"op":"add","target":"AC","links":[{"relation":"Covers","id":"FR-01"}]}`
			const ac = `[{"op":"add","kind":"AC","title":"Render the selected template","covers":["FR-01"],"body":"#### Scenario Outline: Select template\n\n- When I select <template>\n- Then the preview displays <status>\n\n##### Examples:\n\n| template | status |\n| --- | --- |\n| summary | ready |"}]`
			preview, _, _ := publishDraftEdit(t, "requirements", ac, grants, true)
			after := preview.Proposal.Files[0].After
			if !strings.Contains(after, "- When I select <template>\r\n") || !strings.Contains(after, "- When I submit <"+name+">\r\n") {
				t.Fatal("outline parameter or line ending was rewritten")
			}
			cliResult(t, 0, "requirements", "check", workflowID)
		})
	}
	t.Run("HTML outside an outline", func(t *testing.T) {
		draftProject(t, strings.Replace(completeDraft, "Protect the customer.", "Protect the customer. <template>", 1))
		cliResult(t, 1, "requirements", "check", workflowID)
	})
}

func TestRequirementsDiagnosticLocation(t *testing.T) {
	draftProject(t, completeDraft)
	const ac = `{"op":"add","kind":"AC","title":"Assess","covers":["FR-01"],"body":"#### Scenario Outline: Bad\n\n- When I pay at <time>\n- Then it works\n\n##### Examples:\n\n| amount |\n| --- |\n| 12 |"}`
	request := "[" + keyCell + "," + ac + "]"
	for _, mode := range [][]string{{"--dry-run"}, {"--save", archiveFile}} {
		detail := refusedEdit(t, 64, "invalid_input", request, previewArgs(goalGrant, mode...)...)
		if detail.Index == nil || *detail.Index != 1 || detail.Field != "body" || detail.ID != "AC-11" || detail.Line != 43 || !strings.Contains(detail.Message, "amount") {
			t.Fatal(detail.Message)
		}
	}
}

func TestRequirementsInterruptedBudget(t *testing.T) {
	// The complete proposal carries both versions of the document.
	// It must fit before any archive or publication, even for a short edit.
	for _, size := range []int{2200000, authorProposalLimit + 1} {
		base := strings.Replace(completeDraft, "## 2. Requirements\n", "## 2. Requirements\n\n"+strings.Repeat("x", size)+"\n", 1)
		draftProject(t, base)
		for _, mode := range [][]string{{"--dry-run"}, {"--save", archiveFile}} {
			before := projectTree(t)
			var out bytes.Buffer
			rc := execute(t.Context(), strings.NewReader(linkedEdit), &out, io.Discard, previewArgs(linkedGrant, mode...), defaultDeps())
			if rc == 0 || !strings.Contains(out.String(), "4194304") || !reflect.DeepEqual(before, projectTree(t)) {
				t.Fatal(rc, out.String()[:min(240, out.Len())])
			}
		}
	}
}
