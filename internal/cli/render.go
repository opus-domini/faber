package cli

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/preview"
)

func newRenderCmd() *cobra.Command {
	var dryRun bool
	cmd := &cobra.Command{
		Use: "render <id-or-slug>", Short: "Write one offline snapshot of a spec and print its file URL",
		Long: "Render every available record of a spec into one local HTML file.\n" +
			"Rerun and reload the same URL to see changes. The file includes the full\n" +
			"Markdown even when opened at #plan or #review. No browser or server starts.",
		Example: "  faber preview render expire-stale-reservations\n  faber preview render 2026-12/13-expire-stale-reservations --dry-run --json",
		Args:    oneArg, RunE: func(cmd *cobra.Command, args []string) error {
			return withProject(cmd, dryRun, func(root *os.Root, project manifest.ProjectInfo) error {
				report, err := inspect(root, args[0])
				if err != nil {
					return err
				}
				result, err := preview.Render(root, report, project.SpecsLang, dryRun)
				if err != nil {
					return err
				}
				if asJSON(cmd) {
					return writeJSON(cmd.OutOrStdout(), result)
				}
				if dryRun {
					cmd.Println(result.Path)
				} else {
					cmd.Println(result.URL)
				}
				return nil
			})
		}}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Check the inputs and print the destination without writing")
	return cmd
}
