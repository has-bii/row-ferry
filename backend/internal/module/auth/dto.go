package auth

import "strings"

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
	if r.Password == "" {
		return map[string]string{"password": "Password is required."}
	}
	return nil
}
