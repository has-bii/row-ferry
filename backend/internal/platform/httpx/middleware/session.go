// Package middleware holds RowFerry's cross-cutting Gin middleware.
package middleware

import (
	"errors"
	"log/slog"
	"mime"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/has-bii/row-ferry/backend/internal/platform/httpx"
)

// Session resolves the session cookie through sessions and refuses with 401
// when there is no live session.
func Session(logger *slog.Logger, sessions httpx.Authenticator) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, _ := c.Cookie(httpx.SessionCookieName)
		p, err := sessions.AuthenticateSession(c.Request.Context(), token)
		if errors.Is(err, httpx.ErrUnauthenticated) {
			httpx.WriteError(c, http.StatusUnauthorized, "unauthenticated", "sign in required")
			return
		}
		if err != nil {
			logger.Error("authenticate session", "error", err)
			httpx.WriteError(c, http.StatusInternalServerError, "internal_error", "internal server error")
			return
		}
		httpx.SetPrincipal(c, p)
		c.Next()
	}
}

// RequireJSON refuses with 415 any state-changing request whose body is not
// JSON.
func RequireJSON() gin.HandlerFunc {
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
			mt, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
			if err != nil || mt != "application/json" {
				httpx.WriteError(c, http.StatusUnsupportedMediaType, "unsupported_media_type", "Content-Type must be application/json")
				return
			}
		}
		c.Next()
	}
}

// RequestLogger logs each request's method, path, status and duration.
func RequestLogger(logger *slog.Logger) gin.HandlerFunc {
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

// Recovery turns a panic into a uniform 500.
func Recovery(logger *slog.Logger) gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, err any) {
		logger.Error("panic recovered", "error", err, "path", c.Request.URL.Path)
		httpx.WriteError(c, http.StatusInternalServerError, "internal_error", "internal server error")
	})
}
