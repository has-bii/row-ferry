// Package testutil holds shared integration-test helpers.
package testutil

import (
	"context"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/has-bii/row-ferry/backend/internal/platform/database"
)

// Postgres is a throwaway PostgreSQL started for one test.
type Postgres struct {
	URL       string
	Container *postgres.PostgresContainer
}

// StartPostgres starts PostgreSQL via testcontainers and applies RowFerry's
// migrations. The test is skipped when Docker is unavailable.
func StartPostgres(t *testing.T) *Postgres {
	t.Helper()
	ctx := context.Background()
	if !dockerAvailable() {
		t.Skip("docker unavailable; skipping integration test")
	}
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("rowferry"),
		postgres.WithUsername("rowferry"),
		postgres.WithPassword("rowferry"),
		testcontainers.WithWaitStrategy(wait.ForLog("database system is ready to accept connections").
			WithOccurrence(2).WithStartupTimeout(60*time.Second)),
	)
	if err != nil {
		t.Fatalf("start postgres: %v", err)
	}
	t.Cleanup(func() { _ = testcontainers.TerminateContainer(c) })
	url, err := c.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("connection string: %v", err)
	}
	if err := database.Migrate(ctx, url); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return &Postgres{URL: url, Container: c}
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
