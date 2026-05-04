package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/neysanfoo/zen/internal/config"
	"github.com/neysanfoo/zen/internal/ui"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage zen configuration",
	Run: func(_ *cobra.Command, _ []string) {
		fmt.Printf("  %s  %s\n", ui.Bold("Config:"), config.Path())
		fmt.Println()
		for _, key := range config.Keys() {
			val, _ := cfg.Get(key)
			fmt.Printf("  %-16s  %s\n", ui.Cyan(key), val)
		}
	},
}

var configGetCmd = &cobra.Command{
	Use:       "get <key>",
	Short:     "Get a config value",
	Args:      cobra.ExactArgs(1),
	ValidArgs: config.Keys(),
	RunE: func(_ *cobra.Command, args []string) error {
		val, ok := cfg.Get(args[0])
		if !ok {
			ui.Error("Unknown key: %s (valid: %v)", args[0], config.Keys())
			return fmt.Errorf("unknown key")
		}
		fmt.Println(val)
		return nil
	},
}

var configSetCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "Set a config value",
	Args:  cobra.ExactArgs(2),
	RunE: func(_ *cobra.Command, args []string) error {
		if !cfg.Set(args[0], args[1]) {
			ui.Error("Unknown key: %s (valid: %v)", args[0], config.Keys())
			return fmt.Errorf("unknown key")
		}
		if err := config.Save(cfg); err != nil {
			ui.Error("Failed to save: %v", err)
			return err
		}
		ui.Success("Set %s = %s", args[0], args[1])
		return nil
	},
}

func init() {
	configCmd.AddCommand(configGetCmd, configSetCmd)
}
