//go:build integration

package user_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"testing"

	"github.com/has-bii/row-ferry/backend/internal/app"
	"github.com/has-bii/row-ferry/backend/internal/testutil/apptest"
)

type userBody struct {
	ID          int64  `json:"id"`
	Email       string `json:"email"`
	DisplayName string `json:"displayName"`
	Role        string `json:"role"`
	Disabled    bool   `json:"disabled"`
}

func signInAdmin(t *testing.T, h http.Handler) *http.Cookie {
	t.Helper()
	apptest.MustCreateUser(t, "admin@example.com", "admin", "admin password")
	return apptest.SignIn(t, h, "admin@example.com", "admin password")
}

func newUserJSON(email, password, role string) string {
	b, _ := json.Marshal(map[string]string{"email": email, "displayName": "Grace Hopper", "password": password, "role": role})
	return string(b)
}

func createMember(t *testing.T, h http.Handler, admin *http.Cookie, email, password string) userBody {
	t.Helper()
	rec := apptest.Request(h, http.MethodPost, "/api/v1/users", newUserJSON(email, password, "member"), admin)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body %s", rec.Code, rec.Body)
	}
	var u userBody
	if err := json.Unmarshal(rec.Body.Bytes(), &u); err != nil {
		t.Fatal(err)
	}
	return u
}

func userPath(id int64, suffix string) string {
	return fmt.Sprintf("/api/v1/users/%d%s", id, suffix)
}

func adminIDByEmail(t *testing.T, a *app.App, email string) int64 {
	t.Helper()
	var id int64
	if err := a.DB.QueryRow(context.Background(), "SELECT id FROM users WHERE email = $1", email).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func changePassword(h http.Handler, c *http.Cookie, current, next string) int {
	body, _ := json.Marshal(map[string]string{"currentPassword": current, "newPassword": next})
	return apptest.Request(h, http.MethodPut, "/api/v1/me/password", string(body), c).Code
}

func TestAdminCreatesUserWhoCanSignIn(t *testing.T) {
	a := apptest.New(t, pg)
	admin := signInAdmin(t, a.Router)

	rec := apptest.Request(a.Router, http.MethodPost, "/api/v1/users", newUserJSON("grace@example.com", "cobol rules", "member"), admin)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body %s", rec.Code, rec.Body)
	}
	var created userBody
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	want := userBody{ID: created.ID, Email: "grace@example.com", DisplayName: "Grace Hopper", Role: "member"}
	if created != want || created.ID == 0 {
		t.Errorf("created = %+v, want %+v", created, want)
	}

	apptest.SignIn(t, a.Router, "grace@example.com", "cobol rules")
}

func TestAdminListsAndGetsUsers(t *testing.T) {
	a := apptest.New(t, pg)
	admin := signInAdmin(t, a.Router)
	apptest.Request(a.Router, http.MethodPost, "/api/v1/users", newUserJSON("grace@example.com", "cobol rules", "member"), admin)

	rec := apptest.Request(a.Router, http.MethodGet, "/api/v1/users", "", admin)
	if rec.Code != http.StatusOK {
		t.Fatalf("list status = %d, body %s", rec.Code, rec.Body)
	}
	var list []userBody
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].Email != "admin@example.com" || list[0].Role != "admin" || list[1].Email != "grace@example.com" || list[1].Role != "member" || list[1].Disabled {
		t.Fatalf("list = %+v", list)
	}

	rec = apptest.Request(a.Router, http.MethodGet, fmt.Sprintf("/api/v1/users/%d", list[1].ID), "", admin)
	var one userBody
	if err := json.Unmarshal(rec.Body.Bytes(), &one); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("get status = %d, body %s", rec.Code, rec.Body)
	}
	if one != list[1] {
		t.Errorf("get = %+v, want %+v", one, list[1])
	}

	for _, path := range []string{"/api/v1/users/999999", "/api/v1/users/abc"} {
		if rec := apptest.Request(a.Router, http.MethodGet, path, "", admin); rec.Code != http.StatusNotFound {
			t.Errorf("GET %s status = %d, want 404", path, rec.Code)
		}
	}
}

