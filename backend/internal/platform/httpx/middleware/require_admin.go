package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/has-bii/row-ferry/backend/internal/platform/httpx"
)

// RequireAdmin refuses with 403 any Protected request whose Principal is not
// an Admin.
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !httpx.CurrentPrincipal(c).IsAdmin {
			httpx.WriteError(c, http.StatusForbidden, "forbidden", "admin role required")
			return
		}
		c.Next()
	}
}
