package cmd

import (
	"github.com/spf13/cobra"
)

var frontendCmd = &cobra.Command{
	Use:     "frontend",
	Aliases: []string{"front"},
	Short:   "Manage the Vite/React frontend",
}

var frontendInstallCmd = &cobra.Command{
	Use:   "install",
	Short: "Install frontend dependencies with bun",
	RunE: func(cmd *cobra.Command, args []string) error {
		return runProcess("bun", "install")
	},
}

var frontendDevCmd = &cobra.Command{
	Use:   "dev",
	Short: "Start the Vite dev server",
	RunE: func(cmd *cobra.Command, args []string) error {
		return runProcess("bun", "run", "dev")
	},
}

var frontendBuildCmd = &cobra.Command{
	Use:   "build",
	Short: "Build the client and SSR bundles",
	RunE: func(cmd *cobra.Command, args []string) error {
		return runProcess("bun", "run", "build:all")
	},
}

var frontendSSRCmd = &cobra.Command{
	Use:   "ssr",
	Short: "Start the Inertia SSR server",
	RunE: func(cmd *cobra.Command, args []string) error {
		return runProcess("bun", "run", "ssr")
	},
}

func init() {
	frontendCmd.AddCommand(frontendInstallCmd, frontendDevCmd, frontendBuildCmd, frontendSSRCmd)
	rootCmd.AddCommand(frontendCmd)
}
