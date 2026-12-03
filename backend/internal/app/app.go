// Package app assembles RowFerry.
package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/has-bii/row-ferry/backend/internal/platform/config"
	"github.com/has-bii/row-ferry/backend/internal/platform/logging"
)

const shutdownTimeout = 10 * time.Second

type App struct {
	Config config.Config
	Logger *slog.Logger
	Router *gin.Engine
}

// FromEnv loads config via getenv, builds the JSON logger writing to logOut,
// then calls New.
func FromEnv(getenv func(string) string, logOut io.Writer) (*App, error) {
	cfg, err := config.Load(getenv)
	if err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}
	return New(cfg, logging.New(logOut, cfg.LogLevel)), nil
}

func New(cfg config.Config, logger *slog.Logger) *App {
	r := gin.New()
	r.Use(gin.Recovery())
	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	return &App{Config: cfg, Logger: logger, Router: r}
}

// Run serves HTTP until ctx is cancelled, then shuts down gracefully.
func (a *App) Run(ctx context.Context) error {
	srv := &http.Server{Addr: a.Config.ListenAddr, Handler: a.Router, ReadHeaderTimeout: 10 * time.Second}
	errCh := make(chan error, 1)
	go func() {
		a.Logger.Info("listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}
	a.Logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
