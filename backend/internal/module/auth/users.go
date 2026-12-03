package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"

	"github.com/has-bii/row-ferry/backend/internal/httpapi"
)

// ErrUserNotFound is returned when no User has the requested id.
var ErrUserNotFound = errors.New("user not found")

// ListUsers returns every User ordered by id.
func (s *Service) ListUsers(ctx context.Context) ([]User, error) {
	rows, err := s.q.ListUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	users := make([]User, len(rows))
	for i, row := range rows {
		users[i] = toUser(row)
	}
	return users, nil
}

// GetUser returns the User with id, or ErrUserNotFound.
func (s *Service) GetUser(ctx context.Context, id int64) (User, error) {
	row, err := s.q.GetUserByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrUserNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("get user: %w", err)
	}
	return toUser(row), nil
}

type adminUserResponse struct {
	ID          int64  `json:"id"`
	Email       string `json:"email"`
	DisplayName string `json:"displayName"`
	Role        Role   `json:"role"`
	Disabled    bool   `json:"disabled"`
}

func toAdminUserResponse(u User) adminUserResponse {
	return adminUserResponse{ID: u.ID, Email: u.Email, DisplayName: u.DisplayName, Role: u.Role, Disabled: u.Disabled}
}

type createUserRequest struct {
	Email       string `json:"email"`
	DisplayName string `json:"displayName"`
	Password    string `json:"password"`
	Role        string `json:"role"`
}

func (h *Handlers) mountUsers(g httpapi.Groups) {
	admin := g.Protected.Group("/users", httpapi.RequireAdmin())
	admin.POST("", h.createUser)
	admin.GET("", h.listUsers)
	admin.GET("/:id", h.getUser)
	h.mountUserManagement(admin)
}

func (h *Handlers) createUser(c *gin.Context) {
	var req createUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpapi.WriteError(c, http.StatusBadRequest, "invalid_json", "request body must be a JSON object")
		return
	}
	u, err := h.svc.CreateUser(c.Request.Context(), NewUser{Email: req.Email, DisplayName: req.DisplayName, Password: req.Password, Role: Role(req.Role)})
	var verr *ValidationError
	switch {
	case errors.As(err, &verr):
		httpapi.WriteError(c, http.StatusUnprocessableEntity, "invalid_"+verr.Field, verr.Message)
	case errors.Is(err, ErrDuplicateEmail):
		httpapi.WriteError(c, http.StatusConflict, "duplicate_email", ErrDuplicateEmail.Error())
	case err != nil:
		h.internalError(c, "create user", err)
	default:
		c.JSON(http.StatusCreated, toAdminUserResponse(u))
	}
}

func (h *Handlers) listUsers(c *gin.Context) {
	users, err := h.svc.ListUsers(c.Request.Context())
	if err != nil {
		h.internalError(c, "list users", err)
		return
	}
	body := make([]adminUserResponse, len(users))
	for i, u := range users {
		body[i] = toAdminUserResponse(u)
	}
	c.JSON(http.StatusOK, body)
}

func (h *Handlers) getUser(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httpapi.WriteError(c, http.StatusNotFound, "user_not_found", ErrUserNotFound.Error())
		return
	}
	u, err := h.svc.GetUser(c.Request.Context(), id)
	if errors.Is(err, ErrUserNotFound) {
		httpapi.WriteError(c, http.StatusNotFound, "user_not_found", ErrUserNotFound.Error())
		return
	}
	if err != nil {
		h.internalError(c, "get user", err)
		return
	}
	c.JSON(http.StatusOK, toAdminUserResponse(u))
}
