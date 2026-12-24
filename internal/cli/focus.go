package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/spec"
	"github.com/opus-domini/faber/pkg/faber"
)

// showFocus prints what a record holds and where each part stands, or one part
// with its source and with everything that names it.
func showFocus(cmd *cobra.Command, root *os.Root, kind, query, item string) error {
	r, err := inspect(root, query)
	if err != nil {
		return err
	}
	f, err := r.Focus(kind, item)
	if err != nil {
		return err
	}
	if asJSON(cmd) {
		return writeJSON(cmd.OutOrStdout(), f)
	}
	out := cmd.OutOrStdout()
	printTitle(out, commandName(cmd), f.ID)
	file := func(path string) string { return strings.TrimPrefix(path, "specs/"+f.ID+"/") }
	rows := [][]string{{file(f.Path), f.State, f.Digest}}
	if f.Approval != nil {
		rows = append(rows, []string{"Approval", f.Approval.State})
	}
	printRows(out, rowIndent, rows)
	for _, issue := range f.Issues {
		_, _ = fmt.Fprintf(out, "%sL%d %s\n", rowIndent, issue.Line, terminalText(issue.Message))
	}
	if f.Item != nil {
		printPart(out, *f.Item, file)
		return nil
	}
	widest := 0
	for _, p := range f.Items {
		widest = max(widest, p.Line)
	}
	rows = nil
	for _, p := range f.Items {
		line := ""
		if p.Line > 0 {
			line = lineRef(p.Line, widest)
		}
		rows = append(rows, []string{line, p.ID, p.Severity, p.State, p.In, terminalText(p.Text)})
	}
	printRows(out, detailIndent, rows)
	return nil
}

func printPart(out io.Writer, p spec.PartDetail, file func(path string) string) {
	if p.Source != "" {
		lines := fmt.Sprintf("L%d", p.Line)
		if p.EndLine > p.Line {
			lines += fmt.Sprintf("–L%d", p.EndLine)
		}
		_, _ = fmt.Fprintf(out, "%s%s  %s\n\n%s\n\n", rowIndent, p.ID, lines, terminalText(p.Source))
	}
	var links [][]string
	for _, l := range p.Links {
		links = append(links, []string{"Names", l.ID, l.Relation, fmt.Sprintf("%s:%d", file(l.Path), l.Line)})
	}
	for _, l := range p.Incoming {
		links = append(links, []string{"Named by", l.ID, l.Relation, fmt.Sprintf("%s:%d", file(l.Path), l.Line)})
	}
	printRows(out, detailIndent, links)
	widest := 0
	for _, s := range p.Statements {
		widest = max(widest, s.Line)
	}
	rows := make([][]string, len(p.Statements))
	for i, s := range p.Statements {
		word := s.Word
		if s.From != "" {
			word += " from " + s.From
		}
		rows[i] = []string{lineRef(s.Line, widest), s.In, word, terminalText(s.Text)}
	}
	printRows(out, detailIndent, rows)
}

// focusFlags reads a record in part. A decision has only an index.
type focusFlags struct {
	index bool
	item  string
}

func (f focusFlags) validate(cmd *cobra.Command) error {
	if cmd.Flags().Changed("item") && (f.item == "" || f.index) {
		return fmt.Errorf("%w: use --index for the list or --item with one ID from it", faber.ErrUsage)
	}
	return nil
}
