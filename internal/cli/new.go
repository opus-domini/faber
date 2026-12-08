package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/scaffold"
	"github.com/opus-domini/faber/internal/spec"
	"github.com/opus-domini/faber/pkg/faber"
)

const maxWizardAttempts = 3

var errWizardAborted = errors.New("project creation aborted by user")

type newFlags struct {
	dir            string
	module         string
	author         string
	description    string
	goVersion      string
	lang           string
	docsLang       string
	specsLang      string
	storage        string
	cliCap         bool
	apiCap         bool
	webCap         bool
	daemonCap      bool
	omarchyCap     bool
	agents         []string
	gitInit        bool
	force          bool
	dryRun         bool
	interactive    bool
	nonInteractive bool
	asJSON         bool
}

func newNewCmd(stdinIsTTY, stdoutIsTTY func() bool) *cobra.Command {
	f := &newFlags{
		goVersion: spec.DefaultGoVersion,
		storage:   string(spec.StorageNone),
		gitInit:   true,
	}

	cmd := &cobra.Command{
		Use:   "new [name]",
		Short: "Craft a new Go repository with built-in guardrails and SDLC skills",
		Long: "Scaffold a Go repository with pinned toolchain (mise.toml), golangci-lint v2 depguard\n" +
			"boundaries, uniform Makefile gates (ci-fast/ci-full/docs-check), Docsify documentation,\n" +
			"8 canonical SDLC skills, specs/README.md, and a deterministic .faber.json manifest.\n\n" +
			"CAPABILITY RULES:\n" +
			"  - Bare --storage (without value) defaults to sqlite; supported: sqlite, postgres, mysql, mariadb, none.\n" +
			"  - --web generates a Vite + React + TS SPA in web/ embedded via internal/ui and implies --api.\n" +
			"  - --omarchy generates an Omarchy bar plugin in internal/omarchy/plugin/ (installed by make install-omarchy) and implies --cli.\n" +
			"  - --agent claude adds opt-in relative symlinks under .claude/skills/ pointing to canonical .agents/skills/.\n\n" +
			"LANGUAGE CONFIGURATION:\n" +
			"  - Code, comments, CLI, Makefile, and commits always use English (en).\n" +
			"  - Docs and specs languages default to \"en\" and are recorded explicitly in .faber.json.\n" +
			"  - Precedence: --docs-lang > $FABER_DOCS_LANG > --lang > $FABER_LANG > en (same for --specs-lang / $FABER_SPECS_LANG).\n\n" +
			"AGENT & NON-INTERACTIVE USAGE:\n" +
			"  - Supplying <name> never auto-triggers interactive prompts (pass --interactive explicitly to force the wizard).\n" +
			"  - Running `faber new` with no <name> on an interactive TTY (stdin+stdout, TERM!=dumb) starts the wizard.\n" +
			"  - Pass --non-interactive and --json (or set CI=true / FABER_NON_INTERACTIVE=1) to guarantee no prompts.\n" +
			"  - Pass --dry-run to validate inputs and list every file that would be created without writing to disk.\n\n" +
			"EXIT CODES:\n" +
			"  0   Project created (or dry-run plan succeeded)\n" +
			"  1   Target directory is not empty (without --force), aborted wizard, or I/O error\n" +
			"  64  Invalid project name, module path, language tag, storage engine, or flag combination",
		Example: "  faber new flag-service --module github.com/acme/flag-service --cli --api --storage --non-interactive --json\n" +
			"  faber new portal --module github.com/acme/portal --lang pt-BR --web --dry-run --json\n" +
			"  faber new billing-api --docs-lang en --specs-lang pt-BR --api --non-interactive\n" +
			"  faber new --interactive",
		Args: atMostOneArg,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runNew(cmd, args, f, stdinIsTTY, stdoutIsTTY)
		},
	}

	cmd.Flags().StringVar(&f.dir, "dir", "", "Target directory (defaults to ./<name>)")
	cmd.Flags().StringVar(&f.module, "module", "", "Go module path (defaults to $FABER_MODULE_PREFIX/<name> or example.com/<name>)")
	cmd.Flags().StringVar(&f.author, "author", "", "Project author/maintainer (defaults to $FABER_AUTHOR or Maintainer)")
	cmd.Flags().StringVar(&f.description, "description", "", "Short project description")
	cmd.Flags().StringVar(&f.goVersion, "go-version", spec.DefaultGoVersion, "Go version pinned in go.mod and mise.toml")
	cmd.Flags().StringVar(&f.lang, "lang", "", "Default BCP-47 language for docs and specs (defaults to $FABER_LANG or en)")
	cmd.Flags().StringVar(&f.docsLang, "docs-lang", "", "BCP-47 language for living docs/ (overrides $FABER_DOCS_LANG and --lang)")
	cmd.Flags().StringVar(&f.specsLang, "specs-lang", "", "BCP-47 language for specs/ (overrides $FABER_SPECS_LANG and --lang)")
	cmd.Flags().BoolVar(&f.cliCap, "cli", false, "Include grouped Cobra CLI layer")
	cmd.Flags().BoolVar(&f.apiCap, "api", false, "Include net/http API layer with /healthz and DTOs")
	cmd.Flags().StringVar(&f.storage, "storage", string(spec.StorageNone), "Storage adapter: sqlite, postgres, mysql, mariadb, or none (bare --storage defaults to sqlite)")
	cmd.Flags().BoolVar(&f.webCap, "web", false, "Include embedded Vite + React + TS SPA in web/ (implies --api)")
	cmd.Flags().BoolVar(&f.daemonCap, "daemon", false, "Include daemon lifecycle and systemd user unit")
	cmd.Flags().BoolVar(&f.omarchyCap, "omarchy", false, "Include Omarchy bar plugin packaging (implies --cli)")
	cmd.Flags().StringSliceVar(&f.agents, "agent", nil, "Create opt-in vendor skill symlinks (supported: claude)")
	cmd.Flags().BoolVar(&f.gitInit, "git-init", true, "Initialize a local Git repository (branch main)")
	cmd.Flags().BoolVar(&f.force, "force", false, "Allow writing into a non-empty target directory")
	cmd.Flags().BoolVar(&f.dryRun, "dry-run", false, "Validate options and preview planned files without writing to disk")
	cmd.Flags().BoolVar(&f.interactive, "interactive", false, "Prompt interactively for project options")
	cmd.Flags().BoolVar(&f.nonInteractive, "non-interactive", false, "Disable prompts and fail if required arguments are missing")
	cmd.Flags().BoolVar(&f.asJSON, "json", false, "Emit generation result as JSON (implies no prompts)")
	return cmd
}

