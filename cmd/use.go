package cmd

import "github.com/spf13/cobra"

var useCmd = &cobra.Command{
	Use:               "use <name>",
	Short:             "Activate an existing environment",
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: completeEnvNames,
	RunE: func(_ *cobra.Command, args []string) error {
		return activate(args[0])
	},
}
