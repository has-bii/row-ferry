package middleware

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"syscall"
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

func newRecoveryRouter(buf *bytes.Buffer, h gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	logger := logging.New(buf, slog.LevelDebug)
	r := gin.New()
	r.Use(Recovery(logger))
	r.GET("/boom", h)
	return r
}

func logLines(buf *bytes.Buffer) []map[string]any {
	var out []map[string]any
	for _, l := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		if l == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err == nil {
			out = append(out, m)
		}
	}
	return out
}

func TestRecoveryAfterResponseWrittenOnlyLogs(t *testing.T) {
	var buf bytes.Buffer
	r := newRecoveryRouter(&buf, func(c *gin.Context) {
		c.String(http.StatusOK, "partial")
		panic("late")
	})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/boom", nil))

	if rec.Code != http.StatusOK || rec.Body.String() != "partial" {
		t.Fatalf("status = %d body = %q", rec.Code, rec.Body)
	}
	lines := logLines(&buf)
	if len(lines) != 1 || lines[0]["msg"] != "panic recovered" {
		t.Fatalf("logs = %q", buf.String())
	}
}

func TestRecoveryRepanicsErrAbortHandler(t *testing.T) {
	var buf bytes.Buffer
	r := newRecoveryRouter(&buf, func(c *gin.Context) { panic(http.ErrAbortHandler) })
	rec := httptest.NewRecorder()
	var got any
	func() {
		defer func() { got = recover() }()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/boom", nil))
	}()

	if got != http.ErrAbortHandler {
		t.Fatalf("recovered %v, want http.ErrAbortHandler", got)
	}
	if buf.Len() != 0 || rec.Body.Len() != 0 {
		t.Fatalf("logs = %q body = %q", buf.String(), rec.Body)
	}
}

func TestRecoveryBrokenConnectionLogsWithoutStackOrResponse(t *testing.T) {
	for _, errno := range []syscall.Errno{syscall.EPIPE, syscall.ECONNRESET} {
		t.Run(errno.Error(), func(t *testing.T) {
			var buf bytes.Buffer
			opErr := &net.OpError{Op: "write", Net: "tcp", Err: os.NewSyscallError("write", errno)}
			if !errors.Is(opErr, errno) {
				t.Fatal("bad fixture")
			}
			r := newRecoveryRouter(&buf, func(c *gin.Context) { panic(opErr) })
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/boom", nil))

			if rec.Body.Len() != 0 || rec.Header().Get("Content-Type") != "" {
				t.Fatalf("body = %q headers = %v", rec.Body, rec.Header())
			}
			lines := logLines(&buf)
			if len(lines) != 1 {
				t.Fatalf("logs = %q", buf.String())
			}
			if _, ok := lines[0]["stack"]; ok {
				t.Fatalf("unexpected stack: %v", lines[0])
			}
		})
	}
}
