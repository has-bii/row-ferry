package database_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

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

func openPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()
	pool, err := database.Open(ctx, testutil.FreshDatabase(t, pg))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, "CREATE TABLE marks (v int)"); err != nil {
		t.Fatal(err)
	}
	return pool
}

func countMarks(t *testing.T, db database.DB) int {
	t.Helper()
	var n int
	if err := db.QueryRow(context.Background(), "SELECT count(*) FROM marks").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func insertMark(t *testing.T, ctx context.Context, tx database.DB) {
	t.Helper()
	if _, err := tx.Exec(ctx, "INSERT INTO marks VALUES (1)"); err != nil {
		t.Fatal(err)
	}
}

func TestInTxCommitsWhenFnSucceeds(t *testing.T) {
	pool := openPool(t)
	ctx := context.Background()
	err := database.InTx(ctx, pool, func(tx database.DB) error {
		insertMark(t, ctx, tx)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if n := countMarks(t, pool); n != 1 {
		t.Fatalf("rows = %d, want 1", n)
	}
}

func TestInTxRollsBackAndReturnsFnErrorUnchanged(t *testing.T) {
	pool := openPool(t)
	ctx := context.Background()
	want := errors.New("boom")
	err := database.InTx(ctx, pool, func(tx database.DB) error {
		insertMark(t, ctx, tx)
		return want
	})
	if err != want {
		t.Fatalf("err = %v, want %v", err, want)
	}
	if n := countMarks(t, pool); n != 0 {
		t.Fatalf("rows = %d, want 0", n)
	}
}

func TestInTxRollsBackWhenContextCancelled(t *testing.T) {
	pool := openPool(t)
	ctx, cancel := context.WithCancel(context.Background())
	want := errors.New("cancelled work")
	err := database.InTx(ctx, pool, func(tx database.DB) error {
		insertMark(t, ctx, tx)
		cancel()
		return want
	})
	if err != want {
		t.Fatalf("err = %v, want %v", err, want)
	}
	if n := countMarks(t, pool); n != 0 {
		t.Fatalf("rows = %d, want 0", n)
	}
}
