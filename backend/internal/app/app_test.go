package app

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/has-bii/row-ferry/backend/internal/platform/config"
)

const frontendOrigin = "http://localhost:5173"

func newApp(t *testing.T, burst int) *App {
	t.Helper()
	cfg := config.Config{FrontendOrigin: frontendOrigin, RateLimitRPS: 1, RateLimitBurst: burst}
	return New(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), fakePinger{})
}

type fakePinger struct{ err error }

func (f fakePinger) Ping(context.Context) error { return f.err }

func preflight(t *testing.T, origin string) *httptest.ResponseRecorder {
	t.Helper()
	a := newApp(t, 1)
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

func TestRequestsBeyondRateLimitAreRejectedWithCORSHeaders(t *testing.T) {
	a := newApp(t, 2)
	get := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
		req.Header.Set("Origin", frontendOrigin)
		rec := httptest.NewRecorder()
		a.Router.ServeHTTP(rec, req)
		return rec
	}
	get()
	get()

	rec := get()

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}
	if got := rec.Header().Get("Retry-After"); got != "1" {
		t.Fatalf("Retry-After = %q, want \"1\"", got)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != frontendOrigin {
		t.Fatalf("Allow-Origin = %q, want %q", got, frontendOrigin)
	}
	want := `{"error":{"status":429,"code":"rate_limited","title":"Too many requests","message":"Please wait a moment and try again."}}`
	if got := rec.Body.String(); got != want {
		t.Fatalf("body = %s\nwant %s", got, want)
	}
}

func TestPreflightIsNotRateLimited(t *testing.T) {
	a := newApp(t, 0)
	req := httptest.NewRequest(http.MethodOptions, "/api/health", nil)
	req.Header.Set("Origin", frontendOrigin)
	req.Header.Set("Access-Control-Request-Method", http.MethodGet)
	rec := httptest.NewRecorder()
	a.Router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
}

func TestUnmatchedRequestsUseErrorEnvelope(t *testing.T) {
	const notFoundBody = `{"error":{"status":404,"code":"route_not_found","title":"Page not found","message":"The requested endpoint does not exist."}}`
	a := newApp(t, 100)
	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantAllow  string
		wantBody   string
	}{
		{
			"unknown api route",
			http.MethodGet, "/api/nope",
			http.StatusNotFound, "",
			notFoundBody,
		},
		{
			"unknown non-api route",
			http.MethodGet, "/favicon.ico",
			http.StatusNotFound, "",
			notFoundBody,
		},
		{
			"wrong method on known route",
			http.MethodPost, "/api/health",
			http.StatusMethodNotAllowed, "GET, HEAD",
			`{"error":{"status":405,"code":"method_not_allowed","title":"Method not allowed","message":"This endpoint does not support that method."}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			a.Router.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
				t.Fatalf("Content-Type = %q", got)
			}
			if got := rec.Header().Get("Allow"); got != tt.wantAllow {
				t.Fatalf("Allow = %q, want %q", got, tt.wantAllow)
			}
			if got := rec.Body.String(); got != tt.wantBody {
				t.Fatalf("body = %s\nwant %s", got, tt.wantBody)
			}
		})
	}
}

func TestHealthAnswersHead(t *testing.T) {
	a := newApp(t, 100)
	rec := httptest.NewRecorder()
	a.Router.ServeHTTP(rec, httptest.NewRequest(http.MethodHead, "/api/health", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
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
			cfg := config.Config{FrontendOrigin: frontendOrigin, RateLimitRPS: 1, RateLimitBurst: 100}
			a := New(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), fakePinger{err: tt.pingErr})
			rec := httptest.NewRecorder()
			a.Router.ServeHTTP(rec, httptest.NewRequest(tt.method, "/api/health/database", nil))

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
