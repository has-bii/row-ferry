package auth

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/has-bii/row-ferry/backend/internal/module/user"
	"github.com/has-bii/row-ferry/backend/internal/platform/httpx"
)

// AuthenticateSession implements httpx.Authenticator.
func (s *Service) AuthenticateSession(ctx context.Context, token string) (httpx.Principal, error) {
	u, err := s.Authenticate(ctx, token)
	if errors.Is(err, ErrNoSession) {
		return httpx.Principal{}, httpx.ErrUnauthenticated
	}
	if err != nil {
		return httpx.Principal{}, err
	}
	return httpx.Principal{UserID: u.ID, IsAdmin: u.Role == user.RoleAdmin, SessionToken: token}, nil
}

// Handlers serves the auth module's HTTP API.
type Handlers struct {
	svc          *Service
	logger       *slog.Logger
	secureCookie bool
	limiter      *signInLimiter
}

// NewHandlers builds the handlers. secureCookie sets the Secure attribute on
// the session cookie and is false only in dev.
func NewHandlers(svc *Service, logger *slog.Logger, secureCookie bool) *Handlers {
	return &Handlers{svc: svc, logger: logger, secureCookie: secureCookie, limiter: newSignInLimiter(svc.now)}
}

// Mount registers the routes on the /api/v1 groups.
func (h *Handlers) Mount(g httpx.Groups) {
	g.Public.POST("/auth/sign-in", h.signIn)
	g.Protected.POST("/auth/sign-out", h.signOut)
	g.Protected.GET("/me", h.me)
	g.Protected.PATCH("/me", h.updateMe)
	g.Protected.PUT("/me/password", h.changePassword)
}

type updateMeRequest struct {
	DisplayName string `json:"displayName"`
}

func (h *Handlers) updateMe(c *gin.Context) {
	var req updateMeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_json", "request body must be a JSON object")
		return
	}
	u, err := h.svc.UpdateDisplayName(c.Request.Context(), httpx.CurrentPrincipal(c).UserID, req.DisplayName)
	if writeValidationError(c, err) {
		return
	}
	if err != nil {
		h.internalError(c, "update me", err)
		return
	}
	c.JSON(http.StatusOK, userResponse{ID: u.ID, Email: u.Email, DisplayName: u.DisplayName, Role: u.Role})
}

type changePasswordRequest struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

func (h *Handlers) changePassword(c *gin.Context) {
	var req changePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_json", "request body must be a JSON object")
		return
	}
	p := httpx.CurrentPrincipal(c)
	err := h.svc.ChangePassword(c.Request.Context(), p.UserID, p.SessionToken, req.CurrentPassword, req.NewPassword)
	switch {
	case errors.Is(err, ErrWrongCurrentPassword):
		httpx.WriteError(c, http.StatusUnprocessableEntity, "wrong_current_password", err.Error())
	case writeValidationError(c, err):
	case err != nil:
		h.internalError(c, "change password", err)
	default:
		c.Status(http.StatusNoContent)
	}
}

type signInRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type userResponse struct {
	ID          int64     `json:"id"`
	Email       string    `json:"email"`
	DisplayName string    `json:"displayName"`
	Role        user.Role `json:"role"`
}

func (h *Handlers) signIn(c *gin.Context) {
	var req signInRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_json", "request body must be a JSON object")
		return
	}
	ip := c.RemoteIP()
	if h.limiter.blocked(req.Email, ip) {
		httpx.WriteError(c, http.StatusTooManyRequests, "too_many_attempts", "too many failed sign-in attempts, try again later")
		return
	}
	sess, err := h.svc.SignIn(c.Request.Context(), req.Email, req.Password)
	if errors.Is(err, ErrInvalidCredentials) {
		h.limiter.fail(req.Email, ip)
		httpx.WriteError(c, http.StatusUnauthorized, "invalid_credentials", ErrInvalidCredentials.Error())
		return
	}
	if err != nil {
		h.internalError(c, "sign in", err)
		return
	}
	h.limiter.reset(req.Email, ip)
	h.setCookie(c, sess.Token, int(SessionLifetime.Seconds()))
	c.Status(http.StatusNoContent)
}

func (h *Handlers) signOut(c *gin.Context) {
	if err := h.svc.SignOut(c.Request.Context(), httpx.CurrentPrincipal(c).SessionToken); err != nil {
		h.internalError(c, "sign out", err)
		return
	}
	h.setCookie(c, "", -1)
	c.Status(http.StatusNoContent)
}

func (h *Handlers) me(c *gin.Context) {
	u, err := h.svc.Authenticate(c.Request.Context(), httpx.CurrentPrincipal(c).SessionToken)
	if err != nil {
		h.internalError(c, "load me", err)
		return
	}
	c.JSON(http.StatusOK, userResponse{ID: u.ID, Email: u.Email, DisplayName: u.DisplayName, Role: u.Role})
}

func (h *Handlers) setCookie(c *gin.Context, value string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     httpx.SessionCookieName,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.secureCookie,
		SameSite: http.SameSiteLaxMode,
	})
}

func writeValidationError(c *gin.Context, err error) bool {
	var verr *user.ValidationError
	if !errors.As(err, &verr) {
		return false
	}
	httpx.WriteValidationError(c, verr.Field, verr.Message)
	return true
}

func (h *Handlers) internalError(c *gin.Context, op string, err error) {
	h.logger.Error(op, "error", err)
	httpx.WriteError(c, http.StatusInternalServerError, "internal_error", "internal server error")
}
