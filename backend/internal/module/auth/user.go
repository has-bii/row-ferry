package auth

import (
	"context"
	"errors"
	"fmt"
	"github.com/has-bii/row-ferry/backend/internal/platform/password"
	"net/mail"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/has-bii/row-ferry/backend/internal/module/session"
	"github.com/has-bii/row-ferry/backend/internal/platform/database/dbgen"
)

// Role is what a User is allowed to manage.
type Role string

const (
	RoleAdmin  Role = "admin"
	RoleMember Role = "member"
)

// ParseRole accepts "admin" or "member".
func ParseRole(s string) (Role, error) {
	switch r := Role(s); r {
	case RoleAdmin, RoleMember:
		return r, nil
	}
	return "", &ValidationError{Field: "role", Message: "role must be admin or member"}
}

const MinPasswordLength = 8

// User is a person who signs in to RowFerry.
type User struct {
	ID          int64
	Email       string
	DisplayName string
	Role        Role
	Disabled    bool
}

// NewUser is the input for creating a User.
type NewUser struct {
	Email       string
	DisplayName string
	Password    string
	Role        Role
}

// ValidationError reports input that breaks a User rule.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

// ErrDuplicateEmail is returned when another User already has the email,
// compared case-insensitively.
var ErrDuplicateEmail = errors.New("a user with this email already exists")

// Service is the auth module's entry point, shared by HTTP handlers and the CLI.
type Service struct {
	db       DB
	q        *dbgen.Queries
	sessions session.Repository
	now      func() time.Time
}

type txScope struct {
	*dbgen.Queries
	sessions session.Repository
}

// DB is a connection pool that can also start transactions, such as *pgxpool.Pool.
type DB interface {
	dbgen.DBTX
	Begin(ctx context.Context) (pgx.Tx, error)
}

// NewService builds a Service that reads the current time from now.
func NewService(db DB, now func() time.Time) *Service {
	return &Service{db: db, q: dbgen.New(db), sessions: session.NewPostgresRepository(db), now: now}
}

func (s *Service) inTx(ctx context.Context, fn func(q *txScope) error) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(&txScope{Queries: s.q.WithTx(tx), sessions: session.NewPostgresRepository(tx)}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// CreateUser validates u and stores it. Errors are *ValidationError or
// ErrDuplicateEmail for bad input.
func (s *Service) CreateUser(ctx context.Context, u NewUser) (User, error) {
	email := strings.TrimSpace(u.Email)
	if err := validateEmail(email); err != nil {
		return User{}, err
	}
	name, err := validateDisplayName(u.DisplayName)
	if err != nil {
		return User{}, err
	}
	if _, err := ParseRole(string(u.Role)); err != nil {
		return User{}, err
	}
	if err := validatePassword(u.Password); err != nil {
		return User{}, err
	}
	hash, err := password.Hash(u.Password)
	if err != nil {
		return User{}, fmt.Errorf("hash password: %w", err)
	}
	row, err := s.q.CreateUser(ctx, dbgen.CreateUserParams{
		Email:        email,
		DisplayName:  name,
		PasswordHash: hash,
		Role:         dbgen.UserRole(u.Role),
		Now:          timestamptz(s.now()),
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return User{}, ErrDuplicateEmail
		}
		return User{}, fmt.Errorf("insert user: %w", err)
	}
	return toUser(row), nil
}

func validateEmail(email string) error {
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || !strings.Contains(email, "@") {
		return &ValidationError{Field: "email", Message: "email is invalid"}
	}
	return nil
}

func validateDisplayName(name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", &ValidationError{Field: "displayName", Message: "display name is required"}
	}
	return trimmed, nil
}

func validatePassword(p string) error {
	if len([]rune(p)) < MinPasswordLength {
		return &ValidationError{Field: "password", Message: fmt.Sprintf("password must be at least %d characters", MinPasswordLength)}
	}
	return nil
}

func toUser(row dbgen.User) User {
	return User{ID: row.ID, Email: row.Email, DisplayName: row.DisplayName, Role: Role(row.Role), Disabled: row.DisabledAt.Valid}
}

func timestamptz(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}
