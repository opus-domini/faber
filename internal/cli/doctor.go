package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/doctor"
	"github.com/opus-domini/faber/pkg/faber"
)

func newDoctorCmd(runner doctor.Runner, stdoutIsTTY func() bool) *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Validate local Go, lint, and toolchain dependencies",
		Long: "Check whether required toolchain binaries (go, git, make, golangci-lint) and optional\n" +
			"tools (mise, govulncheck, node, npm) are installed and runnable on PATH.\n\n" +
			"EXIT CODES:\n" +
			"  0   All required tools are installed and healthy\n" +
			"  1   One or more required tools are missing or broken (see missing_required in --json)\n" +
			"  64  Invalid arguments or flags",
		Example: "  faber doctor\n  faber doctor --json",
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			report := doctor.RunWithRunner(cmd.Context(), runner)
			if asJSON {
				if err := writeJSON(cmd.OutOrStdout(), report); err != nil {
					return err
				}
			} else {
				printDoctorReport(cmd.OutOrStdout(), report, newStyler(stdoutIsTTY, asJSON))
			}
			if !report.Healthy {
				return faber.ErrCheckFailed
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Emit report as JSON")
	return cmd
}

func printDoctorReport(w io.Writer, report doctor.Report, s styler) {
	_, _ = fmt.Fprintln(w, "Faber Toolchain Doctor")
	for _, c := range report.Checks {
		status := "PASS"
		detail := c.Version
		if !c.Installed {
			if c.Required {
				status = "FAIL"
			} else {
				status = "WARN"
			}
			detail = c.Message
		} else if detail == "" {
			detail = c.Message
		}
		_, _ = fmt.Fprintf(w, "  [%s] %-14s %s\n", s.badge(status), c.Name, detail)
	}
	if report.Healthy {
		_, _ = fmt.Fprintln(w, "Result: healthy")
	} else {
		_, _ = fmt.Fprintf(w, "Result: missing required toolchain dependencies (%s)\n", strings.Join(report.MissingRequired, ", "))
	}
}
