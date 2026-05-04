package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var dirCmd = &cobra.Command{
	Use:   "dir",
	Short: "Print the environments directory path",
	Run: func(_ *cobra.Command, _ []string) {
		fmt.Println(cfg.EnvDir)
	},
}
