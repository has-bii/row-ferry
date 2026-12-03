// Command rowferry serves the RowFerry API.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/has-bii/row-ferry/backend/internal/app"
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
	a, err := app.FromEnv(ctx, os.Getenv, os.Stdout)
	if err != nil {
		return fmt.Errorf("startup failed: %w", err)
	}
	defer a.Close()
	return a.Run(ctx)
}
