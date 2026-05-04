package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/neysanfoo/zen/internal/config"
	"github.com/neysanfoo/zen/internal/env"
	"github.com/neysanfoo/zen/internal/python"
	"github.com/neysanfoo/zen/internal/ui"
)

var (
	cfg *config.Config
	mgr *env.Manager
)

func isShellMode() bool {
	return os.Getenv("ZEN_SHELL") == "1"
}

// validateEnvName rejects names that could escape the env directory or cause shell issues.
func validateEnvName(name string) error {
	if name == "" || name == "." || name == ".." {
		return fmt.Errorf("invalid environment name '%s'", name)
	}
	if strings.ContainsAny(name, "/\\:\x00") {
		return fmt.Errorf("environment name cannot contain path separators")
	}
	if name[0] == '-' {
		return fmt.Errorf("environment name cannot start with '-'")
	}
	return nil
}

// activate outputs the activation command for the shell wrapper to eval.
func activate(name string) error {
	if err := validateEnvName(name); err != nil {
		ui.Error("%v", err)
		return err
	}
	if !mgr.IsEnv(name) {
		if mgr.Exists(name) {
			ui.Error("'%s' is not a valid virtual environment", name)
		} else {
			ui.Error("Environment '%s' does not exist", name)
		}
		return fmt.Errorf("not found")
	}
	if isShellMode() {
		fmt.Println("__ZEN_EVAL__:" + mgr.ActivateCmd(name))
	} else {
		ui.Warn("Shell integration not active. Add to your shell config:")
		fmt.Printf("  eval \"$(zen init %s)\"\n", detectShell())
		fmt.Println()
		ui.Info("To activate manually: %s", mgr.ActivateCmd(name))
		return nil
	}
	ui.Success("Using '%s'", name)
	return nil
}

func detectShell() string {
	shell := os.Getenv("SHELL")
	switch {
	case strings.Contains(shell, "zsh"):
		return "zsh"
	case strings.Contains(shell, "fish"):
		return "fish"
	default:
		return "bash"
	}
}

func completeEnvNames(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	return mgr.Names(), cobra.ShellCompDirectiveNoFileComp
}

var rootCmd = &cobra.Command{
	Use:   "zen [environment]",
	Short: "Zen — fast Python virtual environment manager",
	Long: `Zen is a fast, powerful Python virtual environment manager.

Quick start:
  zen              List all environments
  zen <name>       Create+activate (or just activate if it exists)
  zen create       Create a new environment with options
  zen use          Activate an environment
  zen rm           Remove an environment
  zen run          Run a command inside an environment
  zen python       List available Python versions`,
	Args:          cobra.ArbitraryArgs,
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return runList(cmd, args)
		}
		return runSmartUseOrCreate(args)
	},
	ValidArgsFunction: completeEnvNames,
}

func runSmartUseOrCreate(args []string) error {
	name := args[0]

	if err := validateEnvName(name); err != nil {
		ui.Error("%v", err)
		return err
	}

	// If env already exists, just activate it
	if mgr.IsEnv(name) {
		return activate(name)
	}
	if mgr.Exists(name) {
		ui.Error("'%s' is not a valid virtual environment", name)
		return fmt.Errorf("not a valid env")
	}

	// Create new environment
	pythonArg := cfg.DefaultPython
	if len(args) > 1 {
		pythonArg = args[1]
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
	return activate(name)
}

// Execute is the entry point called from main.
func Execute() {
	cfg = config.Load()
	mgr = env.NewManager(cfg)
	_ = mgr.EnsureDir()

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(
		listCmd, createCmd, useCmd, removeCmd,
		runCmd, infoCmd, dirCmd, initCmd,
		pythonCmd, configCmd,
	)

	// Hidden helper for shell completions
	rootCmd.AddCommand(&cobra.Command{
		Use:    "__complete_envs",
		Hidden: true,
		Run: func(_ *cobra.Command, _ []string) {
			for _, name := range mgr.Names() {
				fmt.Println(name)
			}
		},
	})

	rootCmd.CompletionOptions.HiddenDefaultCmd = true
}
