package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/opus-domini/faber/internal/spec"
)

func refusedAtATerminal(t *testing.T, next []string) {
	t.Helper()
	code, shown := atTerminal(t, nil, "approve", workflowID)
	if code != 1 {
		t.Fatal(code, shown)
	}
	contains(t, shown, next...)
}

// seenAtATerminal checks what is on the screen when the question comes, and
// that --dry-run shows it without one.
func seenAtATerminal(t *testing.T, want []string) {
	t.Helper()
	gitName(t, "Ana Lima")
	code, shown := atTerminal(t, typing("n\n"), "approve", workflowID)
	if code != 1 {
		t.Fatal(code, shown)
	}
	contains(t, shown, append(want, askedFor)...)
	if code, shown = atTerminal(t, nil, "approve", workflowID, "--dry-run"); code != 0 {
		t.Fatal(code, shown)
	}
	contains(t, shown, append(want, dryRunResult)...)
}

// The guides show the whole session. The part after the first blank line exists
// only at a terminal.
func TestGuidesShowTheQuestion(t *testing.T) {
	repo, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	scope, plan := guideRecord(t, "guides/first-feature", "## 1."), guideRecord(t, "guides/plan-a-feature", "## 1.")
	approveProject(t, holdScope)
	gitName(t, "Lab owner")
	id := strings.TrimSpace(cliResult(t, 0, "spec", "new", "expire-stale-reservations", "--compact", "--date", "2026-12-13"))
	for _, step := range []struct{ page, kind, text string }{
		{"docs/guides/first-feature.md", spec.Requirements, scope}, {"docs/guides/plan-a-feature.md", spec.Plan, plan},
	} {
		file := "specs/" + id + "/" + step.kind + ".md"
		header, _, _ := strings.Cut(readFile(t, file), "## 1.")
		putFile(t, file, header+step.text)
		contains(t, readFile(t, filepath.Join(repo, step.page)), "\nfaber approve expire-stale-reservations\n")
		code, shown := atTerminal(t, typing("y\n"), "approve", "expire-stale-reservations")
		if code != 0 {
			t.Fatal(code, shown)
		}
		shown = strings.ReplaceAll(strings.ReplaceAll(shown, "\r\n", "\n"), today(), "2026-12-13")
		for _, first := range []string{"Faber approve · " + id, "Faber records the decision. It does not verify the person."} {
			want := documented(t, repo, step.page, first, 1)
			if !strings.Contains(exampleDigest.ReplaceAllString(shown, "sha256:<digest>"), exampleDigest.ReplaceAllString(want, "sha256:<digest>")) {
				t.Errorf("%s shows\n%s\nand the terminal shows\n%s", step.page, want, shown)
			}
		}
		if step.kind == spec.Requirements {
			cliResult(t, 0, "plan", "new", id)
		}
	}
	cliResult(t, 0, "execution", "new", id, "--dry-run")
}

func TestApproveScopeAndPlan(t *testing.T) {
	approveProject(t, holdScope)
	gitName(t, "Ana Lima")
	reviewed := digest(readFile(t, scopeFile))
	code, shown := atTerminal(t, typing("y\n"), "approve", workflowSlug)
	if code != 0 {
		t.Fatal(code, shown)
	}
	contains(t, shown, reviewed[:len("sha256:")+12], "Record that Ana Lima approves "+scopeFile+"?", "Recorded in "+scopeFile+": approved by Ana Lima on "+today(), "`faber plan new "+workflowID+"`")
	if g := approvalOf(t, spec.Requirements); g != (spec.Approval{State: spec.GateApproved, Actor: "Ana Lima", Date: today(), Source: "Answered at a terminal", Digest: reviewed}) {
		t.Fatal(g)
	}
	openPlan(t)
	code, plan := atTerminal(t, typing("y\n"), "approve", workflowSlug)
	if code != 0 {
		t.Fatal(code, plan)
	}
	contains(t, plan, "Record that Ana Lima approves "+planDraftFile+"?", "Recorded in "+planDraftFile, "`faber execution new "+workflowID+"`")
	if g := approvalOf(t, spec.Plan); g.State != spec.GateApproved || g.Requirements != digest(readFile(t, scopeFile)) {
		t.Fatal(g)
	}
	cliResult(t, 0, "execution", "new", workflowID, "--dry-run")
	for _, bad := range []string{"--expect", "--json", "{"} {
		if strings.Contains(shown+plan, bad) {
			t.Fatalf("a person at a terminal needs no %q:\n%s%s", bad, shown, plan)
		}
	}
}

