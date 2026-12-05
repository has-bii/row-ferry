package health

import (
	"context"
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/apperr"
	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/response"
)

const dbPingTimeout = 2 * time.Second

type Handler struct {
	db     Pinger
	logger *slog.Logger
}

func NewHandler(db Pinger, logger *slog.Logger) *Handler {
	return &Handler{db: db, logger: logger}
}

func (h *Handler) RegisterRoutes(r gin.IRouter) {
	r.GET(Path, h.health)
	r.HEAD(Path, h.health)
	r.GET(DatabasePath, h.database)
	r.HEAD(DatabasePath, h.database)
}

func (h *Handler) health(c *gin.Context) {
	response.OK(c, gin.H{"status": "ok"})
}

func (h *Handler) database(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), dbPingTimeout)
	defer cancel()
	if err := h.db.Ping(ctx); err != nil {
		h.logger.Warn("database ping failed", "err", err)
		response.Error(c, apperr.ServiceUnavailable("database_unavailable", "Database unavailable", "The database cannot be reached right now. Please try again shortly."))
		return
	}
	response.OK(c, gin.H{"status": "ok"})
}
