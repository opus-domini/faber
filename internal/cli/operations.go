package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/lang"
	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/portal"
	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/internal/workspace"
	"github.com/opus-domini/faber/pkg/faber"
)

func readProject(cmd *cobra.Command, run func(*os.Root) error) error {
	_, root, err := safefs.OpenDir(projectDir(cmd))
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	return run(root)
}

func withWriter(cmd *cobra.Command, preview bool, run func(*os.Root) error) error {
	return readProject(cmd, func(root *os.Root) error {
		if !preview {
			lock, err := safefs.Lock(root)
			if err != nil {
				return err
			}
			defer func() { _ = lock.Close() }()
		}
		return run(root)
	})
}

func projectInfo(root *os.Root) (manifest.ProjectInfo, error) {
	m, found, err := manifest.ReadFromRoot(root)
	if err != nil {
		return manifest.ProjectInfo{}, err
	}
	if !found {
		return manifest.ProjectInfo{}, manifest.ErrMissing
	}
	return m.Project, nil
}

// withProject reads the language settings under the same lock as the write.
func withProject(cmd *cobra.Command, preview bool, run func(*os.Root, manifest.ProjectInfo) error) error {
	return withWriter(cmd, preview, func(root *os.Root) error {
		project, err := projectInfo(root)
		if err != nil {
			return err
		}
		return run(root, project)
	})
}

func oneArg(cmd *cobra.Command, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("%w: expected %s", faber.ErrUsage, cmd.Use)
	}
	return nil
}

func newDocsCmd() *cobra.Command {
	var preview bool
	var port int
	group := &cobra.Command{Use: "docs", Short: "Set up, check and serve the documentation portal",
		Long: "The documentation portal is an optional Docsify site under docs/.\n" +
			"It has no build step: the Markdown files are the site.",
		Example: "  faber docs init\n  faber docs check\n  faber docs serve"}
	initSite := &cobra.Command{Use: "init", Short: "Add a Docsify portal around the existing Markdown",
		Long: "Create the site shell, the sidebar, the theme and an empty decision catalog\n" +
			"under docs/. Existing files are never replaced. Pages the sidebar does not\n" +
			"link yet are listed so they can be added.",
		Example: "  faber docs init --dry-run\n  faber docs init",
		Args:    noArgs, RunE: func(cmd *cobra.Command, args []string) error {
			return withProject(cmd, preview, func(root *os.Root, project manifest.ProjectInfo) error {
				files, unlinked, err := portal.Init(root, lang.Template(project.DocsLang), preview)
				return finishSite(cmd, root.Name(), project.DocsLang, preview, files, unlinked, err)
			})
		}}
	initSite.Flags().BoolVar(&preview, "dry-run", false, "Show the files without writing")
	check := &cobra.Command{Use: "check", Short: "Verify sidebar links and find pages nothing links to",
		Long: "Check that every sidebar link opens a page and that every page under docs/\n" +
			"can be reached from the sidebar or from a linked directory index.",
		Args: noArgs, RunE: func(cmd *cobra.Command, args []string) error {
			dir, root, err := safefs.OpenDir(projectDir(cmd))
			if err != nil {
				return err
			}
			defer func() { _ = root.Close() }()
			issues, err := portal.CheckSidebar(filepath.Join(dir, "docs"))
			if err != nil {
				return err
			}
			if asJSON(cmd) {
				if err := writeJSON(cmd.OutOrStdout(), map[string]any{"ok": len(issues) == 0, "issues": issues}); err != nil {
					return err
				}
			} else {
				out := cmd.OutOrStdout()
				printTitle(out, commandName(cmd), dir)
				for _, issue := range issues {
					_, _ = fmt.Fprintln(out, rowIndent+issue)
				}
				if len(issues) == 0 {
					_, _ = fmt.Fprintln(out, "Navigation verified.")
				} else {
					_, _ = fmt.Fprintln(out, counted(len(issues), "navigation issue"))
				}
			}
			if len(issues) > 0 {
				return faber.ErrCheckFailed
			}
			return nil
		}}
	serve := &cobra.Command{Use: "serve", Short: "Serve docs/ on 127.0.0.1 until interrupted",
		Long:    "Serve docs/ on the loopback interface and print the address. Stop with Ctrl+C.",
		Example: "  faber docs serve\n  faber docs serve --port 0",
		Args:    noArgs, RunE: func(cmd *cobra.Command, args []string) error {
			if port < 0 || port > 65535 {
				return fmt.Errorf("%w: port must be between 0 and 65535", faber.ErrUsage)
			}
			_, root, err := safefs.OpenDir(projectDir(cmd))
			if err != nil {
				return err
			}
			defer func() { _ = root.Close() }()
			return portal.Serve(cmd.Context(), root, port, cmd.OutOrStdout())
		}}
	serve.Flags().IntVar(&port, "port", 3000, "Loopback port (0 picks a free port)")
	group.AddCommand(initSite, check, serve)
	return group
}