func TestCreateUserRejectsBadInput(t *testing.T) {
	a := apptest.New(t, pg)
	admin := signInAdmin(t, a.Router)
	apptest.Request(a.Router, http.MethodPost, "/api/v1/users", newUserJSON("grace@example.com", "cobol rules", "member"), admin)

	cases := []struct {
		name, body string
		want       int
	}{
		{"duplicate email any case", newUserJSON("GRACE@example.com", "cobol rules", "member"), http.StatusConflict},
		{"invalid email", newUserJSON("not-an-email", "cobol rules", "member"), http.StatusUnprocessableEntity},
		{"short password", newUserJSON("linus@example.com", "1234567", "member"), http.StatusUnprocessableEntity},
		{"unknown role", newUserJSON("linus@example.com", "cobol rules", "owner"), http.StatusUnprocessableEntity},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if rec := apptest.Request(a.Router, http.MethodPost, "/api/v1/users", tc.body, admin); rec.Code != tc.want {
				t.Errorf("status = %d, want %d, body %s", rec.Code, tc.want, rec.Body)
			}
		})
	}
}

func TestMemberIsForbiddenFromUserAdmin(t *testing.T) {
	a := apptest.New(t, pg)
	apptest.MustCreateUser(t, "member@example.com", "member", "member password")
	member := apptest.SignIn(t, a.Router, "member@example.com", "member password")

	for _, r := range []struct{ method, path, body string }{
		{http.MethodGet, "/api/v1/users", ""},
		{http.MethodGet, "/api/v1/users/1", ""},
		{http.MethodPost, "/api/v1/users", newUserJSON("x@example.com", "cobol rules", "admin")},
	} {
		if rec := apptest.Request(a.Router, r.method, r.path, r.body, member); rec.Code != http.StatusForbidden {
			t.Errorf("%s %s status = %d, want 403", r.method, r.path, rec.Code)
		}
	}
}

func TestNoSignupEndpoint(t *testing.T) {
	a := apptest.New(t, pg)
	admin := signInAdmin(t, a.Router)
	for _, path := range []string{"/api/v1/auth/sign-up", "/api/v1/auth/signup", "/api/v1/signup"} {
		if rec := apptest.Request(a.Router, http.MethodPost, path, newUserJSON("x@example.com", "cobol rules", "admin"), admin); rec.Code != http.StatusNotFound {
			t.Errorf("POST %s status = %d, want 404", path, rec.Code)
		}
	}
}

