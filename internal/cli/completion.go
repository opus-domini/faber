package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/opus-domini/faber/pkg/faber"
)

func newCompletionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "completion [bash|zsh|fish]",
		Short: "Print a shell completion script",
		Long: "Print a completion script for bash, zsh or fish.\n" +
			"The release installer already sets completion up. Use this for a manual install.",
		Example:     "  faber completion bash\n  faber completion zsh\n  faber completion fish",
		ValidArgs:   []string{"bash", "zsh", "fish"},
		Annotations: map[string]string{nativeOutput: "true"},
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 {
				return fmt.Errorf("%w: %s requires exactly 1 shell argument (bash, zsh, or fish)", faber.ErrUsage, cmd.CommandPath())
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			root := cmd.Root()
			out := cmd.OutOrStdout()
			switch args[0] {
			case "bash":
				return root.GenBashCompletionV2(out, true)
			case "zsh":
				return root.GenZshCompletion(out)
			case "fish":
				return root.GenFishCompletion(out, true)
			default:
				return fmt.Errorf("%w: unsupported shell %q (expected bash, zsh, or fish)", faber.ErrUsage, args[0])
			}
		},
	}
}