func runNew(cmd *cobra.Command, args []string, f *newFlags, stdinIsTTY, stdoutIsTTY func() bool) error {
	cfg, err := resolveNewConfig(cmd, args, f, stdinIsTTY, stdoutIsTTY)
	if err != nil {
		return err
	}

	res, err := scaffold.Generate(cmd.Context(), cfg, scaffold.Options{
		TargetDir: f.dir,
		Force:     f.force,
		DryRun:    f.dryRun,
	})
	if err != nil {
		return err
	}

	if f.asJSON {
		return writeJSON(cmd.OutOrStdout(), res)
	}
	printGenerateSummary(cmd.OutOrStdout(), res)
	return nil
}

func resolveNewConfig(cmd *cobra.Command, args []string, f *newFlags, stdinIsTTY, stdoutIsTTY func() bool) (spec.ProjectConfig, error) {
	if f.interactive && f.nonInteractive {
		return spec.ProjectConfig{}, fmt.Errorf("%w: --interactive cannot be combined with --non-interactive", faber.ErrUsage)
	}
	if f.interactive && f.asJSON {
		return spec.ProjectConfig{}, fmt.Errorf("%w: --interactive cannot be combined with --json", faber.ErrUsage)
	}

	docsLang, specsLang, err := resolveLanguageFlags(langFlagInputs{
		lang:          f.lang,
		langSet:       cmd.Flags().Changed("lang"),
		docsLang:      f.docsLang,
		docsLangSet:   cmd.Flags().Changed("docs-lang"),
		specsLang:     f.specsLang,
		specsLangSet:  cmd.Flags().Changed("specs-lang"),
		defaultToBase: true,
	})
	if err != nil {
		return spec.ProjectConfig{}, err
	}

	cfg := spec.ProjectConfig{
		Module:      f.module,
		Author:      f.author,
		Description: f.description,
		GoVersion:   f.goVersion,
		DocsLang:    docsLang,
		SpecsLang:   specsLang,
		CLI:         f.cliCap,
		API:         f.apiCap,
		Storage:     spec.StorageKind(f.storage),
		Web:         f.webCap,
		Daemon:      f.daemonCap,
		Omarchy:     f.omarchyCap,
		Agents:      f.agents,
		GitInit:     f.gitInit,
	}
	if len(args) == 1 {
		cfg.Name = args[0]
	}
	applyEnvDefaults(&cfg)

	if shouldRunWizard(cfg, f, stdinIsTTY, stdoutIsTTY) {
		// Write interactive prompts to stderr so stdout remains clean for structured output.
		if err := runInteractiveWizard(cmd.InOrStdin(), cmd.ErrOrStderr(), &cfg); err != nil {
			return spec.ProjectConfig{}, err
		}
		return cfg, nil
	}
	if cfg.Name == "" {
		return spec.ProjectConfig{}, fmt.Errorf("%w: project name is required (pass <name> or run with --interactive)", faber.ErrUsage)
	}
	return cfg, nil
}

