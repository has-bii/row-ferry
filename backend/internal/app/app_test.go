package app

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/has-bii/row-ferry/backend/internal/platform/config"
	"github.com/has-bii/row-ferry/backend/internal/testutil"
)

func newTestApp(t *testing.T, dbURL string) *App {
	t.Helper()
	cfg := config.Config{ListenAddr: "127.0.0.1:0", Timezone: time.UTC, DatabaseURL: dbURL}
	a, err := New(context.Background(), cfg, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(a.Close)
	return a
}

func do(a *App, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	a.Router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

type errBody struct {
	Error struct{ Code, Message string }
}

func assertError(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d", rec.Code, status)
	}
	var body errBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body %q: %v", rec.Body, err)
	}
	if body.Error.Code != code || body.Error.Message == "" {
		t.Errorf("error = %+v, want code %q with message", body.Error, code)
	}
}

func TestHealthOKWithReachableDatabase(t *testing.T) {
	pg := testutil.StartPostgres(t)
	rec := do(newTestApp(t, pg.URL), "/api/health")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if rec.Body.String() != `{"status":"ok"}` {
		t.Errorf("body = %s", rec.Body)
	}
}

func TestHealth503WhenDatabaseUnavailable(t *testing.T) {
	pg := testutil.StartPostgres(t)
	a := newTestApp(t, pg.URL)
	if err := pg.Container.Stop(context.Background(), nil); err != nil {
		t.Fatalf("stop postgres: %v", err)
	}
	assertError(t, do(a, "/api/health"), http.StatusServiceUnavailable, "database_unavailable")
}

// StartPostgres applies migrations to a fresh database; New applies them
// again at startup, which must be a clean no-op.
func TestMigrationsApplyOnFreshDatabase(t *testing.T) {
	pg := testutil.StartPostgres(t)
	newTestApp(t, pg.URL)
}

func TestUnknownRouteIsUniform404(t *testing.T) {
	pg := testutil.StartPostgres(t)
	assertError(t, do(newTestApp(t, pg.URL), "/api/v1/nope"), http.StatusNotFound, "not_found")
}

func TestPanicIsUniform500(t *testing.T) {
	pg := testutil.StartPostgres(t)
	a := newTestApp(t, pg.URL)
	a.Router.GET("/boom", func(*gin.Context) { panic("kaboom") })
	assertError(t, do(a, "/boom"), http.StatusInternalServerError, "internal_error")
}
