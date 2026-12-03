package auth

import (
	"time"

	"github.com/has-bii/row-ferry/backend/internal/module/user"
)

// SignedIn is a signed-in User. Token is the opaque secret given to the client.
type SignedIn struct {
	Token     string
	User      user.User
	ExpiresAt time.Time
}
