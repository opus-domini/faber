package cli

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/internal/spec"
	"github.com/opus-domini/faber/internal/ui"
	"github.com/opus-domini/faber/internal/workspace"
	"github.com/opus-domini/faber/pkg/faber"
)

// nativeOutput marks a command whose output is never JSON: a server or a script.
const nativeOutput = "native-output"

func newUICmd(deps runtimeDeps) *cobra.Command {
	var port int
	cmd := &cobra.Command{
		Use: "ui [id-or-slug]", Short: "Serve the interface of the specs on 127.0.0.1 until interrupted",
		Long: "Serve an interface that lists the specs of the project and shows each one:\n" +
			"its overview, its records, the plan, the trace of a criterion, the evidence\n" +
			"and the review. Every page reads the records as they are on disk, and the\n" +
			"server writes nothing. Open the printed address. Stop with Ctrl+C.",
		Example:     "  faber ui\n  faber ui expire-stale-reservations\n  faber ui --port 0",
		Annotations: map[string]string{nativeOutput: "true"},
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) > 1 {
				return fmt.Errorf("%w: expected %s", faber.ErrUsage, cmd.Use)
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if port < 0 || port > 65535 {
				return fmt.Errorf("%w: port must be between 0 and 65535", faber.ErrUsage)
			}
			dir, root, err := safefs.OpenDir(projectDir(cmd))
			if err != nil {
				return err
			}
			defer func() { _ = root.Close() }()
			if _, err := projectInfo(root); err != nil {
				return err
			}
			address := "/"
			if len(args) == 1 {
				entry, err := spec.Resolve(root, args[0], "")
				if err != nil {
					return err
				}
				address = "/specs/" + entry.ID
			}
			bundle := ui.Built(deps.bundle)
			if bundle == nil {
				return ui.ErrNoInterface
			}
			return ui.Serve(cmd.Context(), ui.Options{
				Root: root, Name: filepath.Base(dir), GitHead: workspace.GitHead,
				Content: workspace.Content, FindContent: workspace.FindContent,
				Bundle: bundle, Port: port, Path: address, Out: cmd.OutOrStdout(),
			})
		}}
	cmd.Flags().IntVar(&port, "port", 3100, "Loopback port (0 picks a free port)")
	return cmd
}
