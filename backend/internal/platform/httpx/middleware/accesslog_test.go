package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/has-bii/row-ferry/backend/internal/platform/logging"
)

func serveAccessLog(t *testing.T, path string, status int) *bytes.Buffer {
	t.Helper()
	gin.SetMode(gin.TestMode)
	var buf bytes.Buffer
	r := gin.New()
	r.Use(RequestID(), AccessLog(logging.New(&buf, slog.LevelDebug), "/api/health"))
	r.Any("/*path", func(c *gin.Context) { c.Status(status) })
	req := httptest.NewRequest(http.MethodPost, path, nil)
	req.Header.Set(RequestIDHeader, "req-1")
	r.ServeHTTP(httptest.NewRecorder(), req)
	return &buf
}

func TestAccessLogWritesOneLinePerRequest(t *testing.T) {
	buf := serveAccessLog(t, "/api/projects", http.StatusCreated)

	var rec map[string]any
	if err := json.Unmarshal(buf.Bytes(), &rec); err != nil {
		t.Fatalf("decode %q: %v", buf.String(), err)
	}
	if rec["level"] != "INFO" || rec["method"] != "POST" || rec["path"] != "/api/projects" ||
		rec["status"] != float64(201) || rec["request_id"] != "req-1" {
		t.Fatalf("record = %v", rec)
	}
	if _, ok := rec["latency_ms"].(float64); !ok {
		t.Fatalf("latency_ms missing: %v", rec)
	}
}

func TestAccessLogLevelFollowsStatus(t *testing.T) {
	for status, want := range map[int]string{302: "INFO", 404: "WARN", 429: "WARN", 500: "ERROR", 503: "ERROR"} {
		var rec map[string]any
		if err := json.Unmarshal(serveAccessLog(t, "/x", status).Bytes(), &rec); err != nil {
			t.Fatal(err)
		}
		if rec["level"] != want {
			t.Errorf("status %d: level = %v, want %s", status, rec["level"], want)
		}
	}
}

func TestAccessLogSkipsGivenPaths(t *testing.T) {
	for _, path := range []string{"/api/health", "/api/health/"} {
		if buf := serveAccessLog(t, path, http.StatusOK); buf.Len() != 0 {
			t.Errorf("%s: logged skipped path: %s", path, buf)
		}
	}
	if buf := serveAccessLog(t, "/api/healthz", http.StatusOK); buf.Len() == 0 {
		t.Error("/api/healthz: not logged")
	}
}

func TestAccessLogStillLogsFailuresOnSkippedPaths(t *testing.T) {
	for _, status := range []int{http.StatusMethodNotAllowed, http.StatusTooManyRequests, http.StatusInternalServerError} {
		if buf := serveAccessLog(t, "/api/health", status); buf.Len() == 0 {
			t.Errorf("status %d: not logged", status)
		}
	}
}
