package user_test

import (
	"errors"
	"testing"
	"time"

	"github.com/has-bii/row-ferry/backend/internal/module/user"
	"github.com/has-bii/row-ferry/backend/internal/platform/password"
)

type fixture struct {
	svc      *user.Service
	users    *fakeUsers
	sessions *fakeSessions
}

func newFixture() fixture {
	users := newFakeUsers()
	tx := &fakeTx{users: users}
	tx.sessions = &fakeSessions{tx: tx}
	return fixture{
		svc:      user.NewService(users, tx, func() time.Time { return now }),
		users:    users,
		sessions: tx.sessions,
	}
}

func (f fixture) create(t *testing.T, email string, role user.Role) user.User {
	t.Helper()
	u, err := f.svc.Create(ctx, user.NewUser{Email: email, DisplayName: "Name", Password: "long-enough", Role: role})
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func assertValidation(t *testing.T, err error, field string) {
	t.Helper()
	var verr *user.ValidationError
	if !errors.As(err, &verr) || verr.Field != field {
		t.Fatalf("err = %v, want validation error on %s", err, field)
	}
}

func ptr[T any](v T) *T { return &v }

func TestCreateTrimsAndHashesPassword(t *testing.T) {
	f := newFixture()
	u, err := f.svc.Create(ctx, user.NewUser{Email: " a@example.com ", DisplayName: " Ann ", Password: "long-enough", Role: user.RoleMember})
	if err != nil {
		t.Fatal(err)
	}
	if u.Email != "a@example.com" || u.DisplayName != "Ann" {
		t.Fatalf("u = %+v", u)
	}
	if ok, _ := password.Verify(u.PasswordHash, "long-enough"); !ok {
		t.Fatal("password hash does not verify")
	}
}

func TestCreateValidatesInput(t *testing.T) {
	f := newFixture()
	cases := map[string]user.NewUser{
		"email":       {Email: "not-an-email", DisplayName: "N", Password: "long-enough", Role: user.RoleMember},
		"displayName": {Email: "a@example.com", DisplayName: "  ", Password: "long-enough", Role: user.RoleMember},
		"role":        {Email: "a@example.com", DisplayName: "N", Password: "long-enough", Role: "owner"},
		"password":    {Email: "a@example.com", DisplayName: "N", Password: "short", Role: user.RoleMember},
	}
	for field, in := range cases {
		_, err := f.svc.Create(ctx, in)
		assertValidation(t, err, field)
	}
}

func TestCreateRejectsDuplicateEmail(t *testing.T) {
	f := newFixture()
	f.create(t, "a@example.com", user.RoleMember)
	_, err := f.svc.Create(ctx, user.NewUser{Email: "a@example.com", DisplayName: "N", Password: "long-enough", Role: user.RoleMember})
	if !errors.Is(err, user.ErrDuplicateEmail) {
		t.Fatalf("err = %v", err)
	}
}

func TestGetUnknownUserIsNotFound(t *testing.T) {
	f := newFixture()
	if _, err := f.svc.Get(ctx, 9); !errors.Is(err, user.ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
}

func TestUpdateAppliesOnlyGivenFields(t *testing.T) {
	f := newFixture()
	u := f.create(t, "a@example.com", user.RoleMember)
	got, err := f.svc.Update(ctx, u.ID, user.Changes{DisplayName: ptr(" New ")})
	if err != nil || got.DisplayName != "New" || got.Email != "a@example.com" || got.Role != user.RoleMember {
		t.Fatalf("got = %+v, %v", got, err)
	}
}

func TestUpdateValidatesInput(t *testing.T) {
	f := newFixture()
	u := f.create(t, "a@example.com", user.RoleMember)
	_, err := f.svc.Update(ctx, u.ID, user.Changes{Email: ptr("bad")})
	assertValidation(t, err, "email")
	_, err = f.svc.Update(ctx, u.ID, user.Changes{DisplayName: ptr("")})
	assertValidation(t, err, "displayName")
	_, err = f.svc.Update(ctx, u.ID, user.Changes{Role: ptr(user.Role("owner"))})
	assertValidation(t, err, "role")
}

func TestUpdateUnknownUserIsNotFound(t *testing.T) {
	f := newFixture()
	if _, err := f.svc.Update(ctx, 9, user.Changes{}); !errors.Is(err, user.ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
}

func TestLastAdminCannotBeDemotedOrDisabled(t *testing.T) {
	f := newFixture()
	admin := f.create(t, "a@example.com", user.RoleAdmin)
	if _, err := f.svc.Update(ctx, admin.ID, user.Changes{Role: ptr(user.RoleMember)}); !errors.Is(err, user.ErrLastAdmin) {
		t.Fatalf("demote err = %v", err)
	}
	if _, err := f.svc.Disable(ctx, admin.ID); !errors.Is(err, user.ErrLastAdmin) {
		t.Fatalf("disable err = %v", err)
	}
}

func TestAdminCanBeDemotedWhileAnotherActiveAdminRemains(t *testing.T) {
	f := newFixture()
	a := f.create(t, "a@example.com", user.RoleAdmin)
	f.create(t, "b@example.com", user.RoleAdmin)
	got, err := f.svc.Update(ctx, a.ID, user.Changes{Role: ptr(user.RoleMember)})
	if err != nil || got.Role != user.RoleMember {
		t.Fatalf("got = %+v, %v", got, err)
	}
	if _, err := f.svc.Disable(ctx, f.create(t, "c@example.com", user.RoleAdmin).ID); err != nil {
		t.Fatal(err)
	}
}

func TestDisabledAdminDoesNotCountAsActive(t *testing.T) {
	f := newFixture()
	a := f.create(t, "a@example.com", user.RoleAdmin)
	b := f.create(t, "b@example.com", user.RoleAdmin)
	if _, err := f.svc.Disable(ctx, b.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Disable(ctx, a.ID); !errors.Is(err, user.ErrLastAdmin) {
		t.Fatalf("err = %v", err)
	}
}

func TestDisableEndsAllSessionsInTheTransaction(t *testing.T) {
	f := newFixture()
	m := f.create(t, "m@example.com", user.RoleMember)
	got, err := f.svc.Disable(ctx, m.ID)
	if err != nil || !got.Disabled() {
		t.Fatalf("got = %+v, %v", got, err)
	}
	if len(f.sessions.ended) != 1 || f.sessions.ended[0] != m.ID || f.sessions.endedOutsideTx {
		t.Fatalf("ended = %v, outside tx = %v", f.sessions.ended, f.sessions.endedOutsideTx)
	}
}

func TestDisableAgainKeepsOriginalTime(t *testing.T) {
	f := newFixture()
	m := f.create(t, "m@example.com", user.RoleMember)
	earlier := now.Add(-time.Hour)
	f.users.SetDisabledAt(ctx, m.ID, &earlier, earlier)
	got, err := f.svc.Disable(ctx, m.ID)
	if err != nil || !got.DisabledAt.Equal(earlier) {
		t.Fatalf("got = %+v, %v", got, err)
	}
}

func TestEnableLetsUserBackWithoutEndingSessions(t *testing.T) {
	f := newFixture()
	m := f.create(t, "m@example.com", user.RoleMember)
	f.users.SetDisabledAt(ctx, m.ID, &now, now)
	got, err := f.svc.Enable(ctx, m.ID)
	if err != nil || got.Disabled() || len(f.sessions.ended) != 0 {
		t.Fatalf("got = %+v, %v, ended %v", got, err, f.sessions.ended)
	}
}

func TestSetPasswordEndsAllSessionsInTheTransaction(t *testing.T) {
	f := newFixture()
	m := f.create(t, "m@example.com", user.RoleMember)
	if err := f.svc.SetPassword(ctx, m.ID, "another-password"); err != nil {
		t.Fatal(err)
	}
	stored, _ := f.users.GetByID(ctx, m.ID)
	if ok, _ := password.Verify(stored.PasswordHash, "another-password"); !ok {
		t.Fatal("password not replaced")
	}
	if len(f.sessions.ended) != 1 || f.sessions.ended[0] != m.ID || f.sessions.endedOutsideTx {
		t.Fatalf("ended = %v, outside tx = %v", f.sessions.ended, f.sessions.endedOutsideTx)
	}
}

func TestSetPasswordValidatesAndFindsUser(t *testing.T) {
	f := newFixture()
	m := f.create(t, "m@example.com", user.RoleMember)
	assertValidation(t, f.svc.SetPassword(ctx, m.ID, "short"), "password")
	if err := f.svc.SetPassword(ctx, 99, "long-enough"); !errors.Is(err, user.ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
}

func TestListReturnsUsersByID(t *testing.T) {
	f := newFixture()
	a := f.create(t, "a@example.com", user.RoleMember)
	b := f.create(t, "b@example.com", user.RoleMember)
	got, err := f.svc.List(ctx)
	if err != nil || len(got) != 2 || got[0].ID != a.ID || got[1].ID != b.ID {
		t.Fatalf("got = %+v, %v", got, err)
	}
}
