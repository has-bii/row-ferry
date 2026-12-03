//go:build integration

package database_test

import (
	"context"
	"fmt"
	"os"
	"testing"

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
