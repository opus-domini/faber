package cli

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/opus-domini/faber/internal/lang"
	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/templates"
	"github.com/opus-domini/faber/internal/updater"
	"github.com/opus-domini/faber/pkg/faber"
)

func newInitCmd() *cobra.Command {
	var opts updater.InitOptions
	var both string
	cmd := &cobra.Command{
		Use: "init", Short: "Adopt this directory once: install and verify the workflow", Args: noArgs,
		Long: "Install the shared skills and the records guide (specs/README.md), protect\n" +
			".work/ in the root .gitignore, write .faber.json and verify the result.\n\n" +
			"init adopts the working directory, or the one named by -C. A project is\n" +
			"adopted once: init refuses one that already uses Faber. From then on, faber\n" +
			"update brings a new version, faber config set changes the languages and\n" +
			"faber work prepare makes a new clone ready.",
		Example: "  faber init\n  faber init --dry-run\n  faber init --specs-lang pt-BR\n  faber -C ../service init",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := validateLanguageFlags(cmd); err != nil {
				return err
			}
			opts.Defaults = manifest.ProjectInfo{DocsLang: defaultLanguage("FABER_DOCS_LANG"), SpecsLang: defaultLanguage("FABER_SPECS_LANG")}
			opts.DocsLang, opts.SpecsLang = chosenLanguages(both, opts.DocsLang, opts.SpecsLang)
			r, err := updater.Init(selectedDir(cmd), opts)
			return finish(cmd, r, err)
		},
	}
	cmd.Flags().BoolVar(&opts.DryRun, "dry-run", false, "Show what would change without writing")
	addLanguageFlags(cmd, &both, &opts.DocsLang, &opts.SpecsLang)
	return cmd
}

// addLanguageFlags declares the three flags that choose the content languages, for the
// adoption and for a later change.
func addLanguageFlags(cmd *cobra.Command, both, docs, specs *string) {
	cmd.Flags().StringVar(both, "lang", "", "Set both content languages (BCP-47)")
	cmd.Flags().StringVar(docs, "docs-lang", "", "Set the documentation language")
	cmd.Flags().StringVar(specs, "specs-lang", "", "Set the language of specs")
}

// validateLanguageFlags rejects a tag that is not BCP-47 before anything is read or written.
func validateLanguageFlags(cmd *cobra.Command) error {
	for _, name := range []string{"lang", "docs-lang", "specs-lang"} {
		if cmd.Flags().Changed(name) {
			if err := lang.Validate(lang.Normalize(cmd.Flags().Lookup(name).Value.String())); err != nil {
				return err
			}
		}
	}
	return nil
}

// chosenLanguages lets --lang fill in the language that has no flag of its own.
func chosenLanguages(both, docs, specs string) (string, string) {
	if docs == "" {
		docs = both
	}
	if specs == "" {
		specs = both
	}
	return docs, specs
}

func defaultLanguage(axis string) string {
	if v := strings.TrimSpace(os.Getenv(axis)); v != "" {
		return v
	}
	return strings.TrimSpace(os.Getenv("FABER_LANG"))
}

func newUpdateCmd() *cobra.Command {
	var opts updater.Options
	cmd := &cobra.Command{
		Use: "update", Args: noArgs, Short: "Bring managed files to this binary's version and verify them",
		Long: "Replace the files Faber manages with the versions shipped in this binary,\n" +
			"remove the ones it no longer ships, then verify the result. Faber manages\n" +
			"the skills, the records guide and, once faber docs init has recorded the\n" +
			"portal, the files under docs/assets/faber/. Files the team owns are never\n" +
			"touched.\n\n" +
			"A managed file that was edited locally is a conflict and stops the whole\n" +
			"update before any write. Keep the edit in a file of your own: a separate\n" +
			"skill or the team's instructions, and for the portal a style sheet or a\n" +
			"script that docs/index.html loads. Then use --force to take the shipped\n" +
			"version.",
		Example: "  faber update --dry-run\n  faber update\n  faber update --force",
		RunE: func(cmd *cobra.Command, _ []string) error {
			r, err := updater.Update(projectDir(cmd), opts)
			return finish(cmd, r, err)
		},
	}
	cmd.Flags().BoolVar(&opts.DryRun, "dry-run", false, "Show changes and conflicts without writing")
	cmd.Flags().BoolVar(&opts.Force, "force", false, "Discard local edits to managed files and take this version")
	return cmd
}

func finish(cmd *cobra.Command, r updater.Report, err error) error {
	if err != nil {
		return err
	}
	for i, issue := range r.Blockers {
		r.Blockers[i] = projectHint(r.Path, issue)
	}
	r.NextAction = projectHint(r.Path, r.NextAction)
	if r.Verification != nil {
		targetHints(r.Verification)
	}
	if asJSON(cmd) {
		if err := writeJSON(cmd.OutOrStdout(), r); err != nil {
			return err
		}
	} else {
		printOperation(cmd.OutOrStdout(), stylerOf(cmd), cmd.Name(), applyCommand(cmd), r)
	}
	if !r.OK {
		return faber.ErrCheckFailed
	}
	return nil
}

