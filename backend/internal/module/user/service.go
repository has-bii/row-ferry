package user

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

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
	if n := utf8.RuneCountInString(in.Password); n < minPasswordLen || n > maxPasswordLen {
		return User{}, &ValidationError{Fields: map[string]string{
			"password": fmt.Sprintf("Password must be %d to %d characters.", minPasswordLen, maxPasswordLen),
		}}
	}
	hash, err := password.Hash(in.Password)
	if err != nil {
		return User{}, fmt.Errorf("hash password: %w", err)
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

// normalizeEmail returns email trimmed and lowercased, the form Users are stored under.
func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
