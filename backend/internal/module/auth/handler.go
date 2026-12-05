package auth

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/has-bii/row-ferry/backend/internal/module/user"
	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/apperr"
	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/middleware"
	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/response"
)

var (
	errInvalidJSON        = apperr.BadRequest("invalid_json", "Invalid request", "The request body must be valid JSON.")
	errInvalidCredentials = apperr.Unauthorized("invalid_credentials", "Sign-in failed", "The email or password is incorrect.")
	errUnauthenticated    = apperr.Unauthorized("unauthenticated", "Sign in required", "Please sign in to continue.")
)

type Handler struct {
	svc          Service
	secureCookie bool
	cookieName   string
}

// NewHandler returns a Handler that keeps the Session token in the cookie
// cookieName. secureCookie marks it HTTPS-only; turn it off only for local
// HTTP development.
func NewHandler(svc Service, secureCookie bool, cookieName string) *Handler {
	return &Handler{svc: svc, secureCookie: secureCookie, cookieName: cookieName}
}

// RegisterRoutes mounts sign-in, sign-out, /me, and password change.
func (h *Handler) RegisterRoutes(r gin.IRouter) {
	g := r.Group("/auth")
	g.POST("/login", h.login)
	g.POST("/logout", middleware.RequireAuth(), h.logout)
	g.GET("/me", middleware.RequireAuth(), h.me)
	g.POST("/password", middleware.RequireAuth(), h.changePassword)
}

func (h *Handler) login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errInvalidJSON)
		return
	}
	if fields := req.Validate(); fields != nil {
		response.Error(c, apperr.Validation(fields))
		return
	}
	signedIn, err := h.svc.SignIn(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		response.Error(c, toAppErr(err))
		return
	}
	h.setCookie(c, signedIn.Token, int(time.Until(signedIn.ExpiresAt).Round(time.Second).Seconds()))
	response.OK(c, user.ToUserResponse(signedIn.User))
}

func (h *Handler) logout(c *gin.Context) {
	token, _ := c.Cookie(h.cookieName)
	if err := h.svc.SignOut(c.Request.Context(), token); err != nil {
		response.Error(c, toAppErr(err))
		return
	}
	h.setCookie(c, "", -1)
	response.NoContent(c)
}

func (h *Handler) me(c *gin.Context) {
	u, err := h.svc.Me(c.Request.Context(), middleware.PrincipalFrom(c).UserID)
	if err != nil {
		response.Error(c, toAppErr(err))
		return
	}
	response.OK(c, user.ToUserResponse(u))
}

func (h *Handler) changePassword(c *gin.Context) {
	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errInvalidJSON)
		return
	}
	if fields := req.Validate(); fields != nil {
		response.Error(c, apperr.Validation(fields))
		return
	}
	if err := h.svc.ChangePassword(c.Request.Context(), middleware.PrincipalFrom(c).UserID, req.Password); err != nil {
		response.Error(c, toAppErr(err))
		return
	}
	response.NoContent(c)
}

func (h *Handler) setCookie(c *gin.Context, value string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     h.cookieName,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.secureCookie,
		SameSite: http.SameSiteLaxMode,
	})
}

func toAppErr(err error) error {
	switch {
	case errors.Is(err, ErrInvalidCredentials):
		return errInvalidCredentials
	case errors.Is(err, ErrUnauthenticated):
		return errUnauthenticated
	default:
		return err
	}
}
