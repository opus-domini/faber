package cli

import (
	"fmt"
	"runtime"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/pkg/faber"
)

type versionOutput struct {
	Version       string `json:"version"`
	Commit        string `json:"commit,omitempty"`
	GoVersion     string `json:"go_version"`
	SchemaVersion int    `json:"schema_version"`
}

func newVersionCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "version",
		Short: "Print the faber version and supported manifest schema",
		Long: "Print the faber build version, VCS commit, Go runtime version, and supported\n" +
			".faber.json schema version.\n\n" +
			"EXIT CODES:\n" +
			"  0   Success\n" +
			"  64  Invalid arguments or flags",
		Example: "  faber version\n  faber version --json",
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if asJSON {
				return writeJSON(cmd.OutOrStdout(), versionOutput{
					Version:       faber.Version(),
					Commit:        faber.Commit(),
					GoVersion:     runtime.Version(),
					SchemaVersion: manifest.CurrentSchemaVersion,
				})
			}
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "faber version %s\n", versionText())
			return err
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Emit version metadata as JSON")
	return cmd
}

func versionText() string {
	if commit := faber.Commit(); commit != "" {
		return fmt.Sprintf("%s (commit %s)", faber.Version(), commit)
	}
	return faber.Version()
}
