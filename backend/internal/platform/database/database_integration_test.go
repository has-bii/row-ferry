//go:build integration

package database_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/has-bii/row-ferry/backend/internal/platform/database"
	"github.com/has-bii/row-ferry/backend/internal/platform/database/db"
)

func newMigratedDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	base := os.Getenv("TEST_DATABASE_URL")
	if base == "" {
		t.Fatal("TEST_DATABASE_URL is required")
	}
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, base)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { admin.Close(context.Background()) })

	name := fmt.Sprintf("rowferry_it_%d", time.Now().UnixNano())
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatalf("create database: %v", err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec(context.Background(), "DROP DATABASE "+name+" WITH (FORCE)"); err != nil {
			t.Errorf("drop database: %v", err)
		}
	})

	u, err := url.Parse(base)
	if err != nil {
		t.Fatalf("parse TEST_DATABASE_URL: %v", err)
	}
	u.Path = "/" + name
	pool, err := database.New(ctx, u.String())
	if err != nil {
		t.Fatalf("database.New: %v", err)
	}
	t.Cleanup(pool.Close)

	sqlDB := stdlib.OpenDBFromPool(pool)
	t.Cleanup(func() { sqlDB.Close() })
	migrate(t, sqlDB)
	return pool
}

func migrate(t *testing.T, sqlDB *sql.DB) {
	t.Helper()
	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, database.Migrations)
	if err != nil {
		t.Fatalf("goose provider: %v", err)
	}
	if _, err := provider.Up(context.Background()); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
}

func insertUser(ctx context.Context, pool *pgxpool.Pool, email string) (db.User, error) {
	var u db.User
	err := pool.QueryRow(ctx,
		`INSERT INTO users (email, name, "passwordHash") VALUES ($1, 'Bob', 'hash')
		 RETURNING id, email, name, role, "passwordHash", "createdAt"`, email,
	).Scan(&u.ID, &u.Email, &u.Name, &u.Role, &u.PasswordHash, &u.CreatedAt)
	return u, err
}

func TestNewUserGetsDefaults(t *testing.T) {
	pool := newMigratedDB(t)
	before := time.Now().Add(-time.Minute)

	u, err := insertUser(context.Background(), pool, "bob@x.com")
	if err != nil {
		t.Fatalf("insert: %v", err)
	}

	if v := u.ID.Version(); v != 7 {
		t.Errorf("id version = %d, want 7", v)
	}
	if u.Role != db.RoleMember {
		t.Errorf("role = %q, want member", u.Role)
	}
	if u.CreatedAt.Before(before) || u.CreatedAt.After(time.Now().Add(time.Minute)) {
		t.Errorf("createdAt = %v, want about now", u.CreatedAt)
	}
}

func TestEmailsDifferingOnlyInCaseConflict(t *testing.T) {
	pool := newMigratedDB(t)
	ctx := context.Background()
	if _, err := insertUser(ctx, pool, "Bob@x.com"); err != nil {
		t.Fatalf("first insert: %v", err)
	}

	_, err := insertUser(ctx, pool, "bob@x.com")

	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		t.Fatalf("err = %v, want unique_violation (23505)", err)
	}
}

func TestUserMarshalsToCamelCaseWithoutPasswordHash(t *testing.T) {
	pool := newMigratedDB(t)
	u, err := insertUser(context.Background(), pool, "bob@x.com")
	if err != nil {
		t.Fatalf("insert: %v", err)
	}

	raw, err := json.Marshal(u)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	want := []string{"id", "email", "name", "role", "createdAt"}
	if len(got) != len(want) {
		t.Fatalf("keys = %v, want exactly %v", got, want)
	}
	for _, k := range want {
		if _, ok := got[k]; !ok {
			t.Errorf("missing key %q in %s", k, raw)
		}
	}
}
