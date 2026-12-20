package cli

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/spec"
)

const requirementsOutputLimit = 4 << 20

type requirementBuffer struct {
	buf  bytes.Buffer
	full bool
}

func (b *requirementBuffer) Write(data []byte) (int, error) {
	if b.full || len(data) > requirementsOutputLimit-b.buf.Len() {
		b.full = true
		return 0, io.ErrShortWrite
	}
	return b.buf.Write(data)
}

func outputLimitError() error {
	return &spec.RequirementError{Reason: "invalid_input", Field: "output", Detail: "The response would exceed 4 MiB. Inspect the original Markdown."}
}

func requirementsReport(cmd *cobra.Command, value any, render func(io.Writer)) ([]byte, error) {
	var b requirementBuffer
	if asJSON(cmd) {
		if err := writeJSON(&b, value); err != nil && !b.full {
			return nil, err
		}
	} else {
		render(&b)
	}
	if b.full {
		return nil, outputLimitError()
	}
	return b.buf.Bytes(), nil
}

// Only formatted text is for terminal display. Preserve source bytes in
// unfiltered show and the decoded contents of machine-readable fields.
func terminalText(s string) string {
	var out strings.Builder
	for _, r := range strings.ReplaceAll(s, "\r\n", "\n") {
		switch {
		case r == '\n' || r == '\t':
			out.WriteRune(r)
		case unicode.IsControl(r) || unicode.In(r, unicode.Bidi_Control):
			quoted := strconv.QuoteRuneToASCII(r)
			out.WriteString(quoted[1 : len(quoted)-1])
		default:
			out.WriteRune(r)
		}
	}
	return out.String()
}

func recoveryBaseError(r spec.Report) *spec.RequirementError {
	if len(r.Records[spec.Requirements].Source()) > requirementsOutputLimit {
		return inputError("proposal", "The original exceeds the 4 MiB recovery limit. No changes written.")
	}
	return nil
}

func showRequirements(cmd *cobra.Command, root *os.Root, query, item, section string) error {
	r, err := inspect(root, query)
	if err != nil {
		return err
	}
	var focus spec.RequirementsFocus
	if section != "" {
		focus, err = r.FocusRequirementSection(section)
	} else {
		focus, err = r.FocusRequirements(item)
	}
	if err != nil {
		return err
	}
	if _, err := projectInfo(root); err != nil {
		focus.Eligible = false
		focus.Reasons = append(focus.Reasons, err.Error())
	}
	if problem := recoveryBaseError(r); problem != nil {
		focus.Eligible = false
		focus.Reasons = append(focus.Reasons, problem.Detail)
	}
	if focus.Eligible {
		if err := checkDraftAccess(root, r, focus.Path); err != nil {
			focus.Eligible = false
			focus.Reasons = append(focus.Reasons, err.Error())
		}
	}
	data, err := requirementsReport(cmd, focus, func(w io.Writer) {
		printFocus(w, commandName(cmd), focus)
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

func printRequirementItem(w io.Writer, i *spec.RequirementItem) {
	_, _ = fmt.Fprintf(w, "\nL%d–L%d %s\n%s\n", i.Line, i.EndLine, restriction(i.RequirementSummary), terminalText(i.Block))
	for n, group := range [][]spec.ChoiceLink{i.Links, i.Incoming} {
		label := []string{"Outgoing", "Incoming"}[n]
		if group == nil {
			_, _ = fmt.Fprintln(w, label, "unavailable")
		}
		for _, l := range group {
			_, _ = fmt.Fprintf(w, "%s  %s  %s  L%d\n", label, l.Relation, l.ID, l.Line)
		}
	}
}

func printFocus(w io.Writer, name string, focus spec.RequirementsFocus) {
	printTitle(w, name, focus.ID)
	printRows(w, rowIndent, [][]string{{focus.Path, focus.State, focus.Digest}, {"Eligible", fmt.Sprint(focus.Eligible)}, {"Approval", focus.Approval.State}})
	for _, reason := range focus.Reasons {
		_, _ = fmt.Fprintln(w, rowIndent+terminalText(reason))
	}
	if focus.Section != nil {
		_, _ = fmt.Fprintf(w, "L%d–L%d %s\n%s\n", focus.Section.Line, focus.Section.EndLine, terminalText(focus.Section.Name), terminalText(focus.Section.Value))
		return
	}
	if focus.ImpactPlan != "" {
		_, _ = fmt.Fprintln(w, "Plan", focus.ImpactPlan)
	}
	for _, issue := range focus.PlanDiagnostics {
		_, _ = fmt.Fprintf(w, "plan.md L%d %s\n", issue.Line, terminalText(issue.Message))
	}
	if focus.Items != nil {
		_, _ = fmt.Fprintln(w, "Sections", strings.Join(focus.Sections, ", "))
		for _, v := range focus.Retired {
			_, _ = fmt.Fprintf(w, "Retired %s L%d\n", v.ID, v.Line)
		}
		if focus.NoImpacts != nil {
			_, _ = fmt.Fprintln(w, "No impacts", terminalText(focus.NoImpacts.Text))
		}
		rows := [][]string{}
		for _, i := range *focus.Items {
			title := terminalText(i.Summary)
			if i.Truncated {
				title += "…"
			}
			rows = append(rows, []string{fmt.Sprintf("L%d", i.Line), i.ID, restriction(i), title})
		}
		printRows(w, rowIndent, rows)
		return
	}
	printRequirementItem(w, focus.Item)
}
