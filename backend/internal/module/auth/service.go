package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/has-bii/row-ferry/backend/internal/module/session"
	"github.com/has-bii/row-ferry/backend/internal/module/user"
	"github.com/has-bii/row-ferry/backend/internal/platform/password"
)

type service struct {
	users     Users
	sessions  session.Store
	now       func() time.Time
	dummyHash string
}

// NewService returns a Service that reads the time from now.
func NewService(users Users, sessions session.Store, now func() time.Time) Service {
	dummy, err := password.Hash("rowferry-unknown-user")
	if err != nil {
		panic(fmt.Sprintf("hash dummy password: %v", err))
	}
	return &service{users: users, sessions: sessions, now: now, dummyHash: dummy}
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
	sess, err := s.sessions.Create(ctx, session.CreateParams{ID: id, UserID: u.ID, ExpiresAt: s.now().Add(session.Lifetime)})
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
