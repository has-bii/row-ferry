package middleware_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/middleware"
)

const cookieName = "test_session"

func as(p middleware.Principal) middleware.LookupFunc {
	return func(_ context.Context, token string) (middleware.Principal, error) {
		if token != "tok" {
			return middleware.Principal{}, middleware.ErrUnauthenticated
		}
		return p, nil
	}
}

func serve(t *testing.T, lookup middleware.LookupFunc, cookie string, guards ...gin.HandlerFunc) (*httptest.ResponseRecorder, middleware.Principal) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	var seen middleware.Principal
	handlers := append([]gin.HandlerFunc{middleware.LoadPrincipal(cookieName, lookup)}, guards...)
	handlers = append(handlers, func(c *gin.Context) {
		seen = middleware.PrincipalFrom(c)
		c.Status(http.StatusOK)
	})
	r.GET("/", handlers...)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: cookieName, Value: cookie})
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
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

var member = middleware.Principal{UserID: uuid.Must(uuid.NewV7()), Role: middleware.RoleMember}

func TestLoadPrincipalStoresPrincipalForSessionCookie(t *testing.T) {
	rec, got := serve(t, as(member), "tok")

	if rec.Code != http.StatusOK || got != member {
		t.Fatalf("status = %d, principal = %+v, want 200 and %+v", rec.Code, got, member)
	}
}

func TestLoadPrincipalPassesThroughWithoutSession(t *testing.T) {
	for name, cookie := range map[string]string{"no cookie": "", "unknown token": "other"} {
		t.Run(name, func(t *testing.T) {
			rec, got := serve(t, as(member), cookie)

			if rec.Code != http.StatusOK || got != (middleware.Principal{}) {
				t.Fatalf("status = %d, principal = %+v, want 200 and none", rec.Code, got)
			}
		})
	}
}

func TestLoadPrincipalReportsLookupFailureAsInternal(t *testing.T) {
	failing := func(context.Context, string) (middleware.Principal, error) {
		return middleware.Principal{}, errors.New("db down")
	}

	rec, _ := serve(t, failing, "tok")

	assertResponse(t, rec, 500, `{"error":{"status":500,"code":"internal_error","title":"Something went wrong","message":"An unexpected error occurred. Please try again."}}`)
}

func TestRequireAuthAllowsSignedInUser(t *testing.T) {
	rec, got := serve(t, as(member), "tok", middleware.RequireAuth())

	if rec.Code != http.StatusOK || got != member {
		t.Fatalf("status = %d, principal = %+v, want 200 and %+v", rec.Code, got, member)
	}
}

func TestRequireAuthRejectsUnauthenticated(t *testing.T) {
	rec, _ := serve(t, as(member), "", middleware.RequireAuth())

	assertResponse(t, rec, 401, `{"error":{"status":401,"code":"unauthenticated","title":"Sign in required","message":"Please sign in to continue."}}`)
}

func TestRequireAdminRejectsMember(t *testing.T) {
	rec, _ := serve(t, as(member), "tok", middleware.RequireAuth(), middleware.RequireAdmin())

	assertResponse(t, rec, 403, `{"error":{"status":403,"code":"admin_required","title":"Admins only","message":"Only an Admin can do this."}}`)
}

func TestRequireAdminAllowsAdmin(t *testing.T) {
	admin := middleware.Principal{UserID: uuid.Must(uuid.NewV7()), Role: middleware.RoleAdmin}

	rec, _ := serve(t, as(admin), "tok", middleware.RequireAuth(), middleware.RequireAdmin())

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}
