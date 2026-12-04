package auth

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/has-bii/row-ferry/backend/internal/module/user"
	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/apperr"
	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/middleware"
	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/response"
	"github.com/has-bii/row-ferry/backend/internal/platform/password"
)

// CookieName is the cookie that carries the Session token.
const CookieName = "rowferry_session"

var (
	errInvalidJSON        = apperr.BadRequest("invalid_json", "Invalid request", "The request body must be valid JSON.")
	errInvalidCredentials = apperr.Unauthorized("invalid_credentials", "Sign-in failed", "The email or password is incorrect.")
	errPasswordPolicy     = apperr.Validation(map[string]string{
		"password": fmt.Sprintf("Password must be %d to %d characters.", password.MinLen, password.MaxLen),
	})
	errUnauthenticated = apperr.Unauthorized("unauthenticated", "Sign in required", "Please sign in to continue.")
)

type Handler struct {
	svc          Service
	secureCookie bool
}

// NewHandler returns a Handler. secureCookie marks the Session cookie
// HTTPS-only; turn it off only for local HTTP development.
func NewHandler(svc Service, secureCookie bool) *Handler {
	return &Handler{svc: svc, secureCookie: secureCookie}
}

// RegisterRoutes mounts sign-in, sign-out, /me, and password change.
func (h *Handler) RegisterRoutes(r gin.IRouter, auth middleware.Authenticator) {
	g := r.Group("/auth")
	g.POST("/login", h.login)
	g.POST("/logout", middleware.RequireAuth(auth), h.logout)
	g.GET("/me", middleware.RequireAuth(auth), h.me)
	g.POST("/password", middleware.RequireAuth(auth), h.changePassword)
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
	token, _ := c.Cookie(CookieName)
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
		Name:     CookieName,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.secureCookie,
		SameSite: http.SameSiteLaxMode,
	})
}

type authenticator struct {
	svc Service
}

// NewAuthenticator identifies Users by the Session cookie.
func NewAuthenticator(svc Service) middleware.Authenticator {
	return authenticator{svc: svc}
}

func (a authenticator) Authenticate(r *http.Request) (middleware.Principal, error) {
	var token string
	if c, err := r.Cookie(CookieName); err == nil {
		token = c.Value
	}
	h, err := a.svc.Authenticate(r.Context(), token)
	if errors.Is(err, ErrUnauthenticated) {
		return middleware.Principal{}, middleware.ErrUnauthenticated
	}
	if err != nil {
		return middleware.Principal{}, err
	}
	return middleware.Principal{UserID: h.UserID, Role: middleware.Role(h.Role)}, nil
}

func toAppErr(err error) error {
	switch {
	case errors.Is(err, password.ErrPolicy):
		return errPasswordPolicy
	case errors.Is(err, ErrInvalidCredentials):
		return errInvalidCredentials
	case errors.Is(err, ErrUnauthenticated):
		return errUnauthenticated
	default:
		return err
	}
}
