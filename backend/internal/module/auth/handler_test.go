package auth_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/has-bii/row-ferry/backend/internal/module/auth"
	"github.com/has-bii/row-ferry/backend/internal/module/session"
	"github.com/has-bii/row-ferry/backend/internal/module/user"
	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/middleware"
)

var (
	bobID   = uuid.MustParse("01900000-0000-7000-8000-000000000001")
	bob     = user.User{ID: bobID, Email: "bob@x.com", Name: "Bob", Role: user.RoleMember, PasswordHash: "secret-hash", CreatedAt: now}
	bobJSON = `{"id":"01900000-0000-7000-8000-000000000001","email":"bob@x.com","name":"Bob","role":"member","createdAt":"2026-12-04T10:00:00Z"}`
)

type fakeService struct {
	signInEmail, signInPassword string
	signInErr                   error
	signedOut                   []string
	holders                     map[string]session.Holder
	meID                        uuid.UUID
	changedID                   uuid.UUID
	changedPassword             string
	changeErr                   error
}

func (f *fakeService) ChangePassword(_ context.Context, id uuid.UUID, password string) error {
	f.changedID, f.changedPassword = id, password
	return f.changeErr
}

func (f *fakeService) SignIn(_ context.Context, email, password string) (auth.SignedIn, error) {
	f.signInEmail, f.signInPassword = email, password
	if f.signInErr != nil {
		return auth.SignedIn{}, f.signInErr
	}
	return auth.SignedIn{User: bob, Token: "tok", ExpiresAt: time.Now().Add(24 * time.Hour)}, nil
}

func (f *fakeService) SignOut(_ context.Context, token string) error {
	f.signedOut = append(f.signedOut, token)
	return nil
}

func (f *fakeService) Authenticate(_ context.Context, token string) (session.Holder, error) {
	h, ok := f.holders[token]
	if !ok {
		return session.Holder{}, auth.ErrUnauthenticated
	}
	return h, nil
}

func (f *fakeService) Me(_ context.Context, id uuid.UUID) (user.User, error) {
	f.meID = id
	return bob, nil
}

func serve(t *testing.T, svc *fakeService, method, path, body, cookie string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := auth.NewHandler(svc, true)
	h.RegisterRoutes(r.Group("/api"), auth.NewAuthenticator(svc))
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: cookie})
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func assertJSON(t *testing.T, rec *httptest.ResponseRecorder, status int, body string) {
	t.Helper()
	if rec.Code != status {
		t.Errorf("status = %d, want %d", rec.Code, status)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q", ct)
	}
	if got := rec.Body.String(); got != body {
		t.Errorf("body = %s\nwant   %s", got, body)
	}
}

func TestLoginSetsSessionCookieAndReturnsUser(t *testing.T) {
	svc := &fakeService{}

	rec := serve(t, svc, http.MethodPost, "/api/auth/login", `{"email":"bob@x.com","password":"correct-horse"}`, "")

	assertJSON(t, rec, http.StatusOK, `{"data":`+bobJSON+`}`)
	if svc.signInEmail != "bob@x.com" || svc.signInPassword != "correct-horse" {
		t.Errorf("signed in with %q/%q", svc.signInEmail, svc.signInPassword)
	}
	cookie := rec.Header().Get("Set-Cookie")
	for _, part := range []string{"rowferry_session=tok", "Path=/", "Max-Age=86400", "HttpOnly", "Secure", "SameSite=Lax"} {
		if !strings.Contains(cookie, part) {
			t.Errorf("Set-Cookie = %q, missing %q", cookie, part)
		}
	}
}

func TestLoginWithBadCredentialsIs401(t *testing.T) {
	rec := serve(t, &fakeService{signInErr: auth.ErrInvalidCredentials}, http.MethodPost, "/api/auth/login", `{"email":"bob@x.com","password":"nope"}`, "")

	assertJSON(t, rec, http.StatusUnauthorized, `{"error":{"status":401,"code":"invalid_credentials","title":"Sign-in failed","message":"The email or password is incorrect."}}`)
	if c := rec.Header().Get("Set-Cookie"); c != "" {
		t.Errorf("Set-Cookie = %q, want none", c)
	}
}

func TestLoginRequiresEmailAndPassword(t *testing.T) {
	rec := serve(t, &fakeService{}, http.MethodPost, "/api/auth/login", `{"email":" "}`, "")

	assertJSON(t, rec, http.StatusBadRequest, `{"error":{"status":400,"code":"validation_failed","title":"Invalid input","message":"Please fix the highlighted fields.","details":{"email":"Email is required.","password":"Password is required."}}}`)
}

