package middleware

import (
	"context"
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/apperr"
	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/response"
)

type Role string

const (
	RoleAdmin  Role = "admin"
	RoleMember Role = "member"
)

// Principal is the signed-in User making the request.
type Principal struct {
	UserID uuid.UUID
	Role   Role
}

// ErrUnauthenticated means the token matches no unexpired Session.
var ErrUnauthenticated = errors.New("unauthenticated")

// LookupFunc returns the Principal behind a Session token, or
// ErrUnauthenticated when there is none; any other error is reported as a 500.
type LookupFunc func(ctx context.Context, token string) (Principal, error)

const principalKey = "rowferry.principal"

var (
	errUnauthenticated = apperr.Unauthorized("unauthenticated", "Sign in required", "Please sign in to continue.")
	errAdminRequired   = apperr.Forbidden("admin_required", "Admins only", "Only an Admin can do this.")
)

// LoadPrincipal stores the Principal behind the Session cookie for
// PrincipalFrom. Requests without a Session pass through with none.
func LoadPrincipal(cookieName string, lookup LookupFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(cookieName)
		if err != nil || token == "" {
			c.Next()
			return
		}
		p, err := lookup(c.Request.Context(), token)
		if errors.Is(err, ErrUnauthenticated) {
			c.Next()
			return
		}
		if err != nil {
			response.Error(c, err)
			c.Abort()
			return
		}
		c.Set(principalKey, p)
		c.Next()
	}
}

// RequireAuth rejects requests LoadPrincipal did not identify.
func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, ok := c.Get(principalKey); !ok {
			response.Error(c, errUnauthenticated)
			c.Abort()
			return
		}
		c.Next()
	}
}

// RequireAdmin rejects non-Admins, including requests LoadPrincipal did not identify.
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		if PrincipalFrom(c).Role != RoleAdmin {
			response.Error(c, errAdminRequired)
			c.Abort()
			return
		}
		c.Next()
	}
}

// PrincipalFrom returns the Principal stored by LoadPrincipal, or the zero
// Principal when there is none.
func PrincipalFrom(c *gin.Context) Principal {
	p, _ := c.Get(principalKey)
	principal, _ := p.(Principal)
	return principal
}
