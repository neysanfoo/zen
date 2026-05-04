package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/neysanfoo/zen/internal/ui"
)

var removeCmd = &cobra.Command{
	Use:               "remove <name>",
	Aliases:           []string{"rm", "delete"},
	Short:             "Remove a virtual environment",
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: completeEnvNames,
	RunE: func(_ *cobra.Command, args []string) error {
		name := args[0]

		if err := validateEnvName(name); err != nil {
			ui.Error("%v", err)
			return err
		}

		if !mgr.Exists(name) {
			ui.Error("Environment '%s' does not exist", name)
			return fmt.Errorf("not found")
		}

		if mgr.Path(name) == os.Getenv("VIRTUAL_ENV") {
			ui.Warn("'%s' is currently active. Deactivate first.", name)
			return fmt.Errorf("active")
		}

		if err := mgr.Remove(name); err != nil {
			ui.Error("Failed to remove: %v", err)
			return err
		}
		ui.Success("Removed '%s'", name)
		return nil
	},
}