func TestMeReturnsSignedInUser(t *testing.T) {
	svc := &fakeService{holders: map[string]session.Holder{"tok": {UserID: bobID, Role: user.RoleMember}}}

	rec := serve(t, svc, http.MethodGet, "/api/auth/me", "", "tok")

	assertJSON(t, rec, http.StatusOK, `{"data":`+bobJSON+`}`)
	if svc.meID != bobID {
		t.Errorf("me id = %s, want bob", svc.meID)
	}
}

func TestMeWithoutValidSessionIs401(t *testing.T) {
	for name, cookie := range map[string]string{"no cookie": "", "unknown": "bad"} {
		t.Run(name, func(t *testing.T) {
			rec := serve(t, &fakeService{}, http.MethodGet, "/api/auth/me", "", cookie)

			assertJSON(t, rec, http.StatusUnauthorized, `{"error":{"status":401,"code":"unauthenticated","title":"Sign in required","message":"Please sign in to continue."}}`)
		})
	}
}

func TestLogoutEndsSessionAndClearsCookie(t *testing.T) {
	svc := &fakeService{holders: map[string]session.Holder{"tok": {UserID: bobID, Role: user.RoleMember}}}

	rec := serve(t, svc, http.MethodPost, "/api/auth/logout", "", "tok")

	if rec.Code != http.StatusNoContent {
		t.Errorf("status = %d, want 204", rec.Code)
	}
	if len(svc.signedOut) != 1 || svc.signedOut[0] != "tok" {
		t.Errorf("signed out = %v, want tok", svc.signedOut)
	}
	if c := rec.Header().Get("Set-Cookie"); !strings.Contains(c, "rowferry_session=;") || !strings.Contains(c, "Max-Age=0") {
		t.Errorf("Set-Cookie = %q, want cleared cookie", c)
	}
}

func TestAuthenticatorMapsHolderToPrincipal(t *testing.T) {
	svc := &fakeService{holders: map[string]session.Holder{"tok": {UserID: bobID, Role: user.RoleAdmin}}}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: "tok"})

	p, err := auth.NewAuthenticator(svc).Authenticate(req)

	if err != nil || p != (middleware.Principal{UserID: bobID, Role: middleware.RoleAdmin}) {
		t.Errorf("principal = %+v, %v", p, err)
	}
}

func TestChangePasswordSetsSignedInUsersPassword(t *testing.T) {
	svc := &fakeService{holders: map[string]session.Holder{"tok": {UserID: bobID, Role: user.RoleMember}}}

	rec := serve(t, svc, http.MethodPost, "/api/auth/password", `{"password":"correct horse"}`, "tok")

	if rec.Code != http.StatusNoContent {
		t.Errorf("status = %d, want 204", rec.Code)
	}
	if svc.changedID != bobID || svc.changedPassword != "correct horse" {
		t.Errorf("changed %s/%q, want bob/correct horse", svc.changedID, svc.changedPassword)
	}
	if c := rec.Header().Get("Set-Cookie"); c != "" {
		t.Errorf("Set-Cookie = %q, want none", c)
	}
}

func TestChangePasswordWithoutValidSessionIs401(t *testing.T) {
	svc := &fakeService{}

	rec := serve(t, svc, http.MethodPost, "/api/auth/password", `{"password":"correct horse"}`, "")

	assertJSON(t, rec, http.StatusUnauthorized, `{"error":{"status":401,"code":"unauthenticated","title":"Sign in required","message":"Please sign in to continue."}}`)
	if svc.changedPassword != "" {
		t.Errorf("changed password without a Session")
	}
}

func TestChangePasswordRequiresPassword(t *testing.T) {
	svc := &fakeService{holders: map[string]session.Holder{"tok": {UserID: bobID, Role: user.RoleMember}}}

	rec := serve(t, svc, http.MethodPost, "/api/auth/password", `{}`, "tok")

	assertJSON(t, rec, http.StatusBadRequest, `{"error":{"status":400,"code":"validation_failed","title":"Invalid input","message":"Please fix the highlighted fields.","details":{"password":"Password is required."}}}`)
}

func TestChangePasswordBreakingPolicyIs400(t *testing.T) {
	svc := &fakeService{
		holders:   map[string]session.Holder{"tok": {UserID: bobID, Role: user.RoleMember}},
		changeErr: &user.ValidationError{Fields: map[string]string{"password": "Password must be 8 to 64 characters."}},
	}

	rec := serve(t, svc, http.MethodPost, "/api/auth/password", `{"password":"short"}`, "tok")

	assertJSON(t, rec, http.StatusBadRequest, `{"error":{"status":400,"code":"validation_failed","title":"Invalid input","message":"Please fix the highlighted fields.","details":{"password":"Password must be 8 to 64 characters."}}}`)
}
