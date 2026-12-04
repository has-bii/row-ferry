package user

import (
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"
)

type CreateUserRequest struct {
	Email    string `json:"email"`
	Name     string `json:"name"`
	Role     Role   `json:"role"`
	Password string `json:"password"`
}

// Validate checks the request's shape and returns messages keyed by JSON
// field, or nil when it is well formed.
func (r CreateUserRequest) Validate() map[string]string {
	fields := map[string]string{}
	email := strings.TrimSpace(r.Email)
	if email == "" {
		fields["email"] = "Email is required."
	} else if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email {
		fields["email"] = "Enter a valid email address."
	}
	if strings.TrimSpace(r.Name) == "" {
		fields["name"] = "Name is required."
	}
	if r.Role != RoleAdmin && r.Role != RoleMember {
		fields["role"] = "Role must be admin or member."
	}
	if r.Password == "" {
		fields["password"] = "Password is required."
	}
	if len(fields) == 0 {
		return nil
	}
	return fields
}

func (r CreateUserRequest) toInput() CreateInput {
	return CreateInput{Email: r.Email, Name: r.Name, Role: r.Role, Password: r.Password}
}

type UserResponse struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Role      Role      `json:"role"`
	CreatedAt time.Time `json:"createdAt"`
}

func toUserResponse(u User) UserResponse {
	return UserResponse{ID: u.ID, Email: u.Email, Name: u.Name, Role: u.Role, CreatedAt: u.CreatedAt}
}

func toUserResponses(users []User) []UserResponse {
	out := make([]UserResponse, len(users))
	for i, u := range users {
		out[i] = toUserResponse(u)
	}
	return out
}
