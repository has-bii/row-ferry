package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RoleAdmin is the Principal.Role value of an Admin.
const RoleAdmin = "admin"

// RequireAdmin refuses with 403 any Protected request whose Principal is not
// an Admin.
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		if CurrentPrincipal(c).Role != RoleAdmin {
			WriteError(c, http.StatusForbidden, "forbidden", "admin role required")
			return
		}
		c.Next()
	}
}
