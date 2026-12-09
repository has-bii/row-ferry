package user_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/has-bii/row-ferry/backend/internal/module/user"
	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/middleware"
)

var (
	bobID      = uuid.MustParse("01900000-0000-7000-8000-000000000001")
	bobCreated = time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	bob        = user.User{ID: bobID, Email: "bob@x.com", Name: "Bob", Role: user.RoleMember, PasswordHash: "secret-hash", CreatedAt: bobCreated}
	bobJSON    = `{"id":"01900000-0000-7000-8000-000000000001","email":"bob@x.com","name":"Bob","role":"member","createdAt":"2026-12-04T10:00:00Z"}`
)

const cookieName = "test_session"

type fakeService struct {
	got       *user.CreateInput
	createErr error
	users     []user.User
	listErr   error
	actorID   uuid.UUID
	deletedID uuid.UUID
	deleteErr error
	updatedID uuid.UUID
	gotUpdate *user.UpdateInput
	updateErr error
	gotID     uuid.UUID
	getErr    error
}

func (f *fakeService) Get(_ context.Context, id uuid.UUID) (user.User, error) {
	f.gotID = id
	if f.getErr != nil {
		return user.User{}, f.getErr
	}
	return bob, nil
}

func (f *fakeService) Update(_ context.Context, actorID, id uuid.UUID, in user.UpdateInput) (user.User, error) {
	f.actorID, f.updatedID, f.gotUpdate = actorID, id, &in
	if f.updateErr != nil {
		return user.User{}, f.updateErr
	}
	return bob, nil
}

func (f *fakeService) Delete(_ context.Context, actorID, id uuid.UUID) error {
	f.actorID, f.deletedID = actorID, id
	return f.deleteErr
}

func (f *fakeService) Create(_ context.Context, in user.CreateInput) (user.User, error) {
	f.got = &in
	if f.createErr != nil {
		return user.User{}, f.createErr
	}
	return bob, nil
}

func (f *fakeService) List(context.Context) ([]user.User, error) {
	return f.users, f.listErr
}

func serveAs(t *testing.T, role middleware.Role, svc user.Service, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	signedIn := func(context.Context, string) (middleware.Principal, error) {
		return middleware.Principal{UserID: adminID, Role: role}, nil
	}
	user.NewHandler(svc).RegisterRoutes(r.Group("/api", middleware.LoadPrincipal(cookieName, signedIn)))
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: cookieName, Value: "tok"})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func serve(t *testing.T, svc user.Service, method, body string) *httptest.ResponseRecorder {
	t.Helper()
	return serveAs(t, middleware.RoleAdmin, svc, method, "/api/users", body)
}

