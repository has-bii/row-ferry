// Package seeder populates RowFerry's database with the data a fresh install needs.
package seeder

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/has-bii/row-ferry/backend/internal/platform/password"
)

type AdminConfig struct {
	Name     string
	Email    string
	Password string
}

const insertFirstAdmin = `
INSERT INTO users (name, email, role, "passwordHash")
SELECT $1, $2, 'admin', $3
WHERE NOT EXISTS (SELECT 1 FROM users WHERE role = 'admin')`

// SeedAdmin creates the first Admin from cfg and reports false without changes when any Admin already exists.
func SeedAdmin(ctx context.Context, pool *pgxpool.Pool, cfg AdminConfig) (bool, error) {
	email := strings.ToLower(strings.TrimSpace(cfg.Email))
	name := strings.TrimSpace(cfg.Name)
	if email == "" {
		return false, errors.New("admin email is required")
	}
	if name == "" {
		return false, errors.New("admin name is required")
	}
	if !password.ValidLength(cfg.Password) {
		return false, fmt.Errorf("admin password must be %d to %d characters", password.MinLen, password.MaxLen)
	}
	hash, err := password.Hash(cfg.Password)
	if err != nil {
		return false, fmt.Errorf("hash password: %w", err)
	}
	tag, err := pool.Exec(ctx, insertFirstAdmin, name, email, hash)
	if err != nil {
		return false, fmt.Errorf("insert admin: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}
