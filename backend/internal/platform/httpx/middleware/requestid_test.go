package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/has-bii/row-ferry/backend/internal/platform/logging"
)

func serveRequestID(t *testing.T, incoming string) (header, inContext string) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RequestID())
	r.GET("/", func(c *gin.Context) {
		inContext = logging.RequestID(c.Request.Context())
		c.Status(http.StatusOK)
	})
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	if incoming != "" {
		req.Header.Set(RequestIDHeader, incoming)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec.Header().Get(RequestIDHeader), inContext
}

func TestRequestIDGeneratesUUIDv7WhenAbsent(t *testing.T) {
	header, inContext := serveRequestID(t, "")

	id, err := uuid.Parse(header)
	if err != nil || id.Version() != 7 {
		t.Fatalf("X-Request-ID = %q, want a UUIDv7", header)
	}
	if inContext != header {
		t.Fatalf("context ID = %q, want %q", inContext, header)
	}
}

func TestRequestIDReusesValidIncomingID(t *testing.T) {
	header, inContext := serveRequestID(t, "abc-123-XYZ")

	if header != "abc-123-XYZ" || inContext != "abc-123-XYZ" {
		t.Fatalf("header = %q, context = %q, want abc-123-XYZ", header, inContext)
	}
}

func TestRequestIDReplacesInvalidIncomingID(t *testing.T) {
	for _, incoming := range []string{"bad id\nforged=1", strings.Repeat("a", 65)} {
		header, _ := serveRequestID(t, incoming)
		if _, err := uuid.Parse(header); err != nil {
			t.Fatalf("incoming %q: X-Request-ID = %q, want a generated UUID", incoming, header)
		}
	}
}

func TestRequestIDIsSetOnAbortedResponses(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RequestID(), RateLimiter(1, 0))
	r.GET("/", func(c *gin.Context) { c.Status(http.StatusOK) })
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusTooManyRequests || rec.Header().Get(RequestIDHeader) == "" {
		t.Fatalf("status = %d, X-Request-ID = %q", rec.Code, rec.Header().Get(RequestIDHeader))
	}
}
