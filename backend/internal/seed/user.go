package seed

import (
	"context"
	"fmt"
	"time"

	"github.com/has-bii/row-ferry/backend/internal/module/user"
	"github.com/has-bii/row-ferry/backend/internal/platform/database"
	"github.com/has-bii/row-ferry/backend/internal/platform/password"
)

const insertAdmin = `
INSERT INTO users (email, display_name, password_hash, role, created_at, updated_at)
VALUES ($1, $2, $3, 'admin', $4, $4)
ON CONFLICT ((lower(email))) DO NOTHING`

// InsertUser stores an Admin unless a User with the same email, ignoring
// case, already exists. It reports whether a row was inserted.
func InsertUser(ctx context.Context, db database.DB, email, name, plain string, now time.Time) (bool, error) {
	email, err := user.NormalizeEmail(email)
	if err != nil {
		return false, err
	}
	if err := user.ValidatePassword(plain); err != nil {
		return false, err
	}
	hash, err := password.Hash(plain)
	if err != nil {
		return false, fmt.Errorf("hash password: %w", err)
	}
	tag, err := db.Exec(ctx, insertAdmin, email, name, hash, now)
	if err != nil {
		return false, fmt.Errorf("insert admin: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}
