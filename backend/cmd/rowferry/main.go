// Command rowferry serves the RowFerry API.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/has-bii/row-ferry/backend/internal/app"
	"github.com/has-bii/row-ferry/backend/internal/module/user"
	"github.com/has-bii/row-ferry/backend/internal/platform/config"
	"github.com/has-bii/row-ferry/backend/internal/platform/database"
	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/middleware"
	"github.com/has-bii/row-ferry/backend/internal/platform/logging"
)

// stubAdmin treats every request as an Admin until the auth module
// implements Sessions.
var stubAdmin = middleware.StaticAuthenticator(middleware.Principal{Role: middleware.RoleAdmin})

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
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}
	logger := logging.New(os.Stdout, cfg.LogLevel)
	slog.SetDefault(logger)
	pool, err := database.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer pool.Close()
	users := user.NewHandler(user.NewService(user.NewStore(pool)))
	return app.New(cfg, logger, pool, stubAdmin, users).Run(ctx)
}
