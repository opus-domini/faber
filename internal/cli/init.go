package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/spec"
	"github.com/opus-domini/faber/internal/updater"
	"github.com/opus-domini/faber/pkg/faber"
)

type initFlags struct {
	dryRun    bool
	force     bool
	asJSON    bool
	module    string
	author    string
	lang      string
	docsLang  string
	specsLang string
	cliCap    bool
	apiCap    bool
	storage   string
	webCap    bool
	daemon    bool
	omarchy   bool
}

func newInitCmd(stdoutIsTTY func() bool) *cobra.Command {
	f := &initFlags{}

	cmd := &cobra.Command{
		Use:     "init [path]",
		Aliases: []string{"adopt"},
		Short:   "Adopt an existing Go repository into the faber SDLC harness",
		Long: "Adopt an existing Go repository (with go.mod) into faber by installing the 13 canonical\n" +
			"harness files (8 sdlc-* skills with structured assets/scripts, specs/README.md,\n" +
			"scripts/go-test-nonempty.sh, and internal/contract/docs_test.go) and writing a deterministic .faber.json manifest.\n\n" +
			"OWNERSHIP & BROWNFIELD SAFETY:\n" +
			"  - Requires go.mod at the repository root to prevent polluting non-Go directories.\n" +
			"  - Refuses to re-initialize an existing .faber.json unless --force is passed (use `faber update` instead).\n" +
			"  - The managed documentation test requires Go 1.25 or later and a linked page in docs/_sidebar.md.\n" +
			"  - Never modifies application business code, Makefile, .golangci.yml, CI workflows, or .gitignore.\n" +
			"  - Preserves non-canonical skills in .agents/skills/ (never managed by faber) and reports them as advisory warnings.\n" +
			"  - All-or-nothing on managed-file conflicts without --force (zero partial disk writes).\n" +
			"  - Reports any remaining manual Golden Path checklist items with actionable hints.\n\n" +
			"CAPABILITY & LANGUAGE OVERRIDES:\n" +
			"  - Infer metadata from go.mod and known directories. Re-initialization keeps declared capabilities unless overridden.\n" +
			"  - Pass --cli, --api, --storage, --web, --daemon, --omarchy, --module, or --author to override\n" +
			"    or supplement inference when a legacy layout differs (e.g. custom storage or web paths).\n" +
			"  - Bare --storage defaults to sqlite; pass --<cap>=false or --storage=none to suppress an inferred capability.\n" +
			"  - Pass --lang, --docs-lang, or --specs-lang (or set FABER_LANG/FABER_DOCS_LANG/FABER_SPECS_LANG) to configure\n" +
			"    project locales in .faber.json (precedence: --docs-lang > $FABER_DOCS_LANG > --lang > $FABER_LANG > existing .faber.json on --force > en).\n\n" +
			"EXIT CODES:\n" +
			"  0   Repository adopted (or dry-run with zero conflicts), even if manual checklist items remain\n" +
			"  1   Already initialized (without --force), conflicts, incompatible manifest or version, missing go.mod, symlink violation, or I/O error\n" +
			"  64  Invalid arguments, flags, module path, author, language tag, or storage engine",
		Example: "  faber init . --dry-run --json\n" +
			"  faber init ../my-service --omarchy --author \"Platform Team\" --lang pt-BR\n" +
			"  faber init ../my-service --force --json",
		Args: atMostOneArg,
		RunE: func(cmd *cobra.Command, args []string) error {
			target := "."
			if len(args) == 1 {
				target = args[0]
			}
			opts, err := buildInitOptions(cmd, f)
			if err != nil {
				return err
			}
			report, err := updater.Init(target, opts)
			if err != nil {
				return err
			}
			if f.asJSON {
				if err := writeJSON(cmd.OutOrStdout(), report); err != nil {
					return err
				}
			} else {
				printInitReport(cmd.OutOrStdout(), report, newStyler(stdoutIsTTY, f.asJSON))
			}
			if report.Conflicts > 0 {
				return faber.ErrCheckFailed
			}
			return nil
		},
	}

	cmd.Flags().BoolVar(&f.dryRun, "dry-run", false, "Preview planned harness files, manifest, warnings, and manual checklist without writing disk")
	cmd.Flags().BoolVar(&f.force, "force", false, "Overwrite divergent managed harness files and allow re-initializing an existing .faber.json")
	cmd.Flags().BoolVar(&f.asJSON, "json", false, "Emit adoption report as JSON")
	cmd.Flags().StringVar(&f.module, "module", "", "Override Go module path inferred from go.mod")
	cmd.Flags().StringVar(&f.author, "author", "", "Override project author/maintainer (defaults to $FABER_AUTHOR or Maintainer)")
	cmd.Flags().StringVar(&f.lang, "lang", "", "Default BCP-47 language for docs and specs (defaults to $FABER_LANG, existing .faber.json on --force, or en)")
	cmd.Flags().StringVar(&f.docsLang, "docs-lang", "", "BCP-47 language for living docs/ (overrides $FABER_DOCS_LANG and --lang)")
	cmd.Flags().StringVar(&f.specsLang, "specs-lang", "", "BCP-47 language for specs/ (overrides $FABER_SPECS_LANG and --lang)")
	cmd.Flags().BoolVar(&f.cliCap, "cli", false, "Explicitly enable (or --cli=false to suppress) the cli capability")
	cmd.Flags().BoolVar(&f.apiCap, "api", false, "Explicitly enable (or --api=false to suppress) the api capability")
	cmd.Flags().StringVar(&f.storage, "storage", string(spec.StorageNone), "Override storage capability: sqlite, postgres, mysql, mariadb, or none (bare --storage defaults to sqlite)")
	cmd.Flags().BoolVar(&f.webCap, "web", false, "Explicitly enable (or --web=false to suppress) the web capability (implies --api)")
	cmd.Flags().BoolVar(&f.daemon, "daemon", false, "Explicitly enable (or --daemon=false to suppress) the daemon capability")
	cmd.Flags().BoolVar(&f.omarchy, "omarchy", false, "Explicitly enable (or --omarchy=false to suppress) the omarchy capability (implies --cli)")
	return cmd
}

