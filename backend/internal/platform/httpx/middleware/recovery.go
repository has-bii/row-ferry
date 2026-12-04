package middleware

import (
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"runtime/debug"
	"syscall"

	"github.com/gin-gonic/gin"

	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/response"
)

// Recovery recovers a panicking handler, logs the panic value and stack at
// Error with the request context, and responds with the 500 error envelope.
// http.ErrAbortHandler is re-panicked so net/http aborts the connection. A
// broken client connection, or a response already started, is only logged.
// Lines carry request_id only when logger comes from logging.New and
// RequestID runs earlier in the chain.
func Recovery(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			v := recover()
			if v == nil {
				return
			}
			if v == http.ErrAbortHandler {
				panic(v)
			}
			ctx := c.Request.Context()
			if isBrokenConnection(v) {
				logger.LogAttrs(ctx, slog.LevelError, "panic recovered: client connection closed", slog.Any("panic", v))
				c.Abort()
				return
			}
			logger.LogAttrs(ctx, slog.LevelError, "panic recovered",
				slog.Any("panic", v),
				slog.String("stack", string(debug.Stack())),
			)
			if !c.Writer.Written() {
				response.Error(c, response.ErrInternal)
			}
			c.Abort()
		}()
		c.Next()
	}
}

func isBrokenConnection(v any) bool {
	err, ok := v.(error)
	if !ok {
		return false
	}
	var opErr *net.OpError
	if !errors.As(err, &opErr) {
		return false
	}
	var sysErr *os.SyscallError
	if !errors.As(opErr, &sysErr) {
		return false
	}
	return errors.Is(sysErr, syscall.EPIPE) || errors.Is(sysErr, syscall.ECONNRESET)
}
