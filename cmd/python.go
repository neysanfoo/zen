package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/neysanfoo/zen/internal/python"
	"github.com/neysanfoo/zen/internal/ui"
)

var pythonCmd = &cobra.Command{
	Use:   "python",
	Short: "List available Python versions on this system",
	RunE: func(_ *cobra.Command, _ []string) error {
		versions := python.FindVersions()
		if len(versions) == 0 {
			ui.Warn("No Python installations found")
			return nil
		}

		fmt.Println(ui.Bold("Available Python versions:"))
		fmt.Println()
		for _, v := range versions {
			fmt.Printf("  %s  %s\n",
				ui.Green(fmt.Sprintf("%-10s", v.Version)),
				ui.Dim(v.Path),
			)
		}
		fmt.Println()
		fmt.Printf("  Default: %s\n", ui.Dim(cfg.DefaultPython))
		return nil
	},
}
