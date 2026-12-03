package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/has-bii/row-ferry/backend/internal/httpapi"
	"github.com/has-bii/row-ferry/backend/internal/platform/database/dbgen"
)

// ErrLastAdmin is returned when a change would leave no active Admin.
var ErrLastAdmin = errors.New("cannot demote or disable the last active admin")

// UserChanges lists the fields to change on a User; nil fields stay as they are.
type UserChanges struct {
	Email       *string
	DisplayName *string
	Role        *Role
}

// UpdateUser applies c to the User with id. Errors are *ValidationError,
// ErrDuplicateEmail, ErrUserNotFound or ErrLastAdmin.
func (s *Service) UpdateUser(ctx context.Context, id int64, c UserChanges) (User, error) {
	if c.Email != nil {
		trimmed := strings.TrimSpace(*c.Email)
		if err := validateEmail(trimmed); err != nil {
			return User{}, err
		}
		c.Email = &trimmed
	}
	if c.DisplayName != nil {
		trimmed := strings.TrimSpace(*c.DisplayName)
		if trimmed == "" {
			return User{}, &ValidationError{Field: "displayName", Message: "display name is required"}
		}
		c.DisplayName = &trimmed
	}
	if c.Role != nil {
		if _, err := ParseRole(string(*c.Role)); err != nil {
			return User{}, err
		}
	}
	var out dbgen.User
	err := s.changeUser(ctx, id, func(dbgen.User) bool {
		return c.Role != nil && *c.Role != RoleAdmin
	}, func(q *dbgen.Queries, cur dbgen.User) (err error) {
		p := dbgen.UpdateUserProfileParams{ID: id, Email: cur.Email, DisplayName: cur.DisplayName, Role: cur.Role, Now: timestamptz(s.now())}
		if c.Email != nil {
			p.Email = *c.Email
		}
		if c.DisplayName != nil {
			p.DisplayName = *c.DisplayName
		}
		if c.Role != nil {
			p.Role = dbgen.UserRole(*c.Role)
		}
		out, err = q.UpdateUserProfile(ctx, p)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrDuplicateEmail
		}
		return err
	})
	if err != nil {
		return User{}, err
	}
	return toUser(out), nil
}

// DisableUser blocks the User from signing in and revokes all of their
// sessions. Errors are ErrUserNotFound or ErrLastAdmin.
func (s *Service) DisableUser(ctx context.Context, id int64) (User, error) {
	return s.setDisabled(ctx, id, timestamptz(s.now()))
}

// EnableUser lets a disabled User sign in again. Errors are ErrUserNotFound.
func (s *Service) EnableUser(ctx context.Context, id int64) (User, error) {
	return s.setDisabled(ctx, id, pgtype.Timestamptz{})
}

func (s *Service) setDisabled(ctx context.Context, id int64, at pgtype.Timestamptz) (User, error) {
	var out dbgen.User
	err := s.changeUser(ctx, id, func(dbgen.User) bool { return at.Valid }, func(q *dbgen.Queries, cur dbgen.User) (err error) {
		if cur.DisabledAt.Valid && at.Valid {
			at = cur.DisabledAt
		}
		out, err = q.SetUserDisabledAt(ctx, dbgen.SetUserDisabledAtParams{ID: id, DisabledAt: at, Now: timestamptz(s.now())})
		if err != nil || !at.Valid {
			return err
		}
		return q.DeleteUserSessions(ctx, id)
	})
	if err != nil {
		return User{}, err
	}
	return toUser(out), nil
}

// SetUserPassword replaces the User's password and revokes all of their
// sessions. Errors are *ValidationError or ErrUserNotFound.
func (s *Service) SetUserPassword(ctx context.Context, id int64, password string) error {
	if err := validatePassword(password); err != nil {
		return err
	}
	hash, err := hashPassword(password)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	return s.changeUser(ctx, id, func(dbgen.User) bool { return false }, func(q *dbgen.Queries, _ dbgen.User) error {
		if err := q.UpdateUserPasswordHash(ctx, dbgen.UpdateUserPasswordHashParams{PasswordHash: hash, Now: timestamptz(s.now()), ID: id}); err != nil {
			return err
		}
		return q.DeleteUserSessions(ctx, id)
	})
}