func newWorkCmd() *cobra.Command {
	var preview bool
	group := &cobra.Command{Use: "work", Short: "Manage the local .work/ directory",
		Long: ".work/ is the local workspace Git ignores: disposable output in .work/tmp/,\n" +
			"external references in .work/refs/ and personal notes in .work/notes/.",
		Example: "  faber work prepare\n  faber work clean --dry-run"}
	group.AddCommand(newWorkPrepareCmd())
	clean := &cobra.Command{Use: "clean", Short: "Remove .work/tmp/ and nothing else",
		Long: "Delete the disposable output under .work/tmp/. References and notes stay.\n" +
			"Faber refuses when Git does not ignore .work/ or tracks a file inside it.",
		Example: "  faber work clean --dry-run\n  faber work clean",
		Args:    noArgs, RunE: func(cmd *cobra.Command, args []string) error {
			dir, root, err := safefs.OpenDir(projectDir(cmd))
			if err != nil {
				return err
			}
			defer func() { _ = root.Close() }()

			path := filepath.Join(dir, ".work", "tmp")
			exists, err := workspace.Clean(root, preview)
			if err != nil {
				return err
			}
			if asJSON(cmd) {
				return writeJSON(cmd.OutOrStdout(), map[string]any{"path": path, dryRunField: preview, "exists_before": exists})
			}
			out := cmd.OutOrStdout()
			printTitle(out, commandName(cmd), dir)
			switch {
			case !exists:
				_, _ = fmt.Fprintln(out, "Nothing to remove. .work/tmp does not exist.")
			case preview:
				printRows(out, rowIndent, [][]string{{"Would remove", ".work/tmp"}})
				_, _ = fmt.Fprintln(out, "Dry run. No files removed.")
			default:
				_, _ = fmt.Fprintln(out, "Removed .work/tmp.")
			}
			return nil
		}}
	clean.Flags().BoolVar(&preview, "dry-run", false, "Show the path without removing it")
	group.AddCommand(clean)
	return group
}

