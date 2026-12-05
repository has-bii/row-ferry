// Command seed creates the first Admin from SEED_USER_* environment variables.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/has-bii/row-ferry/backend/internal/platform/database"
	"github.com/has-bii/row-ferry/backend/internal/seeder"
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
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return errors.New("DATABASE_URL is required")
	}
	cfg := seeder.AdminConfig{
		Name:     os.Getenv("SEED_USER_NAME"),
		Email:    os.Getenv("SEED_USER_EMAIL"),
		Password: os.Getenv("SEED_USER_PASSWORD"),
	}
	if cfg.Name == "" {
		cfg.Name = "Admin"
	}
	if cfg.Email == "" || cfg.Password == "" {
		return errors.New("SEED_USER_EMAIL and SEED_USER_PASSWORD are required")
	}
	pool, err := database.New(ctx, databaseURL)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer pool.Close()
	created, err := seeder.SeedAdmin(ctx, pool, cfg)
	if err != nil {
		return fmt.Errorf("seed admin: %w", err)
	}
	if created {
		slog.Info("created first admin", "email", cfg.Email)
	} else {
		slog.Info("admin exists, skipping")
	}
	return nil
}
