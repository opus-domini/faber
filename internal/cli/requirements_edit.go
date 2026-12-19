package cli

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/internal/spec"
)

var errResponseDelivery = errors.New("response delivery failed")

const requirementsEditHelp = `Edit only a PENDING v5 draft before a plan, execution or review exists.
Resolve the dated ID and base digest with requirements show <spec> --index
--json. Read affected items with --item ID. A project must be adopted.
Check authority first. Deferring a question keeps its targets protected.
Resolve numbered placeholders by hand. Access permissions must survive
replacement. Extended ACLs and special mode bits prevent publication.

Pipe one JSON array to --input -, including for one operation. Use UTF-8,
at most 1 MiB, 128 operations and three container levels. Responses are
limited to 4 MiB. The --json flag controls output only. Fields are exact.

  add           G or NG with text, FR or NFR with text and optional goals,
                AC with title, covers and relative Markdown body. Faber
                assigns IDs. Use optional as (lowercase name starting with
                a letter, digits and hyphens allowed) and refer to @name.
  replace-text  id, old, new. Match one unique literal in editable prose.
  replace-cell  AC id, outline, column, old, new. For a named row include
                where with one other column and its exact value. Omit where
                only to select a unique whole value in the target column.

Use --dry-run first. Review every ID, link, selector, row and exact edit.
Publish the identical input with the same --expect and --expect-after set
to the preview's after digest. Do not change project, ID or request.
Capture exit status and compare the reply with the preview. Reread the
affected items and run requirements check at that digest. A partial draft
can be saved and still fail check. Never repeat additions to fix a check.

Exit 64 means usage or input trouble. Exit 1 means a file or operational
problem. Inspect error.reason, index (zero-based), field, id, line and hint.
On conflict or lost output, stop until the writer has terminated. Keep the
original base and preview. Compare a fresh index and Markdown with the base.
Use each changes[].id as the item ID, not the dated spec ID. Inspect the
actual text, links and selected rows. Check the same revision.
  faber requirements show <spec> --item <ID> --json
  faber requirements check <spec> --json
Report surviving effects without replay. If only some survive or a revert,
meaning or authority is in doubt, ask the owner. Only propose again if all
effects are absent and authorized. Preserve peer edits and review a fresh
preview. Never replay by refreshing the digest.`

const requirementsExamples = `  faber requirements show "$id" --index --json
  faber requirements show "$id" --item FR-01 --json

  # Set id and base from that index. Choose one request and verify its targets.
  request='[{"op":"add","kind":"G","text":"Use one deadline."}]'
  request='[{"op":"add","kind":"FR","as":"expiry","goals":["G-01"],"text":"Reject expired bookings."},{"op":"add","kind":"AC","covers":["@expiry"],"title":"Deadline","body":"- When I pay after expiry\n- Then payment is refused"}]'
  request='[{"op":"replace-text","id":"FR-03","old":"behavior checks","new":"behavioral checks"}]'
  request='[{"op":"replace-cell","id":"AC-10","outline":"Reject an invalid edit","column":"reason","where":{"edit":"NG-1"},"old":"malformed ID","new":"malformed identifier"}]'
  request='[{"op":"replace-cell","id":"AC-01","outline":"Check the example before and after an error","column":"error","old":"an unknown reference","new":"an unknown criterion reference"}]'

  printf '%s\n' "$request" | faber requirements edit "$id" --input - --expect "$base" --dry-run --json
  # Only after review, set after from that preview.
  printf '%s\n' "$request" | faber requirements edit "$id" --input - --expect "$base" --expect-after "$after" --json`

