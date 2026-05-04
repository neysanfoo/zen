package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/neysanfoo/zen/internal/ui"
)

var listCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List all virtual environments",
	RunE:    runList,
}

func runList(_ *cobra.Command, _ []string) error {
	envs, err := mgr.List()
	if err != nil {
		ui.Error("Failed to list environments: %v", err)
		return err
	}

	if len(envs) == 0 {
		ui.Info("No environments yet. Create one with: zen <name>")
		return nil
	}

	for _, e := range envs {
		marker := "  "
		name := e.Name
		if e.Active {
			marker = ui.Green("● ")
			name = ui.Bold(e.Name)
		}

		pyVer := ui.Dim("unknown")
		if e.PythonVersion != "" {
			pyVer = ui.Dim(fmt.Sprintf("Python %s", e.PythonVersion))
		}

		fmt.Printf("%s%s  %s\n", marker, name, pyVer)
	}
	return nil
}
