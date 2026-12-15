package cli

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/portal"
	"github.com/opus-domini/faber/internal/workspace"
)

func newDecisionDraftCmd() *cobra.Command {
	var title string
	var preview bool
	create := &cobra.Command{Use: "new <slug>", Short: "Create a proposed decision and add it to the catalog",
		Long: "Create a decision with the status Proposed, add its row to the catalog and\n" +
			"print its four-digit ID. Use a lowercase slug joined by hyphens.",
		Example: "  faber adr new strict-deadline --title \"Reject reservations at the deadline\"\n  faber adr new strict-deadline --dry-run",
		Args:    oneArg, RunE: func(cmd *cobra.Command, args []string) error {
			return withProject(cmd, preview, func(root *os.Root, p manifest.ProjectInfo) error {
				entry, err := portal.NewDecision(root, args[0], title, p.DocsLang, preview)
				if err != nil {
					return err
				}
				return createdArtifact(cmd, decisionArtifact(entry), p.DocsLang, preview, false)
			})
		}}
	create.Flags().StringVar(&title, "title", "", "Title for the document and its catalog row (default: derived from the slug)")
	create.Flags().BoolVar(&preview, "dry-run", false, "Show the path without writing")
	return create
}

func newPreviewCmd() *cobra.Command {
	group := &cobra.Command{Use: "preview", Short: "Render the snapshot of a spec or check a preview",
		Long: "A preview is disposable HTML under .work/tmp/previews/. A snapshot is the\n" +
			"preview that render writes from the records of a spec. A mockup is a preview\n" +
			"written by hand to show a proposal. check verifies either one.\n" +
			"The Markdown records remain the source."}
	group.AddCommand(newRenderCmd())
	group.AddCommand(&cobra.Command{Use: "check <path>", Short: "Check that a preview is disposable and works offline",
		Long: "Check one file under .work/tmp/previews/: it must carry the disposable\n" +
			"banner, name the record it comes from and load nothing from the network.\n" +
			"Git must ignore .work/, so a preview never reaches a commit.\n" +
			"Prints the file:// URL to open. A passing check still needs a look in a browser.",
		Example: "  faber preview check .work/tmp/previews/expire-stale-reservations.html",
		Args:    oneArg, RunE: func(cmd *cobra.Command, args []string) error {
			return readProject(cmd, func(root *os.Root) error {
				if err := workspace.RequireProtection(root); err != nil {
					return err
				}
				address, err := portal.CheckPreview(cmd.Context(), root, args[0])
				if err != nil {
					return err
				}
				if asJSON(cmd) {
					return writeJSON(cmd.OutOrStdout(), map[string]any{"ok": true, "path": args[0], "url": address})
				}
				cmd.Println(address)
				return nil
			})
		}})
	return group
}
