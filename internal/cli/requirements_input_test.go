package cli

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/spec"
)

const addGoal = `{"op":"add","kind":"G","text":"A goal."}`
const keyCell = `{"op":"replace-cell","id":"AC-10","outline":"Reject an invalid edit","column":"reason","where":{"edit":"NG-1"},"old":"malformed ID","new":"malformed identifier"}`

func TestRequirementsInput(t *testing.T) {
	one := "[" + addGoal + "]"
	selectRow := "[" + keyCell + "]"
	check := func(input string, want int) {
		t.Helper()
		ops, err := parseDraftInput(input)
		if len(ops) != want || (want == 0 && (ops != nil || ExitCode(err) != 64)) || (want > 0 && err != nil) {
			t.Fatalf("input %.160q got %d %v, want %d", input, len(ops), err, want)
		}
	}
	check(one, 1)
	check(selectRow, 1)
	check(strings.Replace(selectRow, `"where":{"edit":"NG-1"},`, "", 1), 1)
	check(`[{"op":"add","kind":"FR","goals":["@fair"],"text":"$5 and 'words' with \u0060code\u0060 \ud83d\ude80"}]`, 1)
	for _, bad := range []string{"", "null", "{}", "[null]", "[]", "[{}]", one + " null", one + "[", one[:len(one)-1],
		`[{"op":"no"}]`, `[{"op":"add","kind":"G","text":null}]`, `[{"op":"add","kind":"FR","text":"one","goals":[null]}]`,
		`[{"op":"add","kind":"G","text":"x","te\u0078t":"y"}]`, `[{"op":"add","kind":"G","text":"x","op":"add"}]`,
		`[{"op":"add","kind":"FR","text":"x","goals":[["G-01"]]}]`,
		`[{"op":"add","kind":"FR","text":"x","goals":[],"id":"FR-02"}]`,
		`[{"op":"add","kind":"G","text":"x","goals":[]}]`,
		`[{"op":"add","kind":"AC","title":"x","body":"- Constraint: x","covers":[]}]`,
		`[{"op":"replace-text","id":"FR-01","old":"old","new":"bad\n- text"}]`,
		strings.Repeat("[", 2000) + strings.Repeat("]", 2000)} {
		check(bad, 0)
	}
	for _, v := range []string{"\xff", `\ud800`, `\udfff`, `\u0000`, `\ud800\u0041`, `\n- FR-01: Injected`} {
		check(strings.Replace(one, "A goal.", v, 1), 0)
	}
	for _, name := range []string{"Text", "id", "title", "unknown"} {
		check(strings.Replace(one, "text", name, 1), 0)
	}
	for _, v := range []string{`null`, `{}`, `{"edit":"NG-1","other":"x"}`, `{"edit":"NG-1","edit":"NG-10a"}`, `{"edit":" NG-1"}`, `{"reason":"text"}`, `{"edit":false}`} {
		check(strings.Replace(selectRow, `{"edit":"NG-1"}`, v, 1), 0)
	}
	for _, n := range []int{127, 128, 129} {
		count := n
		if n > 128 {
			count = 0
		}
		check("["+strings.Repeat(addGoal+",", n-1)+addGoal+"]", count)
	}
	for _, n := range []int{authorInputLimit - 1, authorInputLimit, authorInputLimit + 1} {
		size := 1
		if n > authorInputLimit {
			size = 0
		}
		check(one+strings.Repeat(" ", n-len(one)), size)
	}
	draftProject(t, completeDraft)
	refusedEdit(t, 64, "invalid_input", one, "requirements", "edit", workflowID, "--input", "file", "--scope", goalScope, "--dry-run", "--json")
	null, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = null.Close() }()
	data, err := readAuthorStdin(null, "input", authorInputLimit)
	if err != nil {
		t.Fatal(err)
	}
	if err := validateAuthorJSON(data, "input", '['); ExitCode(err) != 64 {
		t.Fatal(err)
	}
}

func parseDraftInput(input string) ([]spec.RequirementOperation, error) {
	data, err := readAuthorStdin(strings.NewReader(input), "input", authorInputLimit)
	if err != nil {
		return nil, err
	}
	return decodeRequirementsInput(data)
}

func TestRequirementsModes(t *testing.T) {
	draftProject(t, completeDraft)
	for _, flags := range [][]string{
		{"--input", "-", "--expect", digest(completeDraft), "--dry-run"},
		{"--input", "-", "--expect", digest(completeDraft), "--expect-after", digest("other")},
		{"--from", "-"},
		{"--review", "abc"},
		{"--input", "-", "--scope", goalScope, "--save", archiveFile, "--dry-run"},
		{"--input", "-", "--scope", goalScope, "--dry-run=false"},
	} {
		refusedEdit(t, 64, "invalid_input", "["+addGoal+"]", append([]string{"requirements", "edit", workflowID, "--json"}, flags...)...)
	}
	_, err := parseDraftInput(`[{"op":"add","kind":"G","text":0}]`)
	var p *spec.RequirementError
	if !errors.As(err, &p) || p.Index == nil || *p.Index != 0 || p.Field != "text" || p.Reason != "invalid_input" {
		t.Fatal(err)
	}
	cmd := newRoot(defaultDeps())
	for _, n := range []int{requirementsOutputLimit - 1, requirementsOutputLimit, requirementsOutputLimit + 1} {
		data, err := requirementsReport(cmd, nil, func(w io.Writer) { _, _ = io.WriteString(w, strings.Repeat("a", n)) })
		if n <= requirementsOutputLimit && (err != nil || len(data) != n) || n > requirementsOutputLimit && (err == nil || data != nil) {
			t.Fatal(n, err)
		}
	}
	if got := diagnosticLabel(strings.Repeat("<", 1<<20)); got != "[omitted]" {
		t.Fatal(len(got))
	}

	out := cliResult(t, 64, "requirements", "show", workflowID, "--item", "AC-01", "--index", "--json")
	var e cliErrorEnvelope
	if err := json.Unmarshal([]byte(out), &e); err != nil || e.Error.Hint == "" || e.Error.RequirementError == nil || e.Error.Field != "item" {
		t.Fatal(out, err)
	}
}

func FuzzRequirementsInput(f *testing.F) {
	for _, s := range []string{"[" + addGoal + "]", "[" + keyCell + "]", "[" + addGoal + ",", strings.Repeat("[", 129), `[{"op":"add","kind":"G","text":"x","text":null}]`} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		ops, err := parseDraftInput(s)
		if err != nil {
			if ops != nil {
				t.Fatal("leaked partial batch")
			}
			return
		}
		var input []map[string]any
		if !json.Valid([]byte(s)) || json.Unmarshal([]byte(s), &input) != nil || len(input) != len(ops) || len(input) == 0 || len(input) > 128 || len(s) > 1<<20 {
			t.Fatal("invalid request accepted")
		}
		for i, op := range ops {
			if input[i]["op"] != op.Op || op.Op == "add" && input[i]["id"] != nil || op.ID != "" && input[i]["id"] != op.ID {
				t.Fatal(i, op)
			}
		}
	})
}
