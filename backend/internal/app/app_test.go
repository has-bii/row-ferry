package app

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
)

func do(h http.Handler, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func assertError(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d", rec.Code, status)
	}
	var body struct {
		Error struct{ Code, Message string }
	}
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

func dbFreeRouter() *gin.Engine {
	return newRouter(slog.New(slog.NewJSONHandler(io.Discard, nil)), nil, nil)
}

func TestUnknownRouteIsUniform404(t *testing.T) {
	assertError(t, do(dbFreeRouter(), "/api/nope"), http.StatusNotFound, "not_found")
}

func TestPanicIsUniform500(t *testing.T) {
	r := dbFreeRouter()
	r.GET("/boom", func(*gin.Context) { panic("kaboom") })
	assertError(t, do(r, "/boom"), http.StatusInternalServerError, "internal_error")
}