func shouldRunWizard(cfg spec.ProjectConfig, f *newFlags, stdinIsTTY, stdoutIsTTY func() bool) bool {
	if f.interactive {
		return true
	}
	if f.nonInteractive || f.asJSON || envNonInteractive() || isDumbTerm() {
		return false
	}
	if cfg.Name != "" {
		return false
	}
	inTTY := stdinIsTTY != nil && stdinIsTTY()
	outTTY := stdoutIsTTY != nil && stdoutIsTTY()
	return inTTY && outTTY
}

func envNonInteractive() bool {
	return isTruthyEnv("FABER_NON_INTERACTIVE") || isTruthyEnv("CI")
}

func isTruthyEnv(key string) bool {
	val := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	switch val {
	case "", "0", "false", "no", "off":
		return false
	default:
		return true
	}
}

func applyEnvDefaults(cfg *spec.ProjectConfig) {
	if strings.TrimSpace(cfg.Module) == "" && cfg.Name != "" {
		if prefix := strings.TrimRight(strings.TrimSpace(os.Getenv("FABER_MODULE_PREFIX")), "/"); prefix != "" {
			cfg.Module = prefix + "/" + cfg.Name
		}
	}
	if strings.TrimSpace(cfg.Author) == "" {
		if author := strings.TrimSpace(os.Getenv("FABER_AUTHOR")); author != "" {
			cfg.Author = author
		}
	}
}

func runInteractiveWizard(in io.Reader, out io.Writer, cfg *spec.ProjectConfig) error {
	scanner := bufio.NewScanner(in)
	_, _ = fmt.Fprintln(out, "Faber Interactive Project Wizard")

	name, err := promptValidatedString(scanner, out, "Project name (kebab-case)", cfg.Name, spec.ValidateName)
	if err != nil {
		return err
	}
	cfg.Name = name
	applyEnvDefaults(cfg)
	cfg.Normalize()

	mod, err := promptValidatedString(scanner, out, "Go module path", cfg.Module, spec.ValidateModule)
	if err != nil {
		return err
	}
	cfg.Module = mod

	desc, err := promptValidatedString(scanner, out, "Short description", cfg.Description, func(v string) error {
		return spec.ValidateSingleLine("description", v)
	})
	if err != nil {
		return err
	}
	cfg.Description = desc

	// A docs/specs split resolved from flags or environment wins over the single combined prompt.
	if cfg.DocsLang != cfg.SpecsLang {
		_, _ = fmt.Fprintf(out, "  Languages: docs=%s, specs=%s (from flags/env)\n", cfg.DocsLang, cfg.SpecsLang)
	} else {
		lang, err := promptValidatedString(scanner, out, "Docs & specs language", cfg.DocsLang, spec.ValidateLang)
		if err != nil {
			return err
		}
		lang = spec.NormalizeLang(lang)
		cfg.DocsLang = lang
		cfg.SpecsLang = lang
	}

	if err := promptCapabilities(scanner, out, cfg); err != nil {
		return err
	}
	cfg.Normalize()

	printWizardPreview(out, *cfg)
	proceed, err := promptBool(scanner, out, "Proceed?", true)
	if err != nil {
		return err
	}
	if !proceed {
		return errWizardAborted
	}
	return nil
}

