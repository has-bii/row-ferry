package response

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/apperr"
)

type envelope struct {
	Data any `json:"data"`
}

func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, envelope{Data: data})
}

func Created(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, envelope{Data: data})
}

func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

type errorBody struct {
	Status  int    `json:"status"`
	Code    string `json:"code"`
	Title   string `json:"title"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

// ErrInternal is the generic 500 shown for any failure whose detail must not
// reach the client.
var ErrInternal = apperr.Internal("internal_error", "Something went wrong", "An unexpected error occurred. Please try again.")

// Error writes err as an error envelope. Errors that are not an
// *apperr.Error are logged and reported as a generic 500.
func Error(c *gin.Context, err error) {
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae == nil {
		slog.ErrorContext(c.Request.Context(), "unhandled error", "err", err, "method", c.Request.Method, "path", c.Request.URL.Path)
		ae = ErrInternal
	}
	c.JSON(ae.Status, gin.H{"error": errorBody{
		Status:  ae.Status,
		Code:    ae.Code,
		Title:   ae.Title,
		Message: ae.Message,
		Details: ae.Details,
	}})
}
