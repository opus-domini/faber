package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/audit"
)

func TestAlignRows(t *testing.T) {
	green := ansiGreen + ansiBold + "PASS" + ansiReset
	cases := map[string]struct {
		rows [][]string
		want []string
	}{
		"each column is as wide as its widest cell": {
			[][]string{{"L7", "incomplete", "Complete the empty section"}, {"L11", "duplicate", "Use AC-01 once"}},
			[]string{"  L7   incomplete  Complete the empty section", "  L11  duplicate   Use AC-01 once"},
		},
		"a column that is empty in every row is left out": {
			[][]string{{"2026-11/02-a", "", "requirements.md"}, {"2026-12/13-bb", "", "requirements.md"}},
			[]string{"  2026-11/02-a   requirements.md", "  2026-12/13-bb  requirements.md"},
		},
		"a gap keeps the later cells in their column": {
			[][]string{{"a", "research.md", ""}, {"b", "", "requirements.md"}},
			[]string{"  a  research.md", "  b               requirements.md"},
		},
		"a short row does not end in spaces": {
			[][]string{{"research.md", "absent"}, {"requirements.md", "recognized", "sha256:0a"}},
			[]string{"  research.md      absent", "  requirements.md  recognized  sha256:0a"},
		},
		"color codes take no room": {
			[][]string{{green, "work-gitignored", "ok"}, {"FAIL", "faber-manifest", "missing"}},
			[]string{"  " + green + "  work-gitignored  ok", "  FAIL  faber-manifest   missing"},
		},
		"an accented letter is one character wide": {
			[][]string{{"0001", "Decisão", "a.md"}, {"0002", "Prazo", "b.md"}},
			[]string{"  0001  Decisão  a.md", "  0002  Prazo    b.md"},
		},
		"no rows, no lines": {nil, []string{}},
	}
	for name, tc := range cases {
		if got := alignRows(rowIndent, tc.rows); !slices.Equal(got, tc.want) {
			t.Errorf("%s:\n got %q\nwant %q", name, got, tc.want)
		}
	}
}

var (
	fullDigest   = regexp.MustCompile(`sha256:[0-9a-f]{64}`)
	evidenceDate = regexp.MustCompile(`- \*\*Recorded\*\* \d{4}-\d{2}-\d{2}`)
)

// report runs a command and returns its text with the values that change from run to run
// replaced: the project path, every digest and the date of an evidence line.
func report(t *testing.T, project string, code int, args ...string) string {
	t.Helper()
	return layout(t, project, cliResult(t, code, args...), args)
}

func layout(t *testing.T, project, got string, args []string) string {
	t.Helper()
	for line := range strings.SplitSeq(got, "\n") {
		indent := len(line) - len(strings.TrimLeft(line, " "))
		if line != strings.TrimRight(line, " \t") || strings.Contains(line, "\t") || indent != 0 && indent != 2 && indent != 4 {
			t.Fatalf("%v: line %q breaks the layout in\n%s", args, line, got)
		}
	}
	got = strings.ReplaceAll(got, project, "<project>")
	got = fullDigest.ReplaceAllString(got, "sha256:<digest>")
	got = strings.ReplaceAll(got, " on "+today()+"\n", " on <date>\n")
	return evidenceDate.ReplaceAllString(got, "- **Recorded** <date>")
}

