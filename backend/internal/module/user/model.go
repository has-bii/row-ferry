// Package user owns Users and Roles, the User rules, and admin User
// management over HTTP.
package user

import (
	"context"
	"time"
)

// Role is what a User is allowed to manage.
type Role string

const (
	RoleAdmin  Role = "admin"
	RoleMember Role = "member"
)

// ParseRole accepts "admin" or "member"; anything else is a *ValidationError.
func ParseRole(s string) (Role, error) {
	switch r := Role(s); r {
	case RoleAdmin, RoleMember:
		return r, nil
	}
	return "", &ValidationError{Field: "role", Message: "role must be admin or member"}
}

// User is a person who signs in to RowFerry. DisabledAt is nil for an
// enabled User.
type User struct {
	ID           int64
	Email        string
	DisplayName  string
	PasswordHash string
	Role         Role
	DisabledAt   *time.Time
}

// Disabled reports whether the User is blocked from signing in.
func (u User) Disabled() bool { return u.DisabledAt != nil }

// ActiveAdmin reports whether the User counts towards the last-Admin rule.
func (u User) ActiveAdmin() bool { return u.Role == RoleAdmin && !u.Disabled() }

// NewUser is the input for creating a User.
type NewUser struct {
	Email       string
	DisplayName string
	Password    string
	Role        Role
}

// Changes lists the fields to change on a User; nil fields stay as they are.
type Changes struct {
	Email       *string
	DisplayName *string
	Role        *Role
}

// Repository stores Users. Lookups by id or email return ErrNotFound when
// there is no such User; writes to email return ErrDuplicateEmail when another
// User already has it.
type Repository interface {
	Create(ctx context.Context, u User, now time.Time) (User, error)
	GetByID(ctx context.Context, id int64) (User, error)
	GetByEmail(ctx context.Context, email string) (User, error)
	// List returns every User ordered by id.
	List(ctx context.Context) ([]User, error)
	// GetByIDForUpdate is GetByID that also locks the row until the
	// transaction ends.
	GetByIDForUpdate(ctx context.Context, id int64) (User, error)
	// LockActiveAdminIDs locks every active Admin row and returns their ids
	// in ascending order.
	LockActiveAdminIDs(ctx context.Context) ([]int64, error)
	// UpdateProfile stores u's email, display name and role.
	UpdateProfile(ctx context.Context, u User, now time.Time) (User, error)
	UpdateDisplayName(ctx context.Context, id int64, name string, now time.Time) (User, error)
	// SetDisabledAt disables the User at the given time, or enables them when
	// at is nil.
	SetDisabledAt(ctx context.Context, id int64, at *time.Time, now time.Time) (User, error)
	SetPasswordHash(ctx context.Context, id int64, hash string, now time.Time) error
}
