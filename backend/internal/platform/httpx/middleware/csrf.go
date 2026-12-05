package middleware

import (
	"mime"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/apperr"
	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/response"
)

var (
	errForeignOrigin = apperr.Forbidden("origin_forbidden", "Request blocked", "This request did not come from RowFerry.")
	errJSONRequired  = apperr.UnsupportedMediaType("json_required", "Unsupported content type", "Send the request body as JSON.")
)

// CSRF blocks cross-site writes to cookie-authenticated routes. A write must
// not carry a foreign Origin, and any body must be JSON. Browsers cannot send
// a cross-site JSON body without a CORS preflight, which only allowedOrigin passes.
func CSRF(allowedOrigin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			c.Next()
			return
		}
		if origin := c.GetHeader("Origin"); origin != "" && origin != allowedOrigin {
			response.Error(c, errForeignOrigin)
			c.Abort()
			return
		}
		if c.Request.ContentLength != 0 {
			mt, _, err := mime.ParseMediaType(c.ContentType())
			if err != nil || mt != "application/json" {
				response.Error(c, errJSONRequired)
				c.Abort()
				return
			}
		}
		c.Next()
	}
}
