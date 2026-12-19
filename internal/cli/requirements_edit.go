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
--json. Use --item ID for each target and linked item in that index.
Read cited REF entries with research show <spec>.
Confirm the adopted project, draft and requested scope. An item edit
never requires a new spec. Keep unrelated work intact even in a partial
draft. Deferring a question keeps its targets protected.
Resolve numbered placeholders by hand. Access permissions must survive
replacement. Extended ACLs and special mode bits prevent publication.

Pipe one JSON array to --input -, including for one operation. Use UTF-8,
at most 1 MiB, 128 operations and three container levels. Responses are
limited to 4 MiB. The saved base and recovery report must each fit that
limit before publication. The --json flag controls output only. Fields are exact.

  add           G or NG with text, FR or NFR with text and optional goals,
                AC with title, covers and relative Markdown body. Faber
                assigns IDs. Use optional as (lowercase name starting with
                a letter, digits and hyphens allowed) and refer to @name.
  replace-text  id, old, new. Match one unique literal in editable prose.
                This cannot change links, delete declarations or edit
                prose outside the identified item.
  replace-cell  AC id, outline, column, old, new. For a named row include
                where with one other column and its exact value. Omit where
                only to select a unique whole value in the target column.

Use --dry-run first. Review every ID, link, selector, row and exact edit
against the original request. Stop on missing or substituted targets.
In changes, line, end_line and edit_line start at 1 in the result of
the whole batch. Earlier insertions can move headings. The byte offset
starts at 0 in the original draft.
Keep base.md, request.json and preview.json in one private directory.
Publish the identical input with the same --expect and --expect-after set
to the preview's after digest. Do not change project, ID or request.
Save receipt.json if available. Capture the writer's exit status separately.

Exit 64 means usage or input trouble. Exit 1 means a file or operational
problem. Inspect error.reason, index (zero-based), field, id, line and hint.
Wait for writer termination, including after a conflict or lost response.
Run requirements reconcile to verify the receipt, effects and structural
check at one revision. A partial draft can still contain every edit.
Do not replay. Ask the owner about a conflicting receipt identity,
mixed effects or a possible revert.
Only propose again if all effects are absent and authority remains clear.`

const requirementsExamples = `  faber requirements show <id> --index --json
  faber requirements show <id> --item FR-01 --json
  faber requirements show <id>

  Choose one request for request.json and verify its targets.
  [{"op":"add","kind":"G","text":"Use one deadline."}]
  [{"op":"add","kind":"FR","as":"expiry","goals":["G-01"],"text":"Reject expired bookings."},{"op":"add","kind":"AC","covers":["@expiry"],"title":"Deadline","body":"- When I pay after expiry\n- Then payment is refused"}]
  [{"op":"replace-text","id":"FR-03","old":"behavior checks","new":"behavioral checks"}]
  [{"op":"replace-cell","id":"AC-10","outline":"Reject an invalid edit","column":"reason","where":{"edit":"NG-1"},"old":"malformed ID","new":"malformed identifier"}]
  [{"op":"replace-cell","id":"AC-01","outline":"Check the example before and after an error","column":"error","old":"an unknown reference","new":"an unknown criterion reference"}]

  faber requirements edit <id> --input - --expect <base> --dry-run --json
  faber requirements edit <id> --input - --expect <base> --expect-after <reviewed> --json
  faber requirements reconcile <id> --from <directory> --json`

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
		if problem := recoveryBaseError(r); problem != nil {
			return problem
		}
		edit, err := r.PrepareRequirements(req)
		if err != nil {
			return err
		}
		reply, err = requirementsReport(cmd, edit, func(w io.Writer) { printRequirementsEdit(w, cmd, edit) })
		if err != nil {
			return err
		}
		if err := checkRecoveryBudget(edit, asJSON(cmd)); err != nil {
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

// Use the same observation and encoders as reconcile, including the current
// blocks, incoming links and diagnostics. Reserve space even for a lost or
// damaged receipt. A later concurrent change can still enlarge the report.
func checkRecoveryBudget(edit spec.RequirementsEdit, jsonReply bool) error {
	// The saved preview and receipt are JSON even for an agent that also
	// inspects a text response. Escaping the old value can dominate the size.
	if !jsonReply {
		edit.DryRun = false
		var receipt requirementBuffer
		if err := writeJSON(&receipt, edit); err != nil && !receipt.full {
			return err
		}
		if receipt.full {
			return outputLimitError()
		}
	}
	// Before publication the difference can span almost the entire draft.
	// After publication the new blocks and links can dominate instead.
	for i := range edit.Recovery {
		report := reconciliationReport(edit.Recovery[i], "mismatch")
		var machine, text requirementBuffer
		if err := writeJSON(&machine, report); err != nil && !machine.full {
			return err
		}
		printReconciliation(&text, report)
		if machine.full || text.full {
			return inputError("output", "The recovery report would exceed 4 MiB. No changes written.")
		}
	}
	return nil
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
		_, _ = fmt.Fprintf(w, "\n  [%d] %s %s %s  result L%d–L%d  edit L%d  base byte %d\n", c.Index, c.Op, c.Kind, c.ID, c.Line, c.EndLine, c.EditLine, c.Offset)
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
