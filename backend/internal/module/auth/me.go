package auth

import (
	"context"
	"errors"
	"fmt"
	"github.com/has-bii/row-ferry/backend/internal/platform/password"

	"github.com/has-bii/row-ferry/backend/internal/platform/database/dbgen"
)

// ErrWrongCurrentPassword is returned by ChangePassword when the current
// password does not match.
var ErrWrongCurrentPassword = errors.New("current password is incorrect")

// UpdateDisplayName sets the User's display name, trimmed. Errors are
// *ValidationError for a blank name.
func (s *Service) UpdateDisplayName(ctx context.Context, userID int64, displayName string) (User, error) {
	name, err := validateDisplayName(displayName)
	if err != nil {
		return User{}, err
	}
	row, err := s.q.UpdateUserDisplayName(ctx, dbgen.UpdateUserDisplayNameParams{DisplayName: name, Now: timestamptz(s.now()), ID: userID})
	if err != nil {
		return User{}, fmt.Errorf("update display name: %w", err)
	}
	return toUser(row), nil
}

// ChangePassword replaces the User's password and revokes all of the User's
// sessions except the one behind keepToken. Errors are *ValidationError or
// ErrWrongCurrentPassword for bad input.
func (s *Service) ChangePassword(ctx context.Context, userID int64, keepToken, current, next string) error {
	hash, err := s.q.GetUserPasswordHash(ctx, userID)
	if err != nil {
		return fmt.Errorf("load password hash: %w", err)
	}
	ok, err := password.Verify(hash, current)
	if err != nil {
		return fmt.Errorf("verify password: %w", err)
	}
	if !ok {
		return ErrWrongCurrentPassword
	}
	if err := validatePassword(next); err != nil {
		return err
	}
	newHash, err := password.Hash(next)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	return s.inTx(ctx, func(q *dbgen.Queries) error {
		if err := q.UpdateUserPasswordHash(ctx, dbgen.UpdateUserPasswordHashParams{PasswordHash: newHash, Now: timestamptz(s.now()), ID: userID}); err != nil {
			return fmt.Errorf("update password: %w", err)
		}
		if err := q.DeleteOtherSessions(ctx, dbgen.DeleteOtherSessionsParams{UserID: userID, KeepIDHash: hashToken(keepToken)}); err != nil {
			return fmt.Errorf("revoke other sessions: %w", err)
		}
		return nil
	})
}
