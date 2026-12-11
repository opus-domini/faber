// Package cli builds the faber Cobra command tree, formats human and JSON
// output, and maps errors to stable process exit codes.
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/doctor"
	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/spec"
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
	groupCore       = "core"
	groupAdditional = "additional"
)

type runtimeDeps struct {
	doctorRunner doctor.Runner
	stdinIsTTY   func() bool
	stdoutIsTTY  func() bool
}

func defaultDeps() runtimeDeps {
	return runtimeDeps{
		doctorRunner: nil,
		stdinIsTTY:   func() bool { return isCharDevice(os.Stdin) },
		stdoutIsTTY:  func() bool { return isCharDevice(os.Stdout) },
	}
}

func isCharDevice(f *os.File) bool {
	if f == nil {
		return false
	}
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

// ExitCode maps an error to its stable process exit code.
func ExitCode(err error) int {
	switch {
	case err == nil:
		return exitOK
	case errors.Is(err, faber.ErrUsage):
		return exitUsage
	case strings.Contains(err.Error(), "unknown command"):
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
	if deps.stdinIsTTY == nil {
		deps.stdinIsTTY = func() bool { return false }
	}
	if deps.stdoutIsTTY == nil {
		deps.stdoutIsTTY = func() bool { return false }
	}
	root := newRoot(deps)
	root.SetIn(stdin)
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.SetArgs(normalizeArgs(args))

	if err := root.ExecuteContext(ctx); err != nil {
		code := ExitCode(err)
		// Failed checks, unhealthy doctor runs, and init/update conflicts already emitted their report to stdout.
		if !errors.Is(err, faber.ErrCheckFailed) {
			errCode, hint := errorCodeAndHint(err, args)
			if wantsJSON(args) {
				_ = writeJSON(stdout, cliErrorEnvelope{
					OK: false,
					Error: cliErrorDetail{
						Code:     errCode,
						Message:  err.Error(),
						ExitCode: code,
						Hint:     hint,
					},
				})
			} else {
				_, _ = fmt.Fprintf(stderr, "Error: %v\n", err)
				if hint != "" {
					_, _ = fmt.Fprintf(stderr, "Hint: %s\n", hint)
				}
			}
		}
		return code
	}
	return exitOK
}

func wantsJSON(args []string) bool {
	enabled := false
	for _, arg := range args {
		if arg == "--" {
			break
		}
		switch arg {
		case "--json", "--json=true":
			enabled = true
		case "--json=false":
			enabled = false
		}
	}
	return enabled
}

func errorCodeAndHint(err error, args []string) (code, hint string) {
	if ExitCode(err) == exitUsage {
		return errCodeUsage, fmt.Sprintf("Run %q for valid arguments and flags", helpCommandForArgs(args))
	}
	msg := err.Error()
	switch {
	case strings.Contains(msg, "is not empty"):
		return errCodeOperational, "Choose an empty --dir or pass --force to overwrite"
	case strings.Contains(msg, ".faber.json already exists"):
		return errCodeOperational, `Run "faber update" to evolve managed harness files, or pass --force to re-initialize .faber.json`
	case strings.Contains(msg, "missing .faber.json"):
		return errCodeOperational, `Run "faber init" to adopt this repository first`
	case strings.Contains(msg, "no go.mod found"):
		return errCodeOperational, `Run "go mod init <module>" first, or use "faber new <name>" to scaffold a new repository`
	case errors.Is(err, manifest.ErrDowngrade), errors.Is(err, manifest.ErrDevelopmentBuild):
		return errCodeOperational, "Install the recorded faber release or a newer one before writing"
	case errors.Is(err, manifest.ErrUnsupportedSchema):
		return errCodeOperational, "Upgrade faber to support the newer .faber.json schema"
	case strings.Contains(msg, "is not a directory"):
		return errCodeOperational, "Pass a repository directory path instead of a file"
	default:
		return errCodeOperational, ""
	}
}

func helpCommandForArgs(args []string) string {
	if len(args) > 0 {
		switch args[0] {
		case "new", "init", "adopt", "check", "update", "sync", "doctor", "version", "completion":
			return "faber " + args[0] + " --help"
		}
	}
	return "faber --help"
}

func newRoot(deps runtimeDeps) *cobra.Command {
	root := &cobra.Command{
		Use:   "faber",
		Short: "Craft Go repositories with guardrails that fail the build, not just prompts",
		Long: "Craft Go repositories with guardrails that fail the build, not just prompts. Built for humans and AI agents.\n\n" +
			"AGENT & AUTOMATION CONTRACT:\n" +
			"  - Pass --json on new, init, check, update, doctor, or version for machine-readable stdout.\n" +
			"    Usage (64) and operational (1) errors emit {\"ok\": false, \"error\": {...}}; failed checks,\n" +
			"    unhealthy doctor runs, and init/update conflicts exit 1 with their normal JSON report.\n" +
			"  - Pass --non-interactive (or set CI=true / FABER_NON_INTERACTIVE=1) to disable prompts.\n" +
			"  - Use --dry-run on new, init, and update to preview planned file changes without touching disk.\n\n" +
			"EXIT CODES:\n" +
			"  0   Success (all checks passed or the operation completed)\n" +
			"  1   Operational failure, failed audit/doctor check, or unresolved init/update conflict\n" +
			"  64  Usage error (invalid arguments, flags, project name, or unsupported option)\n\n" +
			"ENVIRONMENT:\n" +
			"  FABER_MODULE_PREFIX     Default Go module prefix (e.g. github.com/acme)\n" +
			"  FABER_AUTHOR            Default project author/maintainer\n" +
			"  FABER_LANG              Default BCP-47 language for docs and specs (default: en)\n" +
			"  FABER_DOCS_LANG         Default BCP-47 language for living docs/ (overrides FABER_LANG)\n" +
			"  FABER_SPECS_LANG        Default BCP-47 language for specs/ (overrides FABER_LANG)\n" +
			"  FABER_NON_INTERACTIVE   Set to 1/true to disable interactive prompts even on a TTY\n" +
			"  CI                      When truthy, disables interactive prompts automatically\n" +
			"  NO_COLOR                When non-empty, disables ANSI styling on TTY output",
		Example: "  faber new flag-service --cli --api --storage --non-interactive --json\n" +
			"  faber init . --dry-run --json\n" +
			"  faber check . --json\n" +
			"  faber update . --dry-run --json\n" +
			"  faber doctor --json",
		Version:       versionText(),
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	root.SetVersionTemplate("faber version {{.Version}}\n")
	root.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error {
		return fmt.Errorf("%w: invalid flag for %q: %w", faber.ErrUsage, cmd.CommandPath(), err)
	})

	root.AddGroup(
		&cobra.Group{ID: groupSetup, Title: "SETUP COMMANDS"},
		&cobra.Group{ID: groupCore, Title: "CORE COMMANDS"},
		&cobra.Group{ID: groupAdditional, Title: "ADDITIONAL COMMANDS"},
	)
	root.SetHelpCommandGroupID(groupAdditional)
	root.SetCompletionCommandGroupID(groupAdditional)
	applyHelpStyle(root)

	addGrouped(root, groupSetup, newDoctorCmd(deps.doctorRunner, deps.stdoutIsTTY))
	addGrouped(root, groupCore, newNewCmd(deps.stdinIsTTY, deps.stdoutIsTTY), newInitCmd(deps.stdoutIsTTY), newCheckCmd(deps.stdoutIsTTY), newUpdateCmd(deps.stdoutIsTTY))
	addGrouped(root, groupAdditional, newVersionCmd(), newCompletionCmd())
	return root
}

func addGrouped(root *cobra.Command, groupID string, cmds ...*cobra.Command) {
	for _, cmd := range cmds {
		cmd.GroupID = groupID
		root.AddCommand(cmd)
	}
}

func normalizeArgs(args []string) []string {
	if len(args) == 0 {
		return args
	}
	isInit := args[0] == "init" || args[0] == "adopt"
	if args[0] != "new" && !isInit {
		return args
	}
	out := make([]string, len(args))
	copy(out, args)
	for i := 1; i < len(out); i++ {
		if out[i] == "--" {
			break
		}
		if out[i] == "--storage" && shouldDefaultBareStorage(out, i, isInit) {
			out[i] = "--storage=" + string(spec.StorageSQLite)
		}
	}
	return out
}

func shouldDefaultBareStorage(args []string, idx int, allowPathNext bool) bool {
	if idx+1 == len(args) {
		return true
	}
	next := args[idx+1]
	if strings.HasPrefix(next, "-") {
		return true
	}
	return allowPathNext && (next == "." || next == ".." || strings.Contains(next, "/"))
}

func writeJSON(w io.Writer, value any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(value)
}

func atMostOneArg(cmd *cobra.Command, args []string) error {
	if len(args) > 1 {
		return fmt.Errorf("%w: %s accepts at most 1 argument(s), got %d", faber.ErrUsage, cmd.CommandPath(), len(args))
	}
	return nil
}

func noArgs(cmd *cobra.Command, args []string) error {
	if len(args) > 0 {
		return fmt.Errorf("%w: %s accepts no positional arguments", faber.ErrUsage, cmd.CommandPath())
	}
	return nil
}

type langFlagInputs struct {
	lang          string
	langSet       bool
	docsLang      string
	docsLangSet   bool
	specsLang     string
	specsLangSet  bool
	defaultToBase bool
}

func resolveLanguageFlags(in langFlagInputs) (docsLang, specsLang string, err error) {
	if in.langSet {
		norm := spec.NormalizeLang(in.lang)
		if err := spec.ValidateLang(norm); err != nil {
			return "", "", err
		}
		in.lang = norm
	}

	envLang := strings.TrimSpace(os.Getenv("FABER_LANG"))
	envDocsLang := strings.TrimSpace(os.Getenv("FABER_DOCS_LANG"))
	envSpecsLang := strings.TrimSpace(os.Getenv("FABER_SPECS_LANG"))

	docsLang, err = resolveAxisLang(in.docsLang, in.docsLangSet, envDocsLang, in.lang, in.langSet, envLang, in.defaultToBase)
	if err != nil {
		return "", "", err
	}
	specsLang, err = resolveAxisLang(in.specsLang, in.specsLangSet, envSpecsLang, in.lang, in.langSet, envLang, in.defaultToBase)
	if err != nil {
		return "", "", err
	}
	return docsLang, specsLang, nil
}

func resolveAxisLang(flagVal string, flagSet bool, envSpecific, langFlag string, langSet bool, envGeneral string, defaultToBase bool) (string, error) {
	var raw string
	switch {
	case flagSet:
		raw = flagVal
	case envSpecific != "":
		raw = envSpecific
	case langSet:
		raw = langFlag
	case envGeneral != "":
		raw = envGeneral
	default:
		if defaultToBase {
			return spec.DefaultLang, nil
		}
		return "", nil
	}
	norm := spec.NormalizeLang(raw)
	if err := spec.ValidateLang(norm); err != nil {
		return "", err
	}
	return norm, nil
}

func formatLanguages(docsLang, specsLang string) string {
	if docsLang == specsLang {
		return docsLang
	}
	return fmt.Sprintf("docs=%s, specs=%s", docsLang, specsLang)
}