func printWizardPreview(out io.Writer, cfg spec.ProjectConfig) {
	caps := "base"
	if list := cfg.Capabilities(); len(list) > 0 {
		caps = "base, " + strings.Join(list, ", ")
	}
	_, _ = fmt.Fprintln(out, "\nPlanned project:")
	_, _ = fmt.Fprintf(out, "  Name:         %s\n", cfg.Name)
	_, _ = fmt.Fprintf(out, "  Module:       %s\n", cfg.Module)
	_, _ = fmt.Fprintf(out, "  Language:     %s\n", formatLanguages(cfg.DocsLang, cfg.SpecsLang))
	_, _ = fmt.Fprintf(out, "  Capabilities: %s\n", caps)
}

func promptCapabilities(scanner *bufio.Scanner, out io.Writer, cfg *spec.ProjectConfig) error {
	var err error
	if cfg.CLI, err = promptBool(scanner, out, "Include grouped Cobra CLI?", cfg.CLI); err != nil {
		return err
	}
	if cfg.API, err = promptBool(scanner, out, "Include HTTP API (/healthz, DTOs)?", cfg.API); err != nil {
		return err
	}
	useStorage, err := promptBool(scanner, out, "Include isolated storage adapter (with depguard)?", cfg.HasStorage())
	if err != nil {
		return err
	}
	if useStorage {
		defaultEngine := cfg.Storage
		if defaultEngine == "" || defaultEngine == spec.StorageNone {
			defaultEngine = spec.StorageSQLite
		}
		engine, promptErr := promptStorageEngine(scanner, out, defaultEngine)
		if promptErr != nil {
			return promptErr
		}
		cfg.Storage = engine
	} else {
		cfg.Storage = spec.StorageNone
	}
	if cfg.Web, err = promptBool(scanner, out, "Include embedded Vite + React SPA? (--web -> enables api)", cfg.Web); err != nil {
		return err
	}
	if cfg.Web && !cfg.API {
		_, _ = fmt.Fprintln(out, "  Note: --web enables --api automatically.")
	}
	if cfg.Daemon, err = promptBool(scanner, out, "Include daemon lifecycle + systemd unit?", cfg.Daemon); err != nil {
		return err
	}
	if cfg.Omarchy, err = promptBool(scanner, out, "Include Omarchy desktop bar plugin? (--omarchy -> enables cli)", cfg.Omarchy); err != nil {
		return err
	}
	if cfg.Omarchy && !cfg.CLI {
		_, _ = fmt.Fprintln(out, "  Note: --omarchy enables --cli automatically.")
	}
	return nil
}

func promptValidatedString(scanner *bufio.Scanner, out io.Writer, label, fallback string, validate func(string) error) (string, error) {
	var lastErr error
	for attempt := 1; attempt <= maxWizardAttempts; attempt++ {
		if fallback != "" {
			_, _ = fmt.Fprintf(out, "  %s [%s]: ", label, fallback)
		} else {
			_, _ = fmt.Fprintf(out, "  %s: ", label)
		}
		val, eof, err := readLineOrFallback(scanner, fallback)
		if err != nil {
			return "", err
		}
		if validate == nil {
			return val, nil
		}
		if valErr := validate(val); valErr != nil {
			lastErr = valErr
			if eof || attempt == maxWizardAttempts {
				return "", lastErr
			}
			_, _ = fmt.Fprintf(out, "  ! %v (try again %d/%d)\n", valErr, attempt, maxWizardAttempts)
			continue
		}
		return val, nil
	}
	return "", lastErr
}

