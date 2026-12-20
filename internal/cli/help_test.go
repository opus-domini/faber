package cli

import (
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestAuthorHelp(t *testing.T) {
	for _, tc := range []struct{ command, argument string }{
		{"preview prepare", "<path>"}, {"preview reconcile", "<path>"},
		{"docs edit", "<path>"}, {"docs reconcile", "<path>"},
		{"adr edit", "<id>"}, {"adr reconcile", "<id>"},
	} {
		out := cliResult(t, 0, append(strings.Fields(tc.command), "--help")...)
		if !strings.Contains(out, "faber "+tc.command+" "+tc.argument+" [flags]") {
			t.Error("wrong destination in usage", tc.command, out)
		}
	}
	for _, record := range []string{"requirements", "research", "plan", "review"} {
		out := cliResult(t, 0, record, "edit", "--help")
		want := "faber " + record + " reconcile <id> --from - --review <reference> --writer-status <exit> --receipt '<receipt>' --json"
		if !strings.Contains(out, want) {
			t.Error("example must pass the observed exit and receipt", record, out)
		}
	}
}

// TestHelpFlagLines pins the flag lines of the help, which Faber formats itself. A boolean
// flag shows no value syntax, a flag that takes a value names its type and its default,
// and the descriptions line up in each section. The flag library changed these lines in a
// minor release, so the test fails if the help falls back to the library's own listing.
func TestHelpFlagLines(t *testing.T) {
	const global = "\nGLOBAL FLAGS\n" +
		"  -C, --dir string   Work on this project directory instead of the nearest adopted one\n" +
		"      --json         Print one JSON document instead of text\n"
	for _, tc := range []struct{ command, flags string }{
		{"docs serve", "FLAGS\n" +
			"  -h, --help       help for serve\n" +
			"      --port int   Loopback port (0 picks a free port) (default 3000)\n"},
		{"spec new", "FLAGS\n" +
			"      --compact        Use the four-section template instead of the full one\n" +
			"      --date string    Date of the spec (YYYY-MM-DD) instead of today\n" +
			"      --dry-run        Show the path without writing\n" +
			"  -h, --help           help for new\n" +
			"      --track string   Template to use: standard or architectural (default \"standard\")\n"},
	} {
		help := cliResult(t, 0, append(strings.Fields(tc.command), "--help")...)
		if want := tc.flags + global; !strings.HasSuffix(help, want) {
			t.Errorf("faber %s --help should end with:\n%s\ngot:\n%s", tc.command, want, help)
		}
	}

	var visit func(cmd *cobra.Command, path []string)
	visit = func(cmd *cobra.Command, path []string) {
		help := cliResult(t, 0, append(path, "--help")...)
		for line := range strings.SplitSeq(help, "\n") {
			if strings.Contains(line, "[=") || line != strings.TrimRight(line, " ") {
				t.Errorf("faber %s --help: unexpected help line %q", strings.Join(path, " "), line)
			}
		}
		for _, child := range cmd.Commands() {
			if child.IsAvailableCommand() {
				visit(child, append(slices.Clip(path), child.Name()))
			}
		}
	}
	visit(newRoot(defaultDeps()), nil)
}
