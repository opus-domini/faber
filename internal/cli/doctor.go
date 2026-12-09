package cli

import (
	"fmt"
	"io"
	"os"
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
			"tools (mise, govulncheck, node, npm) are installed and runnable on PATH. golangci-lint\n" +
			"must be v2, built with a Go major.minor at least as new as the go directive of the\n" +
			"nearest go.mod in or above the current directory; outside a Go module that comparison\n" +
			"is skipped.\n\n" +
			"In --json mode, each check's installed means found on PATH and healthy is true only when\n" +
			"usable; optional tools never make top-level healthy false.\n\n" +
			"EXIT CODES:\n" +
			"  0   All required tools are installed and healthy\n" +
			"  1   A required tool is missing, broken, or incompatible (golangci-lint before v2 or built with an older Go minor)\n" +
			"  64  Invalid arguments or flags",
		Example: "  faber doctor\n  faber doctor --json",
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cwd, _ := os.Getwd()
			report := doctor.Run(cmd.Context(), runner, doctor.Options{Dir: cwd})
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
	nameWidth := toolNameWidth(report.Checks)
	var unhealthyRequired []string
	for _, c := range report.Checks {
		status := "PASS"
		detail := c.Version
		if c.BuiltWith != "" && detail != "" {
			detail = fmt.Sprintf("%s (built with %s)", detail, c.BuiltWith)
		}
		if !c.Healthy {
			if c.Required {
				status = "FAIL"
				unhealthyRequired = append(unhealthyRequired, c.Name)
			} else {
				status = "WARN"
			}
			detail = c.Message
		} else if detail == "" {
			detail = c.Message
		}
		_, _ = fmt.Fprintf(w, "  [%s] %-*s %s\n", s.badge(status), nameWidth, c.Name, detail)
	}
	switch {
	case report.Healthy:
		_, _ = fmt.Fprintln(w, "Result: healthy")
	case len(report.MissingRequired) > 0 && len(report.MissingRequired) == len(unhealthyRequired):
		_, _ = fmt.Fprintf(w, "Result: missing required toolchain dependencies (%s)\n", strings.Join(report.MissingRequired, ", "))
	default:
		_, _ = fmt.Fprintf(w, "Result: unhealthy required toolchain dependencies (%s)\n", strings.Join(unhealthyRequired, ", "))
	}
}

// toolNameWidth sizes the tool-name column from the longest tool name in the
// report, so adding a longer tool name never collapses the gap before detail.
func toolNameWidth(checks []doctor.ToolCheck) int {
	width := 0
	for _, c := range checks {
		width = max(width, len(c.Name))
	}
	return width
}
