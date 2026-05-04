package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/neysanfoo/zen/internal/ui"
)

var infoCmd = &cobra.Command{
	Use:               "info <name>",
	Short:             "Show details about an environment",
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: completeEnvNames,
	RunE: func(_ *cobra.Command, args []string) error {
		if err := validateEnvName(args[0]); err != nil {
			ui.Error("%v", err)
			return err
		}
		info, err := mgr.GetInfo(args[0])
		if err != nil {
			ui.Error("%v", err)
			return err
		}

		status := "inactive"
		if info.Active {
			status = ui.Green("active")
		}

		fmt.Println()
		fmt.Printf("  %s  %s\n", ui.Bold("Name:    "), info.Name)
		fmt.Printf("  %s  %s\n", ui.Bold("Path:    "), info.Path)
		fmt.Printf("  %s  %s\n", ui.Bold("Python:  "), info.PythonVersion)
		fmt.Printf("  %s  %s\n", ui.Bold("Status:  "), status)
		fmt.Printf("  %s  %d\n", ui.Bold("Packages:"), info.PackageCount)
		fmt.Printf("  %s  %s\n", ui.Bold("Size:    "), formatSize(info.Size))
		fmt.Printf("  %s  %s\n", ui.Bold("Created: "), info.Created.Format("2006-01-02 15:04"))
		fmt.Println()
		return nil
	},
}

func formatSize(bytes int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
	)
	switch {
	case bytes >= GB:
		return fmt.Sprintf("%.1f GB", float64(bytes)/float64(GB))
	case bytes >= MB:
		return fmt.Sprintf("%.1f MB", float64(bytes)/float64(MB))
	case bytes >= KB:
		return fmt.Sprintf("%.1f KB", float64(bytes)/float64(KB))
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}
