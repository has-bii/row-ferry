// Package session owns server-side Session storage.
package session

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/has-bii/row-ferry/backend/internal/module/user"
)

// Lifetime is how long a Session lasts after sign-in. It is never extended.
const Lifetime = 24 * time.Hour

// ErrNotFound means no unexpired Session matches the lookup.
var ErrNotFound = errors.New("session not found")

// Session is proof that a User has signed in. ID is the SHA-256 hash of the
// token the client holds; the token itself is never stored.
type Session struct {
	ID        []byte
	UserID    uuid.UUID
	CreatedAt time.Time
	ExpiresAt time.Time
}

// Holder is the User behind an unexpired Session, with their current Role.
type Holder struct {
	UserID uuid.UUID
	Role   user.Role
}

// CreateParams describes a new Session.
type CreateParams struct {
	ID        []byte
	UserID    uuid.UUID
	ExpiresAt time.Time
}

// Store persists Sessions.
type Store interface {
	Create(ctx context.Context, p CreateParams) (Session, error)
	// GetHolder returns ErrNotFound when no unexpired Session has id.
	GetHolder(ctx context.Context, id []byte) (Holder, error)
	// Delete succeeds even when no Session has id.
	Delete(ctx context.Context, id []byte) error
	DeleteExpiredByUser(ctx context.Context, userID uuid.UUID) error
	// DeleteByUserExcept ends every Session of userID other than keepID.
	DeleteByUserExcept(ctx context.Context, userID uuid.UUID, keepID []byte) error
}

// NewToken returns a random token for the client and the ID to store for it.
func NewToken() (token string, id []byte, err error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", nil, err
	}
	token = base64.RawURLEncoding.EncodeToString(b)
	return token, IDFor(token), nil
}

// IDFor returns the stored ID of token.
func IDFor(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}
