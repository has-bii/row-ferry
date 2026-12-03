package response_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/apperr"
	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/response"
)

func serve(write func(c *gin.Context)) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	write(c)
	c.Writer.WriteHeaderNow()
	return rec
}

func TestSuccessResponses(t *testing.T) {
	tests := []struct {
		name       string
		write      func(c *gin.Context)
		wantStatus int
		wantBody   string
	}{
		{"ok wraps data", func(c *gin.Context) { response.OK(c, map[string]string{"status": "ok"}) }, 200, `{"data":{"status":"ok"}}`},
		{"created wraps data", func(c *gin.Context) { response.Created(c, map[string]int{"id": 7}) }, 201, `{"data":{"id":7}}`},
		{"no content has empty body", func(c *gin.Context) { response.NoContent(c) }, 204, ``},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(tt.write)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			wantType := "application/json; charset=utf-8"
			if tt.wantBody == "" {
				wantType = ""
			}
			if got := rec.Header().Get("Content-Type"); got != wantType {
				t.Fatalf("Content-Type = %q, want %q", got, wantType)
			}
			if got := rec.Body.String(); got != tt.wantBody {
				t.Fatalf("body = %s, want %s", got, tt.wantBody)
			}
		})
	}
}

func TestErrorResponses(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantBody   string
	}{
		{
			"app error",
			apperr.NotFound("project_not_found", "Project not found", "Project 42 does not exist."),
			404,
			`{"error":{"status":404,"code":"project_not_found","title":"Project not found","message":"Project 42 does not exist."}}`,
		},
		{
			"wrapped app error with details",
			fmt.Errorf("load: %w", apperr.Conflict("name_taken", "Name taken", "Pick another name.").WithDetails(map[string]string{"name": "x"})),
			409,
			`{"error":{"status":409,"code":"name_taken","title":"Name taken","message":"Pick another name.","details":{"name":"x"}}}`,
		},
		{
			"validation error",
			apperr.Validation(map[string]string{"name": "is required"}),
			400,
			`{"error":{"status":400,"code":"validation_failed","title":"Invalid input","message":"Please fix the highlighted fields.","details":{"name":"is required"}}}`,
		},
		{
			"typed nil app error is treated as unknown",
			error((*apperr.Error)(nil)),
			500,
			`{"error":{"status":500,"code":"internal_error","title":"Something went wrong","message":"An unexpected error occurred. Please try again."}}`,
		},
		{
			"unknown error hides its message",
			errors.New("pq: connection refused"),
			500,
			`{"error":{"status":500,"code":"internal_error","title":"Something went wrong","message":"An unexpected error occurred. Please try again."}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(func(c *gin.Context) { response.Error(c, tt.err) })
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
				t.Fatalf("Content-Type = %q", got)
			}
			if got := rec.Body.String(); got != tt.wantBody {
				t.Fatalf("body = %s, want %s", got, tt.wantBody)
			}
		})
	}
}
