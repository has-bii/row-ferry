// Package apperr defines errors whose Title and Message are safe to show to users.
package apperr

import "net/http"

type Error struct {
	Status  int
	Code    string
	Title   string
	Message string
	Details any
}

func (e *Error) Error() string {
	return e.Code + ": " + e.Message
}

// WithDetails returns a copy of e carrying details; e is not modified.
func (e *Error) WithDetails(details any) *Error {
	cp := *e
	cp.Details = details
	return &cp
}

func newError(status int, code, title, message string) *Error {
	return &Error{Status: status, Code: code, Title: title, Message: message}
}

func BadRequest(code, title, message string) *Error {
	return newError(http.StatusBadRequest, code, title, message)
}

func Unauthorized(code, title, message string) *Error {
	return newError(http.StatusUnauthorized, code, title, message)
}

func Forbidden(code, title, message string) *Error {
	return newError(http.StatusForbidden, code, title, message)
}

func NotFound(code, title, message string) *Error {
	return newError(http.StatusNotFound, code, title, message)
}

func MethodNotAllowed(code, title, message string) *Error {
	return newError(http.StatusMethodNotAllowed, code, title, message)
}

func Conflict(code, title, message string) *Error {
	return newError(http.StatusConflict, code, title, message)
}

func TooManyRequests(code, title, message string) *Error {
	return newError(http.StatusTooManyRequests, code, title, message)
}

func Internal(code, title, message string) *Error {
	return newError(http.StatusInternalServerError, code, title, message)
}

func ServiceUnavailable(code, title, message string) *Error {
	return newError(http.StatusServiceUnavailable, code, title, message)
}

// Validation reports invalid input, keyed by field name.
func Validation(fields map[string]string) *Error {
	return BadRequest("validation_failed", "Invalid input", "Please fix the highlighted fields.").WithDetails(fields)
}

func UnsupportedMediaType(code, title, message string) *Error {
	return newError(http.StatusUnsupportedMediaType, code, title, message)
}
