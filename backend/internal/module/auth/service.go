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

	"github.com/has-bii/row-ferry/backend/internal/module/session"
	"github.com/has-bii/row-ferry/backend/internal/module/user"
	"github.com/has-bii/row-ferry/backend/internal/platform/httpx"
	"github.com/has-bii/row-ferry/backend/internal/platform/password"
)

// SessionLifetime is fixed from sign-in; sessions are never renewed.
const SessionLifetime = 24 * time.Hour

// Service is the auth module's entry point for sign-in, Session
// authentication and /me.
type Service struct {
	users    user.Repository
	sessions session.Repository
	tx       user.TxRunner
	now      func() time.Time
}

// NewService builds a Service that reads the current time from now.
func NewService(users user.Repository, sessions session.Repository, tx user.TxRunner, now func() time.Time) *Service {
	return &Service{users: users, sessions: sessions, tx: tx, now: now}
}

// SignIn checks the credentials and starts a new session.
func (s *Service) SignIn(ctx context.Context, email, plain string) (SignedIn, error) {
	u, err := s.users.GetByEmail(ctx, strings.TrimSpace(email))
	if errors.Is(err, user.ErrNotFound) {
		_, _ = password.Verify(dummyHash, plain)
		return SignedIn{}, ErrInvalidCredentials
	}
	if err != nil {
		return SignedIn{}, fmt.Errorf("load user: %w", err)
	}
	ok, err := password.Verify(u.PasswordHash, plain)
	if err != nil {
		return SignedIn{}, fmt.Errorf("verify password: %w", err)
	}
	if !ok || u.Disabled() {
		return SignedIn{}, ErrInvalidCredentials
	}

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return SignedIn{}, err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	now := s.now()
	expires := now.Add(SessionLifetime)
	if err := s.sessions.Create(ctx, session.Session{
		IDHash:    hashToken(token),
		UserID:    u.ID,
		CreatedAt: now,
		ExpiresAt: expires,
	}); err != nil {
		return SignedIn{}, fmt.Errorf("create session: %w", err)
	}
	return SignedIn{Token: token, User: u, ExpiresAt: expires}, nil
}

// Authenticate returns the User behind token, or session.ErrNoSession.
func (s *Service) Authenticate(ctx context.Context, token string) (user.User, error) {
	if token == "" {
		return user.User{}, session.ErrNoSession
	}
	userID, err := s.sessions.ActiveUserID(ctx, hashToken(token), s.now())
	if errors.Is(err, session.ErrNoSession) {
		return user.User{}, session.ErrNoSession
	}
	if err != nil {
		return user.User{}, fmt.Errorf("load session: %w", err)
	}
	u, err := s.users.GetByID(ctx, userID)
	if errors.Is(err, user.ErrNotFound) {
		return user.User{}, session.ErrNoSession
	}
	if err != nil {
		return user.User{}, fmt.Errorf("load user: %w", err)
	}
	return u, nil
}

// AuthenticateSession implements httpx.Authenticator.
func (s *Service) AuthenticateSession(ctx context.Context, token string) (httpx.Principal, error) {
	u, err := s.Authenticate(ctx, token)
	if errors.Is(err, session.ErrNoSession) {
		return httpx.Principal{}, httpx.ErrUnauthenticated
	}
	if err != nil {
		return httpx.Principal{}, err
	}
	return httpx.Principal{UserID: u.ID, IsAdmin: u.Role == user.RoleAdmin, SessionToken: token}, nil
}

// SignOut revokes the session behind token.
func (s *Service) SignOut(ctx context.Context, token string) error {
	return s.sessions.Delete(ctx, hashToken(token))
}

// UpdateDisplayName sets the User's display name, trimmed. Errors are
// *user.ValidationError for a blank name.
func (s *Service) UpdateDisplayName(ctx context.Context, userID int64, displayName string) (user.User, error) {
	name, err := user.NormalizeDisplayName(displayName)
	if err != nil {
		return user.User{}, err
	}
	u, err := s.users.UpdateDisplayName(ctx, userID, name, s.now())
	if err != nil {
		return user.User{}, fmt.Errorf("update display name: %w", err)
	}
	return u, nil
}

// ChangePassword replaces the User's password and revokes all of the User's
// sessions except the one behind keepToken. Errors are *user.ValidationError
// or ErrWrongCurrentPassword for bad input.
func (s *Service) ChangePassword(ctx context.Context, userID int64, keepToken, current, next string) error {
	return s.tx.InTx(ctx, func(r user.Repos) error {
		u, err := r.Users().GetByIDForUpdate(ctx, userID)
		if err != nil {
			return fmt.Errorf("load user: %w", err)
		}
		ok, err := password.Verify(u.PasswordHash, current)
		if err != nil {
			return fmt.Errorf("verify password: %w", err)
		}
		if !ok {
			return ErrWrongCurrentPassword
		}
		if err := user.ValidatePassword(next); err != nil {
			return err
		}
		newHash, err := password.Hash(next)
		if err != nil {
			return fmt.Errorf("hash password: %w", err)
		}
		if err := r.Users().SetPasswordHash(ctx, userID, newHash, s.now()); err != nil {
			return fmt.Errorf("update password: %w", err)
		}
		if err := r.Sessions().DeleteOthersForUser(ctx, userID, hashToken(keepToken)); err != nil {
			return fmt.Errorf("revoke other sessions: %w", err)
		}
		return nil
	})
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
