// Command rowferry runs the RowFerry backend.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/has-bii/row-ferry/backend/internal/app"
	"github.com/has-bii/row-ferry/backend/internal/platform/config"
	"github.com/has-bii/row-ferry/backend/internal/platform/database"
	"github.com/has-bii/row-ferry/backend/internal/platform/logging"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	err := run(ctx)
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	if len(os.Args) > 1 && os.Args[1] == "migrate" {
		cfg, err := config.Load(os.Getenv)
		if err != nil {
			return fmt.Errorf("invalid configuration: %w", err)
		}
		if err := database.Migrate(ctx, cfg.DatabaseURL); err != nil {
			return fmt.Errorf("migrate failed: %w", err)
		}
		logging.New(os.Stdout, cfg.LogLevel).Info("migrations applied")
		return nil
	}
	a, err := app.FromEnv(ctx, os.Getenv, os.Stdout)
	if err != nil {
		return fmt.Errorf("startup failed: %w", err)
	}
	defer a.Close()
	return a.Run(ctx)
}