func TestApproveAnswers(t *testing.T) {
	const endOfInput = "\x04"
	for _, tc := range []struct {
		name   string
		answer func(io.Writer, func())
		code   int
	}{
		{"y", typing("y\n"), 0},
		{"YES", typing("YES\n"), 0},
		{"n", typing("n\n"), 1},
		{"yep", typing("yep\n"), 1},
		{"Enter alone", typing("\n"), 1},
		{"end of the input", typing(endOfInput), 1},
		// The first Ctrl+D sends what was typed, the second ends the input.
		{"y without Enter", typing("y" + endOfInput + endOfInput), 1},
		{"y on the second line", typing("n\ny\n"), 1},
		{"Ctrl+C", func(_ io.Writer, cancel func()) { cancel() }, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			approveProject(t, holdScope)
			gitName(t, "Ana Lima")
			before := projectTree(t)
			code, shown := atTerminal(t, tc.answer, "approve", workflowID)
			if code != tc.code {
				t.Fatal(code, shown)
			}
			if tc.code == 0 {
				if g := approvalOf(t, spec.Requirements); g.State != spec.GateApproved {
					t.Fatal(g)
				}
				return
			}
			contains(t, shown, askedFor, "nothing was recorded")
			if !maps.Equal(before, projectTree(t)) {
				t.Fatal("no approval, but the project changed")
			}
		})
	}
}

func TestApproveNamesThePerson(t *testing.T) {
	current := digest(holdScope)
	for _, tc := range []struct {
		name, git string
		args      []string
		source    string
	}{
		{"from Git", "Ana Lima", nil, terminalSource},
		{"from --by", "Build agent", []string{"--by", "Ana Lima"}, terminalSource},
		{"every option", "Build agent", []string{"--by", "Ana Lima", "--source", "PR 12", "--expect", current}, "PR 12"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			approveProject(t, holdScope)
			gitName(t, tc.git)
			code, shown := atTerminal(t, typing("y\n"), append([]string{"approve", workflowID}, tc.args...)...)
			if code != 0 {
				t.Fatal(code, shown)
			}
			contains(t, shown, "Faber records the decision. It does not verify the person.\nRecord that Ana Lima approves "+scopeFile+askedFor)
			if g := approvalOf(t, spec.Requirements); g.Actor != "Ana Lima" || g.Source != tc.source {
				t.Fatal(g)
			}
		})
	}
	t.Run("a name that is not UTF-8", func(t *testing.T) {
		approveProject(t, holdScope)
		gitName(t, "Jos\xe9 Lima")
		code, shown := atTerminal(t, typing("y\n"), "approve", workflowID)
		if code != 64 || !strings.Contains(shown, `pass --by as UTF-8 text. Faber cannot record "Jos\xe9 Lima"`) || strings.Contains(shown, "[y/N]") {
			t.Fatal(code, shown)
		}
		assertFile(t, scopeFile, holdScope)
	})
	t.Run("nobody", func(t *testing.T) {
		approveProject(t, holdScope)
		before := projectTree(t)
		code, shown := atTerminal(t, nil, "approve", workflowID)
		if code != 64 || !strings.Contains(shown, "git config user.name is empty. Pass --by") {
			t.Fatal(code, shown)
		}
		if !maps.Equal(before, projectTree(t)) {
			t.Fatal("the project changed")
		}
	})
}

