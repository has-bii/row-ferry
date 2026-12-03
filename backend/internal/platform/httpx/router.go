// Package httpx holds RowFerry's Gin router, route groups, uniform error
// writers and the Principal a Protected request acts as.
package httpx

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

// Middleware is the cross-cutting middleware NewRouter installs. Global runs
// on every request, V1 on every /api/v1 route, and Session on Protected
// routes and unknown /api/v1 paths.
type Middleware struct {
	Global  []gin.HandlerFunc
	V1      []gin.HandlerFunc
	Session gin.HandlerFunc
}

// NewRouter builds the router with mw, 404 handling, the health endpoint and
// /api/v1.
func NewRouter(logger *slog.Logger, db Pinger, mw Middleware, mounts ...Mount) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(mw.Global...)
	r.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/v1/") {
			mw.Session(c)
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
	v1 := r.Group("/api/v1", mw.V1...)
	g := Groups{Public: v1, Protected: v1.Group("", mw.Session)}
	for _, m := range mounts {
		m(g)
	}
	return r
}