func TestValidationErrorsShareOneCodeWithField(t *testing.T) {
	a := apptest.New(t, pg)
	admin := signInAdmin(t, a.Router)
	grace := createMember(t, a.Router, admin, "grace@example.com", "cobol rules")
	for _, r := range []struct{ method, path, body, field string }{
		{http.MethodPost, "/api/v1/users", newUserJSON("not-an-email", "cobol rules", "member"), "email"},
		{http.MethodPatch, userPath(grace.ID, ""), `{"role":"owner"}`, "role"},
		{http.MethodPut, userPath(grace.ID, "/password"), `{"password":"short"}`, "password"},
		{http.MethodPatch, "/api/v1/me", `{"displayName":" "}`, "displayName"},
	} {
		rec := apptest.Request(a.Router, r.method, r.path, r.body, admin)
		apptest.AssertError(t, rec, http.StatusUnprocessableEntity, "validation_failed")
		var body struct {
			Error struct{ Field string }
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Error.Field != r.field {
			t.Errorf("%s %s field = %q, want %q", r.method, r.path, body.Error.Field, r.field)
		}
	}
}

func TestUserCanEditOwnDisplayName(t *testing.T) {
	a := apptest.New(t, pg)
	apptest.MustCreateUser(t, "ada@example.com", "member", "password1")
	c := apptest.SignIn(t, a.Router, "ada@example.com", "password1")

	rec := apptest.Request(a.Router, http.MethodPatch, "/api/v1/me", `{"displayName":"  Countess Ada  "}`, c)
	if rec.Code != http.StatusOK {
		t.Fatalf("patch me status = %d, body %s", rec.Code, rec.Body)
	}
	var me map[string]any
	if err := json.Unmarshal(apptest.Request(a.Router, http.MethodGet, "/api/v1/me", "", c).Body.Bytes(), &me); err != nil {
		t.Fatal(err)
	}
	if me["displayName"] != "Countess Ada" {
		t.Errorf("displayName = %q, want %q", me["displayName"], "Countess Ada")
	}
}

func TestEditDisplayNameRejectsBlank(t *testing.T) {
	a := apptest.New(t, pg)
	apptest.MustCreateUser(t, "ada@example.com", "member", "password1")
	c := apptest.SignIn(t, a.Router, "ada@example.com", "password1")
	apptest.AssertError(t, apptest.Request(a.Router, http.MethodPatch, "/api/v1/me", `{"displayName":"   "}`, c), http.StatusUnprocessableEntity, "validation_failed")
}

func TestChangePasswordWithWrongCurrentPasswordFails(t *testing.T) {
	a := apptest.New(t, pg)
	apptest.MustCreateUser(t, "ada@example.com", "member", "password1")
	c := apptest.SignIn(t, a.Router, "ada@example.com", "password1")

	body := `{"currentPassword":"not-my-password","newPassword":"password2"}`
	apptest.AssertError(t, apptest.Request(a.Router, http.MethodPut, "/api/v1/me/password", body, c), http.StatusUnprocessableEntity, "wrong_current_password")
	if got := apptest.SignInStatus(a.Router, "ada@example.com", "password1"); got != http.StatusNoContent {
		t.Errorf("old password sign-in = %d, want 204", got)
	}
	if got := apptest.SignInStatus(a.Router, "ada@example.com", "password2"); got != http.StatusUnauthorized {
		t.Errorf("new password sign-in = %d, want 401", got)
	}
}

func TestChangePasswordRejectsShortNewPassword(t *testing.T) {
	a := apptest.New(t, pg)
	apptest.MustCreateUser(t, "ada@example.com", "member", "password1")
	c := apptest.SignIn(t, a.Router, "ada@example.com", "password1")
	body := `{"currentPassword":"password1","newPassword":"1234567"}`
	apptest.AssertError(t, apptest.Request(a.Router, http.MethodPut, "/api/v1/me/password", body, c), http.StatusUnprocessableEntity, "validation_failed")
}

func TestChangePasswordSwapsCredentialsAndRevokesOtherSessions(t *testing.T) {
	a := apptest.New(t, pg)
	apptest.MustCreateUser(t, "ada@example.com", "member", "password1")
	current := apptest.SignIn(t, a.Router, "ada@example.com", "password1")
	other := apptest.SignIn(t, a.Router, "ada@example.com", "password1")

	if got := changePassword(a.Router, current, "password1", "new-password"); got != http.StatusNoContent {
		t.Fatalf("change password = %d, want 204", got)
	}
	if got := apptest.SignInStatus(a.Router, "ada@example.com", "password1"); got != http.StatusUnauthorized {
		t.Errorf("old password sign-in = %d, want 401", got)
	}
	if got := apptest.SignInStatus(a.Router, "ada@example.com", "new-password"); got != http.StatusNoContent {
		t.Errorf("new password sign-in = %d, want 204", got)
	}
	if rec := apptest.Request(a.Router, http.MethodGet, "/api/v1/me", "", current); rec.Code != http.StatusOK {
		t.Errorf("current session me = %d, want 200", rec.Code)
	}
	apptest.AssertError(t, apptest.Request(a.Router, http.MethodGet, "/api/v1/me", "", other), http.StatusUnauthorized, "unauthenticated")
}

func TestDisabledUsersExistingSessionIsRejected(t *testing.T) {
	a := apptest.New(t, pg)
	apptest.MustCreateUser(t, "ada@example.com", "member", "password1")
	session := apptest.SignIn(t, a.Router, "ada@example.com", "password1")
	if _, err := a.DB.Exec(context.Background(), "UPDATE users SET disabled_at = now()"); err != nil {
		t.Fatal(err)
	}
	if rec := apptest.Request(a.Router, http.MethodGet, "/api/v1/me", "", session); rec.Code != http.StatusUnauthorized {
		t.Errorf("disabled user's session status = %d, want 401", rec.Code)
	}
}

func TestAdminDisablesAndReenablesUser(t *testing.T) {
	a := apptest.New(t, pg)
	admin := signInAdmin(t, a.Router)
	grace := createMember(t, a.Router, admin, "grace@example.com", "cobol rules")
	graceSession := apptest.SignIn(t, a.Router, "grace@example.com", "cobol rules")

	rec := apptest.Request(a.Router, http.MethodPost, userPath(grace.ID, "/disable"), "{}", admin)
	var got userBody
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != http.StatusOK || !got.Disabled {
		t.Fatalf("disable status = %d, body %s", rec.Code, rec.Body)
	}
	if rec := apptest.Request(a.Router, http.MethodGet, "/api/v1/me", "", graceSession); rec.Code != http.StatusUnauthorized {
		t.Errorf("disabled session status = %d, want 401", rec.Code)
	}
	apptest.AssertError(t, apptest.SignInFrom(a.Router, "10.0.0.1", "grace@example.com", "cobol rules"), http.StatusUnauthorized, "invalid_credentials")

	rec = apptest.Request(a.Router, http.MethodPost, userPath(grace.ID, "/enable"), "{}", admin)
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != http.StatusOK || got.Disabled {
		t.Fatalf("enable status = %d, body %s", rec.Code, rec.Body)
	}
	if rec := apptest.Request(a.Router, http.MethodGet, "/api/v1/me", "", graceSession); rec.Code != http.StatusUnauthorized {
		t.Errorf("revoked session after enable status = %d, want 401", rec.Code)
	}
	apptest.SignIn(t, a.Router, "grace@example.com", "cobol rules")

	if rec := apptest.Request(a.Router, http.MethodPost, userPath(999999, "/disable"), "{}", admin); rec.Code != http.StatusNotFound {
		t.Errorf("disable unknown status = %d, want 404", rec.Code)
	}
}

func TestAdminSetsUserPasswordAndRevokesSessions(t *testing.T) {
	a := apptest.New(t, pg)
	admin := signInAdmin(t, a.Router)
	grace := createMember(t, a.Router, admin, "grace@example.com", "cobol rules")
	graceSession := apptest.SignIn(t, a.Router, "grace@example.com", "cobol rules")

	if rec := apptest.Request(a.Router, http.MethodPut, userPath(grace.ID, "/password"), `{"password":"1234567"}`, admin); rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("short password status = %d, want 422", rec.Code)
	}
	if rec := apptest.Request(a.Router, http.MethodPut, userPath(grace.ID, "/password"), `{"password":"fortran forever"}`, admin); rec.Code != http.StatusNoContent {
		t.Fatalf("set password status = %d, body %s", rec.Code, rec.Body)
	}
	if rec := apptest.Request(a.Router, http.MethodGet, "/api/v1/me", "", graceSession); rec.Code != http.StatusUnauthorized {
		t.Errorf("old session status = %d, want 401", rec.Code)
	}
	if code := apptest.SignInStatus(a.Router, "grace@example.com", "cobol rules"); code != http.StatusUnauthorized {
		t.Errorf("old password sign-in status = %d, want 401", code)
	}
	apptest.SignIn(t, a.Router, "grace@example.com", "fortran forever")
}

