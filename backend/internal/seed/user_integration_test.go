//go:build integration

package seed_test

import (
	"context"
	"testing"
	"time"

	"github.com/has-bii/row-ferry/backend/internal/platform/database"
	"github.com/has-bii/row-ferry/backend/internal/platform/password"
	"github.com/has-bii/row-ferry/backend/internal/seed"
	"github.com/has-bii/row-ferry/backend/internal/testutil"
)

func TestInsertUserCreatesAdminOnce(t *testing.T) {
	ctx := context.Background()
	pool, err := database.Open(ctx, testutil.FreshDatabase(t, pg))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	now := time.Now()

	inserted, err := seed.InsertUser(ctx, pool, "Ada@Example.com", "Ada", "correct horse", now)
	if err != nil || !inserted {
		t.Fatalf("first insert = %v, %v; want true, nil", inserted, err)
	}
	for _, email := range []string{"Ada@Example.com", "ada@example.COM"} {
		inserted, err = seed.InsertUser(ctx, pool, email, "Other", "another password", now)
		if err != nil || inserted {
			t.Fatalf("re-insert %s = %v, %v; want false, nil", email, inserted, err)
		}
	}

	var n int
	var role, hash string
	if err := pool.QueryRow(ctx, "SELECT count(*), min(role::text), min(password_hash) FROM users").Scan(&n, &role, &hash); err != nil {
		t.Fatal(err)
	}
	if n != 1 || role != "admin" {
		t.Errorf("users = %d with role %q, want 1 admin", n, role)
	}
	if ok, err := password.Verify(hash, "correct horse"); err != nil || !ok {
		t.Errorf("stored hash does not verify the first password: %v", err)
	}
}

func TestInsertUserRejectsBadInput(t *testing.T) {
	ctx := context.Background()
	pool, err := database.Open(ctx, testutil.FreshDatabase(t, pg))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := seed.InsertUser(ctx, pool, "not-an-email", "X", "password1", time.Now()); err == nil {
		t.Error("invalid email accepted")
	}
	if _, err := seed.InsertUser(ctx, pool, "a@example.com", "X", "short", time.Now()); err == nil {
		t.Error("short password accepted")
	}
}
