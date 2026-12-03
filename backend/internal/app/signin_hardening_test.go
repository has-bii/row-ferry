package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func signInFrom(h http.Handler, ip, email, password string) *httptest.ResponseRecorder {
	body, _ := json.Marshal(map[string]string{"email": email, "password": password})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/sign-in", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = ip + ":40000"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func failSignIns(t *testing.T, h http.Handler, ip, email string, n int) {
	t.Helper()
	for i := range n {
		rec := signInFrom(h, ip, email, "wrong-password")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("failed attempt %d status = %d, body %s", i+1, rec.Code, rec.Body)
		}
	}
}

func TestDisabledUserSignInIsIdenticalToUnknownEmail(t *testing.T) {
	a := newTestApp(t)
	mustCreateUser(t, "ada@example.com", "member", "password1")
	if _, err := a.DB.Exec(context.Background(), "UPDATE users SET disabled_at = now()"); err != nil {
		t.Fatal(err)
	}
	disabled := signInFrom(a.Router, "10.0.0.1", "ada@example.com", "password1")
	unknown := signInFrom(a.Router, "10.0.0.1", "nobody@example.com", "password1")
	assertError(t, disabled, http.StatusUnauthorized, "invalid_credentials")
	if disabled.Body.String() != unknown.Body.String() {
		t.Errorf("disabled body %s differs from unknown-email body %s", disabled.Body, unknown.Body)
	}
}

func TestRepeatedFailedSignInsAreThrottledForAMinute(t *testing.T) {
	clock := &testClock{t: time.Date(2030, 1, 1, 9, 0, 0, 0, time.UTC)}
	a := newTestApp(t, WithClock(clock.now))
	mustCreateUser(t, "ada@example.com", "member", "password1")

	failSignIns(t, a.Router, "10.0.0.1", "ada@example.com", 5)
	rec := signInFrom(a.Router, "10.0.0.1", "ADA@example.com", "password1")
	assertError(t, rec, http.StatusTooManyRequests, "too_many_attempts")

	clock.advance(time.Minute)
	if rec := signInFrom(a.Router, "10.0.0.1", "ada@example.com", "password1"); rec.Code != http.StatusNoContent {
		t.Fatalf("sign-in after a minute status = %d, body %s", rec.Code, rec.Body)
	}
}

func TestSignInThrottleIsPerEmailAndIP(t *testing.T) {
	a := newTestApp(t)
	mustCreateUser(t, "ada@example.com", "member", "password1")
	mustCreateUser(t, "bob@example.com", "member", "password1")

	failSignIns(t, a.Router, "10.0.0.1", "ada@example.com", 5)
	if rec := signInFrom(a.Router, "10.0.0.1", "bob@example.com", "password1"); rec.Code != http.StatusNoContent {
		t.Errorf("other email status = %d, want 204", rec.Code)
	}
	if rec := signInFrom(a.Router, "10.0.0.2", "ada@example.com", "password1"); rec.Code != http.StatusNoContent {
		t.Errorf("other IP status = %d, want 204", rec.Code)
	}
}

func TestSignInTrimsEmail(t *testing.T) {
	a := newTestApp(t)
	mustCreateUser(t, "ada@example.com", "member", "password1")
	if rec := signInFrom(a.Router, "10.0.0.1", "  Ada@example.com ", "password1"); rec.Code != http.StatusNoContent {
		t.Fatalf("padded email sign-in status = %d, body %s", rec.Code, rec.Body)
	}
}

func TestPaddedEmailsShareThrottle(t *testing.T) {
	a := newTestApp(t)
	mustCreateUser(t, "ada@example.com", "member", "password1")
	failSignIns(t, a.Router, "10.0.0.1", " ada@example.com", 5)
	assertError(t, signInFrom(a.Router, "10.0.0.1", "ada@example.com  ", "password1"), http.StatusTooManyRequests, "too_many_attempts")
}
