package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/pkg/faber"
)

// configChange is the JSON form of faber config set.
type configChange struct {
	Path     string               `json:"path"`
	DryRun   bool                 `json:"dry_run"`
	Changed  bool                 `json:"changed"`
	Previous manifest.ProjectInfo `json:"previous"`
	Project  manifest.ProjectInfo `json:"project"`
}

func newConfigCmd() *cobra.Command {
	group := &cobra.Command{Use: "config", Short: "Show or change the project's settings",
		Long: "A project has two settings: the language of its living documentation and\n" +
			"the language of its initiative records. Both are chosen at faber init and\n" +
			"stored in .faber.json, which nobody needs to open or edit.",
		Example: "  faber config show\n  faber config set --docs-lang pt-BR"}
	show := &cobra.Command{Use: "show", Short: "Print the languages of docs/ and specs/",
		Long: "Print one setting per line, named after the flag that changes it.\n" +
			"With --json, print the same two fields the manifest stores.",
		Example: "  faber config show\n  faber config show --json",
		Args:    noArgs, RunE: func(cmd *cobra.Command, _ []string) error {
			return readProject(cmd, func(root *os.Root) error {
				project, err := projectInfo(root)
				if err != nil {
					return err
				}
				if asJSON(cmd) {
					return writeJSON(cmd.OutOrStdout(), project)
				}
				printRows(cmd.OutOrStdout(), "", settingRows(project))
				return nil
			})
		}}
	var lang, docs, specs string
	var preview bool
	set := &cobra.Command{Use: "set", Short: "Change the language of docs/ or specs/",
		Long: "Store a new language for what Faber writes from now on. Faber translates\n" +
			"nothing: existing pages and records keep the language they were written in.\n" +
			"Only .faber.json changes, so the commit shows who changed it and when.",
		Example: "  faber config set --docs-lang pt-BR\n  faber config set --lang en --dry-run",
		Args:    noArgs, RunE: func(cmd *cobra.Command, _ []string) error {
			if err := validateLanguageFlags(cmd); err != nil {
				return err
			}
			docs, specs := chosenLanguages(lang, docs, specs)
			if docs == "" && specs == "" {
				return fmt.Errorf("%w: name a language with --lang, --docs-lang or --specs-lang", faber.ErrUsage)
			}
			return withWriter(cmd, preview, func(root *os.Root) error {
				before, after, err := manifest.SetLanguages(root, docs, specs, preview)
				if err != nil {
					return err
				}
				change := configChange{Path: root.Name(), DryRun: preview, Changed: before != after, Previous: before, Project: after}
				if asJSON(cmd) {
					return writeJSON(cmd.OutOrStdout(), change)
				}
				printConfigChange(cmd, change)
				return nil
			})
		}}
	addLanguageFlags(set, &lang, &docs, &specs)
	set.Flags().BoolVar(&preview, "dry-run", false, "Show the change without writing")
	group.AddCommand(show, set)
	return group
}

// settingRows names each setting after the flag that changes it.
func settingRows(project manifest.ProjectInfo) [][]string {
	return [][]string{{"docs-lang", project.DocsLang}, {"specs-lang", project.SpecsLang}}
}

func printConfigChange(cmd *cobra.Command, change configChange) {
	out := cmd.OutOrStdout()
	printTitle(out, commandName(cmd), change.Path)
	verb := "Updated"
	if change.DryRun {
		verb = "Would update"
	}
	var rows [][]string
	before, after := settingRows(change.Previous), settingRows(change.Project)
	for i := range after {
		if before[i][1] != after[i][1] {
			rows = append(rows, []string{verb, after[i][0], before[i][1] + " → " + after[i][1]})
		}
	}
	printRows(out, rowIndent, rows)
	switch {
	case !change.Changed && change.DryRun:
		_, _ = fmt.Fprintln(out, "Dry run. Nothing to change.")
	case !change.Changed:
		_, _ = fmt.Fprintln(out, "Already set. No changes required.")
	case change.DryRun:
		_, _ = fmt.Fprintln(out, dryRunResult)
		printHint(out, stylerOf(cmd), "Run `"+invocation(change.Path)+" "+applyCommand(cmd)+"` to apply")
	default:
		_, _ = fmt.Fprintln(out, "Saved to .faber.json. Existing pages and records keep their language.")
	}
}
