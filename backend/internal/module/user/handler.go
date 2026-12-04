package user

import (
	"errors"
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/apperr"
	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/middleware"
	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/response"
	"github.com/has-bii/row-ferry/backend/internal/platform/password"
)

var (
	errInvalidJSON    = apperr.BadRequest("invalid_json", "Invalid request", "The request body must be valid JSON.")
	errEmailTaken     = apperr.Conflict("email_taken", "Email already in use", "Another user already has this email address.")
	errNotFound       = apperr.NotFound("user_not_found", "User not found", "This user does not exist or was deleted.")
	errInvalidID      = apperr.BadRequest("invalid_user_id", "Invalid user ID", "The user ID in the address is not valid.")
	errSelfManage     = apperr.Forbidden("self_manage_forbidden", "Not allowed on your own account", "You cannot change or delete your own account here.")
	errEmptyUpdate    = apperr.BadRequest("empty_update", "Nothing to update", "Provide at least one field to change.")
	errLastAdmin      = apperr.Conflict("last_admin", "Last Admin", "RowFerry must keep at least one Admin.")
	errPasswordPolicy = apperr.Validation(map[string]string{
		"password": fmt.Sprintf("Password must be %d to %d characters.", password.MinLen, password.MaxLen),
	})
)

type Handler struct {
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

// RegisterRoutes mounts the User administration routes, all Admin-only.
func (h *Handler) RegisterRoutes(r gin.IRouter, auth middleware.Authenticator) {
	users := r.Group("/users", middleware.RequireAuth(auth), middleware.RequireAdmin())
	users.GET("", h.list)
	users.POST("", h.create)
	users.PATCH("/:id", h.update)
	users.DELETE("/:id", h.delete)
}

func (h *Handler) create(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errInvalidJSON)
		return
	}
	if fields := req.Validate(); fields != nil {
		response.Error(c, apperr.Validation(fields))
		return
	}
	u, err := h.svc.Create(c.Request.Context(), req.toInput())
	if err != nil {
		response.Error(c, toAppErr(err))
		return
	}
	response.Created(c, ToUserResponse(u))
}

func (h *Handler) list(c *gin.Context) {
	users, err := h.svc.List(c.Request.Context())
	if err != nil {
		response.Error(c, toAppErr(err))
		return
	}
	response.OK(c, toUserResponses(users))
}

func (h *Handler) update(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errInvalidJSON)
		return
	}
	if req.isEmpty() {
		response.Error(c, errEmptyUpdate)
		return
	}
	if fields := req.Validate(); fields != nil {
		response.Error(c, apperr.Validation(fields))
		return
	}
	actor := middleware.PrincipalFrom(c).UserID
	u, err := h.svc.Update(c.Request.Context(), actor, id, req.toInput())
	if err != nil {
		response.Error(c, toAppErr(err))
		return
	}
	response.OK(c, ToUserResponse(u))
}

func (h *Handler) delete(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	actor := middleware.PrincipalFrom(c).UserID
	if err := h.svc.Delete(c.Request.Context(), actor, id); err != nil {
		response.Error(c, toAppErr(err))
		return
	}
	response.NoContent(c)
}

func pathID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, errInvalidID)
		return uuid.Nil, false
	}
	return id, true
}

func toAppErr(err error) error {
	switch {
	case errors.Is(err, password.ErrPolicy):
		return errPasswordPolicy
	case errors.Is(err, ErrEmailTaken):
		return errEmailTaken
	case errors.Is(err, ErrNotFound):
		return errNotFound
	case errors.Is(err, ErrSelfManage):
		return errSelfManage
	case errors.Is(err, ErrLastAdmin):
		return errLastAdmin
	default:
		return err
	}
}
