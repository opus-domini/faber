// Package cli builds the faber Cobra command tree, formats human and JSON
// output, and maps errors to stable process exit codes.
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/portal"
	"github.com/opus-domini/faber/internal/spec"
	"github.com/opus-domini/faber/internal/ui"
	"github.com/opus-domini/faber/internal/updater"
	"github.com/opus-domini/faber/pkg/faber"
)

const (
	exitOK             = 0
	exitGeneric        = 1
	exitUsage          = 64
	errCodeUsage       = "usage_error"
	errCodeOperational = "operational_error"
)

const (
	groupSetup      = "setup"
	groupWorkflow   = "workflow"
	groupTools      = "tools"
	groupAdditional = "additional"
)

type runtimeDeps struct {
	stdoutIsTTY func() bool
	// bundle is the interface faber ui serves, or nil in a binary built without it.
	bundle fs.FS
}

func defaultDeps() runtimeDeps {
	return runtimeDeps{
		stdoutIsTTY: func() bool { return isTerminal(os.Stdout) },
		bundle:      ui.Bundle(),
	}
}

// ExitCode maps an error to its stable process exit code.
func ExitCode(err error) int {
	switch {
	case err == nil:
		return exitOK
	case errors.Is(err, faber.ErrUsage):
		return exitUsage
	default:
		return exitGeneric
	}
}

// Execute runs the root command against standard process streams.
func Execute(ctx context.Context) int {
	return execute(ctx, os.Stdin, os.Stdout, os.Stderr, os.Args[1:], defaultDeps())
}

type cliErrorDetail struct {
	*spec.RequirementError
	Code     string `json:"code"`
	Message  string `json:"message"`
	ExitCode int    `json:"exit_code"`
	Hint     string `json:"hint,omitempty"`
}

type cliErrorEnvelope struct {
	OK    bool           `json:"ok"`
	Error cliErrorDetail `json:"error"`
}

func execute(ctx context.Context, stdin io.Reader, stdout, stderr io.Writer, args []string, deps runtimeDeps) int {
	if deps.stdoutIsTTY == nil {
		deps.stdoutIsTTY = func() bool { return false }
	}
	root := newRoot(deps)
	root.SetIn(stdin)
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.SetArgs(outputFlagsFirst(root, args))

	if command, err := root.ExecuteContextC(ctx); err != nil {
		code := ExitCode(err)
		// Failed checks and reported operations already emitted their report to stdout.
		if !errors.Is(err, faber.ErrCheckFailed) && !errors.Is(err, errResponseDelivery) {
			errCode, hint := errorCodeAndHint(err, command)
			var problem *spec.RequirementError
			if !errors.As(err, &problem) && requirementsInvocation(command, args) {
				switch {
				case code == exitUsage:
					err = inputError("arguments", err.Error())
				case commandName(command) == "requirements show" && errors.Is(err, spec.ErrNoSpec):
					err = &spec.RequirementError{Reason: "unknown_id", Field: "id", Detail: err.Error()}
				default:
					err = &spec.RequirementError{Reason: "draft_locked", Detail: err.Error()}
				}
			}
			if errors.As(err, &problem) {
				safe := *problem
				safe.Field = diagnosticLabel(safe.Field)
				safe.ID = diagnosticLabel(safe.ID)
				safe.Detail = diagnosticLabel(safe.Detail)
				problem, err = &safe, &safe
				hint = "Inspect the affected record and its check at the current revision before proceeding."
			}
			message := err.Error()
			var ready readyCommand
			if !errors.As(err, &ready) {
				message = projectHint(selectedDir(command), message)
			}
			if asJSON(root) {
				_ = writeJSON(stdout, cliErrorEnvelope{
					OK: false,
					Error: cliErrorDetail{
						RequirementError: problem,
						Code:             errCode,
						Message:          message,
						ExitCode:         code,
						Hint:             hint,
					},
				})
			} else {
				_, _ = fmt.Fprintf(stderr, "Error: %s\n", terminalText(message))
				if hint != "" {
					printHint(stderr, styler{}, hint)
				}
			}
		}
		return code
	}
	return exitOK
}

// Argument and flag errors can occur before Cobra has set the selector.
// Leave the contract for ordinary (unfiltered) show unchanged.
func requirementsInvocation(cmd *cobra.Command, args []string) bool {
	if cmd == nil {
		return false
	}
	switch commandName(cmd) {
	case "requirements edit", "requirements reconcile":
		return true
	case "requirements show":
		for i := 0; i < len(args); i++ {
			name, _, assigned := strings.Cut(args[i], "=")
			switch name {
			case "--":
				return false
			case "--index", "--item", "--section":
				return true
			}
			if !assigned && takesValue(cmd, name) {
				i++
			}
		}
	}
	return false
}