func buildInitOptions(cmd *cobra.Command, f *initFlags) (updater.InitOptions, error) {
	author := f.author
	if !cmd.Flags().Changed("author") {
		if envAuthor := strings.TrimSpace(os.Getenv("FABER_AUTHOR")); envAuthor != "" {
			author = envAuthor
		}
	}

	docsLang, specsLang, err := resolveLanguageFlags(langFlagInputs{
		lang:          f.lang,
		langSet:       cmd.Flags().Changed("lang"),
		docsLang:      f.docsLang,
		docsLangSet:   cmd.Flags().Changed("docs-lang"),
		specsLang:     f.specsLang,
		specsLangSet:  cmd.Flags().Changed("specs-lang"),
		defaultToBase: false,
	})
	if err != nil {
		return updater.InitOptions{}, err
	}

	opts := updater.InitOptions{
		DryRun:    f.dryRun,
		Force:     f.force,
		Module:    f.module,
		Author:    author,
		DocsLang:  docsLang,
		SpecsLang: specsLang,
	}
	if cmd.Flags().Changed("cli") {
		v := f.cliCap
		opts.CLI = &v
	}
	if cmd.Flags().Changed("api") {
		v := f.apiCap
		opts.API = &v
	}
	if cmd.Flags().Changed("storage") {
		v := f.storage
		opts.Storage = &v
	}
	if cmd.Flags().Changed("web") {
		v := f.webCap
		opts.Web = &v
	}
	if cmd.Flags().Changed("daemon") {
		v := f.daemon
		opts.Daemon = &v
	}
	if cmd.Flags().Changed("omarchy") {
		v := f.omarchy
		opts.Omarchy = &v
	}
	return opts, nil
}

