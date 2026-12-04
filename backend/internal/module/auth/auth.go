// Package auth owns sign-in, sign-out, /me, and identifying Users by Session cookie.
package auth

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/has-bii/row-ferry/backend/internal/module/session"
	"github.com/has-bii/row-ferry/backend/internal/module/user"
)

var (
	// ErrInvalidCredentials means the email and password match no User. It
	// does not say which of the two was wrong.
	ErrInvalidCredentials = errors.New("invalid credentials")
	// ErrUnauthenticated means the token matches no unexpired Session.
	ErrUnauthenticated = errors.New("unauthenticated")
)

// Users is the part of user.Store that auth reads.
type Users interface {
	// GetByEmail ignores letter case and returns user.ErrNotFound when no User has email.
	GetByEmail(ctx context.Context, email string) (user.User, error)
	// GetByID returns user.ErrNotFound when no User has id.
	GetByID(ctx context.Context, id uuid.UUID) (user.User, error)
}

// Passwords is the part of user.Service that auth uses to change a User's own password.
type Passwords interface {
	// ChangeOwnPassword returns *user.ValidationError when the password breaks
	// policy, or user.ErrNotFound.
	ChangeOwnPassword(ctx context.Context, id uuid.UUID, password string) error
}

// SignedIn is the result of a successful sign-in. Token goes to the client
// and is not recoverable later.
type SignedIn struct {
	User      user.User
	Token     string
	ExpiresAt time.Time
}

// Service signs Users in and out and identifies them by Session token.
type Service interface {
	// SignIn starts a 24-hour Session and returns
	// ErrInvalidCredentials when email and password match no User.
	SignIn(ctx context.Context, email, password string) (SignedIn, error)
	// SignOut ends the Session of token. Unknown tokens are ignored.
	SignOut(ctx context.Context, token string) error
	// Authenticate returns ErrUnauthenticated when token matches no unexpired Session.
	Authenticate(ctx context.Context, token string) (session.Holder, error)
	// Me returns the User with id, or ErrUnauthenticated when they no longer exist.
	Me(ctx context.Context, id uuid.UUID) (user.User, error)
	// ChangePassword sets the password of the User id without asking for the
	// current one and leaves their Sessions open. It returns
	// *user.ValidationError when the password breaks policy, or
	// ErrUnauthenticated when the User no longer exists.
	ChangePassword(ctx context.Context, id uuid.UUID, password string) error
}
