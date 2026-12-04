package user

import (
	"errors"

	"github.com/gin-gonic/gin"

	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/apperr"
	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/middleware"
	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/response"
)

var (
	errInvalidJSON = apperr.BadRequest("invalid_json", "Invalid request", "The request body must be valid JSON.")
	errEmailTaken  = apperr.Conflict("email_taken", "Email already in use", "Another user already has this email address.")
	errNotFound    = apperr.NotFound("user_not_found", "User not found", "This user does not exist or was deleted.")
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
	response.Created(c, toUserResponse(u))
}

func (h *Handler) list(c *gin.Context) {
	users, err := h.svc.List(c.Request.Context())
	if err != nil {
		response.Error(c, toAppErr(err))
		return
	}
	response.OK(c, toUserResponses(users))
}

func toAppErr(err error) error {
	var ve *ValidationError
	switch {
	case errors.As(err, &ve):
		return apperr.Validation(ve.Fields)
	case errors.Is(err, ErrEmailTaken):
		return errEmailTaken
	case errors.Is(err, ErrNotFound):
		return errNotFound
	default:
		return err
	}
}
