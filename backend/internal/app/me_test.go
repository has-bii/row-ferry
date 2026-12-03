package app

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestUserCanEditOwnDisplayName(t *testing.T) {
	a := newTestApp(t)
	mustCreateUser(t, "ada@example.com", "member", "password1")
	c := signIn(t, a.Router, "ada@example.com", "password1")

	rec := request(a.Router, http.MethodPatch, "/api/v1/me", `{"displayName":"  Countess Ada  "}`, c)
	if rec.Code != http.StatusOK {
		t.Fatalf("patch me status = %d, body %s", rec.Code, rec.Body)
	}
	var me map[string]any
	if err := json.Unmarshal(request(a.Router, http.MethodGet, "/api/v1/me", "", c).Body.Bytes(), &me); err != nil {
		t.Fatal(err)
	}
	if me["displayName"] != "Countess Ada" {
		t.Errorf("displayName = %q, want %q", me["displayName"], "Countess Ada")
	}
}

func TestEditDisplayNameRejectsBlank(t *testing.T) {
	a := newTestApp(t)
	mustCreateUser(t, "ada@example.com", "member", "password1")
	c := signIn(t, a.Router, "ada@example.com", "password1")
	assertError(t, request(a.Router, http.MethodPatch, "/api/v1/me", `{"displayName":"   "}`, c), http.StatusUnprocessableEntity, "validation_failed")
}

func changePassword(h http.Handler, c *http.Cookie, current, next string) int {
	body, _ := json.Marshal(map[string]string{"currentPassword": current, "newPassword": next})
	return request(h, http.MethodPut, "/api/v1/me/password", string(body), c).Code
}

func signInStatus(h http.Handler, email, password string) int {
	body, _ := json.Marshal(map[string]string{"email": email, "password": password})
	return request(h, http.MethodPost, "/api/v1/auth/sign-in", string(body), nil).Code
}

func TestChangePasswordWithWrongCurrentPasswordFails(t *testing.T) {
	a := newTestApp(t)
	mustCreateUser(t, "ada@example.com", "member", "password1")
	c := signIn(t, a.Router, "ada@example.com", "password1")

	body := `{"currentPassword":"not-my-password","newPassword":"password2"}`
	assertError(t, request(a.Router, http.MethodPut, "/api/v1/me/password", body, c), http.StatusUnprocessableEntity, "wrong_current_password")
	if got := signInStatus(a.Router, "ada@example.com", "password1"); got != http.StatusNoContent {
		t.Errorf("old password sign-in = %d, want 204", got)
	}
	if got := signInStatus(a.Router, "ada@example.com", "password2"); got != http.StatusUnauthorized {
		t.Errorf("new password sign-in = %d, want 401", got)
	}
}

func TestChangePasswordRejectsShortNewPassword(t *testing.T) {
	a := newTestApp(t)
	mustCreateUser(t, "ada@example.com", "member", "password1")
	c := signIn(t, a.Router, "ada@example.com", "password1")
	body := `{"currentPassword":"password1","newPassword":"1234567"}`
	assertError(t, request(a.Router, http.MethodPut, "/api/v1/me/password", body, c), http.StatusUnprocessableEntity, "validation_failed")
}

func TestChangePasswordSwapsCredentialsAndRevokesOtherSessions(t *testing.T) {
	a := newTestApp(t)
	mustCreateUser(t, "ada@example.com", "member", "password1")
	current := signIn(t, a.Router, "ada@example.com", "password1")
	other := signIn(t, a.Router, "ada@example.com", "password1")

	if got := changePassword(a.Router, current, "password1", "new-password"); got != http.StatusNoContent {
		t.Fatalf("change password = %d, want 204", got)
	}
	if got := signInStatus(a.Router, "ada@example.com", "password1"); got != http.StatusUnauthorized {
		t.Errorf("old password sign-in = %d, want 401", got)
	}
	if got := signInStatus(a.Router, "ada@example.com", "new-password"); got != http.StatusNoContent {
		t.Errorf("new password sign-in = %d, want 204", got)
	}
	if rec := request(a.Router, http.MethodGet, "/api/v1/me", "", current); rec.Code != http.StatusOK {
		t.Errorf("current session me = %d, want 200", rec.Code)
	}
	assertError(t, request(a.Router, http.MethodGet, "/api/v1/me", "", other), http.StatusUnauthorized, "unauthenticated")
}