func TestApproveOutsideATerminal(t *testing.T) {
	const old = "sha256:0000"
	current := digest(holdScope)
	complete := []string{"--expect", current, "--by", "Ana Lima", "--source", "PR 12"}
	stale := []string{"--expect", old, "--by", "Ana Lima", "--source", "PR 12"}
	for _, tc := range []struct {
		name  string
		input string
		args  []string
		code  int
		want  string
	}{
		{"pipe with y", "pipe", nil, 64, "printed"},
		{"null", "null", nil, 64, "printed"},
		{"pipe without a source", "pipe", []string{"--expect", current, "--by", "Ana Lima"}, 64, "printed"},
		{"pipe with an old digest", "pipe", stale, 1, current},
		{"null with every option", "null", complete, 0, "Recorded in"},
		{"terminal with --json", "terminal", append([]string{"--json"}, complete...), 0, `"state": "approved"`},
		{"terminal with --json alone", "terminal", []string{"--json"}, 64, "printed"},
		{"terminal with an old digest", "terminal", []string{"--expect", old}, 1, current},
		{"output in a file", "redirected", nil, 64, "printed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			approveProject(t, holdScope)
			gitName(t, "Build agent")
			before := projectTree(t)
			code, shown := outsideATerminal(t, tc.input, append([]string{"approve", workflowID}, tc.args...)...)
			if code != tc.code || strings.Contains(shown, "[y/N]") {
				t.Fatal(code, shown)
			}
			if tc.code == 0 {
				contains(t, shown, tc.want)
				if g := approvalOf(t, spec.Requirements); g.Actor != "Ana Lima" || g.Source != "PR 12" {
					t.Fatal(g)
				}
				return
			}
			if !maps.Equal(before, projectTree(t)) {
				t.Fatal("the project changed")
			}
			if tc.want != "printed" {
				contains(t, shown, tc.want)
				return
			}
			if strings.HasPrefix(shown, "{") {
				var failure struct{ Error struct{ Message string } }
				if err := json.Unmarshal([]byte(shown), &failure); err != nil {
					t.Fatal(err)
				}
				shown = failure.Error.Message
			}
			command := commandIn(t, shown)
			contains(t, command, "--expect "+current)
			if slices.Contains(tc.args, "--json") != strings.HasSuffix(command, " --json") {
				t.Fatal("the command answers in another form than this one", command)
			}
			if strings.Contains(shown, "Build agent") || strings.Contains(shown, terminalSource) {
				t.Fatal("the command names a person or a source that nobody gave", shown)
			}
			// A command with a placeholder records nothing. The complete one does.
			if code, out := inShell(t, command); code != 64 {
				t.Fatal(code, out)
			}
			assertFile(t, scopeFile, holdScope)
			command = strings.NewReplacer(personPlaceholder, "Ana Lima", sourcePlaceholder, "PR 12").Replace(command)
			if code, out := inShell(t, command); code != 0 {
				t.Fatal(code, out)
			}
			if g := approvalOf(t, spec.Requirements); g.State != spec.GateApproved {
				t.Fatal(g)
			}
		})
	}
}

// outsideATerminal runs a command where Faber must not ask. The output is still
// a terminal unless it is the part that is redirected.
func outsideATerminal(t *testing.T, input string, args ...string) (int, string) {
	t.Helper()
	var in *os.File
	switch input {
	case "terminal":
		return atTerminal(t, nil, args...)
	case "pipe":
		read, write, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = read.Close() }()
		if _, err := write.WriteString("y\n"); err != nil {
			t.Fatal(err)
		}
		if err := write.Close(); err != nil {
			t.Fatal(err)
		}
		in = read
	case "null":
		null, err := os.Open(os.DevNull)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = null.Close() }()
		in = null
	case "redirected":
		person, program := openTerminal(t)
		if _, err := person.WriteString("y\n"); err != nil {
			t.Fatal(err)
		}
		out, err := os.Create(t.TempDir() + "/out")
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = out.Close() }()
		var diag bytes.Buffer
		// A question here has no screen, so it would wait for good.
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()
		code := execute(ctx, program, out, &diag, args, defaultDeps())
		return code, readFile(t, out.Name()) + diag.String()
	}
	return session{input: in}.run(t, args...)
}

// Keys pressed before the text was on the screen say nothing about it.
func TestApproveIgnoresAnEarlyAnswer(t *testing.T) {
	approveProject(t, holdScope)
	gitName(t, "Ana Lima")
	for early, later := range map[string]string{"y\n": "n\n", "y": "\n"} {
		answered := false
		code, shown := session{early: early, answer: func(keyboard io.Writer, _ func()) {
			answered = true
			_, _ = io.WriteString(keyboard, later)
		}}.run(t, "approve", workflowID)
		if code != 1 || !answered {
			t.Fatal(code, shown)
		}
		contains(t, shown, "none yet\n", askedFor, "nothing was recorded")
		assertFile(t, scopeFile, holdScope)
	}
}

