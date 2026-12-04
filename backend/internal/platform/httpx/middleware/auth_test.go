package middleware_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/middleware"
)

type authFunc func(*http.Request) (middleware.Principal, error)

func (f authFunc) Authenticate(r *http.Request) (middleware.Principal, error) { return f(r) }

func as(p middleware.Principal) authFunc {
	return func(*http.Request) (middleware.Principal, error) { return p, nil }
}

func serveAuth(t *testing.T, a middleware.Authenticator, extra ...gin.HandlerFunc) (*httptest.ResponseRecorder, middleware.Principal) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	var seen middleware.Principal
	handlers := append([]gin.HandlerFunc{middleware.RequireAuth(a)}, extra...)
	handlers = append(handlers, func(c *gin.Context) {
		seen = middleware.PrincipalFrom(c)
		c.Status(http.StatusOK)
	})
	r.GET("/", handlers...)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	return rec, seen
}

func assertResponse(t *testing.T, rec *httptest.ResponseRecorder, status int, body string) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d", rec.Code, status)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}
	if got := rec.Body.String(); got != body {
		t.Fatalf("body = %s, want %s", got, body)
	}
}

func TestRequireAuthStoresPrincipal(t *testing.T) {
	want := middleware.Principal{UserID: uuid.Must(uuid.NewV7()), Role: middleware.RoleMember}

	rec, got := serveAuth(t, as(want))

	if rec.Code != http.StatusOK || got != want {
		t.Fatalf("status = %d, principal = %+v, want 200 and %+v", rec.Code, got, want)
	}
}

func TestRequireAuthRejectsUnauthenticated(t *testing.T) {
	a := authFunc(func(*http.Request) (middleware.Principal, error) {
		return middleware.Principal{}, middleware.ErrUnauthenticated
	})

	rec, _ := serveAuth(t, a)

	assertResponse(t, rec, 401, `{"error":{"status":401,"code":"unauthenticated","title":"Sign in required","message":"Please sign in to continue."}}`)
}

func TestRequireAuthReportsOtherFailuresAsInternal(t *testing.T) {
	a := authFunc(func(*http.Request) (middleware.Principal, error) {
		return middleware.Principal{}, errors.New("db down")
	})

	rec, _ := serveAuth(t, a)

	assertResponse(t, rec, 500, `{"error":{"status":500,"code":"internal_error","title":"Something went wrong","message":"An unexpected error occurred. Please try again."}}`)
}

func TestRequireAdminRejectsMember(t *testing.T) {
	a := as(middleware.Principal{UserID: uuid.Must(uuid.NewV7()), Role: middleware.RoleMember})

	rec, _ := serveAuth(t, a, middleware.RequireAdmin())

	assertResponse(t, rec, 403, `{"error":{"status":403,"code":"admin_required","title":"Admins only","message":"Only an Admin can do this."}}`)
}

func TestRequireAdminAllowsAdmin(t *testing.T) {
	a := as(middleware.Principal{UserID: uuid.Must(uuid.NewV7()), Role: middleware.RoleAdmin})

	rec, _ := serveAuth(t, a, middleware.RequireAdmin())

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}
