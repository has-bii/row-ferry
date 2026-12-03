package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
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
	mustCreateUser(t, "admin@example.com", "admin", "admin password")
	return signIn(t, h, "admin@example.com", "admin password")
}

func newUserJSON(email, password, role string) string {
	b, _ := json.Marshal(map[string]string{"email": email, "displayName": "Grace Hopper", "password": password, "role": role})
	return string(b)
}

func TestAdminCreatesUserWhoCanSignIn(t *testing.T) {
	a := newTestApp(t)
	admin := signInAdmin(t, a.Router)

	rec := request(a.Router, http.MethodPost, "/api/v1/users", newUserJSON("grace@example.com", "cobol rules", "member"), admin)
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

	signIn(t, a.Router, "grace@example.com", "cobol rules")
}

func TestAdminListsAndGetsUsers(t *testing.T) {
	a := newTestApp(t)
	admin := signInAdmin(t, a.Router)
	request(a.Router, http.MethodPost, "/api/v1/users", newUserJSON("grace@example.com", "cobol rules", "member"), admin)

	rec := request(a.Router, http.MethodGet, "/api/v1/users", "", admin)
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

	rec = request(a.Router, http.MethodGet, fmt.Sprintf("/api/v1/users/%d", list[1].ID), "", admin)
	var one userBody
	if err := json.Unmarshal(rec.Body.Bytes(), &one); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("get status = %d, body %s", rec.Code, rec.Body)
	}
	if one != list[1] {
		t.Errorf("get = %+v, want %+v", one, list[1])
	}

	for _, path := range []string{"/api/v1/users/999999", "/api/v1/users/abc"} {
		if rec := request(a.Router, http.MethodGet, path, "", admin); rec.Code != http.StatusNotFound {
			t.Errorf("GET %s status = %d, want 404", path, rec.Code)
		}
	}
}

func TestCreateUserRejectsBadInput(t *testing.T) {
	a := newTestApp(t)
	admin := signInAdmin(t, a.Router)
	request(a.Router, http.MethodPost, "/api/v1/users", newUserJSON("grace@example.com", "cobol rules", "member"), admin)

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
			if rec := request(a.Router, http.MethodPost, "/api/v1/users", tc.body, admin); rec.Code != tc.want {
				t.Errorf("status = %d, want %d, body %s", rec.Code, tc.want, rec.Body)
			}
		})
	}
}

func TestMemberIsForbiddenFromUserAdmin(t *testing.T) {
	a := newTestApp(t)
	mustCreateUser(t, "member@example.com", "member", "member password")
	member := signIn(t, a.Router, "member@example.com", "member password")

	for _, r := range []struct{ method, path, body string }{
		{http.MethodGet, "/api/v1/users", ""},
		{http.MethodGet, "/api/v1/users/1", ""},
		{http.MethodPost, "/api/v1/users", newUserJSON("x@example.com", "cobol rules", "admin")},
	} {
		if rec := request(a.Router, r.method, r.path, r.body, member); rec.Code != http.StatusForbidden {
			t.Errorf("%s %s status = %d, want 403", r.method, r.path, rec.Code)
		}
	}
}

func TestNoSignupEndpoint(t *testing.T) {
	a := newTestApp(t)
	admin := signInAdmin(t, a.Router)
	for _, path := range []string{"/api/v1/auth/sign-up", "/api/v1/auth/signup", "/api/v1/signup"} {
		if rec := request(a.Router, http.MethodPost, path, newUserJSON("x@example.com", "cobol rules", "admin"), admin); rec.Code != http.StatusNotFound {
			t.Errorf("POST %s status = %d, want 404", path, rec.Code)
		}
	}
}

func TestValidationErrorsShareOneCodeWithField(t *testing.T) {
	a := newTestApp(t)
	admin := signInAdmin(t, a.Router)
	grace := createMember(t, a.Router, admin, "grace@example.com", "cobol rules")
	for _, r := range []struct{ method, path, body, field string }{
		{http.MethodPost, "/api/v1/users", newUserJSON("not-an-email", "cobol rules", "member"), "email"},
		{http.MethodPatch, userPath(grace.ID, ""), `{"role":"owner"}`, "role"},
		{http.MethodPut, userPath(grace.ID, "/password"), `{"password":"short"}`, "password"},
		{http.MethodPatch, "/api/v1/me", `{"displayName":" "}`, "displayName"},
	} {
		rec := request(a.Router, r.method, r.path, r.body, admin)
		assertError(t, rec, http.StatusUnprocessableEntity, "validation_failed")
		var body struct {
			Error struct{ Field string }
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Error.Field != r.field {
			t.Errorf("%s %s field = %q, want %q", r.method, r.path, body.Error.Field, r.field)
		}
	}
}

func TestUnknownAPIPathNeedsSession(t *testing.T) {
	a := newTestApp(t)
	assertError(t, request(a.Router, http.MethodGet, "/api/v1/nope", "", nil), http.StatusUnauthorized, "unauthenticated")
	admin := signInAdmin(t, a.Router)
	assertError(t, request(a.Router, http.MethodGet, "/api/v1/nope", "", admin), http.StatusNotFound, "not_found")
}
