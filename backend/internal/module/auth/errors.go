package auth

import (
	"errors"
)

var (
	// ErrInvalidCredentials covers an unknown email, a wrong password and a
	// disabled User alike, so callers cannot tell them apart.
	ErrInvalidCredentials = errors.New("invalid email or password")
	// ErrWrongCurrentPassword is returned by ChangePassword when the current
	// password does not match.
	ErrWrongCurrentPassword = errors.New("current password is incorrect")
)
