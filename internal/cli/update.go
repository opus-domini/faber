package cli

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/updater"
	"github.com/opus-domini/faber/pkg/faber"
)

func newUpdateCmd(stdoutIsTTY func() bool) *cobra.Command {
	var (
		dryRun bool
		force  bool
		asJSON bool
	)

	cmd := &cobra.Command{
		Use:     "update [path]",
		Aliases: []string{"sync"},
		Short:   "Evolve managed SDLC skills and harness scripts safely using .faber.json",
		Long: "Evolve the 13 canonical harness files (8 sdlc-* skills with structured assets/scripts,\n" +
			"specs/README.md, scripts/go-test-nonempty.sh, internal/contract/docs_test.go) using two-phase 3-way\n" +
			"SHA-256 conflict detection confined to the repository root via os.OpenRoot.\n\n" +
			"OWNERSHIP & SAFETY:\n" +
			"  - Requires an existing .faber.json manifest (use `faber init` to adopt brownfield repositories).\n" +
			"  - Never modifies application business code (cmd/, internal/health/, internal/api/, Makefile).\n" +
			"  - The checklist covers team-owned files. Retired files stay on disk for manual review.\n" +
			"  - Downgrades are refused even with --force. A dev build can preview a release but cannot replace it.\n" +
			"  - Untouched files (disk hash == .faber.json baseline) update automatically.\n" +
			"  - Any conflict stops the entire update before writing (exit 1). --force replaces local edits.\n\n" +
			"EXIT CODES:\n" +
			"  0   All managed files converged (or dry-run found zero conflicts)\n" +
			"  1   Missing .faber.json, unresolved conflicts, incompatible manifest or version, or I/O error\n" +
			"  64  Invalid arguments or flags",
		Example: "  faber update . --dry-run --json\n  faber update ../my-service\n  faber update ../my-service --force --json",
		Args:    atMostOneArg,
		RunE: func(cmd *cobra.Command, args []string) error {
			target := "."
			if len(args) == 1 {
				target = args[0]
			}
			report, err := updater.Update(target, updater.Options{
				DryRun: dryRun,
				Force:  force,
			})
			if err != nil {
				return err
			}
			if asJSON {
				if err := writeJSON(cmd.OutOrStdout(), report); err != nil {
					return err
				}
			} else {
				printUpdateReport(cmd.OutOrStdout(), report, newStyler(stdoutIsTTY, asJSON))
			}
			if report.Conflicts > 0 {
				return faber.ErrCheckFailed
			}
			return nil
		},
	}

	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Preview updates and conflicts without writing files")
	cmd.Flags().BoolVar(&force, "force", false, "Overwrite locally modified managed files with canonical versions")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Emit update report as JSON")
	return cmd
}

func printUpdateReport(w io.Writer, report updater.Report, s styler) {
	mode, summaryLabel := reportLabels(report.DryRun, report.Conflicts)
	_, _ = fmt.Fprintf(w, "Faber Harness Update (%s): %s\n", mode, report.Path)
	switch {
	case report.DryRun && report.ManifestUpdated:
		_, _ = fmt.Fprintf(w, "  Manifest: %s -> %s (planned)\n", report.PreviousVersion, report.TargetVersion)
	case report.ManifestUpdated:
		_, _ = fmt.Fprintf(w, "  Manifest: %s -> %s (updated)\n", report.PreviousVersion, report.TargetVersion)
	default:
		_, _ = fmt.Fprintf(w, "  Manifest: %s (unchanged)\n", report.PreviousVersion)
	}
	pathWidth := changePathWidth(report.Changes)
	for _, c := range report.Changes {
		if c.Reason != "" {
			_, _ = fmt.Fprintf(w, "  [%s] %-*s (%s)\n", s.actionBadge(string(c.Action)), pathWidth, c.Path, c.Reason)
		} else {
			_, _ = fmt.Fprintf(w, "  [%s] %s\n", s.actionBadge(string(c.Action)), c.Path)
		}
	}
	_, _ = fmt.Fprintf(
		w,
		"%s: %d created, %d updated, %d unchanged, %d conflict(s)\n",
		summaryLabel, report.Created, report.Updated, report.Unchanged, report.Conflicts,
	)
	printAssessment(w, report.Assessment)
	for _, item := range report.Checklist {
		_, _ = fmt.Fprintf(w, "  [TODO] %s: %s. %s\n", item.ID, item.Message, item.Hint)
	}
	if report.NextAction != "" {
		_, _ = fmt.Fprintf(w, "Next: %s\n", report.NextAction)
	}
}

// changePathWidth sizes the managed-path column from the longest path in the
// listing, so a long managed path never pushes its reason out of line.
func changePathWidth(changes []updater.Change) int {
	width := 0
	for _, c := range changes {
		width = max(width, len(c.Path))
	}
	return width
}
