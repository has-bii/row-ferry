package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RequireAdmin refuses with 403 any Protected request whose Principal is not
// an Admin.
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !CurrentPrincipal(c).IsAdmin {
			WriteError(c, http.StatusForbidden, "forbidden", "admin role required")
			return
		}
		c.Next()
	}
}
