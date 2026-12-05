package middleware

import (
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// AccessLog logs one line per request after it completes: Info below 400,
// Warn for 4xx, Error for 5xx. Successful requests to skipPaths, with or
// without a trailing slash, are not logged; failures on them still are.
// Lines carry request_id only when logger comes from logging.New and
// RequestID runs earlier in the chain.
func AccessLog(logger *slog.Logger, skipPaths ...string) gin.HandlerFunc {
	skip := make(map[string]bool, len(skipPaths))
	for _, p := range skipPaths {
		skip[strings.TrimSuffix(p, "/")] = true
	}
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		status := c.Writer.Status()
		if status < http.StatusBadRequest && skip[strings.TrimSuffix(c.Request.URL.Path, "/")] {
			return
		}
		logger.LogAttrs(c.Request.Context(), levelFor(status), "request",
			slog.String("method", c.Request.Method),
			slog.String("path", c.Request.URL.Path),
			slog.Int("status", status),
			slog.Float64("latency_ms", float64(time.Since(start).Microseconds())/1000),
		)
	}
}

func levelFor(status int) slog.Level {
	switch {
	case status >= http.StatusInternalServerError:
		return slog.LevelError
	case status >= http.StatusBadRequest:
		return slog.LevelWarn
	default:
		return slog.LevelInfo
	}
}
