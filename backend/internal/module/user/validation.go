package user

import (
	"fmt"
	"net/mail"
	"strings"
)

const MinPasswordLength = 8

// NormalizeEmail trims email and returns a *ValidationError when it is not a
// bare address.
func NormalizeEmail(email string) (string, error) {
	trimmed := strings.TrimSpace(email)
	addr, err := mail.ParseAddress(trimmed)
	if err != nil || addr.Address != trimmed || !strings.Contains(trimmed, "@") {
		return "", &ValidationError{Field: "email", Message: "email is invalid"}
	}
	return trimmed, nil
}

// NormalizeDisplayName trims name and returns a *ValidationError when it is blank.
func NormalizeDisplayName(name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", &ValidationError{Field: "displayName", Message: "display name is required"}
	}
	return trimmed, nil
}

// ValidatePassword returns a *ValidationError for a password shorter than
// MinPasswordLength characters.
func ValidatePassword(p string) error {
	if len([]rune(p)) < MinPasswordLength {
		return &ValidationError{Field: "password", Message: fmt.Sprintf("password must be at least %d characters", MinPasswordLength)}
	}
	return nil
}
