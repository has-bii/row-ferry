package app

import (
	"context"
	"errors"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/has-bii/row-ferry/backend/internal/module/auth"
	"github.com/has-bii/row-ferry/backend/internal/module/health"
	"github.com/has-bii/row-ferry/backend/internal/module/session"
	"github.com/has-bii/row-ferry/backend/internal/module/user"
	"github.com/has-bii/row-ferry/backend/internal/platform/config"
	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/middleware"
)

// Build does not take ownership of pool; the caller closes it after Run returns.
func Build(cfg config.Config, logger *slog.Logger, pool *pgxpool.Pool) *App {
	userStore := user.NewStore(pool)
	users := user.NewHandler(user.NewService(userStore))
	sessions := session.NewStore(pool)
	authHandler := auth.NewHandler(auth.NewService(userStore, sessions), !cfg.Dev, cfg.SessionCookieName)
	return New(cfg, logger, principalLookup(sessions), health.NewHandler(pool, logger), authHandler, users)
}

func principalLookup(sessions session.Store) middleware.LookupFunc {
	return func(ctx context.Context, token string) (middleware.Principal, error) {
		h, err := sessions.GetHolder(ctx, session.IDFor(token))
		if errors.Is(err, session.ErrNotFound) {
			return middleware.Principal{}, middleware.ErrUnauthenticated
		}
		if err != nil {
			return middleware.Principal{}, err
		}
		return middleware.Principal{UserID: h.UserID, Role: middleware.Role(h.Role)}, nil
	}
}