// Parse the output flag before other flags so even an early parser error has
// the requested format. Cobra remains the sole parser for boolean values.
func outputFlagsFirst(root *cobra.Command, args []string) []string {
	// Find returns the matched command even if argument validation fails.
	cmd, _, _ := root.Find(args)
	var flags, rest []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			rest = append(rest, args[i:]...)
			break
		}
		if arg == "--json" || strings.HasPrefix(arg, "--json=") {
			flags = append(flags, arg)
			continue
		}
		rest = append(rest, arg)
		if takesValue(cmd, arg) && i+1 < len(args) {
			i++
			rest = append(rest, args[i])
		}
	}
	return append(flags, rest...)
}

// Only a value flag on the selected command can consume a literal --json.
func takesValue(cmd *cobra.Command, arg string) bool {
	if name, ok := strings.CutPrefix(arg, "--"); ok {
		f := cmd.Flag(name)
		return f != nil && f.NoOptDefVal == ""
	}
	if len(arg) == 2 && arg[0] == '-' {
		f := cmd.Flags().ShorthandLookup(arg[1:])
		if f == nil {
			f = cmd.InheritedFlags().ShorthandLookup(arg[1:])
		}
		return f != nil && f.NoOptDefVal == ""
	}
	return false
}

func asJSON(cmd *cobra.Command) bool {
	enabled, _ := cmd.Root().PersistentFlags().GetBool("json")
	return enabled
}

// selectedDir is the directory named by -C, or the working directory.
func selectedDir(cmd *cobra.Command) string {
	if dir := cmd.Root().PersistentFlags().Lookup("dir"); dir.Changed {
		return dir.Value.String()
	}
	return "."
}

// projectDir is the adopted project a command works on. Without -C it is the
// nearest directory, from the working directory upwards, that holds .faber.json.
func projectDir(cmd *cobra.Command) string {
	if cmd.Root().PersistentFlags().Changed("dir") {
		return selectedDir(cmd)
	}
	return adoptedAncestor()
}

func adoptedAncestor() string {
	dir, err := os.Getwd()
	if err != nil {
		return "."
	}
	for {
		if _, err := os.Lstat(filepath.Join(dir, manifest.FileName)); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "."
		}
		dir = parent
	}
}

// invocation spells the command prefix that reaches dir from the working directory.
func invocation(dir string) string {
	if dir == "." || sameDir(dir, adoptedAncestor()) {
		return "faber"
	}
	return "faber -C '" + strings.ReplaceAll(dir, "'", "'\\''") + "'"
}

func sameDir(a, b string) bool {
	left, errLeft := os.Stat(a)
	right, errRight := os.Stat(b)
	return errLeft == nil && errRight == nil && os.SameFile(left, right)
}

// Render suggested commands for the same target, in both human and JSON output.
// A command that already names its project stays as it is.
func projectHint(dir, hint string) string {
	own := "`" + invocation(dir) + " "
	return strings.ReplaceAll(strings.ReplaceAll(hint, "`faber ", own), own+"-C ", "`faber -C ")
}

func errorCodeAndHint(err error, cmd *cobra.Command) (code, hint string) {
	switch {
	case errors.Is(err, faber.ErrUsage):
		return errCodeUsage, "Run `" + cmd.CommandPath() + " --help` for valid arguments and flags"
	case errors.Is(err, updater.ErrAdopted):
		// Someone who passed a language meant to change it, and that has its own command.
		hint := "Run `faber check` to verify it"
		for _, name := range []string{"lang", "docs-lang", "specs-lang"} {
			if cmd.Flags().Changed(name) {
				hint = "Run `faber config set` with the same language flags to change them"
			}
		}
		return errCodeOperational, projectHint(selectedDir(cmd), hint)
	case errors.Is(err, manifest.ErrMissing):
		return errCodeOperational, "Run `" + invocation(projectDir(cmd)) + " init` to adopt this project"
	case errors.Is(err, portal.ErrNoPortal):
		return errCodeOperational, "Run `" + invocation(projectDir(cmd)) + " docs init` to create the documentation portal"
	case errors.Is(err, portal.ErrOwnPage):
		return errCodeOperational, projectHint(selectedDir(cmd), "To hand the site to Faber, rename docs/index.html, run `faber docs init` again and move your title, logo and links into the new file")
	case errors.Is(err, errPortalConflict):
		return errCodeOperational, projectHint(selectedDir(cmd), "Move the named files out of that directory, which belongs to Faber, then run `faber docs init` again")
	case errors.Is(err, manifest.ErrOtherRelease):
		return errCodeOperational, projectHint(selectedDir(cmd), "Run `faber update` to bring the harness to this binary's release, then run `faber docs init` again")
	case errors.Is(err, manifest.ErrDowngrade), errors.Is(err, manifest.ErrDevelopmentBuild):
		return errCodeOperational, "Install the recorded faber release or a newer one before writing"
	case errors.Is(err, manifest.ErrUnsupportedSchema):
		return errCodeOperational, "Upgrade faber to support the newer .faber.json schema"
	default:
		return errCodeOperational, ""
	}
}

