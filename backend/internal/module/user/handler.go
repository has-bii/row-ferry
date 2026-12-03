package user

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/has-bii/row-ferry/backend/internal/platform/httpx"
	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/middleware"
)

// Handler serves admin User management under /users.
type Handler struct {
	svc    *Service
	logger *slog.Logger
}

// NewHandler builds the handler.
func NewHandler(svc *Service, logger *slog.Logger) *Handler {
	return &Handler{svc: svc, logger: logger}
}

// Mount registers the routes on the /api/v1 groups.
func (h *Handler) Mount(g httpx.Groups) {
	admin := g.Protected.Group("/users", middleware.RequireAdmin())
	admin.POST("", h.create)
	admin.GET("", h.list)
	admin.GET("/:id", h.get)
	admin.PATCH("/:id", h.update)
	admin.POST("/:id/disable", h.disable)
	admin.POST("/:id/enable", h.enable)
	admin.PUT("/:id/password", h.setPassword)
}

func (h *Handler) create(c *gin.Context) {
	var req createRequest
	if !bindJSON(c, &req) {
		return
	}
	u, err := h.svc.Create(c.Request.Context(), NewUser{Email: req.Email, DisplayName: req.DisplayName, Password: req.Password, Role: Role(req.Role)})
	if err != nil {
		h.writeError(c, "create user", err)
		return
	}
	c.JSON(http.StatusCreated, toResponse(u))
}

func (h *Handler) list(c *gin.Context) {
	users, err := h.svc.List(c.Request.Context())
	if err != nil {
		h.writeError(c, "list users", err)
		return
	}
	body := make([]userResponse, len(users))
	for i, u := range users {
		body[i] = toResponse(u)
	}
	c.JSON(http.StatusOK, body)
}

func (h *Handler) get(c *gin.Context) {
	if id, ok := idParam(c); ok {
		u, err := h.svc.Get(c.Request.Context(), id)
		h.writeUser(c, "get user", u, err)
	}
}

func (h *Handler) update(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var req updateRequest
	if !bindJSON(c, &req) {
		return
	}
	u, err := h.svc.Update(c.Request.Context(), id, Changes(req))
	h.writeUser(c, "update user", u, err)
}

func (h *Handler) disable(c *gin.Context) {
	if id, ok := idParam(c); ok {
		u, err := h.svc.Disable(c.Request.Context(), id)
		h.writeUser(c, "disable user", u, err)
	}
}

func (h *Handler) enable(c *gin.Context) {
	if id, ok := idParam(c); ok {
		u, err := h.svc.Enable(c.Request.Context(), id)
		h.writeUser(c, "enable user", u, err)
	}
}

func (h *Handler) setPassword(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var req setPasswordRequest
	if !bindJSON(c, &req) {
		return
	}
	if err := h.svc.SetPassword(c.Request.Context(), id, req.Password); err != nil {
		h.writeError(c, "set user password", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func bindJSON(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_json", "request body must be a JSON object")
		return false
	}
	return true
}

func idParam(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httpx.WriteError(c, http.StatusNotFound, "user_not_found", ErrNotFound.Error())
		return 0, false
	}
	return id, true
}

func (h *Handler) writeUser(c *gin.Context, op string, u User, err error) {
	if err != nil {
		h.writeError(c, op, err)
		return
	}
	c.JSON(http.StatusOK, toResponse(u))
}

func (h *Handler) writeError(c *gin.Context, op string, err error) {
	var verr *ValidationError
	switch {
	case errors.As(err, &verr):
		httpx.WriteValidationError(c, verr.Field, verr.Message)
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(c, http.StatusNotFound, "user_not_found", ErrNotFound.Error())
	case errors.Is(err, ErrDuplicateEmail):
		httpx.WriteError(c, http.StatusConflict, "duplicate_email", ErrDuplicateEmail.Error())
	case errors.Is(err, ErrLastAdmin):
		httpx.WriteError(c, http.StatusConflict, "last_admin", ErrLastAdmin.Error())
	default:
		h.logger.Error(op, "error", err)
		httpx.WriteError(c, http.StatusInternalServerError, "internal_error", "internal server error")
	}
}
