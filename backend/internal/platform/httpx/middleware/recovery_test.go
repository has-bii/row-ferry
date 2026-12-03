package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/has-bii/row-ferry/backend/internal/platform/logging"
)

func TestRecoveryLogsPanicAndRespondsWithErrorEnvelope(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var buf bytes.Buffer
	logger := logging.New(&buf, slog.LevelDebug)
	r := gin.New()
	r.Use(RequestID(), AccessLog(logger), Recovery(logger))
	r.GET("/boom", func(c *gin.Context) { panic("kaboom") })

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/boom", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q", ct)
	}
	wantBody := `{"error":{"status":500,"code":"internal_error","title":"Something went wrong","message":"An unexpected error occurred. Please try again."}}`
	if rec.Body.String() != wantBody {
		t.Fatalf("body = %s", rec.Body)
	}

	id := rec.Header().Get(RequestIDHeader)
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("want panic + access lines, got %q", buf.String())
	}
	var panicRec, accessRec map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &panicRec); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(lines[1]), &accessRec); err != nil {
		t.Fatal(err)
	}
	if panicRec["level"] != "ERROR" || panicRec["msg"] != "panic recovered" ||
		panicRec["panic"] != "kaboom" || panicRec["request_id"] != id {
		t.Fatalf("panic record = %v", panicRec)
	}
	if stack, _ := panicRec["stack"].(string); !strings.Contains(stack, "goroutine") {
		t.Fatalf("stack missing: %v", panicRec)
	}
	if accessRec["status"] != float64(500) || accessRec["request_id"] != id {
		t.Fatalf("access record = %v", accessRec)
	}
}
