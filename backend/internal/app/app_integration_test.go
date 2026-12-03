//go:build integration

package app_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/has-bii/row-ferry/backend/internal/app"
	"github.com/has-bii/row-ferry/backend/internal/testutil/apptest"
)

func TestHealthOKWithReachableDatabase(t *testing.T) {
	rec := apptest.Request(apptest.New(t, pg).Router, http.MethodGet, "/api/health", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if rec.Body.String() != `{"status":"ok"}` {
		t.Errorf("body = %s", rec.Body)
	}
}

func TestHealth503WhenDatabaseUnavailable(t *testing.T) {
	a := apptest.New(t, pg)
	a.DB.Close() // a closed pool fails every ping, deterministically
	apptest.AssertError(t, apptest.Request(a.Router, http.MethodGet, "/api/health", "", nil), http.StatusServiceUnavailable, "database_unavailable")
}

func TestMigrationsApplyOnFreshDatabase(t *testing.T) {
	a := apptest.New(t, pg)
	var version int64
	err := a.DB.QueryRow(context.Background(),
		"SELECT max(version_id) FROM goose_db_version WHERE is_applied").Scan(&version)
	if err != nil {
		t.Fatalf("read goose_db_version: %v", err)
	}
	if version != 1 {
		t.Errorf("goose version = %d, want 1", version)
	}
}

func TestAppUsesInjectedClock(t *testing.T) {
	fixed := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)
	a := apptest.New(t, pg, app.WithClock(func() time.Time { return fixed }))
	if got := a.Clock(); !got.Equal(fixed) {
		t.Errorf("Clock() = %v, want %v", got, fixed)
	}
}

func TestAppDefaultsToRealClock(t *testing.T) {
	before := time.Now()
	got := apptest.New(t, pg).Clock()
	if got.Before(before) || got.After(time.Now()) {
		t.Errorf("Clock() = %v, not within real time", got)
	}
}

func TestCLICreatedUserCanSignInAndReadProfile(t *testing.T) {
	a := apptest.New(t, pg)
	apptest.MustCreateUser(t, "Ada@Example.com", "admin", "correct horse")

	cookie := apptest.SignIn(t, a.Router, "ada@example.COM", "correct horse")
	rec := apptest.Request(a.Router, http.MethodGet, "/api/v1/me", "", cookie)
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
	apptest.New(t, pg)
	apptest.MustCreateUser(t, "taken@example.com", "member", "password1")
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
			if err := apptest.CreateUser(t, tc.stdin, tc.args...); err == nil {
				t.Fatal("user create succeeded, want error")
			}
		})
	}
}

func TestStateChangingRequestWithoutJSONIs415(t *testing.T) {
	a := apptest.New(t, pg)
	apptest.MustCreateUser(t, "ada@example.com", "member", "password1")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/sign-in",
		strings.NewReader("email=ada@example.com&password=password1"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	a.Router.ServeHTTP(rec, req)
	apptest.AssertError(t, rec, http.StatusUnsupportedMediaType, "unsupported_media_type")
}

func TestUnknownAPIPathNeedsSession(t *testing.T) {
	a := apptest.New(t, pg)
	apptest.AssertError(t, apptest.Request(a.Router, http.MethodGet, "/api/v1/nope", "", nil), http.StatusUnauthorized, "unauthenticated")
	admin := signInAdmin(t, a.Router)
	apptest.AssertError(t, apptest.Request(a.Router, http.MethodGet, "/api/v1/nope", "", admin), http.StatusNotFound, "not_found")
}

func signInAdmin(t *testing.T, h http.Handler) *http.Cookie {
	t.Helper()
	apptest.MustCreateUser(t, "admin@example.com", "admin", "admin password")
	return apptest.SignIn(t, h, "admin@example.com", "admin password")
}