// changeUser runs apply on the locked User in one transaction. When
// removesAdmin reports that the change takes the User out of the active
// Admins, the change is refused if no other active Admin remains. Every
// active Admin row is locked first, so concurrent changes serialise on the
// check.
func (s *Service) changeUser(ctx context.Context, id int64, removesAdmin func(dbgen.User) bool, apply func(*dbgen.Queries, dbgen.User) error) error {
	return s.inTx(ctx, func(q *dbgen.Queries) error {
		admins, err := q.LockActiveAdminIDs(ctx)
		if err != nil {
			return fmt.Errorf("lock admins: %w", err)
		}
		cur, err := q.GetUserByIDForUpdate(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrUserNotFound
		}
		if err != nil {
			return fmt.Errorf("load user: %w", err)
		}
		activeAdmin := cur.Role == dbgen.UserRoleAdmin && !cur.DisabledAt.Valid
		if activeAdmin && len(admins) <= 1 && removesAdmin(cur) {
			return ErrLastAdmin
		}
		return apply(q, cur)
	})
}

type updateUserRequest struct {
	Email       *string `json:"email"`
	DisplayName *string `json:"displayName"`
	Role        *Role   `json:"role"`
}

type setPasswordRequest struct {
	Password string `json:"password"`
}

func (h *Handlers) mountUserManagement(admin *gin.RouterGroup) {
	admin.PATCH("/:id", h.updateUser)
	admin.POST("/:id/disable", h.disableUser)
	admin.POST("/:id/enable", h.enableUser)
	admin.PUT("/:id/password", h.setUserPassword)
}

func (h *Handlers) updateUser(c *gin.Context) {
	id, ok := userIDParam(c)
	if !ok {
		return
	}
	var req updateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpapi.WriteError(c, http.StatusBadRequest, "invalid_json", "request body must be a JSON object")
		return
	}
	u, err := h.svc.UpdateUser(c.Request.Context(), id, UserChanges(req))
	h.writeUserResult(c, "update user", u, err)
}

func (h *Handlers) disableUser(c *gin.Context) {
	if id, ok := userIDParam(c); ok {
		u, err := h.svc.DisableUser(c.Request.Context(), id)
		h.writeUserResult(c, "disable user", u, err)
	}
}

func (h *Handlers) enableUser(c *gin.Context) {
	if id, ok := userIDParam(c); ok {
		u, err := h.svc.EnableUser(c.Request.Context(), id)
		h.writeUserResult(c, "enable user", u, err)
	}
}

func (h *Handlers) setUserPassword(c *gin.Context) {
	id, ok := userIDParam(c)
	if !ok {
		return
	}
	var req setPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpapi.WriteError(c, http.StatusBadRequest, "invalid_json", "request body must be a JSON object")
		return
	}
	if err := h.svc.SetUserPassword(c.Request.Context(), id, req.Password); err != nil {
		h.writeUserResult(c, "set user password", User{}, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func userIDParam(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httpapi.WriteError(c, http.StatusNotFound, "user_not_found", ErrUserNotFound.Error())
		return 0, false
	}
	return id, true
}

func (h *Handlers) writeUserResult(c *gin.Context, op string, u User, err error) {
	var verr *ValidationError
	switch {
	case errors.As(err, &verr):
		httpapi.WriteError(c, http.StatusUnprocessableEntity, "invalid_"+verr.Field, verr.Message)
	case errors.Is(err, ErrUserNotFound):
		httpapi.WriteError(c, http.StatusNotFound, "user_not_found", ErrUserNotFound.Error())
	case errors.Is(err, ErrDuplicateEmail):
		httpapi.WriteError(c, http.StatusConflict, "duplicate_email", ErrDuplicateEmail.Error())
	case errors.Is(err, ErrLastAdmin):
		httpapi.WriteError(c, http.StatusConflict, "last_admin", ErrLastAdmin.Error())
	case err != nil:
		h.internalError(c, op, err)
	default:
		c.JSON(http.StatusOK, toAdminUserResponse(u))
	}
}