// Every report has one layout: a title that names the command and its subject, rows in
// aligned columns, the result, then hints. A preview ends the same way in every command.
func TestReportLayout(t *testing.T) {
	prepareWorkflow(t, false)
	approveFixture(t, "plan")
	cliResult(t, 0, "execution", "new", workflowID)
	execution := cliResult(t, 0, "execution", "show", workflowID)
	project, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if project, err = filepath.EvalSymlinks(project); err != nil {
		t.Fatal(err)
	}
	record := []string{"execution", "record", workflowSlug, "--expect", digest(execution), "--input", "-"}
	const entry = `[{"op":"title","text":"The deadline is refused"},{"op":"done","ids":["M01.TASK01"]},{"op":"pass","ids":["M01.VAL01"],"text":"make test passed"}]`
	steps := []struct {
		name string
		code int
		args []string
		want string
	}{
		{"one spec", 0, []string{"status"}, `Faber status · <project>
  2026-01/05-compare-expiry-clocks  requirements.md  plan.md  execution.md
1 spec
`},
		{"records, then the open items under their plan", 0, []string{"status", workflowSlug}, `Faber status · 2026-01/05-compare-expiry-clocks
  research.md      absent
  requirements.md  recognized  sha256:<digest>  approved by Project owner on <date>
  plan.md          recognized  sha256:<digest>  approved by Project owner on <date>
    L42  [ ]  M01.TASK01   Confirm timeouts
    L46  [ ]  M01.VAL01    Confirm timeouts
    L47  [ ]  M01.VAL02    Confirm timeouts
    L51  [ ]  M01.CLOSE01  Confirm timeouts
    L57  [ ]  FINAL01      Verify all criteria against the final revision
    L58  [ ]  FINAL02      Verify that the documentation and the open risks match the result
  execution.md     recognized  sha256:<digest>  0 of 6
  review.md        absent
  Stands   Open: M01.TASK01 and 5 more
  Project  no commit
`},
		{"an edit preview reads like a diff", 0, append(slices.Clone(record), "--dry-run"), `Faber execution record · 2026-01/05-compare-expiry-clocks
  Would update  execution.md
    L23  [x]  M01.TASK01
    L24  [x]  M01.VAL01
    +    ### EV-001
    +
    +    **The deadline is refused**
    +
    +    - **Recorded** <date>
    +    - **Done** M01.TASK01
    +    - **Passed** M01.VAL01: make test passed
Dry run. No files written.
`},
		{"an edit prints the digest for the next one", 0, record, `Faber execution record · 2026-01/05-compare-expiry-clocks
  Updated  execution.md  sha256:<digest>
`},
		{"a draft preview", 0, []string{"spec", "new", "move-billing-to-events", "--date", "2026-11-02", "--dry-run"}, `Faber spec new · 2026-11/02-move-billing-to-events
  Would create  specs/2026-11/02-move-billing-to-events/requirements.md
Dry run. No files written.
`},
		{"a new spec prints only its ID", 0, []string{"spec", "new", "move-billing-to-events", "--date", "2026-11-02"}, "2026-11/02-move-billing-to-events\n"},
		{"another one", 0, []string{"spec", "new", "compare-queue-libraries-first", "--date", "2026-12-13"}, "2026-12/13-compare-queue-libraries-first\n"},
		{"a record that joins it prints the same ID", 0, []string{"research", "new", "compare-queue-libraries-first"}, "2026-12/13-compare-queue-libraries-first\n"},
		{"each kind of record has its own column", 0, []string{"status"}, `Faber status · <project>
  2026-01/05-compare-expiry-clocks                       requirements.md  plan.md  execution.md
  2026-11/02-move-billing-to-events                      requirements.md
  2026-12/13-compare-queue-libraries-first  research.md  requirements.md
3 specs
`},

		{"a removal preview", 0, []string{"work", "clean", "--dry-run"}, `Faber work clean · <project>
  Would remove  .work/tmp
Dry run. No files removed.
`},
		{"a removal", 0, []string{"work", "clean"}, "Faber work clean · <project>\nRemoved .work/tmp.\n"},
		{"nothing left to remove", 0, []string{"work", "clean"}, "Faber work clean · <project>\nNothing to remove. .work/tmp does not exist.\n"},
		{"a preparation preview", 0, []string{"work", "prepare", "--dry-run"}, `Faber work prepare · <project>
  Would prepare  .work/tmp
Dry run. No files written.
Hint: Run ` + "`faber work prepare`" + ` to apply
`},
		{"a preparation", 0, []string{"work", "prepare"}, "Faber work prepare · <project>\n  Prepared  .work/tmp\nWorkspace ready.\n"},
		{"nothing left to prepare", 0, []string{"work", "prepare"}, "Faber work prepare · <project>\nAlready prepared. No changes required.\n"},
		{"settings are only their rows", 0, []string{"config", "show"}, "docs-lang   en\nspecs-lang  en\n"},
		{"a setting preview", 0, []string{"config", "set", "--lang", "pt-br", "--dry-run"}, `Faber config set · <project>
  Would update  docs-lang   en → pt-BR
  Would update  specs-lang  en → pt-BR
Dry run. No files written.
Hint: Run ` + "`faber config set --lang pt-br`" + ` to apply
`},
		{"a setting change names what it does not touch", 0, []string{"config", "set", "--specs-lang", "pt-br"}, `Faber config set · <project>
  Updated  specs-lang  en → pt-BR
Saved to .faber.json. Existing pages and records keep their language.
`},
		{"a setting that is already there", 0, []string{"config", "set", "--specs-lang", "pt-BR"}, "Faber config set · <project>\nAlready set. No changes required.\n"},
	}
	for _, step := range steps {
		if got := layout(t, project, callEdit(t, step.code, entry, step.args...), step.args); got != step.want {
			t.Fatalf("%s:\n got:\n%s\nwant:\n%s", step.name, got, step.want)
		}
	}

	// A check lists its rules right under the title. When it fails, it states the count
	// before it says what to do.
	putFile(t, "coverage.out", "local")
	failed := report(t, project, 1, "check")
	if !strings.HasPrefix(failed, "Faber check · <project>\n  PASS  work-gitignored  ") ||
		!strings.HasSuffix(failed, "\n5 passed, 1 failed\nHint: Remove root artifacts before retrying. Use .work/tmp/ for disposable outputs after adoption\n") ||
		!strings.Contains(failed, "\n  FAIL  ephemeral-artifacts-in-work  ephemeral test/coverage artifacts at repo root: coverage.out\n") {
		t.Fatal(failed)
	}
}

// A check report lists the rules right under its title: it states integrity and carries no
// settings. A rule that passes can still carry a next step, and a hint shared by two rules
// prints once.
func TestCheckReport(t *testing.T) {
	const update = "Run `faber update --dry-run` to see what this version changes"
	report := audit.Report{
		Path: "/srv/app", PassedCount: 1, FailedCount: 1,
		Findings: []audit.Finding{
			{ID: "specs-contract", Message: "missing specs/README.md", Hint: update},
			{ID: "faber-manifest", Passed: true, Message: "schema v3 (faber 0.0.1, managed files to update: 2)", Hint: update},
		},
	}
	var out strings.Builder
	printAuditReport(&out, report, styler{})
	want := `Faber check · /srv/app
  FAIL  specs-contract  missing specs/README.md
  PASS  faber-manifest  schema v3 (faber 0.0.1, managed files to update: 2)
1 passed, 1 failed
Hint: Run ` + "`faber update --dry-run`" + ` to see what this version changes
`
	if out.String() != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out.String(), want)
	}
}
