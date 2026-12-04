package auth_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/has-bii/row-ferry/backend/internal/module/auth"
	"github.com/has-bii/row-ferry/backend/internal/module/session"
	"github.com/has-bii/row-ferry/backend/internal/module/user"
	"github.com/has-bii/row-ferry/backend/internal/platform/password"
)

var now = time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)

type fakeUsers struct {
	users   []user.User
	updated []user.UpdateParams
}

func (f *fakeUsers) UpdateByID(_ context.Context, id uuid.UUID, p user.UpdateParams) (user.User, error) {
	for i, u := range f.users {
		if u.ID != id {
			continue
		}
		f.updated = append(f.updated, p)
		if p.PasswordHash != nil {
			u.PasswordHash = *p.PasswordHash
		}
		f.users[i] = u
		return u, nil
	}
	return user.User{}, user.ErrNotFound
}

func (f *fakeUsers) GetByEmail(_ context.Context, email string) (user.User, error) {
	for _, u := range f.users {
		if u.Email == email {
			return u, nil
		}
	}
	return user.User{}, user.ErrNotFound
}

func (f *fakeUsers) GetByID(_ context.Context, id uuid.UUID) (user.User, error) {
	for _, u := range f.users {
		if u.ID == id {
			return u, nil
		}
	}
	return user.User{}, user.ErrNotFound
}

type fakeSessions struct {
	session.Store
	created       []session.CreateParams
	deleted       [][]byte
	expiredPurged []uuid.UUID
	holders       map[string]session.Holder
}

func (f *fakeSessions) Create(_ context.Context, p session.CreateParams) (session.Session, error) {
	f.created = append(f.created, p)
	return session.Session{ID: p.ID, UserID: p.UserID, CreatedAt: now, ExpiresAt: now.Add(24 * time.Hour)}, nil
}

func (f *fakeSessions) Delete(_ context.Context, id []byte) error {
	f.deleted = append(f.deleted, id)
	return nil
}

func (f *fakeSessions) DeleteExpiredByUser(_ context.Context, id uuid.UUID) error {
	f.expiredPurged = append(f.expiredPurged, id)
	return nil
}

func (f *fakeSessions) GetHolder(_ context.Context, id []byte) (session.Holder, error) {
	h, ok := f.holders[string(id)]
	if !ok {
		return session.Holder{}, session.ErrNotFound
	}
	return h, nil
}

func newBob(t *testing.T) user.User {
	t.Helper()
	hash, err := password.Hash("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	return user.User{ID: uuid.New(), Email: "bob@x.com", Name: "Bob", Role: user.RoleMember, PasswordHash: hash}
}

func newService(users *fakeUsers, sessions *fakeSessions) auth.Service {
	return auth.NewService(users, sessions)
}

func TestSignInStartsDaylongSessionStoringOnlyTokenHash(t *testing.T) {
	bob := newBob(t)
	sessions := &fakeSessions{}

	got, err := newService(&fakeUsers{users: []user.User{bob}}, sessions).SignIn(context.Background(), "bob@x.com", "correct-horse")
	if err != nil {
		t.Fatalf("sign in: %v", err)
	}

	if got.User.ID != bob.ID || got.Token == "" || !got.ExpiresAt.Equal(now.Add(24*time.Hour)) {
		t.Errorf("signed in = %+v, want bob, a token, and the stored expiry", got)
	}
	if len(sessions.created) != 1 {
		t.Fatalf("created = %d sessions, want 1", len(sessions.created))
	}
	c := sessions.created[0]
	if string(c.ID) != string(session.IDFor(got.Token)) || c.UserID != bob.ID {
		t.Errorf("stored = %+v, want hash of token for bob", c)
	}
}

func TestSignInPurgesTheUsersExpiredSessions(t *testing.T) {
	bob := newBob(t)
	sessions := &fakeSessions{}

	if _, err := newService(&fakeUsers{users: []user.User{bob}}, sessions).SignIn(context.Background(), "bob@x.com", "correct-horse"); err != nil {
		t.Fatal(err)
	}

	if len(sessions.expiredPurged) != 1 || sessions.expiredPurged[0] != bob.ID {
		t.Errorf("purged = %v, want bob", sessions.expiredPurged)
	}
}

func TestSignInRejectsWrongPasswordAndUnknownEmailAlike(t *testing.T) {
	bob := newBob(t)
	cases := map[string][2]string{
		"wrong password": {"bob@x.com", "wrong-horse"},
		"unknown email":  {"amy@x.com", "correct-horse"},
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			sessions := &fakeSessions{}
			_, err := newService(&fakeUsers{users: []user.User{bob}}, sessions).SignIn(context.Background(), in[0], in[1])
			if !errors.Is(err, auth.ErrInvalidCredentials) {
				t.Errorf("err = %v, want ErrInvalidCredentials", err)
			}
			if len(sessions.created) != 0 {
				t.Errorf("created %d sessions, want none", len(sessions.created))
			}
		})
	}
}

