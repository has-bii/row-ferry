package health_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/has-bii/row-ferry/backend/internal/module/health"
)

type fakePinger struct{ err error }

func (f fakePinger) Ping(context.Context) error { return f.err }

func newRouter(db health.Pinger) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	health.NewHandler(db, slog.New(slog.NewTextHandler(io.Discard, nil))).RegisterRoutes(r)
	return r
}

func TestHealth(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		t.Run(method, func(t *testing.T) {
			rec := httptest.NewRecorder()
			newRouter(fakePinger{}).ServeHTTP(rec, httptest.NewRequest(method, health.Path, nil))

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", rec.Code)
			}
			if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
				t.Fatalf("Content-Type = %q", got)
			}
			if got := rec.Body.String(); got != `{"data":{"status":"ok"}}` {
				t.Fatalf("body = %s", got)
			}
		})
	}
}

func TestDatabaseHealth(t *testing.T) {
	const okBody = `{"data":{"status":"ok"}}`
	const downBody = `{"error":{"status":503,"code":"database_unavailable","title":"Database unavailable","message":"The database cannot be reached right now. Please try again shortly."}}`
	tests := []struct {
		name       string
		method     string
		pingErr    error
		wantStatus int
		wantBody   string
	}{
		{"GET reachable", http.MethodGet, nil, http.StatusOK, okBody},
		{"HEAD reachable", http.MethodHead, nil, http.StatusOK, okBody},
		{"GET unreachable", http.MethodGet, errors.New("connection refused"), http.StatusServiceUnavailable, downBody},
		{"HEAD unreachable", http.MethodHead, errors.New("connection refused"), http.StatusServiceUnavailable, downBody},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			newRouter(fakePinger{err: tt.pingErr}).ServeHTTP(rec, httptest.NewRequest(tt.method, health.DatabasePath, nil))

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
				t.Fatalf("Content-Type = %q", got)
			}
			if got := rec.Body.String(); got != tt.wantBody {
				t.Fatalf("body = %s\nwant %s", got, tt.wantBody)
			}
		})
	}
}
