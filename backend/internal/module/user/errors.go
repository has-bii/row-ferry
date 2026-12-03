package user

import "errors"

var (
	// ErrNotFound is returned when no User has the requested id or email.
	ErrNotFound = errors.New("user not found")
	// ErrDuplicateEmail is returned when another User already has the email,
	// compared case-insensitively.
	ErrDuplicateEmail = errors.New("a user with this email already exists")
	// ErrLastAdmin is returned when a change would leave no active Admin.
	ErrLastAdmin = errors.New("cannot demote or disable the last active admin")
)

// ValidationError reports input that breaks a User rule.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string { return e.Message }
