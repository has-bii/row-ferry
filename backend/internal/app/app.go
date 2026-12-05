package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/has-bii/row-ferry/backend/internal/module/health"
	"github.com/has-bii/row-ferry/backend/internal/platform/config"
	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/apperr"
	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/middleware"
	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/response"
)

const (
	shutdownTimeout = 10 * time.Second
	apiPrefix       = "/api"
)

// Module mounts its routes under /api.
type Module interface {
	RegisterRoutes(r gin.IRouter)
}

type App struct {
	Config config.Config
	Logger *slog.Logger
	Router *gin.Engine
}

func New(cfg config.Config, logger *slog.Logger, lookup middleware.LookupFunc, modules ...Module) *App {
	r := gin.New()
	r.HandleMethodNotAllowed = true
	r.Use(middleware.RequestID())
	r.Use(middleware.AccessLog(logger, apiPrefix+health.Path, apiPrefix+health.DatabasePath))
	r.Use(middleware.Recovery(logger))
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{cfg.FrontendOrigin},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{middleware.RequestIDHeader},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
	r.Use(middleware.RateLimiter(cfg.RateLimitRPS, cfg.RateLimitBurst))
	r.Use(middleware.CSRF(cfg.FrontendOrigin))
	api := r.Group(apiPrefix, middleware.LoadPrincipal(cfg.SessionCookieName, lookup))
	for _, m := range modules {
		m.RegisterRoutes(api)
	}
	r.NoRoute(func(c *gin.Context) {
		response.Error(c, apperr.NotFound("route_not_found", "Page not found", "The requested endpoint does not exist."))
	})
	r.NoMethod(func(c *gin.Context) {
		response.Error(c, apperr.MethodNotAllowed("method_not_allowed", "Method not allowed", "This endpoint does not support that method."))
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
