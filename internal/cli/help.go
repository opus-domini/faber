package cli

import (
	"fmt"
	"strings"
	"sync"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var helpTemplateOnce sync.Once

const faberUsageTemplate = `USAGE{{if .Runnable}}
  {{.UseLine}}{{end}}{{if .HasAvailableSubCommands}}
  {{.CommandPath}} [command]{{end}}{{if gt (len .Aliases) 0}}

ALIASES
  {{.NameAndAliases}}{{end}}{{if .HasExample}}

EXAMPLES
{{.Example}}{{end}}{{if .HasAvailableSubCommands}}{{$cmds := .Commands}}{{if eq (len .Groups) 0}}

COMMANDS{{range $cmds}}{{if (or .IsAvailableCommand (eq .Name "help"))}}
  {{rpad .Name (commandNamePadding .) }} {{.Short}}{{end}}{{end}}{{else}}{{range $group := .Groups}}

{{.Title}}{{range $cmds}}{{if (and (eq .GroupID $group.ID) (or .IsAvailableCommand (eq .Name "help")))}}
  {{rpad .Name (commandNamePadding .) }} {{.Short}}{{end}}{{end}}{{end}}{{if not .AllChildCommandsHaveGroup}}

ADDITIONAL COMMANDS{{range $cmds}}{{if (and (eq .GroupID "") (or .IsAvailableCommand (eq .Name "help")))}}
  {{rpad .Name (commandNamePadding .) }} {{.Short}}{{end}}{{end}}{{end}}{{end}}{{end}}{{if .HasAvailableLocalFlags}}

FLAGS
{{flagUsages .LocalFlags}}{{end}}{{if .HasAvailableInheritedFlags}}

GLOBAL FLAGS
{{flagUsages .InheritedFlags}}{{end}}{{if .HasAvailableSubCommands}}

Run "{{.CommandPath}} [command] --help" for details on a command.{{end}}
`

func applyHelpStyle(root *cobra.Command) {
	helpTemplateOnce.Do(func() {
		cobra.AddTemplateFunc("commandNamePadding", commandNamePadding)
		cobra.AddTemplateFunc("flagUsages", flagUsages)
	})
	root.SetUsageTemplate(faberUsageTemplate)
}

func commandNamePadding(cmd *cobra.Command) int {
	const minimum = 14
	padding := minimum
	if cmd == nil || cmd.Parent() == nil {
		return padding
	}
	for _, child := range cmd.Parent().Commands() {
		if !child.IsAvailableCommand() && child.Name() != "help" {
			continue
		}
		if width := len(child.Name()); width > padding {
			padding = width
		}
	}
	return padding
}

// flagUsages lists the visible flags of a set, one aligned line each. Faber formats the
// lines itself so that the help does not change with the flag library: pflag 1.1.0, for
// one, appends "[=true|false]" to every boolean flag.
func flagUsages(flags *pflag.FlagSet) string {
	var names, usages []string
	width := 0
	flags.VisitAll(func(flag *pflag.Flag) {
		if flag.Hidden {
			return
		}
		name := "      --" + flag.Name
		if flag.Shorthand != "" {
			name = "  -" + flag.Shorthand + ", --" + flag.Name
		}
		valueName, usage := pflag.UnquoteUsage(flag)
		if valueName != "" {
			name += " " + valueName
		}
		switch flag.DefValue {
		case "", "false", "0", "[]":
		default:
			format := " (default %s)"
			if flag.Value.Type() == "string" {
				format = " (default %q)"
			}
			usage += fmt.Sprintf(format, flag.DefValue)
		}
		names, usages = append(names, name), append(usages, usage)
		width = max(width, len(name))
	})
	lines := make([]string, len(names))
	for i, name := range names {
		lines[i] = strings.TrimRight(fmt.Sprintf("%-*s   %s", width, name, usages[i]), " ")
	}
	return strings.Join(lines, "\n")
}