func assertResponse(t *testing.T, rec *httptest.ResponseRecorder, status int, body string) {
	t.Helper()
	if rec.Code != status {
		t.Errorf("status = %d, want %d", rec.Code, status)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
	if got := rec.Body.String(); got != body {
		t.Errorf("body = %s\nwant   %s", got, body)
	}
}

const validBody = `{"email":"Bob@x.com","name":"Bob","role":"member","password":"correct horse"}`

func TestCreateUserReturnsCreatedUser(t *testing.T) {
	svc := &fakeService{}

	rec := serve(t, svc, http.MethodPost, validBody)

	assertResponse(t, rec, 201, `{"data":`+bobJSON+`}`)
	want := user.CreateInput{Email: "Bob@x.com", Name: "Bob", Role: user.RoleMember, Password: "correct horse"}
	if svc.got == nil || *svc.got != want {
		t.Errorf("service got %+v, want %+v", svc.got, want)
	}
}

func TestCreateUserRejectsInvalidShape(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		details string
	}{
		{"all missing", `{}`, `{"email":"Email is required.","name":"Name is required.","password":"Password is required.","role":"Role must be admin or member."}`},
		{"bad email", `{"email":"bob","name":"Bob","role":"member","password":"correct horse"}`, `{"email":"Enter a valid email address."}`},
		{"display-name email", `{"email":"Bob <bob@x.com>","name":"Bob","role":"member","password":"correct horse"}`, `{"email":"Enter a valid email address."}`},
		{"blank name", `{"email":"bob@x.com","name":"   ","role":"member","password":"correct horse"}`, `{"name":"Name is required."}`},
		{"unknown role", `{"email":"bob@x.com","name":"Bob","role":"owner","password":"correct horse"}`, `{"role":"Role must be admin or member."}`},
		{"7-character password", `{"email":"bob@x.com","name":"Bob","role":"member","password":"abcdefg"}`, `{"password":"Password must be 8 to 64 characters."}`},
		{"65-character password", `{"email":"bob@x.com","name":"Bob","role":"member","password":"` + strings.Repeat("a", 65) + `"}`, `{"password":"Password must be 8 to 64 characters."}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakeService{}

			rec := serve(t, svc, http.MethodPost, tt.body)

			assertResponse(t, rec, 400, `{"error":{"status":400,"code":"validation_failed","title":"Invalid input","message":"Please fix the highlighted fields.","details":`+tt.details+`}}`)
			if svc.got != nil {
				t.Errorf("service was called with %+v", svc.got)
			}
		})
	}
}

func TestCreateUserPasswordLengthCountsCharacters(t *testing.T) {
	for name, pw := range map[string]string{
		"8 characters":           "abcdefgh",
		"8 multibyte characters": "ééééééé€",
		"64 characters":          strings.Repeat("a", 64),
		"spaces count":           "   a    ",
	} {
		t.Run(name, func(t *testing.T) {
			svc := &fakeService{}

			rec := serve(t, svc, http.MethodPost, `{"email":"bob@x.com","name":"Bob","role":"member","password":"`+pw+`"}`)

			if rec.Code != 201 || svc.got == nil || svc.got.Password != pw {
				t.Errorf("status = %d, service got %+v", rec.Code, svc.got)
			}
		})
	}
}

func TestCreateUserRejectsMalformedJSON(t *testing.T) {
	rec := serve(t, &fakeService{}, http.MethodPost, `{"email":`)

	assertResponse(t, rec, 400, `{"error":{"status":400,"code":"invalid_json","title":"Invalid request","message":"The request body must be valid JSON."}}`)
}

func TestCreateUserMapsServiceErrors(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		status int
		body   string
	}{
		{"email taken", user.ErrEmailTaken, 409, `{"error":{"status":409,"code":"email_taken","title":"Email already in use","message":"Another user already has this email address."}}`},
		{"unexpected", errors.New("boom"), 500, `{"error":{"status":500,"code":"internal_error","title":"Something went wrong","message":"An unexpected error occurred. Please try again."}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, &fakeService{createErr: tt.err}, http.MethodPost, validBody)

			assertResponse(t, rec, tt.status, tt.body)
		})
	}
}

func TestListUsersReturnsUsers(t *testing.T) {
	rec := serve(t, &fakeService{users: []user.User{bob}}, http.MethodGet, "")

	assertResponse(t, rec, 200, `{"data":[`+bobJSON+`]}`)
}

func TestListUsersWithNoUsersReturnsEmptyArray(t *testing.T) {
	rec := serve(t, &fakeService{}, http.MethodGet, "")

	assertResponse(t, rec, 200, `{"data":[]}`)
}

func TestUserRoutesAreAdminOnly(t *testing.T) {
	routes := []struct{ method, path string }{
		{http.MethodGet, "/api/users"},
		{http.MethodGet, bobPath},
		{http.MethodPost, "/api/users"},
		{http.MethodPatch, bobPath},
		{http.MethodDelete, bobPath},
	}
	for _, rt := range routes {
		t.Run(rt.method, func(t *testing.T) {
			svc := &fakeService{}

			rec := serveAs(t, middleware.RoleMember, svc, rt.method, rt.path, validBody)

			assertResponse(t, rec, 403, `{"error":{"status":403,"code":"admin_required","title":"Admins only","message":"Only an Admin can do this."}}`)
			if svc.got != nil || svc.actorID != uuid.Nil || svc.gotID != uuid.Nil {
				t.Errorf("service was called")
			}
		})
	}
}

