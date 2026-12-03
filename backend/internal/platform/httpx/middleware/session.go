// Package middleware holds RowFerry's cross-cutting Gin middleware.
package middleware

import (
	"errors"
	"log/slog"
	"net/http"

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
