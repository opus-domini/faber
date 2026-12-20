package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/spec"
)

func reviewSelection(cmd *cobra.Command, round, item string) error {
	flags := cmd.Flags()
	index, _ := flags.GetBool("index")
	if index && (flags.Changed("round") || flags.Changed("item")) || !index && (round == "" || flags.Changed("item") && item == "") {
		return inputError("round", "Choose --index or --round EVAL-ID with optional --item ID.")
	}
	return nil
}

func showReview(cmd *cobra.Command, root *os.Root, query, round, item string) error {
	if err := reviewSelection(cmd, round, item); err != nil {
		return err
	}
	r, err := inspect(root, query)
	if err != nil {
		return err
	}
	f, err := r.FocusReview(round, item)
	if err != nil {
		return err
	}
	if f.Eligible {
		if _, err := projectInfo(root); err != nil {
			f.Reasons = append(f.Reasons, err.Error())
		} else if err := checkDraftAccess(root, r, f.Path); err != nil {
			f.Reasons = append(f.Reasons, err.Error())
		}
		f.Eligible = len(f.Reasons) == 0
	}
	data, err := requirementsReport(cmd, f, func(w io.Writer) {
		printTitle(w, commandName(cmd), f.ID)
		rows := [][]string{{f.Path, f.State, f.Digest}, {"Eligible", fmt.Sprint(f.Eligible)}}
		if f.Latest != nil {
			rows = append(rows, []string{"Last complete", f.Latest.ID, f.Latest.Verdict})
		}
		for _, round := range f.Rounds {
			rows = append(rows, []string{fmt.Sprintf("L%d", round.Line), round.ID, round.Text})
		}
		for _, id := range f.Retired {
			rows = append(rows, []string{fmt.Sprintf("L%d", id.Line), id.ID, "retired"})
		}
		printRows(w, rowIndent, rows)
		for _, reason := range f.Reasons {
			_, _ = fmt.Fprintln(w, rowIndent+terminalText(reason))
		}
		for _, issue := range f.Issues {
			_, _ = fmt.Fprintf(w, "%sL%d %s\n", rowIndent, issue.Line, terminalText(issue.Message))
		}
		printReviewFields(w, "Pending proposals", f.Pending)
		printReviewFields(w, "Recorded fields", f.Recorded)
	})
	if err != nil {
		return err
	}
	return deliverRequirements(cmd.OutOrStdout(), data)
}

func printReviewFields(w io.Writer, label string, round *spec.ReviewRound) {
	if round == nil {
		return
	}
	_, _ = fmt.Fprintln(w, label, round.ID)
	for _, f := range round.Fields {
		_, _ = fmt.Fprintf(w, "  L%d–L%d %s %s · complete %t\n%s\n", f.Line, f.EndLine, f.Kind, f.ID, f.Complete, terminalText(f.Source))
		for _, link := range f.Links {
			_, _ = fmt.Fprintf(w, "  Outgoing  %s  %s  L%d\n", link.Relation, link.ID, link.Line)
		}
		for _, link := range f.Incoming {
			_, _ = fmt.Fprintf(w, "  Incoming  %s  %s  L%d\n", link.Relation, link.ID, link.Line)
		}
	}
}
