package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/audit"
	"github.com/opus-domini/faber/internal/manifest"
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
			[][]string{{"2026-11/02-a", "", "spec.md"}, {"2026-12/13-bb", "", "spec.md"}},
			[]string{"  2026-11/02-a   spec.md", "  2026-12/13-bb  spec.md"},
		},
		"a gap keeps the later cells in their column": {
			[][]string{{"a", "research.md", ""}, {"b", "", "spec.md"}},
			[]string{"  a  research.md", "  b               spec.md"},
		},
		"a short row does not end in spaces": {
			[][]string{{"research.md", "absent"}, {"spec.md", "recognized", "sha256:0a"}},
			[]string{"  research.md  absent", "  spec.md      recognized  sha256:0a"},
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
	evidenceDate = regexp.MustCompile(`- \d{4}-\d{2}-\d{2} · `)
)

// report runs a command and returns its text with the values that change from run to run
// replaced: the project path, every digest and the date of an evidence line.
func report(t *testing.T, project string, code int, args ...string) string {
	t.Helper()
	got := cliResult(t, code, args...)
	for line := range strings.SplitSeq(got, "\n") {
		indent := len(line) - len(strings.TrimLeft(line, " "))
		if line != strings.TrimRight(line, " \t") || strings.Contains(line, "\t") || indent != 0 && indent != 2 && indent != 4 {
			t.Fatalf("%v: line %q breaks the layout in\n%s", args, line, got)
		}
	}
	got = strings.ReplaceAll(got, project, "<project>")
	got = fullDigest.ReplaceAllString(got, "sha256:<digest>")
	return evidenceDate.ReplaceAllString(got, "- <date> · ")
}

