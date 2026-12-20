package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/spec"
)

func TestRequirementsFocus(t *testing.T) {
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init", "--lang", "en")
	cliResult(t, 0, "spec", "new", workflowSlug, "--compact", "--date", "2026-01-05")
	const path = workflowDir + "requirements.md"
	source := cliResult(t, 0, "requirements", "show", workflowID)
	read := func(item string) spec.RequirementsFocus {
		t.Helper()
		flags := []string{"--index"}
		if item != "" {
			flags = []string{"--item", item}
		}
		out := cliResult(t, 0, append([]string{"requirements", "show", workflowSlug, "--json"}, flags...)...)
		var result spec.RequirementsFocus
		if err := json.Unmarshal([]byte(out), &result); err != nil || result.Digest != digest(source) || result.ID != workflowID || result.Path != path || strings.Contains(out, "secret review") || strings.Contains(out, "Unrelated step") {
			t.Fatal(err, out)
		}
		return result
	}
	if got := read(""); !got.Eligible || got.Items == nil || len(*got.Items) != 0 {
		t.Fatal(got)
	}
	source = strings.NewReplacer("## 2.", "- G-01: "+strings.Repeat("é", 120)+"\n\n## 2.", "## 3.", "- FR-09 (G-01): "+strings.Repeat("é", 121)+"\n  with details\n\n  <!-- editorial -->\n\n## 3.", "## 4.", "- AC-11 (FR-09): List specs\n  - Constraint: Unrelated step.\n\n## 4.").Replace(source)
	source = strings.ReplaceAll(source, "\n", "\r\n")
	putFile(t, path, source)
	if err := os.Chmod(path, os.ModeSticky|0o640); err != nil {
		t.Fatal(err)
	}
	if locked := read("FR-09"); locked.Eligible || len(locked.Reasons) != 1 || !strings.Contains(locked.Reasons[0], "special mode") {
		t.Fatal(locked)
	}
	if err := os.Chmod(path, 0o640); err != nil {
		t.Fatal(err)
	}
	items := *read("").Items
	if len(items) != 3 || items[0].ID != "G-01" || items[0].Truncated || items[1].ID != "FR-09" || !items[1].Truncated || items[1].Summary != items[0].Summary || items[2].ID != "AC-11" {
		t.Fatal(items)
	}
	a := read("FR-09")
	line := 1 + strings.Count(strings.Split(source, "- FR-09")[0], "\n")
	if !a.Eligible || a.State != "partial" || a.Item.Line != line || a.Item.EndLine != line+3 || a.Item.Line != items[1].Line || a.Item.Block != "- FR-09 (G-01): "+strings.Repeat("é", 121)+"\r\n  with details\r\n\r\n  <!-- editorial -->" || len(a.Item.Links) != 1 || a.Item.Links[0].ID != "G-01" || len(a.Item.Incoming) != 1 || a.Item.Incoming[0].ID != "AC-11" {
		t.Fatal(a, a.Item)
	}
	if g := read("G-01").Item; g.Links == nil || len(g.Links) != 0 || len(g.Incoming) != 1 || g.Incoming[0].ID != "FR-09" {
		t.Fatal(g)
	}
	putFile(t, workflowDir+"review.md", "secret review")
	if b := read("FR-09"); b.Eligible || len(b.Reasons) == 0 {
		t.Fatal(b)
	}
	cliResult(t, 64, "requirements", "show", workflowID, "--index", "--item", "G-01", "--json")
	cliResult(t, 64, "review", "show", workflowID, "--index", "--round", "EVAL-001", "--json")
	cliResult(t, 1, "requirements", "show", workflowID, "--item", "FR-01", "--json")
	if got := cliResult(t, 0, "requirements", "show", workflowSlug); got != source {
		t.Fatal(got)
	}
	if got := cliResult(t, 0, "requirements", "show", workflowID, "--json"); strings.Contains(got, "eligible") || !strings.Contains(got, `"content"`) {
		t.Fatal(got)
	}
	source = strings.Replace(source, "(G-01)", "(G-99)", 1)
	putFile(t, path, source)
	if result := read("FR-09"); result.State != "invalid" || result.Item.Links != nil || result.Eligible {
		t.Fatal(result)
	}
	if result := read(""); result.State != "invalid" || result.Items == nil || result.Eligible || len(result.Diagnostics) == 0 {
		t.Fatal(result)
	}
	refusedEdit(t, 1, "draft_locked", "", "requirements", "show", workflowID, "--section", "scope", "--json")
	putFile(t, path, source+"\xff")
	cliResult(t, 1, "requirements", "show", workflowID, "--index", "--json")
	assertFile(t, path, cliResult(t, 0, "requirements", "show", workflowID))
	putFile(t, path, strings.Replace(source, strings.Repeat("é", 121), strings.Repeat(">", requirementsOutputLimit/6+1), 1))
	cliResult(t, 64, "requirements", "show", workflowID, "--item", "FR-09", "--json")
	if err := os.Remove(".faber.json"); err != nil {
		t.Fatal(err)
	}
	if got := cliResult(t, 0, "-C", ".", "requirements", "show", workflowID, "--index", "--json"); !strings.Contains(got, `"eligible": false`) {
		t.Fatal(got)
	}
}

