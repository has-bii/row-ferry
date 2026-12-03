// Package app assembles RowFerry. The binary and tests share New.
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
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/has-bii/row-ferry/backend/internal/module/auth"
	"github.com/has-bii/row-ferry/backend/internal/module/session"
	"github.com/has-bii/row-ferry/backend/internal/module/user"
	"github.com/has-bii/row-ferry/backend/internal/platform/config"
	"github.com/has-bii/row-ferry/backend/internal/platform/database"
	"github.com/has-bii/row-ferry/backend/internal/platform/httpx"
	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/middleware"
	"github.com/has-bii/row-ferry/backend/internal/platform/logging"
)

const shutdownTimeout = 10 * time.Second

type App struct {
	Config config.Config
	Logger *slog.Logger
	DB     *pgxpool.Pool
	Router *gin.Engine
	Clock  func() time.Time
}

// Option customises how New assembles the App.
type Option func(*App)

// WithClock makes the App read the current time from now instead of time.Now.
func WithClock(now func() time.Time) Option {
	return func(a *App) { a.Clock = now }
}

// FromEnv is the constructor shared by the binary and tests: it loads config
// via getenv, builds the JSON logger writing to logOut, then calls New.
func FromEnv(ctx context.Context, getenv func(string) string, logOut io.Writer, opts ...Option) (*App, error) {
	cfg, err := config.Load(getenv)
	if err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}
	return New(ctx, cfg, logging.New(logOut, cfg.LogLevel), opts...)
}

// New assembles the application from validated config: it opens the
// database pool and builds the router. The schema must already be migrated.
func New(ctx context.Context, cfg config.Config, logger *slog.Logger, opts ...Option) (*App, error) {
	pool, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}
	a := &App{Config: cfg, Logger: logger, DB: pool, Clock: time.Now}
	for _, opt := range opts {
		opt(a)
	}
	authSvc := auth.NewService(user.NewPostgresRepository(pool), session.NewPostgresRepository(pool), user.NewPostgresTxRunner(pool), a.Clock)
	a.Router = newRouter(logger, pool, authSvc,
		auth.NewHandlers(authSvc, logger, !cfg.Dev).Mount,
		user.NewHandler(user.NewService(user.NewPostgresRepository(pool), user.NewPostgresTxRunner(pool), a.Clock), logger).Mount,
	)
	return a, nil
}

func newRouter(logger *slog.Logger, db httpx.Pinger, sessions httpx.Authenticator, mounts ...httpx.Mount) *gin.Engine {
	return httpx.NewRouter(logger, db, httpx.Middleware{
		Global:  []gin.HandlerFunc{middleware.RequestLogger(logger), middleware.Recovery(logger)},
		V1:      []gin.HandlerFunc{middleware.RequireJSON()},
		Session: middleware.Session(logger, sessions),
	}, mounts...)
}

// Close releases the database pool.
func (a *App) Close() { a.DB.Close() }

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
