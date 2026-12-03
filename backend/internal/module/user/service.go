package user

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/has-bii/row-ferry/backend/internal/platform/password"
)

// Service manages Users on behalf of an Admin or the CLI.
type Service struct {
	users Repository
	tx    TxRunner
	now   func() time.Time
}

// NewService builds a Service that reads the current time from now.
func NewService(users Repository, tx TxRunner, now func() time.Time) *Service {
	return &Service{users: users, tx: tx, now: now}
}

// Create validates u and stores it. Errors are *ValidationError or
// ErrDuplicateEmail for bad input.
func (s *Service) Create(ctx context.Context, u NewUser) (User, error) {
	email, err := NormalizeEmail(u.Email)
	if err != nil {
		return User{}, err
	}
	name, err := NormalizeDisplayName(u.DisplayName)
	if err != nil {
		return User{}, err
	}
	if _, err := ParseRole(string(u.Role)); err != nil {
		return User{}, err
	}
	if err := ValidatePassword(u.Password); err != nil {
		return User{}, err
	}
	hash, err := password.Hash(u.Password)
	if err != nil {
		return User{}, fmt.Errorf("hash password: %w", err)
	}
	created, err := s.users.Create(ctx, User{Email: email, DisplayName: name, PasswordHash: hash, Role: u.Role}, s.now())
	if err != nil && !errors.Is(err, ErrDuplicateEmail) {
		return User{}, fmt.Errorf("insert user: %w", err)
	}
	return created, err
}

// List returns every User ordered by id.
func (s *Service) List(ctx context.Context) ([]User, error) {
	users, err := s.users.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	return users, nil
}

// Get returns the User with id, or ErrNotFound.
func (s *Service) Get(ctx context.Context, id int64) (User, error) {
	u, err := s.users.GetByID(ctx, id)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return User{}, fmt.Errorf("get user: %w", err)
	}
	return u, err
}

// Update applies c to the User with id. Errors are *ValidationError,
// ErrDuplicateEmail, ErrNotFound or ErrLastAdmin.
func (s *Service) Update(ctx context.Context, id int64, c Changes) (User, error) {
	if c.Email != nil {
		email, err := NormalizeEmail(*c.Email)
		if err != nil {
			return User{}, err
		}
		c.Email = &email
	}
	if c.DisplayName != nil {
		name, err := NormalizeDisplayName(*c.DisplayName)
		if err != nil {
			return User{}, err
		}
		c.DisplayName = &name
	}
	if c.Role != nil {
		if _, err := ParseRole(string(*c.Role)); err != nil {
			return User{}, err
		}
	}
	removesAdmin := c.Role != nil && *c.Role != RoleAdmin
	var out User
	err := s.change(ctx, id, removesAdmin, func(r Repos, cur User) (err error) {
		if c.Email != nil {
			cur.Email = *c.Email
		}
		if c.DisplayName != nil {
			cur.DisplayName = *c.DisplayName
		}
		if c.Role != nil {
			cur.Role = *c.Role
		}
		out, err = r.Users().UpdateProfile(ctx, cur, s.now())
		return err
	})
	return out, err
}

// Disable blocks the User from signing in and ends all of their Sessions.
// Errors are ErrNotFound or ErrLastAdmin.
func (s *Service) Disable(ctx context.Context, id int64) (User, error) {
	var out User
	err := s.change(ctx, id, true, func(r Repos, cur User) (err error) {
		at := cur.DisabledAt
		if at == nil {
			now := s.now()
			at = &now
		}
		out, err = r.Users().SetDisabledAt(ctx, id, at, s.now())
		if err != nil {
			return err
		}
		return r.Sessions().DeleteForUser(ctx, id)
	})
	return out, err
}

// Enable lets a disabled User sign in again. Errors are ErrNotFound.
func (s *Service) Enable(ctx context.Context, id int64) (User, error) {
	var out User
	err := s.change(ctx, id, false, func(r Repos, _ User) (err error) {
		out, err = r.Users().SetDisabledAt(ctx, id, nil, s.now())
		return err
	})
	return out, err
}

// SetPassword replaces the User's password and ends all of their Sessions.
// Errors are *ValidationError or ErrNotFound.
func (s *Service) SetPassword(ctx context.Context, id int64, plain string) error {
	if err := ValidatePassword(plain); err != nil {
		return err
	}
	hash, err := password.Hash(plain)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	return s.change(ctx, id, false, func(r Repos, _ User) error {
		if err := r.Users().SetPasswordHash(ctx, id, hash, s.now()); err != nil {
			return err
		}
		return r.Sessions().DeleteForUser(ctx, id)
	})
}

// change runs apply on the locked User in one transaction. When removesAdmin
// is set and the User is an active Admin, the change is refused if no other
// active Admin remains. Every active Admin row is locked first, so concurrent
// changes serialise on the check.
func (s *Service) change(ctx context.Context, id int64, removesAdmin bool, apply func(Repos, User) error) error {
	return s.tx.InTx(ctx, func(r Repos) error {
		admins, err := r.Users().LockActiveAdminIDs(ctx)
		if err != nil {
			return fmt.Errorf("lock admins: %w", err)
		}
		cur, err := r.Users().GetByIDForUpdate(ctx, id)
		if errors.Is(err, ErrNotFound) {
			return err
		}
		if err != nil {
			return fmt.Errorf("load user: %w", err)
		}
		if removesAdmin && cur.ActiveAdmin() && len(admins) <= 1 {
			return ErrLastAdmin
		}
		return apply(r, cur)
	})
}