func promptStorageEngine(scanner *bufio.Scanner, out io.Writer, fallback spec.StorageKind) (spec.StorageKind, error) {
	_, _ = fmt.Fprintln(out, "  Storage engine:")
	_, _ = fmt.Fprintln(out, "    1) sqlite [default]  2) postgres  3) mysql  4) mariadb")

	var lastErr error
	for attempt := 1; attempt <= maxWizardAttempts; attempt++ {
		_, _ = fmt.Fprintf(out, "  Select engine [1-4 or name] [%s]: ", fallback)
		raw, eof, err := readLineOrFallback(scanner, string(fallback))
		if err != nil {
			return "", err
		}
		kind, parseErr := parseWizardStorageChoice(raw)
		if parseErr == nil {
			return kind, nil
		}
		lastErr = parseErr
		if eof || attempt == maxWizardAttempts {
			return "", lastErr
		}
		_, _ = fmt.Fprintf(out, "  ! %v (try again %d/%d)\n", parseErr, attempt, maxWizardAttempts)
	}
	return "", lastErr
}

func parseWizardStorageChoice(raw string) (spec.StorageKind, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", string(spec.StorageSQLite):
		return spec.StorageSQLite, nil
	case "2", string(spec.StoragePostgres):
		return spec.StoragePostgres, nil
	case "3", string(spec.StorageMySQL):
		return spec.StorageMySQL, nil
	case "4", string(spec.StorageMariaDB):
		return spec.StorageMariaDB, nil
	default:
		return "", fmt.Errorf("%w: invalid storage choice %q (select 1-4 or sqlite/postgres/mysql/mariadb)", faber.ErrUsage, raw)
	}
}

func promptBool(scanner *bufio.Scanner, out io.Writer, label string, fallback bool) (bool, error) {
	hint := "y/N"
	if fallback {
		hint = "Y/n"
	}

	var lastErr error
	for attempt := 1; attempt <= maxWizardAttempts; attempt++ {
		_, _ = fmt.Fprintf(out, "  %s (%s): ", label, hint)
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				return false, fmt.Errorf("read input: %w", err)
			}
			return fallback, nil
		}
		val := strings.ToLower(strings.TrimSpace(scanner.Text()))
		switch val {
		case "":
			return fallback, nil
		case "y", "yes", "s", "sim":
			return true, nil
		case "n", "no", "nao", "não":
			return false, nil
		default:
			lastErr = fmt.Errorf("%w: invalid boolean response %q (expected y or n)", faber.ErrUsage, val)
			if attempt == maxWizardAttempts {
				return false, lastErr
			}
			_, _ = fmt.Fprintf(out, "  ! %v (try again %d/%d)\n", lastErr, attempt, maxWizardAttempts)
		}
	}
	return false, lastErr
}

func readLineOrFallback(scanner *bufio.Scanner, fallback string) (value string, eof bool, err error) {
	if !scanner.Scan() {
		if scanErr := scanner.Err(); scanErr != nil {
			return "", true, fmt.Errorf("read input: %w", scanErr)
		}
		return fallback, true, nil
	}
	val := strings.TrimSpace(scanner.Text())
	if val == "" {
		return fallback, false, nil
	}
	return val, false, nil
}

func printGenerateSummary(w io.Writer, res scaffold.Result) {
	capSummary := "base"
	if len(res.Capabilities) > 0 {
		capSummary = "base, " + strings.Join(res.Capabilities, ", ")
	}
	verb := "Created"
	if res.DryRun {
		verb = "Planned (dry-run)"
	}
	_, _ = fmt.Fprintf(w, "%s %s (%s)\n", verb, res.Project.Name, res.Project.Module)
	_, _ = fmt.Fprintf(w, "  Target:       %s\n", res.TargetDir)
	_, _ = fmt.Fprintf(w, "  Language:     %s\n", formatLanguages(res.Project.DocsLang, res.Project.SpecsLang))
	_, _ = fmt.Fprintf(w, "  Capabilities: %s\n", capSummary)
	_, _ = fmt.Fprintf(w, "  Files:        %d\n", len(res.Files))
	if len(res.AgentLinks) > 0 {
		_, _ = fmt.Fprintf(w, "  Agent links:  %d (.claude/skills/)\n", len(res.AgentLinks))
	}
	if res.GitInited {
		_, _ = fmt.Fprintln(w, "  Git:          initialized (branch main)")
	}
	if len(res.NextSteps) > 0 {
		_, _ = fmt.Fprintln(w, "\nNext steps:")
		for _, step := range res.NextSteps {
			_, _ = fmt.Fprintf(w, "  %s\n", step)
		}
	}
}
