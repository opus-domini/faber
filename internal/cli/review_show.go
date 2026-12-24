package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/spec"
)

func showReview(cmd *cobra.Command, root *os.Root, query string, index bool, item string) error {
	if index == (item != "") {
		return inputError("item", "Choose --index or --item with an evaluation, a finding or a criterion.")
	}
	r, err := inspect(root, query)
	if err != nil {
		return err
	}
	f, err := r.FocusReview(item)
	if err != nil {
		return err
	}
	data, err := requirementsReport(cmd, f, func(w io.Writer) {
		printTitle(w, commandName(cmd), f.ID)
		printRows(w, rowIndent, [][]string{{f.Path, f.State, f.Digest}})
		for _, issue := range f.Issues {
			_, _ = fmt.Fprintf(w, "%sL%d %s\n", rowIndent, issue.Line, terminalText(issue.Message))
		}
		printReviewState(w, f)
		if f.Item != nil {
			printReviewItem(w, *f.Item)
		}
	})
	if err != nil {
		return err
	}
	return deliverRequirements(cmd.OutOrStdout(), data)
}

func printReviewState(w io.Writer, f spec.ReviewFocus) {
	widest := 0
	for _, e := range f.Evaluations {
		widest = max(widest, e.Line)
	}
	for _, x := range f.Findings {
		widest = max(widest, x.Line)
	}
	var evaluations, findings, criteria [][]string
	for _, e := range f.Evaluations {
		evaluations = append(evaluations, []string{lineRef(e.Line, widest), e.ID, e.Date, e.Revision, e.Verdict, e.Title})
	}
	for _, x := range f.Findings {
		findings = append(findings, []string{lineRef(x.Line, widest), x.ID, x.Severity, x.Word, x.Evaluation, x.Title})
	}
	for _, j := range f.Criteria {
		criteria = append(criteria, []string{j.ID, j.Word, j.Evaluation})
	}
	printRows(w, detailIndent, evaluations)
	printRows(w, detailIndent, findings)
	printRows(w, detailIndent, criteria)
	if f.NextFinding != "" {
		printRows(w, rowIndent, [][]string{{"Next finding", f.NextFinding}})
	}
}

func printReviewItem(w io.Writer, item spec.ReviewItem) {
	if item.Source != "" {
		_, _ = fmt.Fprintf(w, "%sL%d–L%d %s\n\n%s\n", rowIndent, item.Line, item.EndLine, item.ID, terminalText(item.Source))
	}
	widest := 0
	for _, s := range item.Statements {
		widest = max(widest, s.Line)
	}
	rows := make([][]string, len(item.Statements))
	for i, s := range item.Statements {
		word := s.Word
		if s.From != "" {
			word += " from " + s.From
		}
		rows[i] = []string{lineRef(s.Line, widest), s.Evaluation, word, s.Text}
	}
	printRows(w, detailIndent, rows)
}
