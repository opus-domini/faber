package cli

import (
	"encoding/json/v2"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/spec"
	"github.com/opus-domini/faber/internal/workspace"
)

const recordHelpText = `Append one entry of evidence to execution.md and compute its first section
again: the marks, what is open and which entry each item stands on. A line
that someone wrote there goes away, and the reply shows it. Supply one JSON
array on stdin. An entry can cover several milestones.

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
plan or the requirements changed. After a lost reply, send the same call
again. It is refused if the first one was recorded.`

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
			edits, err := readEntry[spec.EntryEdit](cmd, input, "Use only op, ids, findings, entries and text. The three lists hold strings.")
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

// readEntry reads the operations of one new entry or evaluation.
func readEntry[T any](cmd *cobra.Command, input, known string) ([]T, error) {
	if input != "-" {
		return nil, inputError("input", "Supply one JSON array on stdin, with --input -.")
	}
	body, err := readAuthorStdin(cmd.InOrStdin(), "input", authorInputLimit)
	if err != nil {
		return nil, err
	}
	if err := validateAuthorJSON(body, "input", '['); err != nil {
		return nil, err
	}
	var edits []T
	if err := json.Unmarshal(body, &edits, json.RejectUnknownMembers(true)); err != nil {
		return nil, inputError("input", known)
	}
	return edits, nil
}

const reviewRecordHelpText = `Append one whole evaluation to review.md and compute its first section again:
the verdict, what nobody checked, the findings and which evaluation each
criterion stands on. A line that someone wrote there goes away, and the reply
shows it. Supply one JSON array on stdin.

  title    the result in one line, up to 100 characters. Required
  verdict  approved, changes requested or blocked, in text. Required
  limit    one thing that this evaluation does not cover. Repeat for others
  text     an opening paragraph
  finding  a new problem: ids with the next number, severity (blocker, major,
           minor or suggestion), title, where, text with the proof, and fix
  resolve  ids of earlier findings, and how you checked the repair
  partial  the same, when part of the problem is still there
  open     the same, when nothing changed. A finding that you leave out also
           stays open, and the reply names it
  pass     ids of criteria that you checked now, and what you saw
  carry    ids of criteria that passed before, and why that result still
           holds. Faber names the evaluation that checked each one
  fail     ids of criteria, findings with the open blocker or major to repair,
           and what you saw
  missing  ids of criteria without proof, findings with the open blocker or
           major that asks for it, and what is missing
  defer    ids of criteria, the later phase and its condition
  checks   how you checked: commands, results and what they prove. Required

Every criterion needs one result. An open blocker asks for blocked. An open
major, a failed criterion or a missing proof excludes approved. Changes
requested needs an open major or two open minor findings. A deferred
criterion excludes nothing, and the first section names it.

Texts are Markdown and never executed. Name EV-003, EVAL-001 or REV-002 in
plain words and Faber links them. Take project from
faber status <id> --summary --json before you start to read, and hand it back
with --read. The evaluation covers what you read, even if the project changed
since, and the reply says so. Take the digest for --expect from the same
command. After a lost reply, send the same call again. It is refused if the
first one was recorded.`

func newReviewRecordCmd() *cobra.Command {
	var change spec.Change
	var input, read string
	cmd := &cobra.Command{
		Use:   "record <id-or-slug>",
		Short: "Add a complete evaluation with its verdict, findings and results",
		Long:  reviewRecordHelpText,
		Example: `  faber status expire-stale-reservations --summary --json
  faber review record expire-stale-reservations --expect sha256:41d0... --read "37a1ee3 sha256:eb5b... after EV-004" --input - --dry-run

  [{"op":"title","text":"A request at the deadline is still accepted"},{"op":"verdict","text":"blocked"},{"op":"finding","ids":["REV-001"],"severity":"blocker","title":"The deadline itself is accepted","where":"` + "`expiry.sh:3`" + `","text":"A request at noon returns 0. AC-01 asks for a refusal.","fix":"Compare the hour too."},{"op":"fail","ids":["AC-01"],"findings":["REV-001"],"text":"The request at noon was accepted."},{"op":"checks","text":"I ran ` + "`sh expiry-check.sh`" + ` at 11:59, 12:00 and 12:01."}]
  [{"op":"title","text":"The deadline itself is refused"},{"op":"verdict","text":"approved"},{"op":"resolve","ids":["REV-001"],"text":"The request at noon returns 1. EV-005 repairs it."},{"op":"pass","ids":["AC-01"],"text":"Three requests around the deadline gave the expected answer."},{"op":"checks","text":"I ran ` + "`sh expiry-check.sh`" + ` again."}]`,
		Args: oneArg,
		RunE: func(cmd *cobra.Command, args []string) error {
			edits, err := readEntry[spec.ReviewEdit](cmd, input, "Use only op, ids, findings, severity, title, where, text and fix. The two lists hold strings.")
			if err != nil {
				return err
			}
			snapshot, err := spec.ParseSnapshot(read)
			if err != nil {
				return err
			}
			return runEdit(cmd, args[0], change.Preview, func(root *os.Root, r spec.Report) (spec.Edit, error) {
				now, unread, err := projectSnapshot(root, r)
				if err != nil {
					return spec.Edit{}, err
				}
				edit, err := r.RecordEvaluation(root, change, snapshot, now, edits)
				if unread != "" {
					edit.Warnings = append(edit.Warnings, unread)
				}
				return edit, err
			})
		},
	}
	cmd.Flags().StringVar(&input, "input", "", "Read a nonempty JSON array from stdin with -")
	cmd.Flags().StringVar(&read, "read", "", "The project as you read it, from faber status --summary --json")
	addChangeFlags(cmd, &change, spec.Review)
	return cmd
}

// projectSnapshot says what a reviewer who starts now would read. If Git cannot
// read every file, the snapshot has no digest and unread gives the reason.
func projectSnapshot(root *os.Root, r spec.Report) (now spec.Snapshot, unread string, err error) {
	revision, err := workspace.Revision(root)
	if err != nil {
		return spec.Snapshot{}, "", err
	}
	content, err := workspace.Content(root)
	if err != nil {
		unread = "Git cannot read every file of the project, so a later change goes unnoticed: " + err.Error()
	}
	return spec.Snapshot{Revision: revision, Content: content, After: r.LastEntry()}, unread, nil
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
			printRows(out, detailIndent, droppedLines(edit))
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
	if len(edit.Dropped) > 0 {
		rows = append(rows, []string{"Warning", "The lines after - were in section 1 and Faber did not write them"})
	}
	for _, warning := range edit.Warnings {
		rows = append(rows, []string{"Warning", warning})
	}
	printRows(out, rowIndent, rows)
}

func droppedLines(edit spec.Edit) [][]string {
	var rows [][]string
	for _, line := range edit.Dropped {
		rows = append(rows, []string{"-", terminalText(line)})
	}
	return rows
}

// editLines shows an edit the way a diff would: the lines that section 1 loses, each
// checkbox at its line with the mark it gets, then every appended line behind a plus sign.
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
	for line := range strings.SplitSeq(strings.Trim(edit.Appended, "\r\n"), "\n") {
		appended = append(appended, []string{added, strings.TrimRight(line, "\r")})
	}
	return slices.Concat(alignRows(detailIndent, droppedLines(edit)), alignRows(detailIndent, boxes), alignRows(detailIndent, appended))
}
