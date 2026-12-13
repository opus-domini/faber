package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/spec"
	"github.com/opus-domini/faber/internal/templates"
	"github.com/opus-domini/faber/internal/updater"
	"github.com/opus-domini/faber/pkg/faber"
)

func newInitCmd() *cobra.Command {
	var opts updater.InitOptions
	var lang string
	cmd := &cobra.Command{
		Use: "init", Short: "Install and verify the workflow in this directory", Args: noArgs,
		Long: "Install the shared skills and the records guide (specs/README.md), protect\n" +
			".work/ in the root .gitignore, write .faber.json and verify the result.\n\n" +
			"init adopts the working directory, or the one named by -C. Running it again\n" +
			"keeps the installed files and version. Language flags update the stored preferences.",
		Example: "  faber init\n  faber init --dry-run\n  faber init --specs-lang pt-BR\n  faber -C ../service init",
		RunE: func(cmd *cobra.Command, _ []string) error {
			for _, name := range []string{"lang", "docs-lang", "specs-lang"} {
				if cmd.Flags().Changed(name) {
					if err := spec.ValidateLang(spec.NormalizeLang(cmd.Flags().Lookup(name).Value.String())); err != nil {
						return err
					}
				}
			}
			opts.Defaults = manifest.ProjectInfo{DocsLang: defaultLanguage("FABER_DOCS_LANG"), SpecsLang: defaultLanguage("FABER_SPECS_LANG")}
			if opts.DocsLang == "" {
				opts.DocsLang = lang
			}
			if opts.SpecsLang == "" {
				opts.SpecsLang = lang
			}
			r, err := updater.Init(selectedDir(cmd), opts)
			return finish(cmd, r, err)
		},
	}
	cmd.Flags().BoolVar(&opts.DryRun, "dry-run", false, "Show what would change without writing")
	cmd.Flags().StringVar(&lang, "lang", "", "Set both content languages (BCP-47)")
	cmd.Flags().StringVar(&opts.DocsLang, "docs-lang", "", "Set the documentation language")
	cmd.Flags().StringVar(&opts.SpecsLang, "specs-lang", "", "Set the initiative language")
	return cmd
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
			"then verify the result. Files the team owns are never touched.\n\n" +
			"A managed file that was edited locally is a conflict and stops the whole\n" +
			"update before any write. Keep the edit in a separate skill or in the team's\n" +
			"instructions, then use --force to take the shipped version.",
		Example: "  faber update --dry-run\n  faber update\n  faber update --force",
		RunE: func(cmd *cobra.Command, _ []string) error {
			r, err := updater.Update(projectDir(cmd), opts)
			return finish(cmd, r, err)
		},
	}
	cmd.Flags().BoolVar(&opts.DryRun, "dry-run", false, "Show changes and conflicts without writing")
	cmd.Flags().BoolVar(&opts.Force, "force", false, "Replace locally edited managed files with the shipped versions")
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
		printOperation(cmd.OutOrStdout(), cmd.Name(), applyCommand(cmd), r)
	}
	if !r.OK {
		return faber.ErrCheckFailed
	}
	return nil
}

// applyCommand repeats the options of a preview without --dry-run, so the
// command it suggests applies exactly the plan that was shown.
func applyCommand(cmd *cobra.Command) string {
	apply := cmd.Name()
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

func printOperation(w io.Writer, operation, apply string, r updater.Report) {
	_, _ = fmt.Fprintf(w, "Faber %s · %s\n", operation, r.Path)
	switch {
	case r.DryRun || r.Conflicts > 0 || len(r.Blockers) > 0:
		printPlan(w, apply, r)
	case r.Failure != "":
		_, _ = fmt.Fprintln(w, "Interrupted:", r.Failure)
		for _, file := range r.Applied {
			_, _ = fmt.Fprintln(w, "Applied:", file)
		}
	case !r.OK:
		for _, file := range r.Applied {
			_, _ = fmt.Fprintln(w, "Applied:", file)
		}
		printFindings(w, *r.Verification, styler{})
	default:
		switch {
		case len(r.Applied) == 0:
			_, _ = fmt.Fprintln(w, "Already verified. No changes required.")
		case r.PreviousVersion == "":
			_, _ = fmt.Fprintf(w, "Installed %d skills in .agents/skills/ and the records guide at specs/README.md.\nProtected .work/ and created .faber.json.\n", len(templates.CanonicalSkillNames()))
		default:
			_, _ = fmt.Fprintf(w, "Applied %d change(s). Docs: %s. Specs: %s.\n", len(r.Applied), r.Project.DocsLang, r.Project.SpecsLang)
		}
		_, _ = fmt.Fprintf(w, "All %d checks passed. Faber is ready.\n", r.Verification.PassedCount)
		if r.PreviousVersion == "" {
			_, _ = fmt.Fprintf(w, "Example: %s spec new expire-stale-reservations --compact\n", invocation(r.Path))
		}
	}
	if r.NextAction != "" {
		_, _ = fmt.Fprintln(w, r.NextAction)
	}
}

// printPlan lists the writes a run would make. A run that stops on a conflict
// or blocker prints the same plan, because nothing was written either way.
func printPlan(w io.Writer, apply string, r updater.Report) {
	if r.DryRun {
		_, _ = fmt.Fprintln(w, "Dry run. No files written.")
	} else {
		_, _ = fmt.Fprintln(w, "Stopped before writing. No files changed.")
	}
	_, _ = fmt.Fprintf(w, "  Harness %s · Docs %s · Specs %s\n", r.TargetVersion, r.Project.DocsLang, r.Project.SpecsLang)
	for _, file := range r.Workspace {
		_, _ = fmt.Fprintln(w, "  Would prepare", file)
	}
	pending := len(r.Workspace)
	for _, change := range r.Changes {
		switch change.Action {
		case updater.ActionUnchanged:
			continue
		case updater.ActionCreated:
			_, _ = fmt.Fprintln(w, "  Would create", change.Path)
		case updater.ActionUpdated:
			_, _ = fmt.Fprintf(w, "  Would update %s (%s)\n", change.Path, change.Reason)
		case updater.ActionConflict:
			_, _ = fmt.Fprintf(w, "  Conflict     %s (%s)\n", change.Path, change.Reason)
		}
		pending++
	}
	if r.ManifestUpdated {
		_, _ = fmt.Fprintln(w, "  Would write .faber.json")
		pending++
	}
	for _, issue := range r.Blockers {
		_, _ = fmt.Fprintln(w, "Blocked:", issue)
	}
	switch {
	case !r.CanApply || !r.DryRun:
	case pending == 0:
		_, _ = fmt.Fprintln(w, "Nothing to change.")
	default:
		_, _ = fmt.Fprintf(w, "Run %s %s to apply.\n", invocation(r.Path), apply)
	}
}
