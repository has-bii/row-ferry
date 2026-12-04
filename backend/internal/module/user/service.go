package user

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/has-bii/row-ferry/backend/internal/platform/password"
)

const (
	minPasswordLen = 8
	maxPasswordLen = 64
)

type service struct {
	store Store
}

func NewService(store Store) Service {
	return &service{store: store}
}

func (s *service) Create(ctx context.Context, in CreateInput) (User, error) {
	hash, err := hashPassword(in.Password)
	if err != nil {
		return User{}, err
	}
	return s.store.Create(ctx, CreateParams{
		Email:        normalizeEmail(in.Email),
		Name:         strings.TrimSpace(in.Name),
		Role:         in.Role,
		PasswordHash: hash,
	})
}

func (s *service) List(ctx context.Context) ([]User, error) {
	return s.store.List(ctx)
}

func (s *service) Update(ctx context.Context, actorID, id uuid.UUID, in UpdateInput) (User, error) {
	if actorID == id {
		return User{}, ErrSelfManage
	}
	p := UpdateParams{Role: in.Role}
	if in.Password != nil {
		hash, err := hashPassword(*in.Password)
		if err != nil {
			return User{}, err
		}
		p.PasswordHash = &hash
	}
	if in.Email != nil {
		email := normalizeEmail(*in.Email)
		p.Email = &email
	}
	if in.Name != nil {
		name := strings.TrimSpace(*in.Name)
		p.Name = &name
	}
	if in.Role == nil || *in.Role != RoleMember {
		return s.store.UpdateByID(ctx, id, p)
	}
	var updated User
	err := s.store.Tx(ctx, func(tx Store) error {
		if err := ensureNotLastAdmin(ctx, tx, id); err != nil {
			return err
		}
		var err error
		updated, err = tx.UpdateByID(ctx, id, p)
		return err
	})
	return updated, err
}

func (s *service) Delete(ctx context.Context, actorID, id uuid.UUID) error {
	if actorID == id {
		return ErrSelfManage
	}
	return s.store.Tx(ctx, func(tx Store) error {
		if err := ensureNotLastAdmin(ctx, tx, id); err != nil {
			return err
		}
		return tx.DeleteByID(ctx, id)
	})
}

func (s *service) ChangeOwnPassword(ctx context.Context, id uuid.UUID, plain string) error {
	hash, err := hashPassword(plain)
	if err != nil {
		return err
	}
	_, err = s.store.UpdateByID(ctx, id, UpdateParams{PasswordHash: &hash})
	return err
}

func ensureNotLastAdmin(ctx context.Context, tx Store, id uuid.UUID) error {
	admins, err := tx.LockAdmins(ctx)
	if err != nil {
		return err
	}
	target, err := tx.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if target.Role == RoleAdmin && admins <= 1 {
		return ErrLastAdmin
	}
	return nil
}

func hashPassword(plain string) (string, error) {
	if n := utf8.RuneCountInString(plain); n < minPasswordLen || n > maxPasswordLen {
		return "", &ValidationError{Fields: map[string]string{
			"password": fmt.Sprintf("Password must be %d to %d characters.", minPasswordLen, maxPasswordLen),
		}}
	}
	hash, err := password.Hash(plain)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return hash, nil
}

// normalizeEmail returns email trimmed and lowercased, the form Users are stored under.
func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
