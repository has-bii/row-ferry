package middleware

import (
	"math"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"

	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/apperr"
	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/response"
)

var errRateLimited = apperr.TooManyRequests("rate_limited", "Too many requests", "Please wait a moment and try again.")

// RateLimiter shares one token bucket across all requests, refilling rps
// tokens per second up to burst.
func RateLimiter(rps float64, burst int) gin.HandlerFunc {
	limiter := rate.NewLimiter(rate.Limit(rps), burst)
	return func(c *gin.Context) {
		r := limiter.Reserve()
		if r.OK() && r.Delay() == 0 {
			c.Next()
			return
		}
		retryAfter := time.Second
		if r.OK() {
			retryAfter = max(r.Delay(), time.Second)
			r.Cancel()
		}
		c.Header("Retry-After", strconv.Itoa(int(math.Ceil(retryAfter.Seconds()))))
		response.Error(c, errRateLimited)
		c.Abort()
	}
}
