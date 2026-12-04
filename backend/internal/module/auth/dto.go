package auth

import (
	"fmt"
	"strings"

	"github.com/has-bii/row-ferry/backend/internal/platform/password"
)

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Validate checks the request's shape and returns messages keyed by JSON
// field, or nil when it is well formed.
func (r LoginRequest) Validate() map[string]string {
	fields := map[string]string{}
	if strings.TrimSpace(r.Email) == "" {
		fields["email"] = "Email is required."
	}
	if r.Password == "" {
		fields["password"] = "Password is required."
	}
	if len(fields) == 0 {
		return nil
	}
	return fields
}

type ChangePasswordRequest struct {
	Password string `json:"password"`
}

// Validate checks the request's shape and returns messages keyed by JSON
// field, or nil when it is well formed.
func (r ChangePasswordRequest) Validate() map[string]string {
	switch {
	case r.Password == "":
		return map[string]string{"password": "Password is required."}
	case !password.ValidLength(r.Password):
		return map[string]string{"password": fmt.Sprintf("Password must be %d to %d characters.", password.MinLen, password.MaxLen)}
	}
	return nil
}
