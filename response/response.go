package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/quangquan4179/mc-ec-go-common/errors"
)

// Response represents a standard API response
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrorInfo  `json:"error,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
}

// ErrorInfo represents error information in response
type ErrorInfo struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

// Meta represents metadata in response (pagination, etc.)
type Meta struct {
	Page       int `json:"page,omitempty"`
	PageSize   int `json:"page_size,omitempty"`
	Total      int `json:"total,omitempty"`
	TotalPages int `json:"total_pages,omitempty"`
}

// SuccessResponse sends a success response
func SuccessResponse(c *gin.Context, statusCode int, data interface{}) {
	c.JSON(statusCode, Response{
		Success: true,
		Data:    data,
	})
}

// SuccessResponseWithMeta sends a success response with metadata
func SuccessResponseWithMeta(c *gin.Context, statusCode int, data interface{}, meta *Meta) {
	c.JSON(statusCode, Response{
		Success: true,
		Data:    data,
		Meta:    meta,
	})
}

// ErrorResponse sends an error response
func ErrorResponse(c *gin.Context, err error) {
	appErr := errors.ToAppError(err)
	
	c.JSON(appErr.HTTPStatus, Response{
		Success: false,
		Error: &ErrorInfo{
			Code:    string(appErr.Code),
			Message: appErr.Message,
			Details: appErr.Details,
		},
	})
}

// ErrorResponseWithCode sends an error response with custom code
func ErrorResponseWithCode(c *gin.Context, statusCode int, code errors.ErrorCode, message string) {
	c.JSON(statusCode, Response{
		Success: false,
		Error: &ErrorInfo{
			Code:    string(code),
			Message: message,
		},
	})
}

// ErrorResponseWithDetails sends an error response with details
func ErrorResponseWithDetails(c *gin.Context, statusCode int, code errors.ErrorCode, message string, details interface{}) {
	c.JSON(statusCode, Response{
		Success: false,
		Error: &ErrorInfo{
			Code:    string(code),
			Message: message,
			Details: details,
		},
	})
}

// BadRequest sends a 400 Bad Request response
func BadRequest(c *gin.Context, message string) {
	ErrorResponseWithCode(c, http.StatusBadRequest, errors.ErrCodeInvalidRequest, message)
}

// Unauthorized sends a 401 Unauthorized response
func Unauthorized(c *gin.Context, message string) {
	ErrorResponseWithCode(c, http.StatusUnauthorized, errors.ErrCodeUnauthorized, message)
}

// Forbidden sends a 403 Forbidden response
func Forbidden(c *gin.Context, message string) {
	ErrorResponseWithCode(c, http.StatusForbidden, errors.ErrCodeForbidden, message)
}

// NotFound sends a 404 Not Found response
func NotFound(c *gin.Context, resource string) {
	ErrorResponseWithCode(c, http.StatusNotFound, errors.ErrCodeNotFound, resource+" not found")
}

// Conflict sends a 409 Conflict response
func Conflict(c *gin.Context, message string) {
	ErrorResponseWithCode(c, http.StatusConflict, errors.ErrCodeConflict, message)
}

// InternalError sends a 500 Internal Server Error response
func InternalError(c *gin.Context, message string, err error) {
	appErr := errors.NewInternalError(message, err)
	ErrorResponse(c, appErr)
}

// ValidationError sends a 400 Bad Request response with validation details
func ValidationError(c *gin.Context, message string, details interface{}) {
	ErrorResponseWithDetails(c, http.StatusBadRequest, errors.ErrCodeValidationFailed, message, details)
}

// OK sends a 200 OK response
func OK(c *gin.Context, data interface{}) {
	SuccessResponse(c, http.StatusOK, data)
}

// Created sends a 201 Created response
func Created(c *gin.Context, data interface{}) {
	SuccessResponse(c, http.StatusCreated, data)
}

// NoContent sends a 204 No Content response
func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

// PaginatedResponse sends a paginated response
func PaginatedResponse(c *gin.Context, data interface{}, page, pageSize, total int) {
	totalPages := (total + pageSize - 1) / pageSize
	meta := &Meta{
		Page:       page,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: totalPages,
	}
	SuccessResponseWithMeta(c, http.StatusOK, data, meta)
}