func newWorkPrepareCmd() *cobra.Command {
	var preview bool
	prepare := &cobra.Command{Use: "prepare", Short: "Make .work/ ready in this checkout",
		Long: "Create .work/tmp/ and .work/refs/ with the marker that lets faber work clean\n" +
			"remove disposable output, and restore the .gitignore rule when it is gone.\n\n" +
			"Git never carries .work/, so every new clone needs this once. Faber refuses\n" +
			"to claim a .work/ or a .work/tmp/ that holds files it did not put there.",
		Example: "  faber work prepare --dry-run\n  faber work prepare",
		Args:    noArgs, RunE: func(cmd *cobra.Command, args []string) error {
			dir, root, err := safefs.OpenDir(projectDir(cmd))
			if err != nil {
				return err
			}
			defer func() { _ = root.Close() }()
			// A run that failed halfway still reports what it wrote.
			paths, err := workspace.Prepare(root, preview)
			if err != nil && len(paths) == 0 {
				return err
			}
			if asJSON(cmd) {
				result := map[string]any{"path": dir, dryRunField: preview, "prepared": append([]string{}, paths...)}
				if err == nil {
					return writeJSON(cmd.OutOrStdout(), result)
				}
				result["failure"] = err.Error()
				if writeErr := writeJSON(cmd.OutOrStdout(), result); writeErr != nil {
					return writeErr
				}
				return faber.ErrCheckFailed
			}
			out := cmd.OutOrStdout()
			printTitle(out, commandName(cmd), dir)
			verb := "Prepared"
			if preview {
				verb = "Would prepare"
			}
			rows := make([][]string, len(paths))
			for i, path := range paths {
				rows[i] = []string{verb, path}
			}
			printRows(out, rowIndent, rows)
			if err != nil {
				return err
			}
			switch {
			case len(paths) == 0 && preview:
				_, _ = fmt.Fprintln(out, "Dry run. Nothing to change.")
			case len(paths) == 0:
				_, _ = fmt.Fprintln(out, "Already prepared. No changes required.")
			case preview:
				_, _ = fmt.Fprintln(out, dryRunResult)
				printHint(out, stylerOf(cmd), "Run `"+invocation(dir)+" "+applyCommand(cmd)+"` to apply")
			default:
				_, _ = fmt.Fprintln(out, "Workspace ready.")
			}
			return nil
		}}
	prepare.Flags().BoolVar(&preview, "dry-run", false, "Show the paths without writing")
	return prepare
}

// Keep the draft ID on stdout for command substitution.
func describeTemplate(cmd *cobra.Command, language string) {
	if template := lang.Template(language); template != language {
		cmd.PrintErrf("Using %s template headings for %s content.\n", template, language)
	}
}

func finishSite(cmd *cobra.Command, dir, language string, preview bool, files, unlinked []string, err error) error {
	if err != nil && len(files) == 0 {
		return err
	}
	if asJSON(cmd) {
		result := map[string]any{"ok": err == nil, "files": files, "unlinked": unlinked, dryRunField: preview, "language": language, "template_language": lang.Template(language)}
		if err != nil {
			result["failure"] = err.Error()
		}
		if writeErr := writeJSON(cmd.OutOrStdout(), result); writeErr != nil {
			return writeErr
		}
		if err != nil {
			return faber.ErrCheckFailed
		}
		return nil
	}
	describeTemplate(cmd, language)
	printSite(cmd, dir, preview, err != nil, files, unlinked)
	return err
}

// printSite reports the portal files and the pages the sidebar does not link yet. A run
// that failed halfway lists what it wrote and leaves the result to the error.
func printSite(cmd *cobra.Command, dir string, preview, failed bool, files, unlinked []string) {
	out := cmd.OutOrStdout()
	printTitle(out, commandName(cmd), dir)
	var rows [][]string
	if preview || failed {
		action := "Would create"
		if failed {
			action = "Applied"
		}
		for _, f := range files {
			rows = append(rows, []string{action, f})
		}
	}
	for _, page := range unlinked {
		rows = append(rows, []string{"Not linked", page})
	}
	printRows(out, rowIndent, rows)
	if failed {
		return
	}
	_, _ = fmt.Fprintln(out, siteResult(preview, len(files), len(unlinked) == 0))
	if len(unlinked) > 0 {
		printHint(out, stylerOf(cmd), "Link the pages marked Not linked in docs/_sidebar.md, then run `"+invocation(projectDir(cmd))+" docs check`")
	}
}

func siteResult(preview bool, files int, linked bool) string {
	switch {
	case preview && files == 0:
		return "Dry run. Nothing to create."
	case preview:
		return dryRunResult
	}
	result := "Created " + counted(files, "documentation file") + "."
	if files == 0 {
		result = "Nothing to create."
	}
	if linked {
		result += " Navigation verified."
	}
	return result
}

const dryRunField = "dry_run"
