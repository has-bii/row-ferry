package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/has-bii/row-ferry/backend/internal/module/session"
	"github.com/has-bii/row-ferry/backend/internal/module/user"
	"github.com/has-bii/row-ferry/backend/internal/platform/password"
)

type service struct {
	users     Users
	sessions  session.Store
	dummyHash string
}

func NewService(users Users, sessions session.Store) Service {
	dummy, err := password.Hash("rowferry-unknown-user")
	if err != nil {
		panic(fmt.Sprintf("hash dummy password: %v", err))
	}
	return &service{users: users, sessions: sessions, dummyHash: dummy}
}

func (s *service) SignIn(ctx context.Context, email, plain string) (SignedIn, error) {
	u, err := s.users.GetByEmail(ctx, strings.TrimSpace(email))
	if errors.Is(err, user.ErrNotFound) {
		if _, err := password.Verify(s.dummyHash, plain); err != nil {
			return SignedIn{}, fmt.Errorf("verify dummy password: %w", err)
		}
		return SignedIn{}, ErrInvalidCredentials
	}
	if err != nil {
		return SignedIn{}, err
	}
	ok, err := password.Verify(u.PasswordHash, plain)
	if err != nil {
		return SignedIn{}, fmt.Errorf("verify password: %w", err)
	}
	if !ok {
		return SignedIn{}, ErrInvalidCredentials
	}

	if err := s.sessions.DeleteExpiredByUser(ctx, u.ID); err != nil {
		return SignedIn{}, err
	}
	token, id, err := session.NewToken()
	if err != nil {
		return SignedIn{}, fmt.Errorf("new session token: %w", err)
	}
	sess, err := s.sessions.Create(ctx, session.CreateParams{ID: id, UserID: u.ID})
	if err != nil {
		return SignedIn{}, err
	}
	return SignedIn{User: u, Token: token, ExpiresAt: sess.ExpiresAt}, nil
}

func (s *service) SignOut(ctx context.Context, token string) error {
	return s.sessions.Delete(ctx, session.IDFor(token))
}

func (s *service) Authenticate(ctx context.Context, token string) (session.Holder, error) {
	if token == "" {
		return session.Holder{}, ErrUnauthenticated
	}
	h, err := s.sessions.GetHolder(ctx, session.IDFor(token))
	if errors.Is(err, session.ErrNotFound) {
		return session.Holder{}, ErrUnauthenticated
	}
	return h, err
}

func (s *service) Me(ctx context.Context, id uuid.UUID) (user.User, error) {
	u, err := s.users.GetByID(ctx, id)
	if errors.Is(err, user.ErrNotFound) {
		return user.User{}, ErrUnauthenticated
	}
	return u, err
}

func (s *service) ChangePassword(ctx context.Context, id uuid.UUID, plain string) error {
	hash, err := password.Hash(plain)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	_, err = s.users.UpdateByID(ctx, id, user.UpdateParams{PasswordHash: &hash})
	if errors.Is(err, user.ErrNotFound) {
		return ErrUnauthenticated
	}
	return err
}
