package user_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/has-bii/row-ferry/backend/internal/module/user"
	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/middleware"
)

var (
	bobID      = uuid.MustParse("01900000-0000-7000-8000-000000000001")
	bobCreated = time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	bob        = user.User{ID: bobID, Email: "bob@x.com", Name: "Bob", Role: user.RoleMember, PasswordHash: "secret-hash", CreatedAt: bobCreated}
	bobJSON    = `{"id":"01900000-0000-7000-8000-000000000001","email":"bob@x.com","name":"Bob","role":"member","createdAt":"2026-12-04T10:00:00Z"}`
)

type fakeService struct {
	got       *user.CreateInput
	createErr error
	users     []user.User
	listErr   error
}

func (f *fakeService) Create(_ context.Context, in user.CreateInput) (user.User, error) {
	f.got = &in
	if f.createErr != nil {
		return user.User{}, f.createErr
	}
	return bob, nil
}

func (f *fakeService) List(context.Context) ([]user.User, error) {
	return f.users, f.listErr
}

func serveAs(t *testing.T, role middleware.Role, svc user.Service, method, body string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	auth := middleware.StaticAuthenticator(middleware.Principal{UserID: uuid.Must(uuid.NewV7()), Role: role})
	user.NewHandler(svc).RegisterRoutes(r.Group("/api"), auth)
	req := httptest.NewRequest(method, "/api/users", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func serve(t *testing.T, svc user.Service, method, body string) *httptest.ResponseRecorder {
	t.Helper()
	return serveAs(t, middleware.RoleAdmin, svc, method, body)
}

func assertResponse(t *testing.T, rec *httptest.ResponseRecorder, status int, body string) {
	t.Helper()
	if rec.Code != status {
		t.Errorf("status = %d, want %d", rec.Code, status)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
	if got := rec.Body.String(); got != body {
		t.Errorf("body = %s\nwant   %s", got, body)
	}
}

const validBody = `{"email":"Bob@x.com","name":"Bob","role":"member","password":"correct horse"}`

func TestCreateUserReturnsCreatedUser(t *testing.T) {
	svc := &fakeService{}

	rec := serve(t, svc, http.MethodPost, validBody)

	assertResponse(t, rec, 201, `{"data":`+bobJSON+`}`)
	want := user.CreateInput{Email: "Bob@x.com", Name: "Bob", Role: user.RoleMember, Password: "correct horse"}
	if svc.got == nil || *svc.got != want {
		t.Errorf("service got %+v, want %+v", svc.got, want)
	}
}

func TestCreateUserRejectsInvalidShape(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		details string
	}{
		{"all missing", `{}`, `{"email":"Email is required.","name":"Name is required.","password":"Password is required.","role":"Role must be admin or member."}`},
		{"bad email", `{"email":"bob","name":"Bob","role":"member","password":"x"}`, `{"email":"Enter a valid email address."}`},
		{"display-name email", `{"email":"Bob <bob@x.com>","name":"Bob","role":"member","password":"x"}`, `{"email":"Enter a valid email address."}`},
		{"blank name", `{"email":"bob@x.com","name":"   ","role":"member","password":"x"}`, `{"name":"Name is required."}`},
		{"unknown role", `{"email":"bob@x.com","name":"Bob","role":"owner","password":"x"}`, `{"role":"Role must be admin or member."}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakeService{}

			rec := serve(t, svc, http.MethodPost, tt.body)

			assertResponse(t, rec, 400, `{"error":{"status":400,"code":"validation_failed","title":"Invalid input","message":"Please fix the highlighted fields.","details":`+tt.details+`}}`)
			if svc.got != nil {
				t.Errorf("service was called with %+v", svc.got)
			}
		})
	}
}

func TestCreateUserRejectsMalformedJSON(t *testing.T) {
	rec := serve(t, &fakeService{}, http.MethodPost, `{"email":`)

	assertResponse(t, rec, 400, `{"error":{"status":400,"code":"invalid_json","title":"Invalid request","message":"The request body must be valid JSON."}}`)
}

func TestCreateUserMapsServiceErrors(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		status int
		body   string
	}{
		{"email taken", user.ErrEmailTaken, 409, `{"error":{"status":409,"code":"email_taken","title":"Email already in use","message":"Another user already has this email address."}}`},
		{"password policy", &user.ValidationError{Fields: map[string]string{"password": "Password must be 8 to 64 characters."}}, 400, `{"error":{"status":400,"code":"validation_failed","title":"Invalid input","message":"Please fix the highlighted fields.","details":{"password":"Password must be 8 to 64 characters."}}}`},
		{"unexpected", errors.New("boom"), 500, `{"error":{"status":500,"code":"internal_error","title":"Something went wrong","message":"An unexpected error occurred. Please try again."}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, &fakeService{createErr: tt.err}, http.MethodPost, validBody)

			assertResponse(t, rec, tt.status, tt.body)
		})
	}
}

func TestListUsersReturnsUsers(t *testing.T) {
	rec := serve(t, &fakeService{users: []user.User{bob}}, http.MethodGet, "")

	assertResponse(t, rec, 200, `{"data":[`+bobJSON+`]}`)
}

func TestListUsersWithNoUsersReturnsEmptyArray(t *testing.T) {
	rec := serve(t, &fakeService{}, http.MethodGet, "")

	assertResponse(t, rec, 200, `{"data":[]}`)
}

func TestUserRoutesAreAdminOnly(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		t.Run(method, func(t *testing.T) {
			svc := &fakeService{}

			rec := serveAs(t, middleware.RoleMember, svc, method, validBody)

			assertResponse(t, rec, 403, `{"error":{"status":403,"code":"admin_required","title":"Admins only","message":"Only an Admin can do this."}}`)
			if svc.got != nil {
				t.Errorf("service was called")
			}
		})
	}
}
