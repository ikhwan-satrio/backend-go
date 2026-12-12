package cmd

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
)

var (
	devBackendOnly  bool
	devFrontendOnly bool
)

var devCmd = &cobra.Command{
	Use:   "dev",
	Short: "Run the frontend dev server and backend watch server together",
	RunE: func(cmd *cobra.Command, args []string) error {
		if devBackendOnly && devFrontendOnly {
			return fmt.Errorf("--backend-only and --frontend-only cannot be used together")
		}

		ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
		defer stop()

		var frontendErr <-chan error

		if !devBackendOnly {
			proc, err := startProcess("bun", "run", "dev")
			if err != nil {
				return fmt.Errorf("start frontend: %w", err)
			}

			defer func() {
				_ = proc.Process.Kill()
			}()

			errCh := make(chan error, 1)
			go func() {
				errCh <- proc.Wait()
			}()
			frontendErr = errCh
		}

		if devFrontendOnly {
			select {
			case <-ctx.Done():
				return nil
			case err := <-frontendErr:
				return err
			}
		}

		backendErr := make(chan error, 1)

		go func() {
			backendErr <- runWithWatch(ctx, ".", []string{"serve", "--dev"})
		}()

		select {
		case <-ctx.Done():
			return nil
		case err := <-frontendErr:
			return err
		case err := <-backendErr:
			return err
		}
	},
}

func init() {
	devCmd.Flags().BoolVar(&devBackendOnly, "backend-only", false, "Only run the backend watch server")
	devCmd.Flags().BoolVar(&devFrontendOnly, "frontend-only", false, "Only run the frontend dev server")
	rootCmd.AddCommand(devCmd)
}
