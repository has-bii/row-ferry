package middleware

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/apperr"
	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/response"
)

// Role mirrors the User Role values without importing the user module.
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

// ErrUnauthenticated means the request carries no valid Session.
var ErrUnauthenticated = errors.New("unauthenticated")

// Authenticator identifies the User behind a request. It returns
// ErrUnauthenticated when there is none; any other error is reported as a 500.
type Authenticator interface {
	Authenticate(r *http.Request) (Principal, error)
}

type staticAuthenticator Principal

func (s staticAuthenticator) Authenticate(*http.Request) (Principal, error) {
	return Principal(s), nil
}

// StaticAuthenticator treats every request as made by p.
func StaticAuthenticator(p Principal) Authenticator {
	return staticAuthenticator(p)
}

const principalKey = "rowferry.principal"

var (
	errUnauthenticated = apperr.Unauthorized("unauthenticated", "Sign in required", "Please sign in to continue.")
	errAdminRequired   = apperr.Forbidden("admin_required", "Admins only", "Only an Admin can do this.")
)

// RequireAuth rejects requests without a signed-in User and stores the
// Principal for PrincipalFrom.
func RequireAuth(a Authenticator) gin.HandlerFunc {
	return func(c *gin.Context) {
		p, err := a.Authenticate(c.Request)
		if errors.Is(err, ErrUnauthenticated) {
			err = errUnauthenticated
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

// RequireAdmin rejects non-Admins. It must run after RequireAuth.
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

// PrincipalFrom returns the Principal stored by RequireAuth, or the zero
// Principal when RequireAuth did not run.
func PrincipalFrom(c *gin.Context) Principal {
	p, _ := c.Get(principalKey)
	principal, _ := p.(Principal)
	return principal
}
