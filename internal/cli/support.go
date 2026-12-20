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
	group := &cobra.Command{Use: "preview", Short: "Prepare or check a disposable preview",
		Long: "Use preview prepare for an authorized mockup under .work/tmp/previews/.\n" +
			"Run preview reconcile after publication. Customize the disposable HTML\n" +
			"only after successful reconciliation, then run preview check.\n" +
			"To read a spec in a browser, run faber ui."}
	group.AddCommand(newPreparePreviewCmd(), newAuthorReconcileCmd(previewDomain()))
	group.AddCommand(&cobra.Command{Use: "check <path>", Short: "Check a disposable preview and its local resources",
		Long: "Check one file under .work/tmp/previews/: it must carry the disposable\n" +
			"banner with Non-Authoritative Preview or Prévia não autoritativa,\n" +
			"name one existing record and use only local resources.\n" +
			"Git must ignore .work/, so a preview never reaches a commit.\n" +
			"Prints the file:// URL to open. A passing check still needs a look in a browser.",
		Example: "  faber preview check .work/tmp/previews/expiry-boundary/timeline.html",
		Args:    oneArg, RunE: func(cmd *cobra.Command, args []string) error {
			return readProject(cmd, func(root *os.Root) error {
				if err := workspace.RequireProtection(root); err != nil {
					return err
				}
				address, err := portal.CheckPreview(root, args[0])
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
