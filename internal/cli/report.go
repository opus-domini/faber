package cli

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/manifest"
)

// Text output has one shape. A report opens with a title that names the command and its
// subject, lists rows in aligned columns, states the result and ends with hints. A command
// that yields one value, such as the ID of a new record, prints only that value.

const (
	rowIndent    = "  "
	detailIndent = "    "
)

type stylerKey struct{}

func withStyler(ctx context.Context, s styler) context.Context {
	return context.WithValue(ctx, stylerKey{}, s)
}

// stylerOf returns the styling chosen for this run. Without one, text stays plain.
func stylerOf(cmd *cobra.Command) styler {
	s, _ := cmd.Context().Value(stylerKey{}).(styler)
	return s
}

// commandName is the command as typed after the program name, such as "spec check".
func commandName(cmd *cobra.Command) string {
	return strings.TrimPrefix(cmd.CommandPath(), cmd.Root().Name()+" ")
}

func printTitle(w io.Writer, command, subject string) {
	_, _ = fmt.Fprintf(w, "Faber %s · %s\n", command, subject)
}

// printContext names the harness version and the content languages a report is about.
func printContext(w io.Writer, version string, project manifest.ProjectInfo) {
	_, _ = fmt.Fprintf(w, "Harness %s · Docs %s · Specs %s\n", version, project.DocsLang, project.SpecsLang)
}

func printHint(w io.Writer, s styler, hint string) {
	_, _ = fmt.Fprintf(w, "%s %s\n", s.hintLabel(), hint)
}

func printRows(w io.Writer, indent string, rows [][]string) {
	for _, line := range alignRows(indent, rows) {
		_, _ = fmt.Fprintln(w, line)
	}
}

// alignRows renders rows as a table. Each column is as wide as its widest cell, a column
// that is empty in every row is left out, and no line ends in spaces.
func alignRows(indent string, rows [][]string) []string {
	var widths []int
	for _, row := range rows {
		for i, cell := range row {
			if i == len(widths) {
				widths = append(widths, 0)
			}
			widths[i] = max(widths[i], cellWidth(cell))
		}
	}
	lines := make([]string, len(rows))
	for r, row := range rows {
		var line strings.Builder
		line.WriteString(indent)
		for i, cell := range row {
			if widths[i] == 0 {
				continue
			}
			line.WriteString(cell)
			line.WriteString(strings.Repeat(" ", widths[i]-cellWidth(cell)+2))
		}
		lines[r] = strings.TrimRight(line.String(), " ")
	}
	return lines
}

// cellWidth counts the characters a cell shows, without the color codes around them.
func cellWidth(cell string) int {
	width := 0
	for len(cell) > 0 {
		if rest, ok := strings.CutPrefix(cell, "\033["); ok {
			_, cell, _ = strings.Cut(rest, "m")
			continue
		}
		_, size := utf8.DecodeRuneInString(cell)
		cell = cell[size:]
		width++
	}
	return width
}

// lineRef names a line of the record under inspection. Padding it to the widest number
// keeps the references of one record in a single column.
func lineRef(line, widest int) string {
	return fmt.Sprintf("L%-*d", len(strconv.Itoa(widest)), line)
}

// counted agrees the noun with its number: "1 issue", "2 issues".
func counted(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return strconv.Itoa(n) + " " + noun + "s"
}