var adminID = uuid.MustParse("01900000-0000-7000-8000-0000000000aa")

func serveAt(t *testing.T, svc user.Service, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	return serveAs(t, middleware.RoleAdmin, svc, method, path, body)
}

const bobPath = "/api/users/01900000-0000-7000-8000-000000000001"

func TestDeleteUserReturnsNoContent(t *testing.T) {
	svc := &fakeService{}

	rec := serveAt(t, svc, http.MethodDelete, bobPath, "")

	if rec.Code != 204 || rec.Body.Len() != 0 {
		t.Errorf("status = %d body = %q, want 204 and no body", rec.Code, rec.Body.String())
	}
	if svc.actorID != adminID || svc.deletedID != bobID {
		t.Errorf("service got actor %s id %s, want %s %s", svc.actorID, svc.deletedID, adminID, bobID)
	}
}

func TestUserByIDRoutesRejectMalformedID(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodPatch, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			svc := &fakeService{}

			rec := serveAt(t, svc, method, "/api/users/not-a-uuid", `{"name":"Bob"}`)

			assertResponse(t, rec, 400, `{"error":{"status":400,"code":"invalid_user_id","title":"Invalid user ID","message":"The user ID in the address is not valid."}}`)
			if svc.actorID != uuid.Nil || svc.gotID != uuid.Nil {
				t.Errorf("service was called")
			}
		})
	}
}

var (
	notFoundBody   = `{"error":{"status":404,"code":"user_not_found","title":"User not found","message":"This user does not exist or was deleted."}}`
	selfManageBody = `{"error":{"status":403,"code":"self_manage_forbidden","title":"Not allowed on your own account","message":"You cannot change or delete your own account here."}}`
	lastAdminBody  = `{"error":{"status":409,"code":"last_admin","title":"Last Admin","message":"RowFerry must keep at least one Admin."}}`
)

func TestDeleteUserMapsServiceErrors(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		status int
		body   string
	}{
		{"not found", user.ErrNotFound, 404, notFoundBody},
		{"self", user.ErrSelfManage, 403, selfManageBody},
		{"last admin", user.ErrLastAdmin, 409, lastAdminBody},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serveAt(t, &fakeService{deleteErr: tt.err}, http.MethodDelete, bobPath, "")

			assertResponse(t, rec, tt.status, tt.body)
		})
	}
}

func TestUpdateUserReturnsUpdatedUser(t *testing.T) {
	svc := &fakeService{}

	rec := serveAt(t, svc, http.MethodPatch, bobPath, `{"name":"Bob","role":"admin","password":"correct horse"}`)

	assertResponse(t, rec, 200, `{"data":`+bobJSON+`}`)
	if svc.actorID != adminID || svc.updatedID != bobID || svc.gotUpdate == nil {
		t.Fatalf("service got actor %s id %s input %v", svc.actorID, svc.updatedID, svc.gotUpdate)
	}
	in := svc.gotUpdate
	if in.Name == nil || *in.Name != "Bob" || in.Role == nil || *in.Role != user.RoleAdmin || in.Password == nil || *in.Password != "correct horse" {
		t.Errorf("service got %+v", *in)
	}
}

