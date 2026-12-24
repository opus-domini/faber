package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/lang"
	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/portal"
	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/internal/updater"
	"github.com/opus-domini/faber/internal/workspace"
	"github.com/opus-domini/faber/pkg/faber"
)

// errPortalConflict reports files inside docs/assets/faber/ that Faber did not install.
var errPortalConflict = errors.New("docs/assets/faber/ holds files that differ from the ones Faber ships, and .faber.json does not record them")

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
	if _, err := safefs.StatSingleLink(root, manifest.FileName); err != nil {
		return manifest.ProjectInfo{}, err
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
			"It has no build step: the Markdown files are the site.\n\n" +
			"docs/index.html, the sidebar and the Markdown pages are yours. The theme and\n" +
			"the scripts under docs/assets/faber/ are Faber's: faber update keeps them\n" +
			"current.",
		Example: "  faber docs init\n  faber docs check\n  faber docs serve"}
	initSite := &cobra.Command{Use: "init", Short: "Add a Docsify portal around the existing Markdown",
		Long: "Create the documentation portal under docs/ in two parts.\n\n" +
			"Your part is docs/index.html, the sidebar, the home page and an empty\n" +
			"decision catalog. Set the title, the logo and the repository link in\n" +
			"docs/index.html. A file that exists is never replaced, and a missing one\n" +
			"returns with its defaults.\n\n" +
			"Faber's part is docs/assets/faber/: the theme and the scripts. They are\n" +
			"recorded in .faber.json, so faber update keeps them current and faber check\n" +
			"verifies them.\n\n" +
			"Pages the sidebar does not link yet are listed so they can be added.",
		Example: "  faber docs init --dry-run\n  faber docs init",
		Args:    noArgs, RunE: func(cmd *cobra.Command, args []string) error {
			return withWriter(cmd, preview, func(root *os.Root) error { return initSite(cmd, root, preview) })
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
		Long:        "Serve docs/ on the loopback interface and print the address. Stop with Ctrl+C.",
		Example:     "  faber docs serve\n  faber docs serve --port 0",
		Annotations: map[string]string{nativeOutput: "true"},
		Args:        noArgs, RunE: func(cmd *cobra.Command, args []string) error {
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
	group.AddCommand(initSite, check, serve, newDocsEjectCmd(), newAuthorEditCmd(sidebarDomain()), newAuthorReconcileCmd(sidebarDomain()))
	return group
}

func newDocsEjectCmd() *cobra.Command {
	var preview bool
	eject := &cobra.Command{Use: "eject", Short: "Hand the portal back: Faber stops updating it",
		Long: "Stop recording the files under docs/assets/faber/ in .faber.json. No file\n" +
			"is deleted or changed.\n\n" +
			"From then on the whole site is yours: faber update writes nothing under\n" +
			"docs/, faber check does not read the portal, and a fix that a later release\n" +
			"brings to the theme or the scripts no longer reaches this project.\n\n" +
			"To return, run faber docs init: it records the portal again, or names the\n" +
			"files that stand in the way.",
		Example: "  faber docs eject --dry-run\n  faber docs eject",
		Args:    noArgs, RunE: func(cmd *cobra.Command, args []string) error {
			return withWriter(cmd, preview, func(root *os.Root) error {
				ejected, err := updater.EjectPortal(root, preview)
				if err != nil {
					return err
				}
				if asJSON(cmd) {
					return writeJSON(cmd.OutOrStdout(), map[string]any{"ok": true, "ejected": ejected, dryRunField: preview})
				}
				out := cmd.OutOrStdout()
				printTitle(out, commandName(cmd), root.Name())
				if !preview {
					_, _ = fmt.Fprintf(out, "Stopped recording %s in %s. Every file under docs/ is still in place.\n", counted(len(ejected), "portal file"), manifest.FileName)
					return nil
				}
				rows := make([][]string, 0, len(ejected)+1)
				for _, name := range ejected {
					rows = append(rows, []string{"Would stop recording", name})
				}
				printRows(out, rowIndent, append(rows, []string{"Would write", manifest.FileName}))
				_, _ = fmt.Fprintln(out, dryRunResult)
				printHint(out, stylerOf(cmd), "Run `"+invocation(root.Name())+" "+applyCommand(cmd)+"` to apply")
				return nil
			})
		}}
	eject.Flags().BoolVar(&preview, "dry-run", false, "Show what the manifest would stop recording without writing")
	return eject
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
				return writeJSON(cmd.OutOrStdout(), map[string]any{pathField: path, dryRunField: preview, "exists_before": exists})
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
				result := map[string]any{pathField: dir, dryRunField: preview, "prepared": append([]string{}, paths...)}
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

// initSite creates the portal. Both parts are planned before the first write: the files
// Faber owns, which the manifest records, and the starter files of the team. The team's
// files go last, so a run that stops halfway never leaves docs/index.html without the
// scripts it loads.
func initSite(cmd *cobra.Command, root *os.Root, preview bool) error {
	m, found, err := manifest.ReadFromRoot(root)
	if err != nil {
		return err
	}
	if !found {
		return manifest.ErrMissing
	}
	language, recorded := m.Project.DocsLang, m.RecordsPortal()
	starters, unlinked, err := portal.Init(root, lang.Template(language), recorded, true)
	if err != nil {
		return err
	}
	shipped, err := updater.RecordPortal(root, preview)
	if len(shipped.Conflicts) > 0 {
		return fmt.Errorf("%w: %s", errPortalConflict, strings.Join(shipped.Conflicts, ", "))
	}
	if err != nil {
		// A run that stopped while writing reports what it wrote. The team's files were not reached.
		return finishSite(cmd, root.Name(), language, preview, siteReport{files: shipped.Created}, err)
	}
	if !preview {
		starters, unlinked, err = portal.Init(root, lang.Template(language), recorded, false)
	}
	site := siteReport{files: append(shipped.Created, starters...), unlinked: unlinked, recorded: shipped.Recorded}
	return finishSite(cmd, root.Name(), language, preview, site, err)
}

// siteReport names what docs init created, what the manifest now records and the pages
// the sidebar does not link yet.
type siteReport struct {
	files, unlinked, recorded []string
}

func finishSite(cmd *cobra.Command, dir, language string, preview bool, site siteReport, err error) error {
	if err != nil && len(site.files) == 0 {
		return err
	}
	if asJSON(cmd) {
		result := map[string]any{"ok": err == nil, "files": site.files, "unlinked": site.unlinked, "recorded": site.recorded, dryRunField: preview, "language": language, "template_language": lang.Template(language)}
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
	printSite(cmd, dir, preview, err != nil, site)
	return err
}

// printSite reports the files of the site and the pages the sidebar does not link yet. A
// run that failed halfway lists what it wrote and leaves the result to the error.
func printSite(cmd *cobra.Command, dir string, preview, failed bool, site siteReport) {
	out := cmd.OutOrStdout()
	printTitle(out, commandName(cmd), dir)
	var rows [][]string
	if preview || failed {
		action := "Would create"
		if failed {
			action = "Applied"
		}
		for _, f := range site.files {
			rows = append(rows, []string{action, f})
		}
	}
	if preview && len(site.recorded) > 0 {
		rows = append(rows, []string{"Would write", manifest.FileName})
	}
	for _, page := range site.unlinked {
		rows = append(rows, []string{"Not linked", page})
	}
	printRows(out, rowIndent, rows)
	if failed {
		return
	}
	files, unlinked := site.files, site.unlinked
	_, _ = fmt.Fprintln(out, siteResult(preview, len(files)+len(site.recorded), len(files), len(unlinked) == 0))
	if !preview && len(site.recorded) > 0 {
		_, _ = fmt.Fprintf(out, "Recorded %s in %s.\n", counted(len(site.recorded), "portal file"), manifest.FileName)
	}
	switch {
	case len(unlinked) > 0:
		printHint(out, stylerOf(cmd), "Link the pages marked Not linked in docs/_sidebar.md, then run `"+invocation(projectDir(cmd))+" docs check`")
	case !preview && len(site.recorded) > 0:
		printHint(out, stylerOf(cmd), "Set the title, the logo and the repository link in docs/index.html, then run `"+invocation(projectDir(cmd))+" docs serve`")
	}
}

// siteResult closes the report. writes counts what a preview would write, the manifest
// included, and files what a real run created.
func siteResult(preview bool, writes, files int, linked bool) string {
	switch {
	case preview && writes == 0:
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

const (
	dryRunField = "dry_run"
	pathField   = "path"
)
