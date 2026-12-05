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

// Normalize returns cfg with the email lowercased, surrounding spaces trimmed, and an empty name defaulted to "Admin".
func (cfg AdminConfig) Normalize() AdminConfig {
	cfg.Email = strings.ToLower(strings.TrimSpace(cfg.Email))
	cfg.Name = strings.TrimSpace(cfg.Name)
	if cfg.Name == "" {
		cfg.Name = "Admin"
	}
	return cfg
}

// Validate reports why cfg cannot seed an Admin, or nil.
func (cfg AdminConfig) Validate() error {
	if cfg.Normalize().Email == "" {
		return errors.New("admin email is required")
	}
	if !password.ValidLength(cfg.Password) {
		return fmt.Errorf("admin password must be %d to %d characters", password.MinLen, password.MaxLen)
	}
	return nil
}

// SeedAdmin creates the first Admin from cfg and reports false without changes when any Admin already exists.
func SeedAdmin(ctx context.Context, pool *pgxpool.Pool, cfg AdminConfig) (created bool, err error) {
	if err := cfg.Validate(); err != nil {
		return false, err
	}
	cfg = cfg.Normalize()
	hash, err := password.Hash(cfg.Password)
	if err != nil {
		return false, fmt.Errorf("hash password: %w", err)
	}
	tag, err := pool.Exec(ctx, insertFirstAdmin, cfg.Name, cfg.Email, hash)
	if err != nil {
		return false, fmt.Errorf("insert admin: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}
