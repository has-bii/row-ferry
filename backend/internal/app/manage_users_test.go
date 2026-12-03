package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"testing"
)

func TestDisabledUsersExistingSessionIsRejected(t *testing.T) {
	a := newTestApp(t)
	mustCreateUser(t, "ada@example.com", "member", "password1")
	session := signIn(t, a.Router, "ada@example.com", "password1")
	if _, err := a.DB.Exec(context.Background(), "UPDATE users SET disabled_at = now()"); err != nil {
		t.Fatal(err)
	}
	if rec := request(a.Router, http.MethodGet, "/api/v1/me", "", session); rec.Code != http.StatusUnauthorized {
		t.Errorf("disabled user's session status = %d, want 401", rec.Code)
	}
}

func TestAdminDisablesAndReenablesUser(t *testing.T) {
	a := newTestApp(t)
	admin := signInAdmin(t, a.Router)
	grace := createMember(t, a.Router, admin, "grace@example.com", "cobol rules")
	graceSession := signIn(t, a.Router, "grace@example.com", "cobol rules")

	rec := request(a.Router, http.MethodPost, userPath(grace.ID, "/disable"), "{}", admin)
	var got userBody
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != http.StatusOK || !got.Disabled {
		t.Fatalf("disable status = %d, body %s", rec.Code, rec.Body)
	}
	if rec := request(a.Router, http.MethodGet, "/api/v1/me", "", graceSession); rec.Code != http.StatusUnauthorized {
		t.Errorf("disabled session status = %d, want 401", rec.Code)
	}
	assertError(t, signInFrom(a.Router, "10.0.0.1", "grace@example.com", "cobol rules"), http.StatusUnauthorized, "invalid_credentials")

	rec = request(a.Router, http.MethodPost, userPath(grace.ID, "/enable"), "{}", admin)
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != http.StatusOK || got.Disabled {
		t.Fatalf("enable status = %d, body %s", rec.Code, rec.Body)
	}
	if rec := request(a.Router, http.MethodGet, "/api/v1/me", "", graceSession); rec.Code != http.StatusUnauthorized {
		t.Errorf("revoked session after enable status = %d, want 401", rec.Code)
	}
	signIn(t, a.Router, "grace@example.com", "cobol rules")

	if rec := request(a.Router, http.MethodPost, userPath(999999, "/disable"), "{}", admin); rec.Code != http.StatusNotFound {
		t.Errorf("disable unknown status = %d, want 404", rec.Code)
	}
}

func TestAdminSetsUserPasswordAndRevokesSessions(t *testing.T) {
	a := newTestApp(t)
	admin := signInAdmin(t, a.Router)
	grace := createMember(t, a.Router, admin, "grace@example.com", "cobol rules")
	graceSession := signIn(t, a.Router, "grace@example.com", "cobol rules")

	if rec := request(a.Router, http.MethodPut, userPath(grace.ID, "/password"), `{"password":"1234567"}`, admin); rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("short password status = %d, want 422", rec.Code)
	}
	if rec := request(a.Router, http.MethodPut, userPath(grace.ID, "/password"), `{"password":"fortran forever"}`, admin); rec.Code != http.StatusNoContent {
		t.Fatalf("set password status = %d, body %s", rec.Code, rec.Body)
	}
	if rec := request(a.Router, http.MethodGet, "/api/v1/me", "", graceSession); rec.Code != http.StatusUnauthorized {
		t.Errorf("old session status = %d, want 401", rec.Code)
	}
	if code := signInStatus(a.Router, "grace@example.com", "cobol rules"); code != http.StatusUnauthorized {
		t.Errorf("old password sign-in status = %d, want 401", code)
	}
	signIn(t, a.Router, "grace@example.com", "fortran forever")
}

