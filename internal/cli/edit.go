package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/initiative"
	"github.com/opus-domini/faber/internal/manifest"
)

func newPlanRecordCmd() *cobra.Command {
	var change initiative.Change
	var batch initiative.Batch
	cmd := &cobra.Command{
		Use:   "record <id-or-slug>",
		Short: "Mark plan items done with their evidence, or reopen them",
		Long: "Check or uncheck plan items within one milestone and append one evidence\n" +
			"line to plan.md. Nothing else in the file changes.\n\n" +
			"--expect takes the plan digest printed by faber status. A plan edited since\n" +
			"then is refused, so evidence is never recorded against text nobody read.\n" +
			"--evidence is stored as plain text: the command that ran and its result,\n" +
			"or the reason for reopening. Faber never runs it.",
		Example: "  faber status expire-stale-reservations\n" +
			"  faber plan record expire-stale-reservations --dry-run \\\n" +
			"    --done M01.TASK01,M01.VAL01 --expect sha256:8f2c... \\\n" +
			"    --phase local --revision working-diff \\\n" +
			"    --evidence \"sh expiry-check.sh: 3 passed\"\n" +
			"  faber plan record expire-stale-reservations --reopen M01.VAL01 \\\n" +
			"    --expect sha256:41d0... --phase local --revision working-diff \\\n" +
			"    --evidence \"REV-001: the deadline itself is still accepted\"",
		Args: oneArg,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runEdit(cmd, args[0], change.Preview, func(root *os.Root, r initiative.Report) (initiative.Edit, error) {
				return r.Record(root, change, batch)
			})
		},
	}
	cmd.Flags().StringSliceVar(&batch.Done, "done", nil, "Comma-separated item IDs to mark complete")
	cmd.Flags().StringSliceVar(&batch.Reopen, "reopen", nil, "Comma-separated item IDs to reopen")
	cmd.Flags().StringVar(&batch.Evidence, "evidence", "", "Verification command and its result, or the reason to reopen")
	addChangeFlags(cmd, &change, initiative.Plan)
	return cmd
}

func newReviewReassessCmd() *cobra.Command {
	var change initiative.Change
	cmd := &cobra.Command{
		Use:   "reassess <id-or-slug>",
		Short: "Append a pending evaluation for a new phase or revision",
		Long: "Append an evaluation to review.md with the verdict PENDING, the acceptance\n" +
			"criteria to trace and every finding still open. Earlier evaluations stay\n" +
			"untouched, so the review keeps its history.\n\n" +
			"Fill in the results and the verdict by hand, then run faber review check.\n" +
			"--expect takes the review digest printed by faber status.",
		Example: "  faber status expire-stale-reservations\n" +
			"  faber review reassess expire-stale-reservations \\\n" +
			"    --expect sha256:41d0... --phase local --revision working-diff",
		Args: oneArg,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runEdit(cmd, args[0], change.Preview, func(root *os.Root, r initiative.Report) (initiative.Edit, error) {
				return r.Reassess(root, change)
			})
		},
	}
	addChangeFlags(cmd, &change, initiative.Review)
	return cmd
}

func addChangeFlags(cmd *cobra.Command, change *initiative.Change, kind string) {
	cmd.Flags().StringVar(&change.Expected, "expect", "", "Current "+kind+" digest from faber status")
	cmd.Flags().StringVar(&change.Phase, "phase", "", "Where the verification ran, for example local or ci")
	cmd.Flags().StringVar(&change.Revision, "revision", "", "What was verified: a commit, or working-diff for uncommitted work")
	cmd.Flags().BoolVar(&change.Preview, "dry-run", false, "Show the edit without writing")
}

func runEdit(cmd *cobra.Command, query string, preview bool, apply func(*os.Root, initiative.Report) (initiative.Edit, error)) error {
	return withProject(cmd, preview, func(root *os.Root, _ manifest.ProjectInfo) error {
		r, err := inspect(root, query)
		if err != nil {
			return err
		}
		edit, err := apply(root, r)
		if err != nil {
			return err
		}
		if asJSON(cmd) {
			return writeJSON(cmd.OutOrStdout(), edit)
		}
		out := cmd.OutOrStdout()
		printTitle(out, commandName(cmd), r.ID)
		file := strings.TrimPrefix(edit.Path, "specs/"+r.ID+"/")
		if !preview {
			printRows(out, rowIndent, [][]string{{"Updated", file, edit.After}})
			return nil
		}
		printRows(out, rowIndent, [][]string{{"Would update", file}})
		for _, line := range editLines(edit) {
			_, _ = fmt.Fprintln(out, line)
		}
		_, _ = fmt.Fprintln(out, dryRunResult)
		return nil
	})
}

// editLines shows an edit the way a diff would: each checkbox at its line with the mark it
// gets, then every appended line behind a plus sign.
func editLines(edit initiative.Edit) []string {
	widest := 0
	for _, u := range edit.Updates {
		widest = max(widest, u.Line)
	}
	var boxes [][]string
	for _, u := range edit.Updates {
		mark := "[ ]"
		if u.Checked {
			mark = "[x]"
		}
		boxes = append(boxes, []string{lineRef(u.Line, widest), mark, u.ID})
	}
	added := "+"
	if len(boxes) > 0 {
		added = fmt.Sprintf("%-*s", len(lineRef(widest, widest)), "+")
	}
	var appended [][]string
	for line := range strings.SplitSeq(strings.Trim(edit.Appended, "\r\n"), "\n") {
		appended = append(appended, []string{added, strings.TrimRight(line, "\r")})
	}
	return append(alignRows(detailIndent, boxes), alignRows(detailIndent, appended)...)
}
