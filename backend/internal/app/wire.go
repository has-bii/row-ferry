package app

import (
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/has-bii/row-ferry/backend/internal/module/auth"
	"github.com/has-bii/row-ferry/backend/internal/module/session"
	"github.com/has-bii/row-ferry/backend/internal/module/user"
	"github.com/has-bii/row-ferry/backend/internal/platform/config"
)

// Build does not take ownership of pool; the caller closes it after Run returns.
func Build(cfg config.Config, logger *slog.Logger, pool *pgxpool.Pool) *App {
	userStore := user.NewStore(pool)
	users := user.NewHandler(user.NewService(userStore))
	authSvc := auth.NewService(userStore, session.NewStore(pool))
	authHandler := auth.NewHandler(authSvc, !cfg.Dev)
	return New(cfg, logger, pool, auth.NewAuthenticator(authSvc), authHandler, users)
}
