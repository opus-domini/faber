package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/audit"
	"github.com/opus-domini/faber/pkg/faber"
)

func newCheckCmd(stdoutIsTTY func() bool) *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "check [path]",
		Short: "Audit a Go repository for Golden Path and SDLC harness compliance",
		Long: "Audit a Go repository against the base Golden Path invariants (go.mod, mise.toml,\n" +
			"golangci-lint v2 depguard, Makefile gates, hardened CI, AGENTS.md, 8 sdlc-* skills,\n" +
			"specs/README.md, .work/ ignored, no test/coverage artifacts at the repository root,\n" +
			"no binary media or HTML previews under specs/, Docsify, TestDocsSidebar,\n" +
			"go-test-nonempty.sh, and .faber.json parity) plus contextual rules for\n" +
			"capabilities declared in .faber.json (storage:{sqlite,postgres,mysql,mariadb}, web, omarchy).\n\n" +
			"Static only. The assessment compares capabilities with layout clues and lists active rules.\n" +
			"Run make ci-fast separately to exercise project checks. Each failed finding includes a hint.\n\n" +
			"EXIT CODES:\n" +
			"  0   All checks passed\n" +
			"  1   One or more compliance checks failed, or path could not be audited\n" +
			"  64  Invalid arguments or flags",
		Example: "  faber check .\n  faber check ../my-service --json",
		Args:    atMostOneArg,
		RunE: func(cmd *cobra.Command, args []string) error {
			target := "."
			if len(args) == 1 {
				target = args[0]
			}
			report, err := audit.Check(target)
			if err != nil {
				return err
			}
			if asJSON {
				if err := writeJSON(cmd.OutOrStdout(), report); err != nil {
					return err
				}
			} else {
				printAuditReport(cmd.OutOrStdout(), report, newStyler(stdoutIsTTY, asJSON))
			}
			if !report.Passed {
				return faber.ErrCheckFailed
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Emit audit report as JSON")
	return cmd
}

func printAuditReport(w io.Writer, report audit.Report, s styler) {
	_, _ = fmt.Fprintf(w, "Faber Golden Path Audit: %s\n", report.Path)
	idWidth := findingIDWidth(report.Findings)
	for _, f := range report.Findings {
		badge := "PASS"
		if !f.Passed {
			badge = "FAIL"
		}
		_, _ = fmt.Fprintf(w, "  [%s] %-*s %s (%s)\n", s.badge(badge), idWidth, f.ID, f.Name, f.Message)
		if !f.Passed && f.Hint != "" {
			_, _ = fmt.Fprintf(w, "         %s %s\n", s.hintLabel(), f.Hint)
		}
	}
	printAssessment(w, report.Assessment)
	_, _ = fmt.Fprintf(w, "Summary: %d passed, %d failed\n", report.PassedCount, report.FailedCount)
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

func printAssessment(w io.Writer, a *audit.Assessment) {
	if a == nil {
		return
	}
	_, _ = fmt.Fprintln(w, "Static assessment (no project commands executed):")
	for _, c := range a.Capabilities {
		rules := strings.Join(c.Rules, ", ")
		if rules == "" {
			rules = "no active rules"
		}
		_, _ = fmt.Fprintf(w, "  %s: declared=%t inferred=%t (%s)\n", c.Name, c.Declared, c.Inferred, rules)
	}
	for _, path := range a.RetiredFiles {
		_, _ = fmt.Fprintf(w, "  [RETIRED] %q: review the file and its manifest entry manually\n", path)
	}
	for _, hint := range a.Advice {
		_, _ = fmt.Fprintf(w, "  [REVIEW] %s\n", hint)
	}
}
