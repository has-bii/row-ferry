package user

import (
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/has-bii/row-ferry/backend/internal/platform/password"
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
	checkEmail(fields, r.Email)
	checkName(fields, r.Name)
	checkRole(fields, r.Role)
	checkPassword(fields, r.Password)
	if len(fields) == 0 {
		return nil
	}
	return fields
}

// UpdateUserRequest changes only the fields present in the body.
type UpdateUserRequest struct {
	Email    *string `json:"email"`
	Name     *string `json:"name"`
	Role     *Role   `json:"role"`
	Password *string `json:"password"`
}

func (r UpdateUserRequest) isEmpty() bool {
	return r.Email == nil && r.Name == nil && r.Role == nil && r.Password == nil
}

// Validate checks each present field the way CreateUserRequest does and
// returns messages keyed by JSON field, or nil when it is well formed.
func (r UpdateUserRequest) Validate() map[string]string {
	fields := map[string]string{}
	if r.Email != nil {
		checkEmail(fields, *r.Email)
	}
	if r.Name != nil {
		checkName(fields, *r.Name)
	}
	if r.Role != nil {
		checkRole(fields, *r.Role)
	}
	if r.Password != nil {
		checkPassword(fields, *r.Password)
	}
	if len(fields) == 0 {
		return nil
	}
	return fields
}

func (r UpdateUserRequest) toInput() UpdateInput {
	return UpdateInput{Email: r.Email, Name: r.Name, Role: r.Role, Password: r.Password}
}

func checkEmail(fields map[string]string, raw string) {
	email := strings.TrimSpace(raw)
	if email == "" {
		fields["email"] = "Email is required."
	} else if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email {
		fields["email"] = "Enter a valid email address."
	}
}

func checkName(fields map[string]string, name string) {
	if strings.TrimSpace(name) == "" {
		fields["name"] = "Name is required."
	}
}

func checkRole(fields map[string]string, role Role) {
	if role != RoleAdmin && role != RoleMember {
		fields["role"] = "Role must be admin or member."
	}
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

// ToUserResponse is the wire form of u, shared by every endpoint that returns a User.
func ToUserResponse(u User) UserResponse {
	return UserResponse{ID: u.ID, Email: u.Email, Name: u.Name, Role: u.Role, CreatedAt: u.CreatedAt}
}

func toUserResponses(users []User) []UserResponse {
	out := make([]UserResponse, len(users))
	for i, u := range users {
		out[i] = ToUserResponse(u)
	}
	return out
}

func checkPassword(fields map[string]string, p string) {
	switch {
	case p == "":
		fields["password"] = "Password is required."
	case !password.ValidLength(p):
		fields["password"] = fmt.Sprintf("Password must be %d to %d characters.", password.MinLen, password.MaxLen)
	}
}
