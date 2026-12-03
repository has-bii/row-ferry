package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"mime"
	"net/http"

	"github.com/gin-gonic/gin"
)

// SessionCookieName is the cookie carrying the opaque session token.
const SessionCookieName = "rowferry_session"

// ErrUnauthenticated is what an Authenticator returns for a token that does
// not identify a live session.
var ErrUnauthenticated = errors.New("unauthenticated")

// Principal is the signed-in User a Protected request acts as.
type Principal struct {
	UserID       int64
	Role         string
	SessionToken string
}

// Authenticator resolves a session token to its Principal, returning
// ErrUnauthenticated when there is no live session.
type Authenticator interface {
	AuthenticateSession(ctx context.Context, token string) (Principal, error)
}

const principalKey = "httpapi.principal"

// CurrentPrincipal returns the Principal set by the session middleware.
// It panics outside Protected routes.
func CurrentPrincipal(c *gin.Context) Principal {
	return c.MustGet(principalKey).(Principal)
}

func requireSession(logger *slog.Logger, sessions Authenticator) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, _ := c.Cookie(SessionCookieName)
		p, err := sessions.AuthenticateSession(c.Request.Context(), token)
		if errors.Is(err, ErrUnauthenticated) {
			WriteError(c, http.StatusUnauthorized, "unauthenticated", "sign in required")
			return
		}
		if err != nil {
			logger.Error("authenticate session", "error", err)
			WriteError(c, http.StatusInternalServerError, "internal_error", "internal server error")
			return
		}
		c.Set(principalKey, p)
		c.Next()
	}
}

func requireJSON() gin.HandlerFunc {
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
			mt, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
			if err != nil || mt != "application/json" {
				WriteError(c, http.StatusUnsupportedMediaType, "unsupported_media_type", "Content-Type must be application/json")
				return
			}
		}
		c.Next()
	}
}
