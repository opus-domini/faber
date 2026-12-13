package cli

import (
	"fmt"
	"io"
	"slices"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/audit"
	"github.com/opus-domini/faber/pkg/faber"
)

func newCheckCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "check",
		Short: "Verify the installed workflow without running project code",
		Long: "Verify that the managed files match their recorded hashes, that .work/ is\n" +
			"ignored by Git, and that specs/ and the repository root hold no stray\n" +
			"binaries or test output.\n\n" +
			"The report names the installed harness version and the languages the\n" +
			"project writes docs/ and specs/ in, so nobody reads .faber.json for them.\n\n" +
			"check never runs project code and never judges a record's content.\n" +
			"Use faber <resource> check for one record and run the team's own tests separately.",
		Example: "  faber check\n  faber check --json\n  faber -C ../service check",
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			target := projectDir(cmd)
			report, err := audit.Check(target)
			if err != nil {
				return err
			}
			targetHints(&report)
			if asJSON(cmd) {
				if err := writeJSON(cmd.OutOrStdout(), report); err != nil {
					return err
				}
			} else {
				printAuditReport(cmd.OutOrStdout(), report, stylerOf(cmd))
			}
			if !report.Passed {
				return faber.ErrCheckFailed
			}
			return nil
		},
	}
	return cmd
}

func targetHints(report *audit.Report) {
	for i := range report.Findings {
		f := &report.Findings[i]
		f.Hint = projectHint(report.Path, f.Hint)
	}
}

func printAuditReport(w io.Writer, report audit.Report, s styler) {
	printTitle(w, "check", report.Path)
	if report.Project != nil {
		printContext(w, report.HarnessVersion, *report.Project)
	}
	printFindings(w, report, s)
}

// printFindings lists every rule, then the count, then one hint per distinct next step.
func printFindings(w io.Writer, report audit.Report, s styler) {
	rows := make([][]string, len(report.Findings))
	var hints []string
	for i, f := range report.Findings {
		badge := "PASS"
		if !f.Passed {
			badge = "FAIL"
		}
		rows[i] = []string{s.badge(badge), f.ID, f.Message}
		if f.Hint != "" && !slices.Contains(hints, f.Hint) {
			hints = append(hints, f.Hint)
		}
	}
	printRows(w, rowIndent, rows)
	_, _ = fmt.Fprintf(w, "%d passed, %d failed\n", report.PassedCount, report.FailedCount)
	for _, hint := range hints {
		printHint(w, s, hint)
	}
}
