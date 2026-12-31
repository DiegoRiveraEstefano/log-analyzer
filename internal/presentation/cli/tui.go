package cli

import "github.com/spf13/cobra"

func newTUICmd(deps Dependencies) *cobra.Command {
	var flags FilterFlags

	cmd := &cobra.Command{
		Use:   "tui [paths...]",
		Short: "Open the interactive Bubble Tea v2 log explorer",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runTUI(cmd, deps, args, &flags)
		},
	}

	flags.Bind(cmd)
	return cmd
}
