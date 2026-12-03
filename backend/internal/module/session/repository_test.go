package session_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/has-bii/row-ferry/backend/internal/module/session"
	"github.com/has-bii/row-ferry/backend/internal/platform/database"
	"github.com/has-bii/row-ferry/backend/internal/testutil"
)

var pg *testutil.Postgres

func TestMain(m *testing.M) {
	var err error
	pg, err = testutil.StartPostgres(context.Background())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	code := m.Run()
	pg.Terminate()
	os.Exit(code)
}

var now = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

func openRepo(t *testing.T) (session.Repository, *pgxpool.Pool) {
	t.Helper()
	pool, err := database.Open(context.Background(), testutil.FreshDatabase(t, pg))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return session.NewPostgresRepository(pool), pool
}

func insertUser(t *testing.T, pool *pgxpool.Pool, email string, disabled bool) int64 {
	t.Helper()
	var disabledAt *time.Time
	if disabled {
		disabledAt = &now
	}
	var id int64
	err := pool.QueryRow(context.Background(),
		`INSERT INTO users (email, display_name, password_hash, role, disabled_at, created_at, updated_at)
		 VALUES ($1, 'U', 'x', 'member', $2, $3, $3) RETURNING id`, email, disabledAt, now).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func create(t *testing.T, repo session.Repository, hash string, userID int64, expires time.Time) {
	t.Helper()
	err := repo.Create(context.Background(), session.Session{IDHash: []byte(hash), UserID: userID, CreatedAt: now, ExpiresAt: expires})
	if err != nil {
		t.Fatal(err)
	}
}

func assertActive(t *testing.T, repo session.Repository, hash string, want int64) {
	t.Helper()
	got, err := repo.ActiveUserID(context.Background(), []byte(hash), now)
	if err != nil {
		t.Fatalf("ActiveUserID(%q): %v", hash, err)
	}
	if got != want {
		t.Fatalf("ActiveUserID(%q) = %d, want %d", hash, got, want)
	}
}

func assertNoSession(t *testing.T, repo session.Repository, hash string) {
	t.Helper()
	_, err := repo.ActiveUserID(context.Background(), []byte(hash), now)
	if !errors.Is(err, session.ErrNoSession) {
		t.Fatalf("ActiveUserID(%q) err = %v, want ErrNoSession", hash, err)
	}
}

func TestCreatedSessionResolvesToItsUser(t *testing.T) {
	repo, pool := openRepo(t)
	uid := insertUser(t, pool, "a@example.com", false)
	create(t, repo, "h1", uid, now.Add(time.Hour))
	assertActive(t, repo, "h1", uid)
}

func TestActiveUserIDRejectsUnknownExpiredAndDisabled(t *testing.T) {
	repo, pool := openRepo(t)
	uid := insertUser(t, pool, "a@example.com", false)
	off := insertUser(t, pool, "b@example.com", true)
	create(t, repo, "expired", uid, now)
	create(t, repo, "disabled", off, now.Add(time.Hour))
	assertNoSession(t, repo, "unknown")
	assertNoSession(t, repo, "expired")
	assertNoSession(t, repo, "disabled")
}

func TestDeleteEndsOnlyThatSession(t *testing.T) {
	repo, pool := openRepo(t)
	uid := insertUser(t, pool, "a@example.com", false)
	create(t, repo, "h1", uid, now.Add(time.Hour))
	create(t, repo, "h2", uid, now.Add(time.Hour))
	if err := repo.Delete(context.Background(), []byte("h1")); err != nil {
		t.Fatal(err)
	}
	assertNoSession(t, repo, "h1")
	assertActive(t, repo, "h2", uid)
}

func TestDeleteForUserEndsAllOfThatUsersSessions(t *testing.T) {
	repo, pool := openRepo(t)
	a := insertUser(t, pool, "a@example.com", false)
	b := insertUser(t, pool, "b@example.com", false)
	create(t, repo, "a1", a, now.Add(time.Hour))
	create(t, repo, "a2", a, now.Add(time.Hour))
	create(t, repo, "b1", b, now.Add(time.Hour))
	if err := repo.DeleteForUser(context.Background(), a); err != nil {
		t.Fatal(err)
	}
	assertNoSession(t, repo, "a1")
	assertNoSession(t, repo, "a2")
	assertActive(t, repo, "b1", b)
}

func TestDeleteOthersForUserKeepsOneSession(t *testing.T) {
	repo, pool := openRepo(t)
	a := insertUser(t, pool, "a@example.com", false)
	b := insertUser(t, pool, "b@example.com", false)
	create(t, repo, "keep", a, now.Add(time.Hour))
	create(t, repo, "other", a, now.Add(time.Hour))
	create(t, repo, "b1", b, now.Add(time.Hour))
	if err := repo.DeleteOthersForUser(context.Background(), a, []byte("keep")); err != nil {
		t.Fatal(err)
	}
	assertActive(t, repo, "keep", a)
	assertNoSession(t, repo, "other")
	assertActive(t, repo, "b1", b)
}

func TestRepositoryJoinsCallersTransaction(t *testing.T) {
	_, pool := openRepo(t)
	uid := insertUser(t, pool, "a@example.com", false)
	want := errors.New("abort")
	err := database.InTx(context.Background(), pool, func(tx database.DB) error {
		create(t, session.NewPostgresRepository(tx), "h1", uid, now.Add(time.Hour))
		return want
	})
	if err != want {
		t.Fatalf("err = %v", err)
	}
	assertNoSession(t, session.NewPostgresRepository(pool), "h1")
}
