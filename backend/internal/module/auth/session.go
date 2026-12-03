package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/has-bii/row-ferry/backend/internal/module/session"
	"github.com/has-bii/row-ferry/backend/internal/module/user"
	"github.com/has-bii/row-ferry/backend/internal/platform/password"
)

// SessionLifetime is fixed from sign-in; sessions are never renewed.
const SessionLifetime = 24 * time.Hour

// ErrInvalidCredentials covers an unknown email, a wrong password and a
// disabled User alike, so callers cannot tell them apart.
var ErrInvalidCredentials = errors.New("invalid email or password")

// ErrNoSession is session.ErrNoSession.
var ErrNoSession = session.ErrNoSession

// Session is a signed-in User. Token is the opaque secret given to the client.
type Session struct {
	Token     string
	User      user.User
	ExpiresAt time.Time
}

// SignIn checks the credentials and starts a new session.
func (s *Service) SignIn(ctx context.Context, email, plain string) (Session, error) {
	row, err := s.q.GetUserByEmail(ctx, strings.TrimSpace(email))
	if errors.Is(err, pgx.ErrNoRows) {
		_, _ = password.Verify(dummyHash, plain)
		return Session{}, ErrInvalidCredentials
	}
	if err != nil {
		return Session{}, fmt.Errorf("load user: %w", err)
	}
	ok, err := password.Verify(row.PasswordHash, plain)
	if err != nil {
		return Session{}, fmt.Errorf("verify password: %w", err)
	}
	if !ok || row.DisabledAt.Valid {
		return Session{}, ErrInvalidCredentials
	}

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return Session{}, err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	now := s.now()
	expires := now.Add(SessionLifetime)
	if err := s.sessions.Create(ctx, session.Session{
		IDHash:    hashToken(token),
		UserID:    row.ID,
		CreatedAt: now,
		ExpiresAt: expires,
	}); err != nil {
		return Session{}, fmt.Errorf("create session: %w", err)
	}
	return Session{Token: token, User: toUser(row), ExpiresAt: expires}, nil
}

// Authenticate returns the User behind token, or ErrNoSession.
func (s *Service) Authenticate(ctx context.Context, token string) (user.User, error) {
	if token == "" {
		return user.User{}, ErrNoSession
	}
	userID, err := s.sessions.ActiveUserID(ctx, hashToken(token), s.now())
	if errors.Is(err, session.ErrNoSession) {
		return user.User{}, ErrNoSession
	}
	if err != nil {
		return user.User{}, fmt.Errorf("load session: %w", err)
	}
	row, err := s.q.GetUserByID(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return user.User{}, ErrNoSession
	}
	if err != nil {
		return user.User{}, fmt.Errorf("load user: %w", err)
	}
	return toUser(row), nil
}

// SignOut revokes the session behind token.
func (s *Service) SignOut(ctx context.Context, token string) error {
	return s.sessions.Delete(ctx, hashToken(token))
}

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

var dummyHash = func() string {
	h, err := password.Hash("rowferry-timing-equaliser")
	if err != nil {
		panic(err)
	}
	return h
}()
