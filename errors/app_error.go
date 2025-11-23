package errors

import (
	"fmt"
	"net/http"
)

// AppError represents an application error with code, message, and details
type AppError struct {
	Code       ErrorCode   `json:"code"`
	Message    string      `json:"message"`
	Details    interface{} `json:"details,omitempty"`
	HTTPStatus int         `json:"-"`
	Err        error       `json:"-"`
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// Unwrap returns the underlying error
func (e *AppError) Unwrap() error {
	return e.Err
}

// NewAppError creates a new AppError
func NewAppError(code ErrorCode, message string) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		HTTPStatus: code.GetHTTPStatus(),
	}
}

// NewAppErrorWithDetails creates a new AppError with details
func NewAppErrorWithDetails(code ErrorCode, message string, details interface{}) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		Details:    details,
		HTTPStatus: code.GetHTTPStatus(),
	}
}

// NewAppErrorWithError creates a new AppError wrapping an existing error
func NewAppErrorWithError(code ErrorCode, message string, err error) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		HTTPStatus: code.GetHTTPStatus(),
		Err:        err,
	}
}

// WrapError wraps an existing error into an AppError
func WrapError(err error, code ErrorCode, message string) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		HTTPStatus: code.GetHTTPStatus(),
		Err:        err,
	}
}

// IsAppError checks if an error is an AppError
func IsAppError(err error) bool {
	_, ok := err.(*AppError)
	return ok
}

// ToAppError converts an error to AppError
func ToAppError(err error) *AppError {
	if appErr, ok := err.(*AppError); ok {
		return appErr
	}
	return NewAppErrorWithError(ErrCodeInternalError, "Internal server error", err)
}

// Common error constructors

// NewInternalError creates an internal server error
func NewInternalError(message string, err error) *AppError {
	return NewAppErrorWithError(ErrCodeInternalError, message, err)
}

// NewInvalidRequestError creates an invalid request error
func NewInvalidRequestError(message string) *AppError {
	return NewAppError(ErrCodeInvalidRequest, message)
}

// NewValidationError creates a validation error with details
func NewValidationError(message string, details interface{}) *AppError {
	return NewAppErrorWithDetails(ErrCodeValidationFailed, message, details)
}

// NewNotFoundError creates a not found error
func NewNotFoundError(resource string) *AppError {
	return NewAppError(ErrCodeNotFound, fmt.Sprintf("%s not found", resource))
}

// NewUnauthorizedError creates an unauthorized error
func NewUnauthorizedError(message string) *AppError {
	return NewAppError(ErrCodeUnauthorized, message)
}

// NewForbiddenError creates a forbidden error
func NewForbiddenError(message string) *AppError {
	return NewAppError(ErrCodeForbidden, message)
}

// NewConflictError creates a conflict error
func NewConflictError(message string) *AppError {
	return NewAppError(ErrCodeConflict, message)
}

// GetHTTPStatus returns the HTTP status code for an error
func GetHTTPStatus(err error) int {
	if appErr, ok := err.(*AppError); ok {
		if appErr.HTTPStatus != 0 {
			return appErr.HTTPStatus
		}
		return appErr.Code.GetHTTPStatus()
	}
	return http.StatusInternalServerError
}

