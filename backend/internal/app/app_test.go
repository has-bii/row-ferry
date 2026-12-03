package app

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/has-bii/row-ferry/backend/internal/platform/config"
)

const frontendOrigin = "http://localhost:5173"

func preflight(t *testing.T, origin string) *httptest.ResponseRecorder {
	t.Helper()
	a := New(config.Config{FrontendOrigin: frontendOrigin}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodOptions, "/api/health", nil)
	req.Header.Set("Origin", origin)
	req.Header.Set("Access-Control-Request-Method", http.MethodGet)
	rec := httptest.NewRecorder()
	a.Router.ServeHTTP(rec, req)
	return rec
}

func TestPreflightFromFrontendOriginIsAllowedWithCredentials(t *testing.T) {
	rec := preflight(t, frontendOrigin)

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != frontendOrigin {
		t.Fatalf("Allow-Origin = %q, want %q", got, frontendOrigin)
	}
	if got := rec.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
		t.Fatalf("Allow-Credentials = %q, want \"true\"", got)
	}
}

func TestPreflightFromOtherOriginIsNotAllowed(t *testing.T) {
	rec := preflight(t, "http://evil.example")

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("Allow-Origin = %q, want empty", got)
	}
	if got := rec.Header().Get("Access-Control-Allow-Credentials"); got != "" {
		t.Fatalf("Allow-Credentials = %q, want empty", got)
	}
}