func newRequirementsEditCmd() *cobra.Command {
	var req spec.RequirementsRequest
	var input string
	cmd := &cobra.Command{
		Use: "edit <dated-id>", Short: "Preview or publish a guarded change to a requirements draft",
		Long: requirementsEditHelp, Example: requirementsExamples, Args: oneArg,
		RunE: func(cmd *cobra.Command, args []string) error {
			req.ID = args[0]
			if cmd.Flags().Changed("dry-run") == cmd.Flags().Changed("expect-after") {
				return inputError("expect-after", "Use exactly one of --dry-run and --expect-after.")
			}
			if err := req.ValidateMode(); err != nil {
				return err
			}
			ops, err := readRequirementsInput(cmd.InOrStdin(), input)
			if err != nil {
				return err
			}
			req.Operations = ops
			return runRequirementsEdit(cmd, req)
		},
	}
	f := cmd.Flags()
	f.StringVar(&input, "input", "", "Read one JSON array from stdin with -")
	f.StringVar(&req.Before, "expect", "", "Expected whole-file sha256 digest")
	f.StringVar(&req.After, "expect-after", "", "Publish only the reviewed result digest")
	f.BoolVar(&req.Preview, "dry-run", false, "Preview the complete change without writing")
	return cmd
}

const savedRequirements = "Updated requirements.md. Verify the affected items and run requirements check."

func runRequirementsEdit(cmd *cobra.Command, req spec.RequirementsRequest) error {
	var reply []byte
	err := withProject(cmd, req.Preview, func(root *os.Root, _ manifest.ProjectInfo) error {
		r, err := spec.InspectRequirementsEdit(root, req.ID)
		if err != nil {
			return err
		}
		edit, err := r.PrepareRequirements(req)
		if err != nil {
			return err
		}
		reply, err = requirementsReport(cmd, edit, func(w io.Writer) { printRequirementsEdit(w, cmd, edit) })
		if err != nil {
			return err
		}
		if req.Preview {
			// A preview must leave room for the receipt in the same format.
			extra := len(savedRequirements) - len(dryRunResult)
			if asJSON(cmd) {
				extra = len("false") - len("true")
			}
			if len(reply) > requirementsOutputLimit-extra {
				return outputLimitError()
			}
			return nil
		}
		return r.PublishRequirements(root, edit)
	})
	if errors.Is(err, safefs.ErrWriterBusy) {
		return &spec.RequirementError{Reason: "draft_locked", Detail: "Cannot lock the project. Another writer is active. Inspect the current draft before proposing again."}
	}
	if err != nil {
		return err
	}
	return deliverRequirements(cmd.OutOrStdout(), reply)
}

// No second envelope can repair a damaged stream. The write may already
// have succeeded when the process learns the reader has disappeared.
func deliverRequirements(w io.Writer, data []byte) error {
	n, err := w.Write(data)
	if err != nil || n != len(data) {
		return errResponseDelivery
	}
	return nil
}

func printRequirementsEdit(w io.Writer, cmd *cobra.Command, e spec.RequirementsEdit) {
	printTitle(w, commandName(cmd), e.ID)
	printRows(w, rowIndent, [][]string{{e.Path, e.State}, {"Before", e.Before}, {"After", e.After}})
	for _, c := range e.Changes {
		_, _ = fmt.Fprintf(w, "\n  [%d] %s %s %s  L%d–L%d  edit L%d  byte %d\n", c.Index, c.Op, c.Kind, c.ID, c.Line, c.EndLine, c.EditLine, c.Offset)
		if c.As != "" {
			_, _ = fmt.Fprintf(w, "    @%s → %s\n", c.As, c.ID)
		}
		for _, link := range c.Links {
			_, _ = fmt.Fprintf(w, "    %s %s L%d\n", link.Relation, link.ID, link.Line)
		}
		if cell := c.Cell; cell != nil {
			_, _ = fmt.Fprintf(w, "    Outline %q  column %q\n", cell.Outline, cell.Column)
			if cell.Where == nil {
				_, _ = fmt.Fprintln(w, "    Unique whole value")
			}
			for k, v := range cell.Where {
				_, _ = fmt.Fprintf(w, "    Where %s = %q\n", k, v)
			}
			for i, col := range cell.Columns {
				_, _ = fmt.Fprintf(w, "    %s = %q\n", col, cell.Row[i])
			}
		}
		_, _ = fmt.Fprintf(w, "    - %q\n    + %q\n", c.Old, c.New)
	}
	if e.DryRun {
		_, _ = fmt.Fprintln(w, dryRunResult)
	} else {
		_, _ = fmt.Fprintln(w, savedRequirements)
	}
}
