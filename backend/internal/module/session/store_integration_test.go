//go:build integration

package session_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/has-bii/row-ferry/backend/internal/module/session"
	"github.com/has-bii/row-ferry/backend/internal/module/user"
	"github.com/has-bii/row-ferry/backend/internal/platform/testutil/dbtest"
)

func setup(t *testing.T) (*pgxpool.Pool, session.Store, user.User) {
	t.Helper()
	pool := dbtest.New(t)
	u, err := user.NewStore(pool).Create(context.Background(), user.CreateParams{
		Email: "bob@x.com", Name: "Bob", Role: user.RoleAdmin, PasswordHash: "hash",
	})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	return pool, session.NewStore(pool), u
}

func mustCreate(t *testing.T, s session.Store, userID uuid.UUID, expiresAt time.Time) []byte {
	t.Helper()
	_, id, err := session.NewToken()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Create(context.Background(), session.CreateParams{ID: id, UserID: userID, ExpiresAt: expiresAt}); err != nil {
		t.Fatalf("create session: %v", err)
	}
	return id
}

func TestGetHolderReturnsUserAndCurrentRole(t *testing.T) {
	pool, s, u := setup(t)
	id := mustCreate(t, s, u.ID, time.Now().Add(time.Hour))
	member := user.RoleMember
	if _, err := user.NewStore(pool).UpdateByID(context.Background(), u.ID, user.UpdateParams{Role: &member}); err != nil {
		t.Fatal(err)
	}

	h, err := s.GetHolder(context.Background(), id)
	if err != nil {
		t.Fatalf("get holder: %v", err)
	}
	if h.UserID != u.ID || h.Role != user.RoleMember {
		t.Errorf("holder = %+v, want %s member", h, u.ID)
	}
}

func TestGetHolderIgnoresExpiredAndUnknownSessions(t *testing.T) {
	_, s, u := setup(t)
	expired := mustCreate(t, s, u.ID, time.Now().Add(-time.Second))

	for name, id := range map[string][]byte{"expired": expired, "unknown": session.IDFor("nope")} {
		if _, err := s.GetHolder(context.Background(), id); !errors.Is(err, session.ErrNotFound) {
			t.Errorf("%s: err = %v, want ErrNotFound", name, err)
		}
	}
}

func TestDeleteEndsSession(t *testing.T) {
	_, s, u := setup(t)
	id := mustCreate(t, s, u.ID, time.Now().Add(time.Hour))

	if err := s.Delete(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetHolder(context.Background(), id); !errors.Is(err, session.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestDeleteExpiredByUserKeepsActiveSessions(t *testing.T) {
	pool, s, u := setup(t)
	mustCreate(t, s, u.ID, time.Now().Add(-time.Second))
	active := mustCreate(t, s, u.ID, time.Now().Add(time.Hour))

	if err := s.DeleteExpiredByUser(context.Background(), u.ID); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM sessions").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetHolder(context.Background(), active); n != 1 || err != nil {
		t.Errorf("rows = %d, active err = %v; want 1 row and active kept", n, err)
	}
}

func TestDeleteByUserExceptKeepsOnlyKept(t *testing.T) {
	_, s, u := setup(t)
	keep := mustCreate(t, s, u.ID, time.Now().Add(time.Hour))
	other := mustCreate(t, s, u.ID, time.Now().Add(time.Hour))

	if err := s.DeleteByUserExcept(context.Background(), u.ID, keep); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetHolder(context.Background(), keep); err != nil {
		t.Errorf("kept: %v", err)
	}
	if _, err := s.GetHolder(context.Background(), other); !errors.Is(err, session.ErrNotFound) {
		t.Errorf("other: err = %v, want ErrNotFound", err)
	}
}

func TestDeletingUserEndsTheirSessions(t *testing.T) {
	pool, s, u := setup(t)
	id := mustCreate(t, s, u.ID, time.Now().Add(time.Hour))

	if err := user.NewStore(pool).DeleteByID(context.Background(), u.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetHolder(context.Background(), id); !errors.Is(err, session.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestUserStoreEndSessionsEndsAllOfThatUsersSessions(t *testing.T) {
	pool, s, u := setup(t)
	a := mustCreate(t, s, u.ID, time.Now().Add(time.Hour))
	b := mustCreate(t, s, u.ID, time.Now().Add(time.Hour))

	if err := user.NewStore(pool).EndSessions(context.Background(), u.ID); err != nil {
		t.Fatal(err)
	}
	for _, id := range [][]byte{a, b} {
		if _, err := s.GetHolder(context.Background(), id); !errors.Is(err, session.ErrNotFound) {
			t.Errorf("err = %v, want ErrNotFound", err)
		}
	}
}
