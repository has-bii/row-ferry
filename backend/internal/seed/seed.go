// Package seed creates the first Admin of a fresh RowFerry install.
package seed

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/has-bii/row-ferry/backend/internal/platform/database"
)

const defaultName = "Admin"

// Run reads DATABASE_URL and SEED_USER_* via getenv and inserts the first
// Admin. Re-running with an existing email changes nothing.
func Run(ctx context.Context, getenv func(string) string, out io.Writer) error {
	dbURL := getenv("DATABASE_URL")
	email, pass := getenv("SEED_USER_EMAIL"), getenv("SEED_USER_PASSWORD")
	if dbURL == "" {
		return errors.New("DATABASE_URL is required")
	}
	if email == "" || pass == "" {
		return errors.New("SEED_USER_EMAIL and SEED_USER_PASSWORD are required")
	}
	name := getenv("SEED_USER_NAME")
	if name == "" {
		name = defaultName
	}

	pool, err := database.Open(ctx, dbURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	inserted, err := InsertUser(ctx, pool, email, name, pass, time.Now())
	if err != nil {
		return err
	}
	if inserted {
		fmt.Fprintf(out, "created admin %s\n", email)
	} else {
		fmt.Fprintf(out, "already seeded: %s exists\n", email)
	}
	return nil
}