func TestUpdateUserRejectsInvalidShape(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		details string
	}{
		{"blank name", `{"name":"  "}`, `{"name":"Name is required."}`},
		{"unknown role", `{"role":"owner"}`, `{"role":"Role must be admin or member."}`},
		{"empty password", `{"password":""}`, `{"password":"Password is required."}`},
		{"short password", `{"password":"short"}`, `{"password":"Password must be 8 to 64 characters."}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakeService{}

			rec := serveAt(t, svc, http.MethodPatch, bobPath, tt.body)

			assertResponse(t, rec, 400, `{"error":{"status":400,"code":"validation_failed","title":"Invalid input","message":"Please fix the highlighted fields.","details":`+tt.details+`}}`)
			if svc.gotUpdate != nil {
				t.Errorf("service was called with %+v", *svc.gotUpdate)
			}
		})
	}
}

func TestUpdateUserWithNoFieldsIsRejected(t *testing.T) {
	svc := &fakeService{}

	rec := serveAt(t, svc, http.MethodPatch, bobPath, `{}`)

	assertResponse(t, rec, 400, `{"error":{"status":400,"code":"empty_update","title":"Nothing to update","message":"Provide at least one field to change."}}`)
	if svc.gotUpdate != nil {
		t.Errorf("service was called")
	}
}

func TestUpdateUserWithOnlyEmailIsRejected(t *testing.T) {
	svc := &fakeService{}

	rec := serveAt(t, svc, http.MethodPatch, bobPath, `{"email":"rob@x.com"}`)

	assertResponse(t, rec, 400, `{"error":{"status":400,"code":"empty_update","title":"Nothing to update","message":"Provide at least one field to change."}}`)
	if svc.gotUpdate != nil {
		t.Errorf("service was called")
	}
}

func TestUpdateUserPassesOnlyNonEmailFieldsToService(t *testing.T) {
	svc := &fakeService{}

	rec := serveAt(t, svc, http.MethodPatch, bobPath, `{"email":"rob@x.com","name":"Rob"}`)

	assertResponse(t, rec, 200, `{"data":`+bobJSON+`}`)
	if svc.gotUpdate == nil || svc.gotUpdate.Name == nil || *svc.gotUpdate.Name != "Rob" {
		t.Fatalf("service got %+v", svc.gotUpdate)
	}
	if svc.gotUpdate.Role != nil || svc.gotUpdate.Password != nil {
		t.Errorf("service got fields beyond name: %+v", *svc.gotUpdate)
	}
}

func TestUpdateUserRejectsMalformedJSON(t *testing.T) {
	rec := serveAt(t, &fakeService{}, http.MethodPatch, bobPath, `{"name":`)

	assertResponse(t, rec, 400, `{"error":{"status":400,"code":"invalid_json","title":"Invalid request","message":"The request body must be valid JSON."}}`)
}

func TestUpdateUserMapsServiceErrors(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		status int
		body   string
	}{
		{"not found", user.ErrNotFound, 404, notFoundBody},
		{"self", user.ErrSelfManage, 403, selfManageBody},
		{"last admin", user.ErrLastAdmin, 409, lastAdminBody},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serveAt(t, &fakeService{updateErr: tt.err}, http.MethodPatch, bobPath, `{"name":"Bob"}`)

			assertResponse(t, rec, tt.status, tt.body)
		})
	}
}

func TestGetUserReturnsUser(t *testing.T) {
	svc := &fakeService{}

	rec := serveAt(t, svc, http.MethodGet, bobPath, "")

	assertResponse(t, rec, 200, `{"data":`+bobJSON+`}`)
	if svc.gotID != bobID {
		t.Errorf("service got id %s, want %s", svc.gotID, bobID)
	}
}

func TestGetUserMapsNotFound(t *testing.T) {
	rec := serveAt(t, &fakeService{getErr: user.ErrNotFound}, http.MethodGet, bobPath, "")

	assertResponse(t, rec, 404, notFoundBody)
}

func TestGetUserSignedOutIsUnauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	noSession := func(context.Context, string) (middleware.Principal, error) {
		return middleware.Principal{}, errors.New("no session")
	}
	svc := &fakeService{}
	user.NewHandler(svc).RegisterRoutes(r.Group("/api", middleware.LoadPrincipal(cookieName, noSession)))
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, bobPath, nil))

	assertResponse(t, rec, 401, `{"error":{"status":401,"code":"unauthenticated","title":"Sign in required","message":"Please sign in to continue."}}`)
	if svc.gotID != uuid.Nil {
		t.Errorf("service was called")
	}
}
