package app

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/has-bii/row-ferry/backend/internal/httpapi"
	"github.com/has-bii/row-ferry/backend/internal/testutil"
)

// pg is shared by all tests in this package; nil when Docker is unavailable.
var pg *testutil.Postgres

func TestMain(m *testing.M) {
	var err error
	pg, err = testutil.StartPostgres(context.Background())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	code := m.Run()
	pg.Terminate()
	os.Exit(code)
}

func newTestApp(t *testing.T, opts ...Option) *App {
	t.Helper()
	t.Setenv("DATABASE_URL", testutil.FreshDatabase(t, pg))
	t.Setenv("ENCRYPTION_KEY", base64.StdEncoding.EncodeToString(make([]byte, 32)))
	t.Setenv("LISTEN_ADDR", "127.0.0.1:0")
	a, err := FromEnv(context.Background(), os.Getenv, io.Discard, opts...)
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}
	t.Cleanup(a.Close)
	return a
}

func do(h http.Handler, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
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

func TestFromEnvRejectsInvalidConfig(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("ENCRYPTION_KEY", "")
	if _, err := FromEnv(context.Background(), os.Getenv, io.Discard); err == nil {
		t.Fatal("FromEnv succeeded with empty config")
	}
}

func TestHealthOKWithReachableDatabase(t *testing.T) {
	rec := do(newTestApp(t).Router, "/api/health")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if rec.Body.String() != `{"status":"ok"}` {
		t.Errorf("body = %s", rec.Body)
	}
}

func TestHealth503WhenDatabaseUnavailable(t *testing.T) {
	a := newTestApp(t)
	a.DB.Close() // a closed pool fails every ping, deterministically
	assertError(t, do(a.Router, "/api/health"), http.StatusServiceUnavailable, "database_unavailable")
}

func TestMigrationsApplyOnFreshDatabase(t *testing.T) {
	a := newTestApp(t)
	var version int64
	err := a.DB.QueryRow(context.Background(),
		"SELECT max(version_id) FROM goose_db_version WHERE is_applied").Scan(&version)
	if err != nil {
		t.Fatalf("read goose_db_version: %v", err)
	}
	if version != 1 {
		t.Errorf("goose version = %d, want 1", version)
	}
}

func dbFreeRouter() *gin.Engine {
	return httpapi.NewRouter(slog.New(slog.NewJSONHandler(io.Discard, nil)), nil, nil)
}

func TestUnknownRouteIsUniform404(t *testing.T) {
	assertError(t, do(dbFreeRouter(), "/api/v1/nope"), http.StatusNotFound, "not_found")
}

func TestPanicIsUniform500(t *testing.T) {
	r := dbFreeRouter()
	r.GET("/boom", func(*gin.Context) { panic("kaboom") })
	assertError(t, do(r, "/boom"), http.StatusInternalServerError, "internal_error")
}

func TestAppUsesInjectedClock(t *testing.T) {
	fixed := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)
	a := newTestApp(t, WithClock(func() time.Time { return fixed }))
	if got := a.Clock(); !got.Equal(fixed) {
		t.Errorf("Clock() = %v, want %v", got, fixed)
	}
}

func TestAppDefaultsToRealClock(t *testing.T) {
	before := time.Now()
	got := newTestApp(t).Clock()
	if got.Before(before) || got.After(time.Now()) {
		t.Errorf("Clock() = %v, not within real time", got)
	}
}
