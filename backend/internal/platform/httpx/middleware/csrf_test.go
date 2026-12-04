package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/middleware"
)

const frontend = "https://app.example.com"

func serveCSRF(t *testing.T, method, origin, contentType, body string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.CSRF(frontend))
	r.Handle(method, "/", func(c *gin.Context) { c.Status(http.StatusOK) })
	req := httptest.NewRequest(method, "/", strings.NewReader(body))
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestCSRFAllowsFrontendJSONWrites(t *testing.T) {
	for _, m := range []string{http.MethodPost, http.MethodPatch, http.MethodPut, http.MethodDelete} {
		if rec := serveCSRF(t, m, frontend, "application/json; charset=utf-8", `{}`); rec.Code != http.StatusOK {
			t.Errorf("%s: status = %d, want 200", m, rec.Code)
		}
	}
}

func TestCSRFAllowsBodylessWritesWithoutContentType(t *testing.T) {
	if rec := serveCSRF(t, http.MethodPost, frontend, "", ""); rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
}

func TestCSRFAllowsWritesWithoutOrigin(t *testing.T) {
	if rec := serveCSRF(t, http.MethodPost, "", "application/json", `{}`); rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
}

func TestCSRFIgnoresReads(t *testing.T) {
	if rec := serveCSRF(t, http.MethodGet, "https://evil.example.com", "text/plain", ""); rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
}

func TestCSRFRejectsForeignOrigin(t *testing.T) {
	rec := serveCSRF(t, http.MethodPost, "https://evil.example.com", "application/json", `{}`)

	assertResponse(t, rec, 403, `{"error":{"status":403,"code":"origin_forbidden","title":"Request blocked","message":"This request did not come from RowFerry."}}`)
}

func TestCSRFRejectsNonJSONBodies(t *testing.T) {
	for _, ct := range []string{"text/plain", "application/x-www-form-urlencoded", "multipart/form-data; boundary=x", ""} {
		rec := serveCSRF(t, http.MethodPost, frontend, ct, `a=b`)

		assertResponse(t, rec, 415, `{"error":{"status":415,"code":"json_required","title":"Unsupported content type","message":"Send the request body as JSON."}}`)
	}
}
