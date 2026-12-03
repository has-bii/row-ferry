// Package session owns stored Sessions. It has no service or handler; auth
// and user end and resolve Sessions through Repository.
package session

import (
	"context"
	"errors"
	"time"
)

// ErrNoSession is returned for a missing, unknown, expired or revoked Session,
// or one whose User is disabled.
var ErrNoSession = errors.New("no valid session")

// Session is a stored Session. IDHash is the hash of the client's token; the
// token itself is never stored.
type Session struct {
	IDHash    []byte
	UserID    int64
	CreatedAt time.Time
	ExpiresAt time.Time
}

// Repository stores Sessions.
type Repository interface {
	Create(ctx context.Context, s Session) error
	// ActiveUserID returns the User behind idHash, or ErrNoSession when the
	// Session is unknown, expired at now, or its User is disabled.
	ActiveUserID(ctx context.Context, idHash []byte, now time.Time) (int64, error)
	Delete(ctx context.Context, idHash []byte) error
	DeleteForUser(ctx context.Context, userID int64) error
	DeleteOthersForUser(ctx context.Context, userID int64, keepIDHash []byte) error
}
