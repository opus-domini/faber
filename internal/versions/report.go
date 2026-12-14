package versions

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// The exit codes of the comparison.
const (
	// ExitCurrent: every entry is current, held or floating.
	ExitCurrent = 0
	// ExitBehind: an entry is behind, a hold has ended, an advisory affects
	// what the browser loads or a commit is not the one of its version.
	ExitBehind = 1
	// ExitIncomplete: nothing is behind, and the comparison is not whole: a
	// source gave no answer or the inventory could not be read.
	ExitIncomplete = 2
)

// Run reads what a repository writes for each entry of an inventory, compares
// it with the sources at one moment and prints the report. It returns the
// exit code.
func Run(ctx context.Context, out io.Writer, fsys fs.FS, inventory []Entry, sources Sources, now time.Time) int {
	listed, err := Read(fsys, inventory)
	if err != nil {
		_, _ = fmt.Fprintf(out, "Versions check · the inventory could not be read\n  %v\n", err)
		return ExitIncomplete
	}
	rows := sources.Compare(ctx, listed, now)
	Report(out, rows, now)
	return Exit(rows)
}

// Exit is the exit code a set of rows asks for.
func Exit(rows []Row) int {
	code := ExitCurrent
	for _, r := range rows {
		switch {
		case r.State == Behind || r.Wrong:
			return ExitBehind
		case r.State == NoAnswer:
			code = ExitIncomplete
		}
	}
	return code
}

// Report prints the rows in the layout of the CLI: a title, one aligned row
// per entry with its notes below it, the result and a hint.
func Report(out io.Writer, rows []Row, now time.Time) {
	_, _ = fmt.Fprintf(out, "Versions check · latest stable on %s\n", now.UTC().Format(time.DateOnly))
	cells := make([][]string, 0, len(rows))
	for _, r := range rows {
		where, written := "", ""
		if len(r.Listed.Written) > 0 {
			w := r.Listed.Written[0]
			where, written = fmt.Sprintf("%s:%d", w.File, w.Line), w.Version
		}
		cells = append(cells, []string{r.Listed.Entry.Name, where, written, r.Counts, r.State.String()})
	}
	counted := map[State]int{}
	affected := 0
	for i, line := range alignRows("  ", cells) {
		r := rows[i]
		counted[r.State]++
		_, _ = fmt.Fprintln(out, line)
		for _, a := range r.Advisories {
			affected++
			// The Go vulnerability database rates no advisory.
			_, _ = fmt.Fprintf(out, "    %s\n", strings.Join(slices.DeleteFunc([]string{a.ID, a.Severity, a.Summary}, func(s string) bool { return s == "" }), "  "))
		}
		for _, note := range r.Notes {
			_, _ = fmt.Fprintf(out, "    %s\n", note)
		}
	}
	_, _ = fmt.Fprintf(out, "%d current, %d held, %d floating, %d behind, %d without an answer, %d %s\n",
		counted[Current], counted[Held], counted[Floating], counted[Behind], counted[NoAnswer], affected, plural(affected, "advisory", "advisories"))
	switch Exit(rows) {
	case ExitBehind:
		_, _ = fmt.Fprintln(out, "Hint: move each entry to the version its row names, in the file its row names. An entry that cannot move yet takes a hold with a reason and a date in internal/versions/inventory.go.")
	case ExitIncomplete:
		_, _ = fmt.Fprintln(out, "Hint: a source gave no answer, so nothing here says that those entries are current. Run the comparison again.")
	}
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// alignRows renders rows as a table. Each column is as wide as its widest
// cell, and no line ends in spaces.
func alignRows(indent string, rows [][]string) []string {
	var widths []int
	for _, row := range rows {
		for i, cell := range row {
			if i == len(widths) {
				widths = append(widths, 0)
			}
			widths[i] = max(widths[i], utf8.RuneCountInString(cell))
		}
	}
	lines := make([]string, len(rows))
	for r, row := range rows {
		var line strings.Builder
		line.WriteString(indent)
		for i, cell := range row {
			line.WriteString(cell)
			line.WriteString(strings.Repeat(" ", widths[i]-utf8.RuneCountInString(cell)+2))
		}
		lines[r] = strings.TrimRight(line.String(), " ")
	}
	return lines
}
