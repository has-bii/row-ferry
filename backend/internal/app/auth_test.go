package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

type testClock struct{ t time.Time }

func (c *testClock) now() time.Time          { return c.t }
func (c *testClock) advance(d time.Duration) { c.t = c.t.Add(d) }

func createUser(t *testing.T, stdin string, args ...string) error {
	t.Helper()
	return Command(context.Background(), append([]string{"user", "create"}, args...), os.Getenv, strings.NewReader(stdin), &strings.Builder{})
}

func mustCreateUser(t *testing.T, email, role, password string) {
	t.Helper()
	if err := createUser(t, password+"\n", "--email", email, "--name", "Ada Lovelace", "--role", role); err != nil {
		t.Fatalf("user create: %v", err)
	}
}

func request(h http.Handler, method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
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

func signIn(t *testing.T, h http.Handler, email, password string) *http.Cookie {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"email": email, "password": password})
	rec := request(h, http.MethodPost, "/api/v1/auth/sign-in", string(body), nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("sign-in status = %d, body %s", rec.Code, rec.Body)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("sign-in set %d cookies, want 1", len(cookies))
	}
	return cookies[0]
}

func TestCLICreatedUserCanSignInAndReadProfile(t *testing.T) {
	a := newTestApp(t)
	mustCreateUser(t, "Ada@Example.com", "admin", "correct horse")

	cookie := signIn(t, a.Router, "ada@example.COM", "correct horse")
	rec := request(a.Router, http.MethodGet, "/api/v1/me", "", cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("me status = %d, body %s", rec.Code, rec.Body)
	}
	var me map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &me); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"email": "Ada@Example.com", "displayName": "Ada Lovelace", "role": "admin"}
	for k, v := range want {
		if me[k] != v {
			t.Errorf("me[%q] = %q, want %q", k, me[k], v)
		}
	}
}

func TestCLIRejectsBadInput(t *testing.T) {
	newTestApp(t)
	mustCreateUser(t, "taken@example.com", "member", "password1")
	cases := map[string]struct {
		stdin string
		args  []string
	}{
		"invalid email":    {"password1\n", []string{"--email", "not-an-email", "--name", "X", "--role", "member"}},
		"duplicate email":  {"password1\n", []string{"--email", "TAKEN@example.com", "--name", "X", "--role", "member"}},
		"short password":   {"1234567\n", []string{"--email", "new@example.com", "--name", "X", "--role", "member"}},
		"unknown role":     {"password1\n", []string{"--email", "new@example.com", "--name", "X", "--role", "owner"}},
		"password in argv": {"password1\n", []string{"--email", "new@example.com", "--name", "X", "--role", "member", "--password", "password1"}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if err := createUser(t, tc.stdin, tc.args...); err == nil {
				t.Fatal("user create succeeded, want error")
			}
		})
	}
}

func TestSignInWithWrongCredentialsIsGeneric401(t *testing.T) {
	a := newTestApp(t)
	mustCreateUser(t, "ada@example.com", "member", "password1")
	for _, body := range []string{
		`{"email":"ada@example.com","password":"wrong-password"}`,
		`{"email":"nobody@example.com","password":"password1"}`,
	} {
		rec := request(a.Router, http.MethodPost, "/api/v1/auth/sign-in", body, nil)
		assertError(t, rec, http.StatusUnauthorized, "invalid_credentials")
		if len(rec.Result().Cookies()) != 0 {
			t.Error("failed sign-in set a cookie")
		}
	}
}

func TestSessionCookieAttributes(t *testing.T) {
	a := newTestApp(t)
	mustCreateUser(t, "ada@example.com", "member", "password1")
	c := signIn(t, a.Router, "ada@example.com", "password1")
	if !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || !c.Secure {
		t.Errorf("cookie = %+v, want HttpOnly, SameSite=Lax, Secure", c)
	}
	if c.MaxAge != 24*60*60 {
		t.Errorf("MaxAge = %d, want 86400", c.MaxAge)
	}
}

func TestSessionCookieNotSecureInDev(t *testing.T) {
	t.Setenv("APP_ENV", "dev")
	a := newTestApp(t)
	mustCreateUser(t, "ada@example.com", "member", "password1")
	if c := signIn(t, a.Router, "ada@example.com", "password1"); c.Secure {
		t.Error("cookie is Secure in dev")
	}
}

func TestSignOutRevokesSession(t *testing.T) {
	a := newTestApp(t)
	mustCreateUser(t, "ada@example.com", "member", "password1")
	c := signIn(t, a.Router, "ada@example.com", "password1")
	if rec := request(a.Router, http.MethodPost, "/api/v1/auth/sign-out", "{}", c); rec.Code != http.StatusNoContent {
		t.Fatalf("sign-out status = %d, body %s", rec.Code, rec.Body)
	}
	assertError(t, request(a.Router, http.MethodGet, "/api/v1/me", "", c), http.StatusUnauthorized, "unauthenticated")
}

func TestSessionExpiresAfter24Hours(t *testing.T) {
	clock := &testClock{t: time.Date(2030, 1, 1, 9, 0, 0, 0, time.UTC)}
	a := newTestApp(t, WithClock(clock.now))
	mustCreateUser(t, "ada@example.com", "member", "password1")
	c := signIn(t, a.Router, "ada@example.com", "password1")

	clock.advance(24*time.Hour - time.Second)
	if rec := request(a.Router, http.MethodGet, "/api/v1/me", "", c); rec.Code != http.StatusOK {
		t.Fatalf("me before expiry = %d", rec.Code)
	}
	clock.advance(time.Second)
	assertError(t, request(a.Router, http.MethodGet, "/api/v1/me", "", c), http.StatusUnauthorized, "unauthenticated")
}

func TestProtectedRouteRequiresKnownSession(t *testing.T) {
	a := newTestApp(t)
	assertError(t, request(a.Router, http.MethodGet, "/api/v1/me", "", nil), http.StatusUnauthorized, "unauthenticated")
	unknown := &http.Cookie{Name: "rowferry_session", Value: "bogus"}
	assertError(t, request(a.Router, http.MethodGet, "/api/v1/me", "", unknown), http.StatusUnauthorized, "unauthenticated")
	if rec := request(a.Router, http.MethodGet, "/api/health", "", nil); rec.Code != http.StatusOK {
		t.Errorf("health status = %d, want 200", rec.Code)
	}
}

func TestStateChangingRequestWithoutJSONIs415(t *testing.T) {
	a := newTestApp(t)
	mustCreateUser(t, "ada@example.com", "member", "password1")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/sign-in",
		strings.NewReader("email=ada@example.com&password=password1"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	a.Router.ServeHTTP(rec, req)
	assertError(t, rec, http.StatusUnsupportedMediaType, "unsupported_media_type")
}
