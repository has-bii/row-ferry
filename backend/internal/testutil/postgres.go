// Package testutil holds shared integration-test helpers.
package testutil

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

// Postgres is a throwaway PostgreSQL server shared by a test package.
// It applies no migrations; databases it hands out are empty.
type Postgres struct {
	URL       string
	terminate func()
}

// StartPostgres starts PostgreSQL via testcontainers, typically from
// TestMain. It returns (nil, nil) when Docker is unavailable.
func StartPostgres(ctx context.Context) (*Postgres, error) {
	if !dockerAvailable() {
		return nil, nil
	}
	c, err := postgres.Run(ctx, "postgres:19-alpine",
		postgres.WithDatabase("rowferry"),
		postgres.WithUsername("rowferry"),
		postgres.WithPassword("rowferry"),
		testcontainers.WithWaitStrategy(wait.ForLog("database system is ready to accept connections").
			WithOccurrence(2).WithStartupTimeout(60*time.Second)),
	)
	if err != nil {
		return nil, fmt.Errorf("start postgres: %w", err)
	}
	u, err := c.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		_ = testcontainers.TerminateContainer(c)
		return nil, fmt.Errorf("connection string: %w", err)
	}
	return &Postgres{URL: u, terminate: func() { _ = testcontainers.TerminateContainer(c) }}, nil
}

// Terminate stops the server. Safe on nil.
func (p *Postgres) Terminate() {
	if p != nil {
		p.terminate()
	}
}

var dbSeq atomic.Int64

// FreshDatabase creates a new database on p, applies the migrations from
// internal/platform/database/migrations, and returns its URL. The test is skipped when p is nil (Docker unavailable).
func FreshDatabase(t *testing.T, p *Postgres) string {
	t.Helper()
	if p == nil {
		t.Skip("docker unavailable; skipping integration test")
	}
	ctx := context.Background()
	name := fmt.Sprintf("test_%d_%d", time.Now().UnixNano(), dbSeq.Add(1))
	conn, err := pgx.Connect(ctx, p.URL)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer conn.Close(ctx)
	if _, err := conn.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatalf("create database: %v", err)
	}
	u, err := url.Parse(p.URL)
	if err != nil {
		t.Fatalf("parse url: %v", err)
	}
	u.Path = "/" + name
	migrate(t, u.String())
	return u.String()
}

func migrate(t *testing.T, dbURL string) {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	dir := filepath.Join(filepath.Dir(file), "..", "platform", "database", "migrations")
	db, err := sql.Open("pgx", dbURL)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()
	p, err := goose.NewProvider(goose.DialectPostgres, db, os.DirFS(dir))
	if err != nil {
		t.Fatalf("goose provider: %v", err)
	}
	if _, err := p.Up(context.Background()); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
}

func dockerAvailable() (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	p, err := testcontainers.NewDockerProvider()
	if err != nil {
		return false
	}
	defer p.Close()
	return p.Health(context.Background()) == nil
}
