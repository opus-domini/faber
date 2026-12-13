package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/portal"
	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/internal/spec"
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
				files, unlinked, err := portal.Init(root, spec.TemplateLanguage(project.DocsLang), preview)
				return finishSite(cmd, project.DocsLang, preview, files, unlinked, err)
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
				for _, issue := range issues {
					cmd.Println(issue)
				}
				cmd.Printf("Documentation navigation: %d issue(s)\n", len(issues))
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
			"external references in .work/refs/ and personal notes in .work/notes/."}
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
			switch {
			case !exists:
				cmd.Printf("Nothing to remove at %s\n", path)
			case preview:
				cmd.Printf("Would remove %s\n", path)
			default:
				cmd.Printf("Removed %s\n", path)
			}
			return nil
		}}
	clean.Flags().BoolVar(&preview, "dry-run", false, "Show the path without removing it")
	group.AddCommand(clean)
	return group
}

// Keep the draft ID on stdout for command substitution.
func describeTemplate(cmd *cobra.Command, lang string) {
	if language := spec.TemplateLanguage(lang); language != lang {
		cmd.PrintErrf("Using %s template headings for %s content.\n", language, lang)
	}
}

func finishSite(cmd *cobra.Command, lang string, preview bool, files, unlinked []string, err error) error {
	if err != nil && len(files) == 0 {
		return err
	}
	if asJSON(cmd) {
		result := map[string]any{"ok": err == nil, "files": files, "unlinked": unlinked, dryRunField: preview, "language": lang, "template_language": spec.TemplateLanguage(lang)}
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
	describeTemplate(cmd, lang)
	switch {
	case err != nil:
		for _, f := range files {
			cmd.Println("Applied:", f)
		}
		return err
	case preview:
		cmd.Println("Dry run. No files written.")
		for _, f := range files {
			cmd.Println("  Would create", f)
		}
	case len(unlinked) > 0:
		cmd.Printf("%d new documentation files.\n", len(files))
	default:
		cmd.Printf("%d new documentation files. Navigation verified.\n", len(files))
	}
	if len(unlinked) > 0 {
		cmd.Printf("%d existing page(s) are not in the sidebar yet:\n", len(unlinked))
		for _, page := range unlinked {
			cmd.Println(" ", page)
		}
		cmd.Printf("Link them in docs/_sidebar.md, then run %s docs check\n", invocation(projectDir(cmd)))
	}
	return nil
}

const dryRunField = "dry_run"
