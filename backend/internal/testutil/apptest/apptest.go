package apptest

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/has-bii/row-ferry/backend/internal/app"
	"github.com/has-bii/row-ferry/backend/internal/module/user"
	"github.com/has-bii/row-ferry/backend/internal/platform/database"
	"github.com/has-bii/row-ferry/backend/internal/testutil"
)

func New(t *testing.T, pg *testutil.Postgres, opts ...app.Option) *app.App {
	t.Helper()
	t.Setenv("DATABASE_URL", testutil.FreshDatabase(t, pg))
	t.Setenv("ENCRYPTION_KEY", base64.StdEncoding.EncodeToString(make([]byte, 32)))
	t.Setenv("LISTEN_ADDR", "127.0.0.1:0")
	a, err := app.FromEnv(context.Background(), os.Getenv, io.Discard, opts...)
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}
	t.Cleanup(a.Close)
	return a
}

type Clock struct{ T time.Time }

func (c *Clock) Now() time.Time          { return c.T }
func (c *Clock) Advance(d time.Duration) { c.T = c.T.Add(d) }

func MustCreateUser(t *testing.T, email, role, password string) {
	t.Helper()
	ctx := context.Background()
	pool, err := database.Open(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer pool.Close()
	svc := user.NewService(user.NewPostgresRepository(pool), user.NewPostgresTxRunner(pool), time.Now)
	if _, err := svc.Create(ctx, user.NewUser{Email: email, DisplayName: "Ada Lovelace", Password: password, Role: user.Role(role)}); err != nil {
		t.Fatalf("create user: %v", err)
	}
}

func Request(h http.Handler, method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	return serve(h, req)
}

func signInRequest(email, password string) *http.Request {
	body, _ := json.Marshal(map[string]string{"email": email, "password": password})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/sign-in", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	return req
}

func serve(h http.Handler, req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func SignInFrom(h http.Handler, ip, email, password string) *httptest.ResponseRecorder {
	req := signInRequest(email, password)
	req.RemoteAddr = ip + ":40000"
	return serve(h, req)
}

func SignInStatus(h http.Handler, email, password string) int {
	return serve(h, signInRequest(email, password)).Code
}

func SignIn(t *testing.T, h http.Handler, email, password string) *http.Cookie {
	t.Helper()
	rec := serve(h, signInRequest(email, password))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("sign-in status = %d, body %s", rec.Code, rec.Body)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("sign-in set %d cookies, want 1", len(cookies))
	}
	return cookies[0]
}

func AssertError(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) {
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
