package errors

import (
	"errors"
	"fmt"
	"net/http"
)

type AppError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Err     error  `json:"-"`
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func (e *AppError) StatusCode() int {
	return e.Code
}

func NewAppError(code int, message string, err error) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// Predefined errors
var (
	ErrNotFound       = NewAppError(http.StatusNotFound, "Resource not found", nil)
	ErrUnauthorized   = NewAppError(http.StatusUnauthorized, "Unauthorized", nil)
	ErrForbidden      = NewAppError(http.StatusForbidden, "Forbidden", nil)
	ErrBadRequest     = NewAppError(http.StatusBadRequest, "Bad request", nil)
	ErrInternalServer = NewAppError(http.StatusInternalServerError, "Internal server error", nil)
	ErrConflict       = NewAppError(http.StatusConflict, "Conflict", nil)
)

// Domain specific errors
var (
	ErrDeviceNotFound     = NewAppError(http.StatusNotFound, "Device not found", nil)
	ErrDeviceOffline      = NewAppError(http.StatusConflict, "Device is offline", nil)
	ErrCommandFailed      = NewAppError(http.StatusInternalServerError, "Command execution failed", nil)
	ErrCommandTimeout     = NewAppError(http.StatusRequestTimeout, "Command execution timeout", nil)
	ErrInvalidCredentials = NewAppError(http.StatusUnauthorized, "Invalid credentials", nil)
	ErrUserExists         = NewAppError(http.StatusConflict, "User already exists", nil)
	ErrInvalidToken       = NewAppError(http.StatusUnauthorized, "Invalid token", nil)
	ErrTokenExpired       = NewAppError(http.StatusUnauthorized, "Token expired", nil)
)

// Helper functions
func IsNotFound(err error) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code == http.StatusNotFound
	}
	return false
}

func IsUnauthorized(err error) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code == http.StatusUnauthorized
	}
	return false
}

func IsForbidden(err error) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code == http.StatusForbidden
	}
	return false
}

func IsBadRequest(err error) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code == http.StatusBadRequest
	}
	return false
}

func IsConflict(err error) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code == http.StatusConflict
	}
	return false
}

func Wrap(err error, message string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", message, err)
}

func Wrapf(err error, format string, args ...interface{}) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf(format+": %w", append(args, err)...)
}