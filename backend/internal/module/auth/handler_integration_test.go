//go:build integration

package auth_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/has-bii/row-ferry/backend/internal/app"
	"github.com/has-bii/row-ferry/backend/internal/testutil/apptest"
)

func TestSignInWithWrongCredentialsIsGeneric401(t *testing.T) {
	a := apptest.New(t, pg)
	apptest.MustCreateUser(t, "ada@example.com", "member", "password1")
	for _, body := range []string{
		`{"email":"ada@example.com","password":"wrong-password"}`,
		`{"email":"nobody@example.com","password":"password1"}`,
	} {
		rec := apptest.Request(a.Router, http.MethodPost, "/api/v1/auth/sign-in", body, nil)
		apptest.AssertError(t, rec, http.StatusUnauthorized, "invalid_credentials")
		if len(rec.Result().Cookies()) != 0 {
			t.Error("failed sign-in set a cookie")
		}
	}
}

func TestSessionCookieAttributes(t *testing.T) {
	a := apptest.New(t, pg)
	apptest.MustCreateUser(t, "ada@example.com", "member", "password1")
	c := apptest.SignIn(t, a.Router, "ada@example.com", "password1")
	if !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || !c.Secure {
		t.Errorf("cookie = %+v, want HttpOnly, SameSite=Lax, Secure", c)
	}
	if c.MaxAge != 24*60*60 {
		t.Errorf("MaxAge = %d, want 86400", c.MaxAge)
	}
}

func TestSessionCookieNotSecureInDev(t *testing.T) {
	t.Setenv("APP_ENV", "dev")
	a := apptest.New(t, pg)
	apptest.MustCreateUser(t, "ada@example.com", "member", "password1")
	if c := apptest.SignIn(t, a.Router, "ada@example.com", "password1"); c.Secure {
		t.Error("cookie is Secure in dev")
	}
}

func TestSignOutRevokesSession(t *testing.T) {
	a := apptest.New(t, pg)
	apptest.MustCreateUser(t, "ada@example.com", "member", "password1")
	c := apptest.SignIn(t, a.Router, "ada@example.com", "password1")
	if rec := apptest.Request(a.Router, http.MethodPost, "/api/v1/auth/sign-out", "{}", c); rec.Code != http.StatusNoContent {
		t.Fatalf("sign-out status = %d, body %s", rec.Code, rec.Body)
	}
	apptest.AssertError(t, apptest.Request(a.Router, http.MethodGet, "/api/v1/me", "", c), http.StatusUnauthorized, "unauthenticated")
}

func TestSessionExpiresAfter24Hours(t *testing.T) {
	clock := &apptest.Clock{T: time.Date(2030, 1, 1, 9, 0, 0, 0, time.UTC)}
	a := apptest.New(t, pg, app.WithClock(clock.Now))
	apptest.MustCreateUser(t, "ada@example.com", "member", "password1")
	c := apptest.SignIn(t, a.Router, "ada@example.com", "password1")

	clock.Advance(24*time.Hour - time.Second)
	if rec := apptest.Request(a.Router, http.MethodGet, "/api/v1/me", "", c); rec.Code != http.StatusOK {
		t.Fatalf("me before expiry = %d", rec.Code)
	}
	clock.Advance(time.Second)
	apptest.AssertError(t, apptest.Request(a.Router, http.MethodGet, "/api/v1/me", "", c), http.StatusUnauthorized, "unauthenticated")
}

func TestProtectedRouteRequiresKnownSession(t *testing.T) {
	a := apptest.New(t, pg)
	apptest.AssertError(t, apptest.Request(a.Router, http.MethodGet, "/api/v1/me", "", nil), http.StatusUnauthorized, "unauthenticated")
	unknown := &http.Cookie{Name: "rowferry_session", Value: "bogus"}
	apptest.AssertError(t, apptest.Request(a.Router, http.MethodGet, "/api/v1/me", "", unknown), http.StatusUnauthorized, "unauthenticated")
	if rec := apptest.Request(a.Router, http.MethodGet, "/api/health", "", nil); rec.Code != http.StatusOK {
		t.Errorf("health status = %d, want 200", rec.Code)
	}
}

