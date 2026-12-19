package cli

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/spec"
)

const requirementsOutputLimit = 4 << 20

func requirementsReport(cmd *cobra.Command, value any, render func(io.Writer)) ([]byte, error) {
	var buf bytes.Buffer
	if asJSON(cmd) {
		if err := writeJSON(&buf, value); err != nil {
			return nil, err
		}
	} else {
		render(&buf)
	}
	if buf.Len() > requirementsOutputLimit {
		return nil, &spec.RequirementError{Reason: "invalid_input", Field: "output", Detail: "The response would exceed 4 MiB. Inspect the original Markdown."}
	}
	return buf.Bytes(), nil
}

func showRequirements(cmd *cobra.Command, root *os.Root, query, item string) error {
	r, err := inspect(root, query)
	if err != nil {
		return err
	}
	focus, err := r.FocusRequirements(item)
	if err != nil {
		return err
	}
	if _, err := projectInfo(root); err != nil {
		focus.Eligible = false
		focus.Reasons = append(focus.Reasons, err.Error())
	}
	data, err := requirementsReport(cmd, focus, func(w io.Writer) {
		printTitle(w, commandName(cmd), focus.ID)
		printRows(w, rowIndent, [][]string{{focus.Path, focus.State, focus.Digest}, {"Eligible", fmt.Sprint(focus.Eligible)}})
		for _, reason := range focus.Reasons {
			_, _ = fmt.Fprintln(w, rowIndent+reason)
		}
		if focus.Items != nil {
			rows := [][]string{}
			for _, i := range *focus.Items {
				title := i.Summary
				if i.Truncated {
					title += "…"
				}
				rows = append(rows, []string{fmt.Sprintf("L%d", i.Line), i.ID, restriction(i), title})
			}
			printRows(w, rowIndent, rows)
			return
		}
		i := focus.Item
		_, _ = fmt.Fprintf(w, "\nL%d–L%d %s\n%s\n", i.Line, i.EndLine, restriction(i.RequirementSummary), i.Block)
		for n, group := range [][]spec.ChoiceLink{i.Links, i.Incoming} {
			label := []string{"Outgoing", "Incoming"}[n]
			if group == nil {
				_, _ = fmt.Fprintln(w, label, "unavailable")
			}
			for _, l := range group {
				_, _ = fmt.Fprintf(w, "%s  %s  %s  L%d\n", label, l.Relation, l.ID, l.Line)
			}
		}
	})
	if err != nil {
		return err
	}
	return deliverRequirements(cmd.OutOrStdout(), data)
}

func restriction(i spec.RequirementSummary) string {
	switch {
	case !i.Complete:
		return "incomplete"
	case i.ProtectedBy == nil:
		return "unknown"
	case len(i.ProtectedBy) > 0:
		return "protected by " + strings.Join(i.ProtectedBy, ", ")
	default:
		return ""
	}
}
