package httpx

import (
	"context"
	"errors"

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
	IsAdmin      bool
	SessionToken string
}

// Authenticator resolves a session token to its Principal, returning
// ErrUnauthenticated when there is no live session.
type Authenticator interface {
	AuthenticateSession(ctx context.Context, token string) (Principal, error)
}

const principalKey = "httpx.principal"

// SetPrincipal records the Principal the request acts as.
func SetPrincipal(c *gin.Context, p Principal) {
	c.Set(principalKey, p)
}

// CurrentPrincipal returns the Principal set by the session middleware.
// It panics outside Protected routes.
func CurrentPrincipal(c *gin.Context) Principal {
	return c.MustGet(principalKey).(Principal)
}
