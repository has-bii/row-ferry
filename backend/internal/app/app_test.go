package app

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/has-bii/row-ferry/backend/internal/platform/config"
)

func newTestApp(t *testing.T) *App {
	t.Helper()
	cfg := config.Config{ListenAddr: "127.0.0.1:0", Timezone: time.UTC}
	return New(cfg, slog.New(slog.NewJSONHandler(io.Discard, nil)))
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

func TestHealth(t *testing.T) {
	rec := do(newTestApp(t), "/api/health")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if rec.Body.String() != `{"status":"ok"}` {
		t.Errorf("body = %s", rec.Body)
	}
}

func TestUnknownRouteIsUniform404(t *testing.T) {
	assertError(t, do(newTestApp(t), "/api/v1/nope"), http.StatusNotFound, "not_found")
}

func TestPanicIsUniform500(t *testing.T) {
	a := newTestApp(t)
	a.Router.GET("/boom", func(*gin.Context) { panic("kaboom") })
	assertError(t, do(a, "/boom"), http.StatusInternalServerError, "internal_error")
}
