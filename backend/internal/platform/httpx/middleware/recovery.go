package middleware

import (
	"fmt"
	"log/slog"
	"runtime/debug"

	"github.com/gin-gonic/gin"

	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/apperr"
	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/response"
)

var errPanic = apperr.Internal("internal_error", "Something went wrong", "An unexpected error occurred. Please try again.")

// Recovery recovers a panicking handler, logs the panic value and stack at
// Error with the request context, and responds with the 500 error envelope.
func Recovery(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			v := recover()
			if v == nil {
				return
			}
			logger.LogAttrs(c.Request.Context(), slog.LevelError, "panic recovered",
				slog.String("panic", fmt.Sprint(v)),
				slog.String("stack", string(debug.Stack())),
				slog.String("method", c.Request.Method),
				slog.String("path", c.Request.URL.Path),
			)
			response.Error(c, errPanic)
			c.Abort()
		}()
		c.Next()
	}
}
