package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/spec"
)

// IDs are comma separated. Never let a CSV reader silently drop a second line.
func collectIDs(dst *[]string) func(string) error {
	return func(value string) error {
		ids := strings.Split(value, ",")
		for _, id := range ids {
			if id == "" || strings.ContainsAny(id, "\r\n") {
				return fmt.Errorf("expected nonempty IDs on one line")
			}
		}
		*dst = append(*dst, ids...)
		return nil
	}
}

func newExecutionRecordCmd() *cobra.Command {
	var change spec.Change
	var batch spec.Batch
	var observed []string
	cmd := &cobra.Command{
		Use:   "record <id-or-slug>",
		Short: "Mark plan items done with their evidence, or reopen them",
		Long: "Update one milestone or the final checks and append the evidence to execution.md.\n" +
			"Observe a result or correct an earlier entry without changing any checkboxes.\n" +
			"Use the execution digest from faber status. If the plan or requirements\n" +
			"have changed, recording is refused. Evidence is text and never executed.",
		Example: "  faber status expire-stale-reservations\n" +
			"  faber execution record expire-stale-reservations --dry-run \\\n" +
			"    --done M01.TASK01,M01.VAL01 --expect sha256:8f2c... \\\n" +
			"    --phase local --revision working-diff \\\n" +
			"    --evidence \"sh expiry-check.sh: 3 passed\"\n" +
			"  faber execution record expire-stale-reservations --reopen M01.VAL01,M01.CLOSE01 --finding REV-001 \\\n" +
			"    --expect sha256:41d0... --phase local --revision working-diff \\\n" +
			"    --evidence \"REV-001: the deadline itself is still accepted\"",
		Args: oneArg,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runEdit(cmd, args[0], change.Preview, func(root *os.Root, r spec.Report) (spec.Edit, error) {
				batch.Observe = strings.Join(observed, ",")
				return r.Record(root, change, batch)
			})
		},
	}
	cmd.Flags().Func("done", "Comma-separated item IDs to mark complete", collectIDs(&batch.Done))
	cmd.Flags().Func("reopen", "Comma-separated item IDs to reopen", collectIDs(&batch.Reopen))
	cmd.Flags().Func("finding", "Review findings motivating this event (REV-001,REV-002)", collectIDs(&batch.Findings))
	cmd.Flags().StringVar(&batch.Evidence, "evidence", "", "Verification and outcome or reason to reopen. Supports multiple lines")
	cmd.Flags().Func("observe", "Record a result for milestones (M01 or M01,M02) or FINAL without changing progress", collectIDs(&observed))
	cmd.Flags().Func("correct", "Correct an earlier event by ID, for example EV-001", func(id string) error {
		if batch.Correct != "" || strings.TrimSpace(id) == "" || strings.ContainsAny(id, ",\r\n") {
			return fmt.Errorf("expected one event ID")
		}
		batch.Correct = id
		return nil
	})
	addChangeFlags(cmd, &change, spec.Execution)
	return cmd
}

func newReviewIndexCmd() *cobra.Command {
	var digest string
	var preview bool
	cmd := &cobra.Command{
		Use:   "index <id-or-slug>",
		Short: "Refresh the generated Markdown index without changing evaluation bodies",
		Args:  oneArg,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runEdit(cmd, args[0], preview, func(root *os.Root, r spec.Report) (spec.Edit, error) {
				return r.IndexReview(root, digest, preview)
			})
		},
	}
	cmd.Flags().StringVar(&digest, "expect", "", "Current review digest from faber status")
	cmd.Flags().BoolVar(&preview, "dry-run", false, "Show the generated index without writing")
	return cmd
}

func newReviewReassessCmd() *cobra.Command {
	var change spec.Change
	cmd := &cobra.Command{
		Use:   "reassess <id-or-slug>",
		Short: "Append a pending evaluation for a new phase or revision",
		Long: "Append an evaluation to review.md with the verdict PENDING, the acceptance\n" +
			"criteria to trace and every finding still open. Earlier evaluations stay\n" +
			"untouched, so the review keeps its history.\n\n" +
			"Inspect pending fields with review show --index. Check the completed review with review check.\n" +
			"--expect takes the review digest printed by faber status.",
		Example: "  faber status expire-stale-reservations\n" +
			"  faber review reassess expire-stale-reservations \\\n" +
			"    --expect sha256:41d0... --phase local --revision working-diff",
		Args: oneArg,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runEdit(cmd, args[0], change.Preview, func(root *os.Root, r spec.Report) (spec.Edit, error) {
				return r.Reassess(root, change)
			})
		},
	}
	addChangeFlags(cmd, &change, spec.Review)
	return cmd
}

func addChangeFlags(cmd *cobra.Command, change *spec.Change, kind string) {
	cmd.Flags().StringVar(&change.Expected, "expect", "", "Current "+kind+" digest from faber status")
	cmd.Flags().StringVar(&change.Phase, "phase", "", "Where the verification ran, for example local or ci")
	cmd.Flags().StringVar(&change.Revision, "revision", "", "What was verified: a commit, or working-diff for uncommitted work")
	cmd.Flags().BoolVar(&change.Preview, "dry-run", false, "Show the edit without writing")
}

func runEdit(cmd *cobra.Command, query string, preview bool, apply func(*os.Root, spec.Report) (spec.Edit, error)) error {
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
			printEditWarnings(out, edit)
			return nil
		}
		printRows(out, rowIndent, [][]string{{"Would update", file}})
		for _, line := range editLines(edit) {
			_, _ = fmt.Fprintln(out, line)
		}
		printEditWarnings(out, edit)
		_, _ = fmt.Fprintln(out, dryRunResult)
		return nil
	})
}

func printEditWarnings(out io.Writer, edit spec.Edit) {
	var rows [][]string
	for _, warning := range edit.Warnings {
		rows = append(rows, []string{"Warning", warning})
	}
	printRows(out, rowIndent, rows)
}

// editLines shows an edit the way a diff would: each checkbox at its line with the mark it
// gets, then every appended line behind a plus sign.
func editLines(edit spec.Edit) []string {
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
	for line := range strings.SplitSeq(strings.Trim(edit.Index+edit.Appended, "\r\n"), "\n") {
		appended = append(appended, []string{added, strings.TrimRight(line, "\r")})
	}
	return append(alignRows(detailIndent, boxes), alignRows(detailIndent, appended)...)
}