func TestApproveOnlyTheTextShown(t *testing.T) {
	t.Run("the record changes while the question waits", func(t *testing.T) {
		approveProject(t, holdScope)
		gitName(t, "Ana Lima")
		code, shown := atTerminal(t, func(keyboard io.Writer, _ func()) {
			publishDraftEdit(t, spec.Requirements, `[{"op":"replace-text","id":"NFR-01","old":"Read one clock.","new":"Read one shared clock."}]`,
				`{"op":"replace-text","target":"NFR-01","exact":"Read one shared clock."}`, true)
			_, _ = io.WriteString(keyboard, "y\n")
		}, "approve", workflowID)
		if code != 1 {
			t.Fatal(code, shown)
		}
		contains(t, shown, " requirements.md changed before the decision was recorded. Nothing was recorded. Read the new text with `faber requirements show "+workflowID+"`. Then run `faber approve "+workflowID+"` again")
		assertFile(t, scopeFile, strings.Replace(holdScope, "Read one clock.", "Read one shared clock.", 1))
	})
	for _, c := range []struct {
		waits   string
		changes []string
		says    string
	}{
		{spec.Requirements, []string{spec.Research}, "research.md changed"},
		{spec.Requirements, []string{spec.Requirements, spec.Research}, "requirements.md and research.md changed"},
		{spec.Plan, []string{spec.Research}, "research.md changed"},
		{spec.Plan, []string{spec.Plan, spec.Research}, "plan.md and research.md changed"},
		{spec.Plan, []string{spec.Plan, spec.Requirements}, "plan.md and requirements.md changed"},
		{spec.Plan, []string{spec.Plan, spec.Requirements, spec.Research}, "plan.md, requirements.md and research.md changed"},
	} {
		t.Run("under the "+c.waits+", "+c.says, func(t *testing.T) {
			approveProject(t, holdScope)
			gitName(t, "Ana Lima")
			cliResult(t, 0, "research", "new", workflowID)
			putFile(t, workflowDir+"research.md", filled(readFile(t, workflowDir+"research.md")))
			replaceOnce(t, scopeFile, "Read one clock.", "Read one clock, as in [REF-01](research.md).")
			if c.waits == spec.Plan {
				approveNow(t, spec.Requirements)
				openPlan(t)
			}
			project, err := os.Getwd()
			if err != nil {
				t.Fatal(err)
			}
			record := func(kind string) string { return filepath.Join(project, workflowDir+kind+".md") }
			want := readFile(t, record(c.waits))
			if slices.Contains(c.changes, c.waits) {
				want += "\nThe opposite holds.\n"
			}
			t.Chdir(t.TempDir())
			code, shown := atTerminal(t, func(keyboard io.Writer, _ func()) {
				for _, kind := range c.changes {
					putFile(t, record(kind), readFile(t, record(kind))+"\nThe opposite holds.\n")
				}
				_, _ = io.WriteString(keyboard, "y\n")
			}, "-C", project, "approve", workflowID)
			if code != 1 {
				t.Fatal(code, shown)
			}
			assertFile(t, record(c.waits), want)
			// The question shows changes only since an approval, and never the
			// research, so the message names a command for each new text.
			at := "`faber -C '" + project + "' "
			var show []string
			for _, kind := range slices.Sorted(slices.Values(c.changes)) {
				show = append(show, at+kind+" show "+workflowID+"`")
				contains(t, cliResult(t, 0, "-C", project, kind, "show", workflowID), "The opposite holds.")
			}
			commands := strings.Join(show, ", ")
			if last := len(show) - 1; last > 0 {
				commands = strings.Join(show[:last], ", ") + " and " + show[last]
			}
			contains(t, shown, " "+c.says+" before the decision was recorded. Nothing was recorded. Read the new text with "+commands+". Then run "+at+"approve "+workflowID+"` again")
		})
	}
	t.Run("research that nobody cites changes", func(t *testing.T) {
		approveProject(t, holdScope)
		gitName(t, "Ana Lima")
		code, shown := atTerminal(t, func(keyboard io.Writer, _ func()) {
			putFile(t, workflowDir+"research.md", "# Notes\n")
			_, _ = io.WriteString(keyboard, "y\n")
		}, "approve", workflowID)
		if code != 0 {
			t.Fatal(code, shown)
		}
	})
	t.Run("the scope changes while the plan waits", func(t *testing.T) {
		approveProject(t, holdScope)
		gitName(t, "Ana Lima")
		approveNow(t, spec.Requirements)
		openPlan(t)
		plan := readFile(t, planDraftFile)
		project, err := os.Getwd()
		if err != nil {
			t.Fatal(err)
		}
		t.Chdir(t.TempDir())
		code, shown := atTerminal(t, func(keyboard io.Writer, _ func()) {
			replaceOnce(t, filepath.Join(project, scopeFile), "Read one clock.", "Read one shared clock.")
			_, _ = io.WriteString(keyboard, "y\n")
		}, "-C", project, "approve", workflowID)
		if code != 1 {
			t.Fatal(code, shown)
		}
		contains(t, shown, " requirements.md changed before the decision was recorded. Nothing was recorded. Read the new text with `faber -C '"+project+"' requirements show "+workflowID+"`. Then run")
		t.Chdir(project)
		assertFile(t, planDraftFile, plan)
	})
}
