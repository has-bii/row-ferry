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

func CreateUser(t *testing.T, stdin string, args ...string) error {
	t.Helper()
	return app.Command(context.Background(), append([]string{"user", "create"}, args...), os.Getenv, strings.NewReader(stdin), &strings.Builder{})
}

func MustCreateUser(t *testing.T, email, role, password string) {
	t.Helper()
	if err := CreateUser(t, password+"\n", "--email", email, "--name", "Ada Lovelace", "--role", role); err != nil {
		t.Fatalf("user create: %v", err)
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
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func SignInFrom(h http.Handler, ip, email, password string) *httptest.ResponseRecorder {
	body, _ := json.Marshal(map[string]string{"email": email, "password": password})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/sign-in", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = ip + ":40000"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func SignInStatus(h http.Handler, email, password string) int {
	body, _ := json.Marshal(map[string]string{"email": email, "password": password})
	return Request(h, http.MethodPost, "/api/v1/auth/sign-in", string(body), nil).Code
}

func SignIn(t *testing.T, h http.Handler, email, password string) *http.Cookie {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"email": email, "password": password})
	rec := Request(h, http.MethodPost, "/api/v1/auth/sign-in", string(body), nil)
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