func TestSignInNormalizesEmail(t *testing.T) {
	bob := newBob(t)

	if _, err := newService(&fakeUsers{users: []user.User{bob}}, &fakeSessions{}).SignIn(context.Background(), "  bob@x.com ", "correct-horse"); err != nil {
		t.Errorf("sign in: %v", err)
	}
}

func TestSignOutDeletesTheTokensSession(t *testing.T) {
	sessions := &fakeSessions{}

	if err := newService(&fakeUsers{}, sessions).SignOut(context.Background(), "tok"); err != nil {
		t.Fatal(err)
	}

	if len(sessions.deleted) != 1 || string(sessions.deleted[0]) != string(session.IDFor("tok")) {
		t.Errorf("deleted = %v, want hash of tok", sessions.deleted)
	}
}

func TestAuthenticateLooksUpTokenHash(t *testing.T) {
	h := session.Holder{UserID: uuid.New(), Role: user.RoleAdmin}
	sessions := &fakeSessions{holders: map[string]session.Holder{string(session.IDFor("tok")): h}}
	svc := newService(&fakeUsers{}, sessions)

	got, err := svc.Authenticate(context.Background(), "tok")
	if err != nil || got != h {
		t.Errorf("holder = %+v, %v; want %+v", got, err, h)
	}
	if _, err := svc.Authenticate(context.Background(), "other"); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Errorf("unknown token err = %v, want ErrUnauthenticated", err)
	}
	if _, err := svc.Authenticate(context.Background(), ""); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Errorf("empty token err = %v, want ErrUnauthenticated", err)
	}
}

func TestMeReturnsUserOrUnauthenticated(t *testing.T) {
	bob := newBob(t)
	svc := newService(&fakeUsers{users: []user.User{bob}}, &fakeSessions{})

	if got, err := svc.Me(context.Background(), bob.ID); err != nil || got.ID != bob.ID {
		t.Errorf("me = %+v, %v; want bob", got, err)
	}
	if _, err := svc.Me(context.Background(), uuid.New()); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Errorf("err = %v, want ErrUnauthenticated", err)
	}
}

func TestChangePasswordStoresOnlyAHashForThatUser(t *testing.T) {
	bob, other := newBob(t), newBob(t)
	other.ID = uuid.New()
	users := &fakeUsers{users: []user.User{other, bob}}

	if err := newService(users, &fakeSessions{}).ChangePassword(context.Background(), bob.ID, "battery staple"); err != nil {
		t.Fatalf("change: %v", err)
	}

	if users.users[0].PasswordHash != other.PasswordHash {
		t.Errorf("other user's password changed")
	}
	p := users.updated[0]
	if p.Email != nil || p.Name != nil || p.Role != nil {
		t.Errorf("update = %+v, want password only", p)
	}
	ok, err := password.Verify(users.users[1].PasswordHash, "battery staple")
	if err != nil || !ok {
		t.Errorf("stored hash does not verify the password: ok=%v err=%v", ok, err)
	}
}

func TestChangePasswordToTheCurrentOneIsAllowed(t *testing.T) {
	bob := newBob(t)
	users := &fakeUsers{users: []user.User{bob}}

	if err := newService(users, &fakeSessions{}).ChangePassword(context.Background(), bob.ID, "correct-horse"); err != nil {
		t.Fatalf("change: %v", err)
	}
	if len(users.updated) != 1 {
		t.Errorf("updated %d times, want 1", len(users.updated))
	}
}

func TestChangePasswordBreakingPolicyIsRejected(t *testing.T) {
	bob := newBob(t)
	users := &fakeUsers{users: []user.User{bob}}

	err := newService(users, &fakeSessions{}).ChangePassword(context.Background(), bob.ID, "short")

	var ve *user.ValidationError
	if !errors.As(err, &ve) || ve.Fields["password"] != "Password must be 8 to 64 characters." {
		t.Fatalf("err = %v, want password ValidationError", err)
	}
	if len(users.updated) != 0 {
		t.Errorf("updated %+v", users.updated)
	}
}

func TestChangePasswordOfDeletedUserIsUnauthenticated(t *testing.T) {
	err := newService(&fakeUsers{}, &fakeSessions{}).ChangePassword(context.Background(), uuid.New(), "battery staple")

	if !errors.Is(err, auth.ErrUnauthenticated) {
		t.Fatalf("err = %v, want ErrUnauthenticated", err)
	}
}
