// Package app assembles RowFerry. The binary and tests share New.
package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/has-bii/row-ferry/backend/internal/httpapi"
	"github.com/has-bii/row-ferry/backend/internal/platform/config"
)

const shutdownTimeout = 10 * time.Second

// App is the assembled application.
type App struct {
	Config config.Config
	Logger *slog.Logger
	Router *gin.Engine
}

// New assembles the application from validated config.
func New(cfg config.Config, logger *slog.Logger) *App {
	return &App{Config: cfg, Logger: logger, Router: httpapi.NewRouter(logger)}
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
