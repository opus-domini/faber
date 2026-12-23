package cli

import (
	"encoding/json/v2"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/spec"
	"github.com/opus-domini/faber/internal/workspace"
)

const recordHelpText = `Append one entry of evidence to execution.md and compute its first section
again: the marks, what is open and which entry each item stands on. Supply
one JSON array on stdin. An entry can cover several milestones.

  title    the result in one line, up to 100 characters. Required
  done     ids of tasks. Text is optional
  pass     ids of checks (VAL, CLOSE, FINAL), and the result in text. A
           check that already holds can pass again with a newer result
  fail     ids of open checks that were tried, and what happened
  reopen   ids of marked items, the findings that ask for it, and why
  observe  ids of items, milestones or FINAL, without a change of marks
  limit    ids of items, and what their evidence does not cover
  lift     the entry that stated a limit, its ids, and why it is gone
  correct  the entries that say something wrong, and what is right
  text     paragraphs, lists, tables and code that belong to the whole entry

Use one operation for each separate result or reason. Faber writes the date
and the commit, reopens the closure of the milestone and the final checks
with anything else that reopens, and links the entries that this one
repairs. Text is Markdown and never executed.

Take the digest for --expect from faber status. Recording is refused if the
plan or the requirements changed. After a lost reply, read the last entry
with faber execution show. Send again only what is not there.`

func newExecutionRecordCmd() *cobra.Command {
	var change spec.Change
	var input string
	cmd := &cobra.Command{
		Use:   "record <id-or-slug>",
		Short: "Add an entry of evidence and mark or reopen the items it names",
		Long:  recordHelpText,
		Example: `  faber status expire-stale-reservations
  faber execution record expire-stale-reservations --expect sha256:8f2c... --input - --dry-run

  Choose one entry for stdin.
  [{"op":"title","text":"A request at the deadline is refused"},{"op":"done","ids":["M01.TASK01"]},{"op":"pass","ids":["M01.VAL01"],"text":"` + "`sh expiry-check.sh`" + `: 3 passed."}]
  [{"op":"title","text":"The deadline itself is still accepted"},{"op":"reopen","ids":["M01.TASK01","M01.VAL01"],"findings":["REV-001"],"text":"The check compares the day and drops the hour."}]`,
		Args: oneArg,
		RunE: func(cmd *cobra.Command, args []string) error {
			edits, err := readEntry(cmd, input)
			if err != nil {
				return err
			}
			return runEdit(cmd, args[0], change.Preview, func(root *os.Root, r spec.Report) (spec.Edit, error) {
				revision, err := workspace.Revision(root)
				if err != nil {
					return spec.Edit{}, err
				}
				change.Revision = revision
				return r.Record(root, change, edits)
			})
		},
	}
	cmd.Flags().StringVar(&input, "input", "", "Read a nonempty JSON array from stdin with -")
	addChangeFlags(cmd, &change, spec.Execution)
	return cmd
}

func readEntry(cmd *cobra.Command, input string) ([]spec.EntryEdit, error) {
	if input != "-" {
		return nil, inputError("input", "Supply the entry as one JSON array on stdin, with --input -.")
	}
	body, err := readAuthorStdin(cmd.InOrStdin(), "input", authorInputLimit)
	if err != nil {
		return nil, err
	}
	if err := validateAuthorJSON(body, "input", '['); err != nil {
		return nil, err
	}
	var edits []spec.EntryEdit
	if err := json.Unmarshal(body, &edits, json.RejectUnknownMembers(true)); err != nil {
		return nil, inputError("input", "Use only op, ids, findings, entries and text. The three lists hold strings.")
	}
	return edits, nil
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
	cmd.Flags().StringVar(&change.Phase, "phase", "", "Where the verification ran, for example local or ci")
	cmd.Flags().StringVar(&change.Revision, "revision", "", "What was verified: a commit, or working-diff for uncommitted work")
	addChangeFlags(cmd, &change, spec.Review)
	return cmd
}

func addChangeFlags(cmd *cobra.Command, change *spec.Change, kind string) {
	cmd.Flags().StringVar(&change.Expected, "expect", "", "Current "+kind+" digest from faber status")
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
