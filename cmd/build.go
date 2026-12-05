package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var (
	buildSkipFrontend bool
	buildOutput       string
)

var buildCmd = &cobra.Command{
	Use:   "build",
	Short: "Build the frontend bundles and the backend binary",
	RunE: func(cmd *cobra.Command, args []string) error {
		if !buildSkipFrontend {
			fmt.Println("[build] building frontend...")
			if err := runProcess("bun", "run", "build:all"); err != nil {
				return fmt.Errorf("build frontend: %w", err)
			}
		}

		if err := os.MkdirAll(filepath.Dir(buildOutput), 0o755); err != nil {
			return fmt.Errorf("create output directory: %w", err)
		}

		fmt.Printf("[build] building backend to %s...\n", buildOutput)
		if err := runProcess("go", "build", "-o", buildOutput, "."); err != nil {
			return fmt.Errorf("build backend: %w", err)
		}

		return nil
	},
}

func init() {
	buildCmd.Flags().BoolVar(&buildSkipFrontend, "skip-frontend", false, "Skip building the frontend bundles")
	buildCmd.Flags().StringVarP(&buildOutput, "output", "o", "bin/backend-go", "Path to the backend binary")
	rootCmd.AddCommand(buildCmd)
}