// applyCommand repeats the options of a preview without --dry-run, so the
// command it suggests applies exactly the plan that was shown.
func applyCommand(cmd *cobra.Command) string {
	apply := commandName(cmd)
	cmd.Flags().Visit(func(f *pflag.Flag) {
		switch {
		case f.Name == "dry-run" || cmd.Root().PersistentFlags().Lookup(f.Name) != nil:
		case f.Value.Type() == "bool":
			apply += " --" + f.Name
		default:
			apply += " --" + f.Name + " " + f.Value.String()
		}
	})
	return apply
}

// dryRunResult closes every preview, whatever the command.
const dryRunResult = "Dry run. No files written."

func printOperation(w io.Writer, s styler, operation, apply string, r updater.Report) {
	printTitle(w, operation, r.Path)
	hint := r.NextAction
	switch {
	case r.DryRun || r.Conflicts > 0 || len(r.Blockers) > 0:
		if applyHint := printPlan(w, apply, r); hint == "" {
			hint = applyHint
		}
	case r.Failure != "":
		printRows(w, rowIndent, appliedRows(r.Applied))
		_, _ = fmt.Fprintln(w, "Interrupted:", r.Failure)
	case !r.OK:
		printRows(w, rowIndent, appliedRows(r.Applied))
		printFindings(w, *r.Verification, s)
	default:
		switch {
		case len(r.Applied) == 0:
			_, _ = fmt.Fprintln(w, "Already verified. No changes required.")
		case r.PreviousVersion == "":
			_, _ = fmt.Fprintf(w, "Installed %d skills in .agents/skills/ and the records guide at specs/README.md.\nProtected .work/ and created .faber.json.\n", len(templates.CanonicalSkillNames()))
			hint = projectHint(r.Path, "Try `faber spec new expire-stale-reservations --compact`")
		default:
			printRows(w, rowIndent, removedRows(r))
			_, _ = fmt.Fprintf(w, "Applied %s.\n", counted(len(r.Applied), "change"))
		}
		_, _ = fmt.Fprintf(w, "All %d checks passed. Faber is ready.\n", r.Verification.PassedCount)
	}
	if hint != "" {
		printHint(w, s, hint)
	}
}

// removedRows names what an update deleted. Everything else it wrote is still there to
// read, and a deletion is the one change nobody can inspect afterwards.
func removedRows(r updater.Report) [][]string {
	var rows [][]string
	for _, change := range r.Changes {
		if change.Action == updater.ActionRemoved && slices.Contains(r.Applied, change.Path) {
			rows = append(rows, []string{"Removed", change.Path})
		}
	}
	return rows
}

func appliedRows(files []string) [][]string {
	rows := make([][]string, len(files))
	for i, file := range files {
		rows[i] = []string{"Applied", file}
	}
	return rows
}

// planContext names what a run would bring to which version: the harness, with the
// portal when the manifest records it, and for an adoption the languages it would store.
func planContext(r updater.Report) string {
	context := "Harness " + r.TargetVersion
	if r.Portal {
		context = "Harness and portal " + r.TargetVersion
	}
	if r.Project != nil {
		context += " · Docs " + r.Project.DocsLang + " · Specs " + r.Project.SpecsLang
	}
	return context
}

// printPlan names the version a run would install, and for an adoption the languages it
// would store. It lists the writes and returns the hint that applies them. A run that
// stops on a conflict or blocker prints the same plan, because nothing was written
// either way.
func printPlan(w io.Writer, apply string, r updater.Report) (hint string) {
	_, _ = fmt.Fprintln(w, planContext(r))
	var rows [][]string
	for _, file := range r.Workspace {
		rows = append(rows, []string{"Would prepare", file})
	}
	for _, change := range r.Changes {
		switch change.Action {
		case updater.ActionUnchanged:
		case updater.ActionCreated:
			rows = append(rows, []string{"Would create", change.Path})
		case updater.ActionUpdated:
			rows = append(rows, []string{"Would update", change.Path, change.Reason})
		case updater.ActionRemoved:
			rows = append(rows, []string{"Would remove", change.Path, change.Reason})
		case updater.ActionConflict:
			rows = append(rows, []string{"Conflict", change.Path, change.Reason})
		}
	}
	if r.ManifestUpdated {
		rows = append(rows, []string{"Would write", ".faber.json"})
	}
	printRows(w, rowIndent, rows)
	switch {
	case !r.DryRun:
		_, _ = fmt.Fprintln(w, "Stopped before writing. No files changed.")
	case r.CanApply && len(rows) == 0:
		_, _ = fmt.Fprintln(w, "Dry run. Nothing to change.")
	default:
		_, _ = fmt.Fprintln(w, dryRunResult)
		if r.CanApply {
			hint = "Run `" + invocation(r.Path) + " " + apply + "` to apply"
		}
	}
	for _, issue := range r.Blockers {
		_, _ = fmt.Fprintln(w, "Blocked:", issue)
	}
	return hint
}
