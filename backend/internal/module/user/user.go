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
	ID           uuid.UUID
	Email        string
	Name         string
	Role         Role
	PasswordHash string
	CreatedAt    time.Time
}

var (
	// ErrNotFound means no User matches the lookup.
	ErrNotFound = errors.New("user not found")
	// ErrEmailTaken means another User already has the email, compared case-insensitively.
	ErrEmailTaken = errors.New("email already taken")
	// ErrSelfManage means an Admin tried to manage their own account.
	ErrSelfManage = errors.New("cannot manage own user")
	// ErrLastAdmin means the change would leave RowFerry without an Admin.
	ErrLastAdmin = errors.New("last admin")
)

// ValidationError reports business-rule failures keyed by input field.
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string {
	return "invalid user input"
}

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
	// LockAdmins returns how many Admins exist and, inside Tx, locks those
	// Users until the transaction ends.
	LockAdmins(ctx context.Context) (int, error)
	// Tx runs fn in one transaction, committing only when fn returns nil.
	// The Store given to fn runs inside that transaction; calling Tx on it fails.
	Tx(ctx context.Context, fn func(Store) error) error
}

// CreateInput describes a new User as an Admin enters it. Password is plain text.
type CreateInput struct {
	Email    string
	Name     string
	Role     Role
	Password string
}

// UpdateInput changes a User as an Admin enters it. A nil field is left
// unchanged; Password is plain text.
type UpdateInput struct {
	Email    *string
	Name     *string
	Role     *Role
	Password *string
}

// Service applies the rules for administering Users.
type Service interface {
	// Create returns *ValidationError when the password breaks policy and
	// ErrEmailTaken when the email is in use.
	Create(ctx context.Context, in CreateInput) (User, error)
	// List returns every User, oldest first.
	List(ctx context.Context) ([]User, error)
	// Update changes the User id on behalf of actorID. It returns
	// ErrSelfManage, *ValidationError when the password breaks policy,
	// ErrNotFound, ErrEmailTaken, or ErrLastAdmin.
	Update(ctx context.Context, actorID, id uuid.UUID, in UpdateInput) (User, error)
	// Delete removes the User id on behalf of actorID. It returns
	// ErrSelfManage, ErrNotFound, or ErrLastAdmin.
	Delete(ctx context.Context, actorID, id uuid.UUID) error
	// ChangeOwnPassword sets the password of the User id, who is acting on
	// their own account. It returns *ValidationError when the password breaks
	// policy, or ErrNotFound.
	ChangeOwnPassword(ctx context.Context, id uuid.UUID, password string) error
}