// Both adoption and update report planned actions when writes are blocked.
func reportLabels(dryRun bool, conflicts int) (mode, summary string) {
	switch {
	case dryRun:
		return "dry-run", "Summary"
	case conflicts > 0:
		return "aborted: no files written", "Planned (not applied)"
	default:
		return "apply", "Summary"
	}
}

func printInitReport(w io.Writer, report updater.InitReport, s styler) {
	mode, summaryLabel := reportLabels(report.DryRun, report.Conflicts)
	caps := "none"
	if len(report.Project.Capabilities) > 0 {
		caps = strings.Join(report.Project.Capabilities, ", ")
	}

	_, _ = fmt.Fprintf(w, "Faber Repository Adoption (%s): %s\n", mode, report.Path)
	_, _ = fmt.Fprintf(w, "  Project:      %s (%s)\n", report.Project.Name, report.Project.Module)
	_, _ = fmt.Fprintf(w, "  Author:       %s\n", report.Project.Author)
	_, _ = fmt.Fprintf(w, "  Language:     %s\n", formatLanguages(report.Project.DocsLang, report.Project.SpecsLang))
	_, _ = fmt.Fprintf(w, "  Capabilities: %s\n", caps)
	_, _ = fmt.Fprintf(w, "  Manifest:     %s\n", formatInitManifestStatus(report))

	_, _ = fmt.Fprintln(w, "\nManaged harness files:")
	pathWidth := changePathWidth(report.Changes)
	for _, c := range report.Changes {
		if c.Reason != "" {
			_, _ = fmt.Fprintf(w, "  [%s] %-*s (%s)\n", s.actionBadge(string(c.Action)), pathWidth, c.Path, c.Reason)
		} else {
			_, _ = fmt.Fprintf(w, "  [%s] %s\n", s.actionBadge(string(c.Action)), c.Path)
		}
	}
	_, _ = fmt.Fprintf(
		w,
		"  %s: %d created, %d updated, %d unchanged, %d conflict(s)\n",
		summaryLabel, report.Created, report.Updated, report.Unchanged, report.Conflicts,
	)

	if len(report.Warnings) > 0 {
		_, _ = fmt.Fprintln(w, "\nWarnings:")
		for _, warn := range report.Warnings {
			_, _ = fmt.Fprintf(w, "  [%s] %s\n", s.badge("WARN"), warn)
		}
	}

	if len(report.Checklist) > 0 {
		_, _ = fmt.Fprintf(w, "\nManual checklist (%d remaining Golden Path item(s)):\n", len(report.Checklist))
		idWidth := findingIDWidth(report.Checklist)
		for _, f := range report.Checklist {
			_, _ = fmt.Fprintf(w, "  [%s] %-*s %s (%s)\n", s.badge("TODO"), idWidth, f.ID, f.Name, f.Message)
			if f.Hint != "" {
				_, _ = fmt.Fprintf(w, "         %s %s\n", s.hintLabel(), f.Hint)
			}
		}
	} else {
		_, _ = fmt.Fprintln(w, "\nManual checklist: none (no outstanding structural checks)")
	}

	printAssessment(w, report.Assessment)
	if len(report.NextActions) > 0 {
		_, _ = fmt.Fprintln(w, "\nNext:")
		for i, action := range report.NextActions {
			_, _ = fmt.Fprintf(w, "  %d. %s\n", i+1, action)
		}
	}
}

func formatInitManifestStatus(report updater.InitReport) string {
	switch {
	case report.Conflicts > 0:
		return ".faber.json (not written; resolve conflicts or pass --force)"
	case report.DryRun && report.Reinitialized:
		return fmt.Sprintf(".faber.json (planned re-init for faber %s)", report.TargetVersion)
	case report.DryRun:
		return fmt.Sprintf(".faber.json (planned for faber %s)", report.TargetVersion)
	case report.Reinitialized:
		return fmt.Sprintf(".faber.json (re-initialized for faber %s)", report.TargetVersion)
	default:
		return fmt.Sprintf(".faber.json (created for faber %s)", report.TargetVersion)
	}
}
