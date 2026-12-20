package cli

import (
	"fmt"
	"runtime"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/pkg/faber"
)

type versionOutput struct {
	Authoring     authorCatalog `json:"authoring"`
	Capabilities  []string      `json:"capabilities"`
	Version       string        `json:"version"`
	Commit        string        `json:"commit,omitempty"`
	GoVersion     string        `json:"go_version"`
	SchemaVersion int           `json:"schema_version"`
}

func newVersionCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "version",
		Short: "Print the faber version and commit",
		Long: "Print the version and commit. With --json, also print the Go runtime, the\n" +
			".faber.json schema this binary writes and the commands it supports.",
		Example: "  faber version\n  faber version --json",
		Args:    noArgs,
		RunE:    printVersion,
	}
	return cmd
}

func printVersion(cmd *cobra.Command, _ []string) error {
	if asJSON(cmd) {
		return writeJSON(cmd.OutOrStdout(), versionOutput{
			Capabilities:  capabilities(cmd.Root()),
			Authoring:     authorCapabilities(),
			Version:       faber.Version(),
			Commit:        faber.Commit(),
			GoVersion:     runtime.Version(),
			SchemaVersion: manifest.CurrentSchemaVersion,
		})
	}
	_, err := fmt.Fprintf(cmd.OutOrStdout(), "faber version %s\n", versionText())
	return err
}

func versionText() string {
	if commit := faber.Commit(); commit != "" {
		return fmt.Sprintf("%s (commit %s)", faber.Version(), commit)
	}
	return faber.Version()
}

func capabilities(root *cobra.Command) []string {
	var commands []string
	var visit func(*cobra.Command)
	visit = func(c *cobra.Command) {
		if c.Runnable() && c != root && !c.HasAvailableSubCommands() {
			commands = append(commands, strings.TrimPrefix(c.CommandPath(), root.Name()+" "))
		}
		for _, child := range c.Commands() {
			if child.IsAvailableCommand() && child.Name() != "completion" && child.Name() != "help" {
				visit(child)
			}
		}
	}
	visit(root)
	slices.Sort(commands)
	return commands
}
