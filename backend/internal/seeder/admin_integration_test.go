//go:build integration

package seeder_test

import (
	"context"
	"testing"

	"github.com/has-bii/row-ferry/backend/internal/module/user"
	"github.com/has-bii/row-ferry/backend/internal/platform/password"
	"github.com/has-bii/row-ferry/backend/internal/platform/testutil/dbtest"
	"github.com/has-bii/row-ferry/backend/internal/seeder"
)

func TestSeedAdminCreatesAdminInEmptyDatabase(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)

	created, err := seeder.SeedAdmin(ctx, pool, seeder.AdminConfig{
		Name: " Root ", Email: " Root@X.com ", Password: "s3cret-pass",
	})
	if err != nil {
		t.Fatalf("SeedAdmin: %v", err)
	}
	if !created {
		t.Fatal("created = false, want true")
	}

	u, err := user.NewStore(pool).GetByEmail(ctx, "root@x.com")
	if err != nil {
		t.Fatalf("GetByEmail: %v", err)
	}
	if u.Name != "Root" || u.Email != "root@x.com" || u.Role != user.RoleAdmin {
		t.Fatalf("got %+v, want Root/root@x.com/admin", u)
	}
	ok, err := password.Verify(u.PasswordHash, "s3cret-pass")
	if err != nil || !ok {
		t.Fatalf("Verify = %v, %v; want true", ok, err)
	}
}

func TestSeedAdminSkipsOnSecondRun(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	cfg := seeder.AdminConfig{Name: "Root", Email: "root@x.com", Password: "s3cret-pass"}
	if _, err := seeder.SeedAdmin(ctx, pool, cfg); err != nil {
		t.Fatalf("first SeedAdmin: %v", err)
	}

	created, err := seeder.SeedAdmin(ctx, pool, cfg)
	if err != nil {
		t.Fatalf("second SeedAdmin: %v", err)
	}
	if created {
		t.Fatal("created = true, want false")
	}
}

func TestSeedAdminSkipsWhenAnotherAdminExists(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	store := user.NewStore(pool)
	if _, err := store.Create(ctx, user.CreateParams{
		Email: "alice@x.com", Name: "Alice", Role: user.RoleAdmin, PasswordHash: "hash",
	}); err != nil {
		t.Fatalf("Create: %v", err)
	}

	created, err := seeder.SeedAdmin(ctx, pool, seeder.AdminConfig{
		Name: "Root", Email: "root@x.com", Password: "s3cret-pass",
	})
	if err != nil {
		t.Fatalf("SeedAdmin: %v", err)
	}
	if created {
		t.Fatal("created = true, want false")
	}
	users, err := store.List(ctx)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(users) != 1 {
		t.Fatalf("got %d users, want 1", len(users))
	}
}

func TestSeedAdminDefaultsEmptyNameToAdmin(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	if _, err := seeder.SeedAdmin(ctx, pool, seeder.AdminConfig{Email: "root@x.com", Password: "s3cret-pass"}); err != nil {
		t.Fatalf("SeedAdmin: %v", err)
	}
	u, err := user.NewStore(pool).GetByEmail(ctx, "root@x.com")
	if err != nil {
		t.Fatalf("GetByEmail: %v", err)
	}
	if u.Name != "Admin" {
		t.Fatalf("Name = %q, want Admin", u.Name)
	}
}
