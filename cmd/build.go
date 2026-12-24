package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var buildOutput string

var buildCmd = &cobra.Command{
	Use:   "build",
	Short: "Build the backend binary",
	RunE: func(cmd *cobra.Command, args []string) error {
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
	buildCmd.Flags().StringVarP(&buildOutput, "output", "o", "bin/backend-go", "Path to the backend binary")
	rootCmd.AddCommand(buildCmd)
}