// Every report has one layout: a title that names the command and its subject, rows in
// aligned columns, the result, then hints. A preview ends the same way in every command.
func TestReportLayout(t *testing.T) {
	plan := prepareWorkflow(t, false)
	project, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if project, err = filepath.EvalSymlinks(project); err != nil {
		t.Fatal(err)
	}
	record := []string{"plan", "record", workflowSlug, "--done", "M01.TASK01,M01.VAL01", "--expect", digest(plan),
		"--phase", "local", "--revision", "diff 1", "--evidence", "make test passed"}
	steps := []struct {
		name string
		code int
		args []string
		want string
	}{
		{"one initiative", 0, []string{"status"}, `Faber status · <project>
  2026-01/05-compare-expiry-clocks  spec.md  plan.md
1 initiative
`},
		{"records, then the open items under their plan", 0, []string{"status", workflowSlug}, `Faber status · 2026-01/05-compare-expiry-clocks
  research.md  absent
  spec.md      recognized  sha256:<digest>
  plan.md      recognized  sha256:<digest>
    L34  [ ]  M01.TASK01   Confirm timeouts
    L35  [ ]  M01.VAL01    Confirm timeouts
    L36  [ ]  M01.VAL02    Confirm timeouts
    L37  [ ]  M01.CLOSE01  Confirm timeouts
    L44  [ ]               Verify all criteria against the final revision.
    L45  [ ]               Recheck documentation and outstanding work for this phase.
  review.md    absent
`},
		{"an edit preview reads like a diff", 0, append(slices.Clone(record), "--dry-run"), `Faber plan record · 2026-01/05-compare-expiry-clocks
  Would update  plan.md
    L34  [x]  M01.TASK01
    L35  [x]  M01.VAL01
    +    ## Evidence
    +
    +    - <date> · Completed M01.TASK01, M01.VAL01 · local · diff 1 · make test passed
Dry run. No files written.
`},
		{"an edit prints the digest for the next one", 0, record, `Faber plan record · 2026-01/05-compare-expiry-clocks
  Updated  plan.md  sha256:<digest>
`},
		{"a draft preview", 0, []string{"spec", "new", "move-billing-to-events", "--date", "2026-11-02", "--dry-run"}, `Faber spec new · 2026-11/02-move-billing-to-events
  Would create  specs/2026-11/02-move-billing-to-events/spec.md
Dry run. No files written.
`},
		{"a new record prints only its ID", 0, []string{"spec", "new", "move-billing-to-events", "--date", "2026-11-02"}, "2026-11/02-move-billing-to-events\n"},
		{"another one", 0, []string{"research", "new", "compare-queue-libraries-first", "--date", "2026-12-13"}, "2026-12/13-compare-queue-libraries-first\n"},
		{"each kind of record has its own column", 0, []string{"status"}, `Faber status · <project>
  2026-01/05-compare-expiry-clocks                       spec.md  plan.md
  2026-11/02-move-billing-to-events                      spec.md
  2026-12/13-compare-queue-libraries-first  research.md
3 initiatives
`},
		{"a listing is only its rows", 0, []string{"spec", "list"}, "2026-01/05-compare-expiry-clocks\n2026-11/02-move-billing-to-events\n"},
		{"a removal preview", 0, []string{"work", "clean", "--dry-run"}, `Faber work clean · <project>
  Would remove  .work/tmp
Dry run. No files removed.
`},
		{"a removal", 0, []string{"work", "clean"}, "Faber work clean · <project>\nRemoved .work/tmp.\n"},
		{"nothing left to remove", 0, []string{"work", "clean"}, "Faber work clean · <project>\nNothing to remove. .work/tmp does not exist.\n"},
	}
	for _, step := range steps {
		if got := report(t, project, step.code, step.args...); got != step.want {
			t.Fatalf("%s:\n got:\n%s\nwant:\n%s", step.name, got, step.want)
		}
	}

	// A check names the harness and the languages under its title. When it fails, it states
	// the count before it says what to do.
	putFile(t, "coverage.out", "local")
	failed := report(t, project, 1, "check")
	if !strings.HasPrefix(failed, "Faber check · <project>\nHarness dev · Docs en · Specs en\n  PASS  work-gitignored  ") ||
		!strings.HasSuffix(failed, "\n5 passed, 1 failed\nHint: Remove root artifacts before retrying. Use .work/tmp/ for disposable outputs after adoption\n") ||
		!strings.Contains(failed, "\n  FAIL  ephemeral-artifacts-in-work  ephemeral test/coverage artifacts at repo root: coverage.out\n") {
		t.Fatal(failed)
	}
}

// A check report opens with the harness and the languages when a manifest names them. A
// rule that passes can still carry a next step, and a hint shared by two rules prints once.
func TestCheckReport(t *testing.T) {
	const update = "Run `faber update --dry-run` to see what this version changes"
	report := audit.Report{
		Path: "/srv/app", HarnessVersion: "0.0.1", Project: &manifest.ProjectInfo{DocsLang: "en", SpecsLang: "pt-BR"},
		PassedCount: 1, FailedCount: 1,
		Findings: []audit.Finding{
			{ID: "specs-contract", Message: "missing specs/README.md", Hint: update},
			{ID: "faber-manifest", Passed: true, Message: "schema v3 (faber 0.0.1, managed files to update: 2)", Hint: update},
		},
	}
	var out strings.Builder
	printAuditReport(&out, report, styler{})
	want := `Faber check · /srv/app
Harness 0.0.1 · Docs en · Specs pt-BR
  FAIL  specs-contract  missing specs/README.md
  PASS  faber-manifest  schema v3 (faber 0.0.1, managed files to update: 2)
1 passed, 1 failed
Hint: Run ` + "`faber update --dry-run`" + ` to see what this version changes
`
	if out.String() != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out.String(), want)
	}

	// Without a readable manifest there is nothing to name, so the line is left out.
	report.HarnessVersion, report.Project = "", nil
	out.Reset()
	printAuditReport(&out, report, styler{})
	if got := out.String(); strings.Contains(got, "Harness") || !strings.HasPrefix(got, "Faber check · /srv/app\n  FAIL  specs-contract") {
		t.Fatal(got)
	}
}
