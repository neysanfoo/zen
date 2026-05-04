package cmd

import (
	"github.com/spf13/cobra"

	"github.com/neysanfoo/zen/internal/python"
	"github.com/neysanfoo/zen/internal/ui"
)

var createCmd = &cobra.Command{
	Use:   "create <name>",
	Short: "Create a new virtual environment",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		p, _ := cmd.Flags().GetString("python")
		r, _ := cmd.Flags().GetString("requirements")
		return doCreate(args[0], p, r)
	},
}

func init() {
	createCmd.Flags().StringP("python", "p", "", "Python version or path (e.g. 3.11, python3.12, /usr/bin/python3)")
	createCmd.Flags().StringP("requirements", "r", "", "Install packages from requirements file after creation")
	_ = createCmd.RegisterFlagCompletionFunc("python", completePythonVersions)
}

func completePythonVersions(_ *cobra.Command, _ []string, _ string) ([]string, cobra.ShellCompDirective) {
	versions := python.FindVersions()
	comps := make([]string, 0, len(versions))
	for _, v := range versions {
		comps = append(comps, v.Version+"\t"+v.Path)
	}
	return comps, cobra.ShellCompDirectiveNoFileComp
}

func doCreate(name, pythonArg, reqsFile string) error {
	if err := validateEnvName(name); err != nil {
		ui.Error("%v", err)
		return err
	}
	if pythonArg == "" {
		pythonArg = cfg.DefaultPython
	}

	resolved, err := python.Resolve(pythonArg)
	if err != nil {
		ui.Error("%v", err)
		return err
	}

	ver := python.GetVersion(resolved)
	ui.Info("Creating '%s' (Python %s)", name, ver)
	if err := mgr.Create(name, resolved); err != nil {
		ui.Error("Failed to create environment: %v", err)
		return err
	}
	ui.Success("Created '%s'", name)

	if reqsFile != "" {
		ui.Info("Installing packages from %s", reqsFile)
		if err := mgr.InstallRequirements(name, reqsFile); err != nil {
			ui.Error("Failed to install requirements: %v", err)
			return err
		}
		ui.Success("Requirements installed")
	}

	return nil
}
