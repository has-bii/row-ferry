// Package user owns User accounts and their administration.
package user

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

// Role decides what a User may do.
type Role string

const (
	RoleAdmin  Role = "admin"
	RoleMember Role = "member"
)

// User is a person who can sign in to RowFerry.
type User struct {
	ID           uuid.UUID `json:"id"`
	Email        string    `json:"email"`
	Name         string    `json:"name"`
	Role         Role      `json:"role"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"createdAt"`
}

var (
	// ErrNotFound means no User matches the lookup.
	ErrNotFound = errors.New("user not found")
	// ErrEmailTaken means another User already has the email, compared case-insensitively.
	ErrEmailTaken = errors.New("email already taken")
)

// CreateParams describes a new User. Every field is required; PasswordHash
// must already be hashed.
type CreateParams struct {
	Email        string
	Name         string
	Role         Role
	PasswordHash string
}

// UpdateParams changes a User. A nil field is left unchanged.
type UpdateParams struct {
	Email        *string
	Name         *string
	Role         *Role
	PasswordHash *string
}

// Store persists Users.
type Store interface {
	// GetByID returns ErrNotFound when no User has id.
	GetByID(ctx context.Context, id uuid.UUID) (User, error)
	// GetByEmail ignores letter case and returns ErrNotFound when no User has email.
	GetByEmail(ctx context.Context, email string) (User, error)
	// List returns every User, oldest first.
	List(ctx context.Context) ([]User, error)
	// Create returns ErrEmailTaken when the email is in use.
	Create(ctx context.Context, p CreateParams) (User, error)
	// UpdateByID returns the updated User, ErrNotFound, or ErrEmailTaken.
	UpdateByID(ctx context.Context, id uuid.UUID, p UpdateParams) (User, error)
	// DeleteByID returns ErrNotFound when no User has id.
	DeleteByID(ctx context.Context, id uuid.UUID) error
}
