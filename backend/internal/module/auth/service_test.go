package auth_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/has-bii/row-ferry/backend/internal/module/auth"
	"github.com/has-bii/row-ferry/backend/internal/module/session"
	"github.com/has-bii/row-ferry/backend/internal/module/user"
	"github.com/has-bii/row-ferry/backend/internal/platform/password"
)

var ctx = context.Background()

type fixture struct {
	svc   *auth.Service
	users *fakeUsers
	now   time.Time
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	hash, err := password.Hash("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	users := &fakeUsers{byID: map[int64]user.User{
		1: {ID: 1, Email: "ann@example.com", DisplayName: "Ann", PasswordHash: hash, Role: user.RoleAdmin},
	}}
	sessions := &fakeSessions{users: users, byHash: map[string]session.Session{}}
	f := &fixture{users: users, now: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	f.svc = auth.NewService(users, sessions, &fakeTx{users: users, sessions: sessions}, func() time.Time { return f.now })
	return f
}

func (f *fixture) signIn(t *testing.T, plain string) string {
	t.Helper()
	s, err := f.svc.SignIn(ctx, "ann@example.com", plain)
	if err != nil {
		t.Fatal(err)
	}
	return s.Token
}

func TestSignInRejectsBadCredentials(t *testing.T) {
	cases := map[string]struct {
		email, password string
		disable         bool
	}{
		"unknown email":  {email: "nobody@example.com", password: "correct-horse"},
		"wrong password": {email: "ann@example.com", password: "wrong-horse"},
		"disabled user":  {email: "ann@example.com", password: "correct-horse", disable: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			if tc.disable {
				u := f.users.byID[1]
				u.DisabledAt = &f.now
				f.users.byID[1] = u
			}
			_, err := f.svc.SignIn(ctx, tc.email, tc.password)
			if !errors.Is(err, auth.ErrInvalidCredentials) {
				t.Fatalf("err = %v, want ErrInvalidCredentials", err)
			}
		})
	}
}

func TestSignedInSessionAuthenticatesUntilExpiry(t *testing.T) {
	f := newFixture(t)
	token := f.signIn(t, "correct-horse")

	f.now = f.now.Add(auth.SessionLifetime - time.Second)
	u, err := f.svc.Authenticate(ctx, token)
	if err != nil || u.ID != 1 {
		t.Fatalf("u = %+v, err = %v", u, err)
	}

	f.now = f.now.Add(time.Second)
	if _, err := f.svc.Authenticate(ctx, token); !errors.Is(err, session.ErrNoSession) {
		t.Fatalf("err = %v, want ErrNoSession", err)
	}
}

func TestSignOutEndsSession(t *testing.T) {
	f := newFixture(t)
	token := f.signIn(t, "correct-horse")
	if err := f.svc.SignOut(ctx, token); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Authenticate(ctx, token); !errors.Is(err, session.ErrNoSession) {
		t.Fatalf("err = %v, want ErrNoSession", err)
	}
}

func TestChangePasswordKeepsCurrentSessionAndEndsOthers(t *testing.T) {
	f := newFixture(t)
	current := f.signIn(t, "correct-horse")
	other := f.signIn(t, "correct-horse")

	if err := f.svc.ChangePassword(ctx, 1, current, "correct-horse", "battery-staple"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Authenticate(ctx, current); err != nil {
		t.Fatalf("current session: %v", err)
	}
	if _, err := f.svc.Authenticate(ctx, other); !errors.Is(err, session.ErrNoSession) {
		t.Fatalf("other session err = %v, want ErrNoSession", err)
	}
	f.signIn(t, "battery-staple")
}

func TestChangePasswordRejectsWrongCurrentPassword(t *testing.T) {
	f := newFixture(t)
	current := f.signIn(t, "correct-horse")
	other := f.signIn(t, "correct-horse")

	err := f.svc.ChangePassword(ctx, 1, current, "wrong-horse", "battery-staple")
	if !errors.Is(err, auth.ErrWrongCurrentPassword) {
		t.Fatalf("err = %v, want ErrWrongCurrentPassword", err)
	}
	if _, err := f.svc.Authenticate(ctx, other); err != nil {
		t.Fatalf("other session ended: %v", err)
	}
	f.signIn(t, "correct-horse")
}

func TestChangePasswordVerifiesAgainstRowLockedInTransaction(t *testing.T) {
	f := newFixture(t)
	current := f.signIn(t, "correct-horse")
	rotated, err := password.Hash("rotated-elsewhere")
	if err != nil {
		t.Fatal(err)
	}
	inTx := &fakeUsers{byID: map[int64]user.User{1: {ID: 1, Email: "ann@example.com", PasswordHash: rotated, Role: user.RoleAdmin}}}
	sessions := &fakeSessions{users: inTx, byHash: map[string]session.Session{}}
	svc := auth.NewService(f.users, sessions, &fakeTx{users: inTx, sessions: sessions}, func() time.Time { return f.now })

	err = svc.ChangePassword(ctx, 1, current, "correct-horse", "battery-staple")
	if !errors.Is(err, auth.ErrWrongCurrentPassword) {
		t.Fatalf("err = %v, want ErrWrongCurrentPassword", err)
	}
}

func TestUpdateDisplayNameTrims(t *testing.T) {
	f := newFixture(t)
	u, err := f.svc.UpdateDisplayName(ctx, 1, "  Annie ")
	if err != nil || u.DisplayName != "Annie" {
		t.Fatalf("u = %+v, err = %v", u, err)
	}
}
