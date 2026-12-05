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

func mustCreate(t *testing.T, s session.Store, userID uuid.UUID) []byte {
	t.Helper()
	_, id, err := session.NewToken()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Create(context.Background(), session.CreateParams{ID: id, UserID: userID}); err != nil {
		t.Fatalf("create session: %v", err)
	}
	return id
}

func expire(t *testing.T, pool *pgxpool.Pool, id []byte) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), `UPDATE sessions SET "expiresAt" = now() - interval '1 second' WHERE id = $1`, id); err != nil {
		t.Fatalf("expire session: %v", err)
	}
}

func TestCreateExpiresTwentyFourHoursAfterCreation(t *testing.T) {
	_, s, u := setup(t)
	_, id, err := session.NewToken()
	if err != nil {
		t.Fatal(err)
	}

	got, err := s.Create(context.Background(), session.CreateParams{ID: id, UserID: u.ID})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	if d := got.ExpiresAt.Sub(got.CreatedAt); d != 24*time.Hour {
		t.Errorf("expiresAt - createdAt = %v, want 24h", d)
	}
}

func TestGetHolderReturnsUserAndCurrentRole(t *testing.T) {
	pool, s, u := setup(t)
	id := mustCreate(t, s, u.ID)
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
	pool, s, u := setup(t)
	expired := mustCreate(t, s, u.ID)
	expire(t, pool, expired)

	for name, id := range map[string][]byte{"expired": expired, "unknown": session.IDFor("nope")} {
		if _, err := s.GetHolder(context.Background(), id); !errors.Is(err, session.ErrNotFound) {
			t.Errorf("%s: err = %v, want ErrNotFound", name, err)
		}
	}
}

func TestDeleteEndsSession(t *testing.T) {
	_, s, u := setup(t)
	id := mustCreate(t, s, u.ID)

	if err := s.Delete(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetHolder(context.Background(), id); !errors.Is(err, session.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestDeleteExpiredByUserKeepsActiveSessions(t *testing.T) {
	pool, s, u := setup(t)
	expire(t, pool, mustCreate(t, s, u.ID))
	active := mustCreate(t, s, u.ID)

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

func TestDeletingUserEndsTheirSessions(t *testing.T) {
	pool, s, u := setup(t)
	id := mustCreate(t, s, u.ID)

	if err := user.NewStore(pool).DeleteByID(context.Background(), u.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetHolder(context.Background(), id); !errors.Is(err, session.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}