func adminIDByEmail(t *testing.T, a *App, email string) int64 {
	t.Helper()
	var id int64
	if err := a.DB.QueryRow(context.Background(), "SELECT id FROM users WHERE email = $1", email).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestLastActiveAdminCannotBeDemotedOrDisabled(t *testing.T) {
	a := newTestApp(t)
	admin := signInAdmin(t, a.Router)
	self := adminIDByEmail(t, a, "admin@example.com")

	assertError(t, request(a.Router, http.MethodPatch, userPath(self, ""), `{"role":"member"}`, admin), http.StatusConflict, "last_admin")
	assertError(t, request(a.Router, http.MethodPost, userPath(self, "/disable"), "{}", admin), http.StatusConflict, "last_admin")

	grace := createMember(t, a.Router, admin, "grace@example.com", "cobol rules")
	request(a.Router, http.MethodPost, userPath(grace.ID, "/disable"), "{}", admin)
	request(a.Router, http.MethodPatch, userPath(grace.ID, ""), `{"role":"admin"}`, admin)
	assertError(t, request(a.Router, http.MethodPatch, userPath(self, ""), `{"role":"member"}`, admin), http.StatusConflict, "last_admin")

	request(a.Router, http.MethodPost, userPath(grace.ID, "/enable"), "{}", admin)
	if rec := request(a.Router, http.MethodPatch, userPath(self, ""), `{"role":"member"}`, admin); rec.Code != http.StatusOK {
		t.Errorf("demote with another active admin status = %d, body %s", rec.Code, rec.Body)
	}
}

func TestConcurrentChangesCannotRemoveEveryAdmin(t *testing.T) {
	for round := range 8 {
		t.Run(fmt.Sprint(round), func(t *testing.T) {
			a := newTestApp(t)
			mustCreateUser(t, "ada@example.com", "admin", "password1")
			mustCreateUser(t, "grace@example.com", "admin", "password2")
			ada := signIn(t, a.Router, "ada@example.com", "password1")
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
					codes[i] = request(a.Router, ch.method, ch.path, ch.body, ada).Code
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
	a := newTestApp(t)
	mustCreateUser(t, "member@example.com", "member", "member password")
	member := signIn(t, a.Router, "member@example.com", "member password")

	for _, r := range []struct{ method, path, body string }{
		{http.MethodPatch, "/api/v1/users/1", `{"role":"admin"}`},
		{http.MethodPost, "/api/v1/users/1/disable", "{}"},
		{http.MethodPost, "/api/v1/users/1/enable", "{}"},
		{http.MethodPut, "/api/v1/users/1/password", `{"password":"cobol rules"}`},
	} {
		if rec := request(a.Router, r.method, r.path, r.body, member); rec.Code != http.StatusForbidden {
			t.Errorf("%s %s status = %d, want 403", r.method, r.path, rec.Code)
		}
	}
}

func createMember(t *testing.T, h http.Handler, admin *http.Cookie, email, password string) userBody {
	t.Helper()
	rec := request(h, http.MethodPost, "/api/v1/users", newUserJSON(email, password, "member"), admin)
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

func TestAdminEditsUserEmailNameAndRole(t *testing.T) {
	a := newTestApp(t)
	admin := signInAdmin(t, a.Router)
	grace := createMember(t, a.Router, admin, "grace@example.com", "cobol rules")

	rec := request(a.Router, http.MethodPatch, userPath(grace.ID, ""), `{"email":"hopper@example.com","displayName":"Admiral Hopper","role":"admin"}`, admin)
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

	rec = request(a.Router, http.MethodPatch, userPath(grace.ID, ""), `{"displayName":"Grace"}`, admin)
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("partial patch status = %d, body %s", rec.Code, rec.Body)
	}
	if want.DisplayName = "Grace"; got != want {
		t.Errorf("partially patched = %+v, want %+v", got, want)
	}

	signIn(t, a.Router, "hopper@example.com", "cobol rules")
}

func TestEditUserRejectsBadInput(t *testing.T) {
	a := newTestApp(t)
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
			if rec := request(a.Router, http.MethodPatch, tc.path, tc.body, admin); rec.Code != tc.want {
				t.Errorf("status = %d, want %d, body %s", rec.Code, tc.want, rec.Body)
			}
		})
	}
}