func TestLastActiveAdminCannotBeDemotedOrDisabled(t *testing.T) {
	a := apptest.New(t, pg)
	admin := signInAdmin(t, a.Router)
	self := adminIDByEmail(t, a, "admin@example.com")

	apptest.AssertError(t, apptest.Request(a.Router, http.MethodPatch, userPath(self, ""), `{"role":"member"}`, admin), http.StatusConflict, "last_admin")
	apptest.AssertError(t, apptest.Request(a.Router, http.MethodPost, userPath(self, "/disable"), "{}", admin), http.StatusConflict, "last_admin")

	grace := createMember(t, a.Router, admin, "grace@example.com", "cobol rules")
	apptest.Request(a.Router, http.MethodPost, userPath(grace.ID, "/disable"), "{}", admin)
	apptest.Request(a.Router, http.MethodPatch, userPath(grace.ID, ""), `{"role":"admin"}`, admin)
	apptest.AssertError(t, apptest.Request(a.Router, http.MethodPatch, userPath(self, ""), `{"role":"member"}`, admin), http.StatusConflict, "last_admin")

	apptest.Request(a.Router, http.MethodPost, userPath(grace.ID, "/enable"), "{}", admin)
	if rec := apptest.Request(a.Router, http.MethodPatch, userPath(self, ""), `{"role":"member"}`, admin); rec.Code != http.StatusOK {
		t.Errorf("demote with another active admin status = %d, body %s", rec.Code, rec.Body)
	}
}