func failSignIns(t *testing.T, h http.Handler, ip, email string, n int) {
	t.Helper()
	for i := range n {
		rec := apptest.SignInFrom(h, ip, email, "wrong-password")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("failed attempt %d status = %d, body %s", i+1, rec.Code, rec.Body)
		}
	}
}

func TestDisabledUserSignInIsIdenticalToUnknownEmail(t *testing.T) {
	a := apptest.New(t, pg)
	apptest.MustCreateUser(t, "ada@example.com", "member", "password1")
	if _, err := a.DB.Exec(context.Background(), "UPDATE users SET disabled_at = now()"); err != nil {
		t.Fatal(err)
	}
	disabled := apptest.SignInFrom(a.Router, "10.0.0.1", "ada@example.com", "password1")
	unknown := apptest.SignInFrom(a.Router, "10.0.0.1", "nobody@example.com", "password1")
	apptest.AssertError(t, disabled, http.StatusUnauthorized, "invalid_credentials")
	if disabled.Body.String() != unknown.Body.String() {
		t.Errorf("disabled body %s differs from unknown-email body %s", disabled.Body, unknown.Body)
	}
}

func TestRepeatedFailedSignInsAreThrottledForAMinute(t *testing.T) {
	clock := &apptest.Clock{T: time.Date(2030, 1, 1, 9, 0, 0, 0, time.UTC)}
	a := apptest.New(t, pg, app.WithClock(clock.Now))
	apptest.MustCreateUser(t, "ada@example.com", "member", "password1")

	failSignIns(t, a.Router, "10.0.0.1", "ada@example.com", 5)
	rec := apptest.SignInFrom(a.Router, "10.0.0.1", "ADA@example.com", "password1")
	apptest.AssertError(t, rec, http.StatusTooManyRequests, "too_many_attempts")

	clock.Advance(time.Minute)
	if rec := apptest.SignInFrom(a.Router, "10.0.0.1", "ada@example.com", "password1"); rec.Code != http.StatusNoContent {
		t.Fatalf("sign-in after a minute status = %d, body %s", rec.Code, rec.Body)
	}
}

func TestSignInThrottleIsPerEmailAndIP(t *testing.T) {
	a := apptest.New(t, pg)
	apptest.MustCreateUser(t, "ada@example.com", "member", "password1")
	apptest.MustCreateUser(t, "bob@example.com", "member", "password1")

	failSignIns(t, a.Router, "10.0.0.1", "ada@example.com", 5)
	if rec := apptest.SignInFrom(a.Router, "10.0.0.1", "bob@example.com", "password1"); rec.Code != http.StatusNoContent {
		t.Errorf("other email status = %d, want 204", rec.Code)
	}
	if rec := apptest.SignInFrom(a.Router, "10.0.0.2", "ada@example.com", "password1"); rec.Code != http.StatusNoContent {
		t.Errorf("other IP status = %d, want 204", rec.Code)
	}
}

func TestSignInTrimsEmail(t *testing.T) {
	a := apptest.New(t, pg)
	apptest.MustCreateUser(t, "ada@example.com", "member", "password1")
	if rec := apptest.SignInFrom(a.Router, "10.0.0.1", "  Ada@example.com ", "password1"); rec.Code != http.StatusNoContent {
		t.Fatalf("padded email sign-in status = %d, body %s", rec.Code, rec.Body)
	}
}

func TestPaddedEmailsShareThrottle(t *testing.T) {
	a := apptest.New(t, pg)
	apptest.MustCreateUser(t, "ada@example.com", "member", "password1")
	failSignIns(t, a.Router, "10.0.0.1", " ada@example.com", 5)
	apptest.AssertError(t, apptest.SignInFrom(a.Router, "10.0.0.1", "ada@example.com  ", "password1"), http.StatusTooManyRequests, "too_many_attempts")
}