func newRoot(deps runtimeDeps) *cobra.Command {
	root := &cobra.Command{
		Use:   "faber",
		Short: "An engineering harness for people and AI agents",
		Long: "Faber brings a shared engineering workflow to any repository.\n" +
			"Use faber <resource> <action> to manage Markdown records.\n" +
			"Resume work across sessions with faber status.\n\n" +
			"Start with faber init. Every other command finds the adopted project from\n" +
			"any subdirectory. Use -C to name another one.\n" +
			"Commands that write accept --dry-run. Use --json for automation.\n\n" +
			"Exit codes: 0 success, 1 failed check or operation, 64 usage error.",
		Example: "  faber init\n  faber spec new expire-stale-reservations --compact\n  faber status expire-stale-reservations\n  faber check --json\n  faber -C ../service update --dry-run",
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			cmd.SetContext(withStyler(cmd.Context(), newStyler(deps.stdoutIsTTY)))
			if strings.TrimSpace(selectedDir(cmd)) == "" {
				return fmt.Errorf("%w: -C requires a non-empty directory", faber.ErrUsage)
			}
			if asJSON(cmd) && cmd.Annotations[nativeOutput] != "" {
				return fmt.Errorf("%w: %s produces native output only", faber.ErrUsage, cmd.CommandPath())
			}
			return nil
		},
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	root.PersistentFlags().StringP("dir", "C", "", "Work on this project directory instead of the nearest adopted one")
	root.PersistentFlags().Bool("json", false, "Print one JSON document instead of text")
	version := root.Flags().BoolP("version", "v", false, "Print the faber version and commit")
	root.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error {
		return fmt.Errorf("%w: invalid flag for %q: %w", faber.ErrUsage, cmd.CommandPath(), err)
	})

	root.AddGroup(
		&cobra.Group{ID: groupSetup, Title: "SETUP COMMANDS"},
		&cobra.Group{ID: groupWorkflow, Title: "SPEC COMMANDS"},
		&cobra.Group{ID: groupTools, Title: "DOCUMENTATION AND WORKSPACE COMMANDS"},
		&cobra.Group{ID: groupAdditional, Title: "ADDITIONAL COMMANDS"},
	)
	root.SetHelpCommandGroupID(groupAdditional)
	root.SetCompletionCommandGroupID(groupAdditional)
	applyHelpStyle(root)

	addGrouped(root, groupSetup, newInitCmd(), newCheckCmd(), newUpdateCmd(), newConfigCmd())
	addGrouped(root, groupWorkflow, newStatusCmd(), newApproveCmd(), newUICmd(deps), newSpecCmd(), newRecordCmd(spec.Requirements), newRecordCmd(spec.Research), newRecordCmd(spec.Plan), newRecordCmd(spec.Execution), newRecordCmd(spec.Review))
	addGrouped(root, groupTools, newRecordCmd(adrKind), newPreviewCmd(), newChallengeCmd(), newDocsCmd(), newWorkCmd())
	addGrouped(root, groupAdditional, newVersionCmd(), newCompletionCmd())
	guardAuthorFlags(root)
	for _, group := range append(root.Commands(), root) {
		if group == root || group.HasSubCommands() {
			group.SuggestionsMinimumDistance = 2
			group.Args = func(cmd *cobra.Command, args []string) error {
				if len(args) > 0 {
					hint := ""
					if matches := cmd.SuggestionsFor(args[0]); len(matches) > 0 {
						hint = ". Did you mean " + cmd.CommandPath() + " " + matches[0] + "?"
					}
					return fmt.Errorf("%w: unknown command %q for %s%s", faber.ErrUsage, args[0], cmd.CommandPath(), hint)
				}
				return nil
			}
			group.RunE = func(cmd *cobra.Command, args []string) error {
				if cmd == root && *version {
					return printVersion(cmd, args)
				}
				return cmd.Help()
			}
		}
	}
	root.SetHelpCommand(&cobra.Command{Use: "help [command]", Short: "Help about any command", GroupID: groupAdditional, RunE: func(cmd *cobra.Command, args []string) error {
		target, rest, err := cmd.Root().Find(args)
		if err != nil || len(rest) > 0 {
			return fmt.Errorf("%w: unknown help topic %q", faber.ErrUsage, strings.Join(args, " "))
		}
		return target.Help()
	}})
	return root
}

func addGrouped(root *cobra.Command, groupID string, cmds ...*cobra.Command) {
	for _, cmd := range cmds {
		cmd.GroupID = groupID
		root.AddCommand(cmd)
	}
}

func writeJSON(w io.Writer, value any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(value)
}

func noArgs(cmd *cobra.Command, args []string) error {
	if len(args) > 0 {
		return fmt.Errorf("%w: %s accepts no positional arguments", faber.ErrUsage, cmd.CommandPath())
	}
	return nil
}
