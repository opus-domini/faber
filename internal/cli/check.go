package cli

import (
	"fmt"
	"io"
	"slices"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/audit"
	"github.com/opus-domini/faber/pkg/faber"
)

func newCheckCmd(stdoutIsTTY func() bool) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "check",
		Short: "Verify the installed workflow without running project code",
		Long: "Verify that the managed files match their recorded hashes, that .work/ is\n" +
			"ignored by Git, and that specs/ and the repository root hold no stray\n" +
			"binaries or test output.\n\n" +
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
				printAuditReport(cmd.OutOrStdout(), report, newStyler(stdoutIsTTY, false))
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
	_, _ = fmt.Fprintf(w, "Faber check · %s\n", report.Path)
	printFindings(w, report, s)
}

func printFindings(w io.Writer, report audit.Report, s styler) {
	idWidth := findingIDWidth(report.Findings)
	var hints []string
	for _, f := range report.Findings {
		badge := "PASS"
		if !f.Passed {
			badge = "FAIL"
		}
		_, _ = fmt.Fprintf(w, "  %s  %-*s  %s\n", s.badge(badge), idWidth, f.ID, f.Message)
		if !f.Passed && f.Hint != "" && !slices.Contains(hints, f.Hint) {
			hints = append(hints, f.Hint)
		}
	}
	for _, hint := range hints {
		_, _ = fmt.Fprintf(w, "%s %s\n", s.hintLabel(), hint)
	}
	_, _ = fmt.Fprintf(w, "%d passed, %d failed\n", report.PassedCount, report.FailedCount)
}

// findingIDWidth sizes the finding-ID column from the longest ID in the listing,
// so a new long rule ID never collapses the gap before the name column.
func findingIDWidth(findings []audit.Finding) int {
	width := 0
	for _, f := range findings {
		width = max(width, len(f.ID))
	}
	return width
}
