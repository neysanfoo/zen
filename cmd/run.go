package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/neysanfoo/zen/internal/ui"
)

var runCmd = &cobra.Command{
	Use:                "run <env> <command> [args...]",
	Short:              "Run a command inside an environment",
	Long:               "Execute a command using the environment's Python and PATH without activating it.",
	Example:            "  zen run myenv python script.py\n  zen run myenv pip install requests\n  zen run myenv pytest -v",
	DisableFlagParsing: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
			return cmd.Help()
		}
		if len(args) < 2 {
			ui.Error("Usage: zen run <env> <command> [args...]")
			return fmt.Errorf("not enough arguments")
		}
		name := args[0]
		if err := validateEnvName(name); err != nil {
			ui.Error("%v", err)
			return err
		}
		if !mgr.IsEnv(name) {
			ui.Error("Environment '%s' does not exist", name)
			return fmt.Errorf("not found")
		}
		if err := mgr.Run(name, args[1], args[2:]); err != nil {
			ui.Error("%v", err)
			return err
		}
		return nil
	},
}
