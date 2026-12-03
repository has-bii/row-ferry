// Package httpapi holds RowFerry's Gin router, handlers and middleware.
package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// WriteError writes the uniform error body { "error": { "code", "message" } }.
func WriteError(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": gin.H{"code": code, "message": message}})
}

// WriteValidationError writes a 422 uniform error body with code
// "validation_failed" and the offending input field.
func WriteValidationError(c *gin.Context, field, message string) {
	c.AbortWithStatusJSON(http.StatusUnprocessableEntity, gin.H{"error": gin.H{"code": "validation_failed", "message": message, "field": field}})
}

type Pinger interface {
	Ping(ctx context.Context) error
}

const healthPingTimeout = 2 * time.Second

// Groups are the /api/v1 route groups a module mounts its handlers on.
// Every Protected route requires a session; Public routes do not.
type Groups struct {
	Public    *gin.RouterGroup
	Protected *gin.RouterGroup
}

// Mount registers a module's handlers.
type Mount func(Groups)

// NewRouter builds the router with logging, recovery, 404 handling, the
// health endpoint and /api/v1. State-changing /api/v1 requests must be JSON;
// Protected routes and unknown /api/v1 paths resolve the session cookie
// through sessions.
func NewRouter(logger *slog.Logger, db Pinger, sessions Authenticator, mounts ...Mount) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(requestLogger(logger), gin.CustomRecovery(func(c *gin.Context, err any) {
		logger.Error("panic recovered", "error", err, "path", c.Request.URL.Path)
		WriteError(c, http.StatusInternalServerError, "internal_error", "internal server error")
	}))
	session := requireSession(logger, sessions)
	r.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/v1/") {
			session(c)
			return
		}
		c.Next()
	}, func(c *gin.Context) {
		WriteError(c, http.StatusNotFound, "not_found", "route not found")
	})

	r.GET("/api/health", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), healthPingTimeout)
		defer cancel()
		if err := db.Ping(ctx); err != nil {
			logger.Warn("health: database unreachable", "error", err)
			WriteError(c, http.StatusServiceUnavailable, "database_unavailable", "database is unreachable")
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	v1 := r.Group("/api/v1", requireJSON())
	g := Groups{Public: v1, Protected: v1.Group("", session)}
	for _, m := range mounts {
		m(g)
	}
	return r
}

func requestLogger(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		logger.Info("request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"duration", time.Since(start),
		)
	}
}
