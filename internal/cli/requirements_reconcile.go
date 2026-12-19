package cli

import (
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/internal/spec"
	"github.com/opus-domini/faber/pkg/faber"
)

const reconcileHelp = `Compare a saved edit with one inspection of requirements.md. Read only.
Wait for the original writer to finish first. Use the same project and
dated ID. Keep these files in a private project-relative directory:

  base.md       original requirements show output
  request.json  exact input array sent to requirements edit
  preview.json  original --dry-run --json output
  receipt.json  writer's --json reply, if available

Faber rebuilds the preview, verifies all changes including row selectors,
then reports each current declaration, its links and any difference from
the reviewed result. Check the owner's request for omitted operations.
A missing ID does not establish absence. Look for moved or renamed text.

Exit 0 requires a matching receipt, exact result and passing structural
check. Exit 1 can still mean the changes are present. Read the report.
Never infer writer status, authorship or authority to retry from the file.`

func newRequirementsReconcileCmd() *cobra.Command {
	var dir string
	cmd := &cobra.Command{
		Use: "reconcile <dated-id>", Short: "Verify a saved edit against the current draft without writing",
		Long: reconcileHelp, Args: oneArg,
		Example: "  faber requirements reconcile 2026-12/13-expire-stale-reservations --from .work/tmp/expiry --json",
		RunE: func(cmd *cobra.Command, args []string) error {
			if !fs.ValidPath(dir) || dir == "." {
				return inputError("from", "Supply a project-relative directory with the saved edit.")
			}
			return readProject(cmd, func(root *os.Root) error {
				return reconcileRequirements(cmd, root, args[0], dir)
			})
		},
	}
	cmd.Flags().StringVar(&dir, "from", "", "Directory containing the original edit files")
	return cmd
}

type reconciliation struct {
	spec.RequirementsObservation
	Receipt string `json:"receipt"`
	OK      bool   `json:"ok"`
}

func reconcileRequirements(cmd *cobra.Command, root *os.Root, id, dir string) error {
	r, err := inspect(root, id)
	if err != nil {
		return err
	}
	if r.ID != id {
		return inputError("id", "Supply the resolved dated ID.")
	}
	base, err := readEditFile(root, dir, "base.md", requirementsOutputLimit)
	if err != nil {
		return err
	}
	request, err := readEditFile(root, dir, "request.json", requirementsBytes)
	if err != nil {
		return err
	}
	ops, err := decodeRequirementsInput(request)
	if err != nil {
		return err
	}
	saved, err := readEditFile(root, dir, "preview.json", requirementsOutputLimit)
	if err != nil {
		return err
	}
	preview, observed, err := r.ReconcileRequirements(base, ops)
	if err != nil {
		return err
	}
	if !matchesEdit(saved, preview) {
		return inputError("preview.json", "The saved preview does not match this spec, base and request. Check the original files.")
	}
	receipt, err := compareReceipt(root, dir, preview)
	if err != nil {
		return err
	}
	report := reconciliation{RequirementsObservation: observed, Receipt: receipt}
	report.OK = report.CheckOK && report.MatchesReviewedResult && report.Receipt == "matches"
	data, err := requirementsReport(cmd, report, func(w io.Writer) { printReconciliation(w, cmd, report) })
	if err != nil {
		return err
	}
	if err := deliverRequirements(cmd.OutOrStdout(), data); err != nil {
		return err
	}
	if !report.OK {
		return faber.ErrCheckFailed
	}
	return nil
}

func compareReceipt(root *os.Root, dir string, preview spec.RequirementsEdit) (string, error) {
	receipt, err := readEditFile(root, dir, "receipt.json", requirementsOutputLimit)
	if errors.Is(err, os.ErrNotExist) {
		return "missing", nil
	}
	if err != nil {
		return "", err
	}
	preview.DryRun = false
	if !matchesEdit(receipt, preview) {
		return "mismatch", nil
	}
	return "matches", nil
}

// Compare every field, including aliases and selectors. Formatting and object
// order are immaterial. Duplicate members and trailing values are invalid.
func matchesEdit(saved jsontext.Value, expected spec.RequirementsEdit) bool {
	raw, err := json.Marshal(expected)
	want := jsontext.Value(raw)
	order := jsontext.ReorderRawObjects(true)
	return err == nil && saved.Format(order) == nil && want.Format(order) == nil && bytes.Equal(saved, want)
}

func readEditFile(root *os.Root, dir, name string, limit int) ([]byte, error) {
	file := path.Join(dir, name)
	if _, err := safefs.StatRegularNoSymlink(root, file); err != nil {
		return nil, err
	}
	f, err := root.Open(file)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, int64(limit)+1))
	if len(data) > limit {
		return nil, inputError(name, fmt.Sprintf("Limit this file to %d bytes.", limit))
	}
	return data, err
}

func printReconciliation(w io.Writer, cmd *cobra.Command, report reconciliation) {
	printTitle(w, commandName(cmd), report.ID)
	printRows(w, rowIndent, [][]string{
		{report.Report.Path, report.State}, {"Current", report.Digest}, {"Base", report.Before}, {"Reviewed", report.After},
		{"Matches base", fmt.Sprint(report.MatchesBase)}, {"Matches reviewed result", fmt.Sprint(report.MatchesReviewedResult)},
		{"Receipt", report.Receipt}, {"Structural check", fmt.Sprint(report.CheckOK)},
	})
	for _, issue := range report.Issues {
		_, _ = fmt.Fprintf(w, "  L%d %s  %s\n", issue.Line, issue.Code, terminalText(issue.Message))
	}
	for _, effect := range report.Effects {
		_, _ = fmt.Fprintf(w, "\n  %s  %s  %s\n", effect.ID, effect.Op, effect.Status)
		if effect.Item != nil {
			printRequirementItem(w, effect.Item)
		}
	}
	if diff := report.Difference; diff != nil {
		_, _ = fmt.Fprintf(w, "\n  Difference from reviewed result at L%d\n    - %q\n    + %q\n", diff.Line, diff.Reviewed, diff.Current)
	}
	_, _ = fmt.Fprintln(w, "Observed state only. Verify writer status separately. Do not replay.")
}