func TestFocusedReadErrors(t *testing.T) {
	draftProject(t, completeDraft)
	for _, tc := range []struct {
		args   []string
		code   int
		reason string
	}{
		{[]string{"missing", "--index"}, 1, "unknown_id"},
		{[]string{"missing", "--item", "FR-01"}, 1, "unknown_id"},
		{[]string{"missing", "--section", "scope"}, 1, "unknown_id"},
		{[]string{workflowID, "--section"}, 64, "invalid_input"},
		{[]string{"--item", "FR-01"}, 64, "invalid_input"},
		{[]string{workflowID, "--item"}, 64, "invalid_input"},
		{[]string{workflowID, "--bad", "--index"}, 64, "invalid_input"},
		{[]string{workflowID, "--input", "--index"}, 64, "invalid_input"},
		{[]string{workflowID, "--expect", "--item", "FR-01"}, 64, "invalid_input"},
		{[]string{"bad/id", "--index"}, 64, "invalid_input"},
	} {
		args := append([]string{"requirements", "show", "--json"}, tc.args...)
		refusedEdit(t, tc.code, tc.reason, "", args...)
	}
	refusedEdit(t, 64, "invalid_input", "", "requirements", "show", workflowID, "--index", "--expect", "--json")
	refusedEdit(t, 64, "invalid_input", "", "requirements", "show", workflowID, "--item", "FR-01", "--input", "--json")
	raw := cliResult(t, 1, "requirements", "show", "missing", "--json")
	if strings.Contains(raw, `"reason"`) {
		t.Fatal(raw)
	}
}

func TestAmbiguousRequirementsSection(t *testing.T) {
	const heading = "### Adversarial Consensus Summary"
	draftProject(t, completeDraft+"\n"+heading+"\n\nFirst choice.\n\n"+heading+"\n\nAnother choice.\n")
	for _, flags := range [][]string{{"--index"}, {"--section", "challenge"}} {
		args := append([]string{"requirements", "show", workflowID, "--json"}, flags...)
		err := refusedEdit(t, 1, "ambiguous_passage", "", args...)
		if err.Field != "challenge" || err.Line == 0 {
			t.Fatal(err)
		}
	}
	if out := cliResult(t, 0, "requirements", "show", workflowID, "--item", "FR-01", "--json"); !strings.Contains(out, "Reject late payments.") {
		t.Fatal(out)
	}
}

func TestFullRequirementsChallenge(t *testing.T) {
	t.Chdir(t.TempDir())
	cliResult(t, 0, "init", "--lang", "en")
	cliResult(t, 0, "spec", "new", workflowSlug, "--date", "2026-01-05")
	const title = "### Adversarial Consensus Summary\n\n"
	body := strings.Replace(readFile(t, scopeFile), "## 5.", title+"An unrelated example.\n\n## 5.", 1)
	putFile(t, scopeFile, body)
	refusedEdit(t, 1, "unknown_id", "", "requirements", "show", workflowID, "--section", "challenge", "--json")
	putFile(t, scopeFile, strings.Replace(body, "## 10.", title+"The actual summary.\n\n## 10.", 1))
	raw := cliResult(t, 0, "requirements", "show", workflowID, "--section", "challenge", "--json")
	var f spec.RequirementsFocus
	if err := json.Unmarshal([]byte(raw), &f); err != nil || f.Section == nil || f.Section.Value != "The actual summary." {
		t.Fatal(err, raw)
	}
}

func TestFocusedReadControls(t *testing.T) {
	const control = "First\x1b[31m red\x1b[0m and \u009b31m"
	src := strings.Replace(completeDraft, "Protect the customer.", control, 1)
	draftProject(t, src)
	for _, args := range [][]string{{"--index"}, {"--item", "G-01"}} {
		cmd := append([]string{"requirements", "show", workflowID}, args...)
		out := cliResult(t, 0, cmd...)
		if strings.ContainsAny(out, "\x1b\u009b") || !strings.Contains(out, `First\x1b[31m`) {
			t.Fatal(out)
		}
		var focus spec.RequirementsFocus
		if err := json.Unmarshal([]byte(cliResult(t, 0, append(cmd, "--json")...)), &focus); err != nil {
			t.Fatal(err)
		}
		if focus.Item != nil && !strings.Contains(focus.Item.Block, control) || focus.Items != nil && (*focus.Items)[0].Summary != control {
			t.Fatal(focus)
		}
	}
	assertFile(t, scopeFile, cliResult(t, 0, "requirements", "show", workflowID))
}

func TestWideRequirementsIndex(t *testing.T) {
	// A full response must stop the renderer without buffering later rows.
	var limit requirementBuffer
	if n, err := limit.Write([]byte(strings.Repeat("x", requirementsOutputLimit-2))); err != nil || n != requirementsOutputLimit-2 {
		t.Fatal(n, err)
	}
	if n, err := limit.Write([]byte("too long")); n != 0 || err == nil {
		t.Fatal(n, err)
	}
	if n, err := limit.Write([]byte("x")); n != 0 || err == nil || limit.buf.Len() != requirementsOutputLimit-2 {
		t.Fatal(n, err)
	}

	var b strings.Builder
	for i := 10; i < 3010; i++ {
		fmt.Fprintf(&b, "- FR-%d: read\n", i)
	}
	fmt.Fprintf(&b, "- FR-%s4: wide\n", strings.Repeat("0", 4096))
	src := strings.Replace(completeDraft, "## 3.", b.String()+"\n## 3.", 1)
	draftProject(t, src)
	got := cliResult(t, 64, "requirements", "show", workflowID, "--index")
	if got != "" {
		t.Fatal("published a partial report")
	}
	assertFile(t, scopeFile, src)
}