func TestConcurrentChangesCannotRemoveEveryAdmin(t *testing.T) {
	for round := range 8 {
		t.Run(fmt.Sprint(round), func(t *testing.T) {
			a := apptest.New(t, pg)
			apptest.MustCreateUser(t, "ada@example.com", "admin", "password1")
			apptest.MustCreateUser(t, "grace@example.com", "admin", "password2")
			ada := apptest.SignIn(t, a.Router, "ada@example.com", "password1")
			adaID := adminIDByEmail(t, a, "ada@example.com")
			graceID := adminIDByEmail(t, a, "grace@example.com")

			changes := []struct {
				method, path, body string
			}{
				{http.MethodPatch, userPath(adaID, ""), `{"role":"member"}`},
				{http.MethodPost, userPath(graceID, "/disable"), "{}"},
			}
			codes := make([]int, len(changes))
			var start, done sync.WaitGroup
			start.Add(1)
			for i, ch := range changes {
				done.Add(1)
				go func() {
					defer done.Done()
					start.Wait()
					codes[i] = apptest.Request(a.Router, ch.method, ch.path, ch.body, ada).Code
				}()
			}
			start.Done()
			done.Wait()

			var active int
			if err := a.DB.QueryRow(context.Background(), "SELECT count(*) FROM users WHERE role = 'admin' AND disabled_at IS NULL").Scan(&active); err != nil {
				t.Fatal(err)
			}
			if active != 1 {
				t.Errorf("active admins = %d, want 1 (codes %v)", active, codes)
			}
			if ok := (codes[0] == http.StatusOK) != (codes[1] == http.StatusOK); !ok {
				t.Errorf("codes = %v, want exactly one 200", codes)
			}
		})
	}
}

func TestMemberIsForbiddenFromUserManagement(t *testing.T) {
	a := apptest.New(t, pg)
	apptest.MustCreateUser(t, "member@example.com", "member", "member password")
	member := apptest.SignIn(t, a.Router, "member@example.com", "member password")

	for _, r := range []struct{ method, path, body string }{
		{http.MethodPatch, "/api/v1/users/1", `{"role":"admin"}`},
		{http.MethodPost, "/api/v1/users/1/disable", "{}"},
		{http.MethodPost, "/api/v1/users/1/enable", "{}"},
		{http.MethodPut, "/api/v1/users/1/password", `{"password":"cobol rules"}`},
	} {
		if rec := apptest.Request(a.Router, r.method, r.path, r.body, member); rec.Code != http.StatusForbidden {
			t.Errorf("%s %s status = %d, want 403", r.method, r.path, rec.Code)
		}
	}
}

func TestAdminEditsUserEmailNameAndRole(t *testing.T) {
	a := apptest.New(t, pg)
	admin := signInAdmin(t, a.Router)
	grace := createMember(t, a.Router, admin, "grace@example.com", "cobol rules")

	rec := apptest.Request(a.Router, http.MethodPatch, userPath(grace.ID, ""), `{"email":"hopper@example.com","displayName":"Admiral Hopper","role":"admin"}`, admin)
	if rec.Code != http.StatusOK {
		t.Fatalf("patch status = %d, body %s", rec.Code, rec.Body)
	}
	var got userBody
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	want := userBody{ID: grace.ID, Email: "hopper@example.com", DisplayName: "Admiral Hopper", Role: "admin"}
	if got != want {
		t.Errorf("patched = %+v, want %+v", got, want)
	}

	rec = apptest.Request(a.Router, http.MethodPatch, userPath(grace.ID, ""), `{"displayName":"Grace"}`, admin)
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("partial patch status = %d, body %s", rec.Code, rec.Body)
	}
	if want.DisplayName = "Grace"; got != want {
		t.Errorf("partially patched = %+v, want %+v", got, want)
	}

	apptest.SignIn(t, a.Router, "hopper@example.com", "cobol rules")
}

func TestEditUserRejectsBadInput(t *testing.T) {
	a := apptest.New(t, pg)
	admin := signInAdmin(t, a.Router)
	grace := createMember(t, a.Router, admin, "grace@example.com", "cobol rules")

	cases := []struct {
		name, path, body string
		want             int
	}{
		{"duplicate email any case", userPath(grace.ID, ""), `{"email":"ADMIN@example.com"}`, http.StatusConflict},
		{"invalid email", userPath(grace.ID, ""), `{"email":"nope"}`, http.StatusUnprocessableEntity},
		{"blank name", userPath(grace.ID, ""), `{"displayName":"  "}`, http.StatusUnprocessableEntity},
		{"unknown role", userPath(grace.ID, ""), `{"role":"owner"}`, http.StatusUnprocessableEntity},
		{"unknown user", userPath(999999, ""), `{"displayName":"X"}`, http.StatusNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if rec := apptest.Request(a.Router, http.MethodPatch, tc.path, tc.body, admin); rec.Code != tc.want {
				t.Errorf("status = %d, want %d, body %s", rec.Code, tc.want, rec.Body)
			}
		})
	}
}
