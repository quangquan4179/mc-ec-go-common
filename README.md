# Go Common - Shared Package

Shared package cho errors và responses chuẩn cho toàn bộ microservices.

## Installation

```bash
# Trong mỗi service, thêm dependency:
go get github.com/mc-ec/go-common
```

## Usage

### Errors

#### Standard Error Codes

```go
import "github.com/mc-ec/go-common/errors"

// Sử dụng error codes
err := errors.NewAppError(
    errors.ErrCodeUserNotFound,
    "User not found",
)
```

#### Tạo AppError

```go
// Simple error
err := errors.NewAppError(
    errors.ErrCodeInvalidRequest,
    "Invalid email format",
)

// Error with details
err := errors.NewValidationError(
    "Validation failed",
    map[string]string{
        "email": "Invalid email format",
        "password": "Password must be at least 6 characters",
    },
)

// Error wrapping existing error
err := errors.WrapError(
    dbErr,
    errors.ErrCodeInternalError,
    "Failed to save user",
)
```

#### Common Error Constructors

```go
// Internal error
err := errors.NewInternalError("Database connection failed", dbErr)

// Invalid request
err := errors.NewInvalidRequestError("Missing required field: email")

// Validation error
err := errors.NewValidationError("Validation failed", validationDetails)

// Not found
err := errors.NewNotFoundError("User")

// Unauthorized
err := errors.NewUnauthorizedError("Invalid token")

// Forbidden
err := errors.NewForbiddenError("Insufficient permissions")

// Conflict
err := errors.NewConflictError("User already exists")
```

### Responses

#### Success Responses

```go
import "github.com/mc-ec/go-common/response"

// 200 OK
response.OK(c, data)

// 201 Created
response.Created(c, data)

// 204 No Content
response.NoContent(c)

// Paginated response
response.PaginatedResponse(c, data, page, pageSize, total)
```

#### Error Responses

```go
// Tự động convert AppError
response.ErrorResponse(c, err)

// Custom error
response.ErrorResponseWithCode(c, http.StatusBadRequest, errors.ErrCodeInvalidRequest, "Invalid request")

// Error with details
response.ErrorResponseWithDetails(c, http.StatusBadRequest, errors.ErrCodeValidationFailed, "Validation failed", details)

// Convenience methods
response.BadRequest(c, "Invalid email format")
response.Unauthorized(c, "Invalid token")
response.Forbidden(c, "Insufficient permissions")
response.NotFound(c, "User")
response.Conflict(c, "User already exists")
response.InternalError(c, "Database error", err)
response.ValidationError(c, "Validation failed", validationDetails)
```

## Response Format

### Success Response

```json
{
  "success": true,
  "data": {
    "id": "123",
    "email": "user@example.com"
  }
}
```

### Success Response with Pagination

```json
{
  "success": true,
  "data": [...],
  "meta": {
    "page": 1,
    "page_size": 20,
    "total": 100,
    "total_pages": 5
  }
}
```

### Error Response

```json
{
  "success": false,
  "error": {
    "code": "USER_NOT_FOUND",
    "message": "User not found",
    "details": null
  }
}
```

### Error Response with Details

```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_FAILED",
    "message": "Validation failed",
    "details": {
      "email": "Invalid email format",
      "password": "Password must be at least 6 characters"
    }
  }
}
```

## Error Codes

### Common Errors (0xxx)
- `INTERNAL_ERROR`
- `INVALID_REQUEST`
- `VALIDATION_FAILED`
- `NOT_FOUND`
- `UNAUTHORIZED`
- `FORBIDDEN`
- `CONFLICT`
- `TOO_MANY_REQUESTS`
- `SERVICE_UNAVAILABLE`

### Auth Errors (1xxx)
- `USER_ALREADY_EXISTS`
- `INVALID_CREDENTIALS`
- `USER_NOT_FOUND`
- `INVALID_TOKEN`
- `INVALID_REFRESH_TOKEN`
- `TOKEN_EXPIRED`
- `INVALID_EMAIL`
- `INVALID_PASSWORD`
- `INSUFFICIENT_PERMISSIONS`

### Product Errors (2xxx)
- `PRODUCT_NOT_FOUND`
- `PRODUCT_UNAVAILABLE`
- `INVALID_PRODUCT_DATA`
- `CATEGORY_NOT_FOUND`

### Cart Errors (3xxx)
- `CART_NOT_FOUND`
- `CART_ITEM_NOT_FOUND`
- `INVALID_CART_ITEM`
- `CART_EMPTY`

### Checkout Errors (4xxx)
- `CHECKOUT_FAILED`
- `INVALID_SHIPPING_ADDRESS`
- `INVALID_PAYMENT_METHOD`
- `INSUFFICIENT_STOCK`
- `ORDER_NOT_FOUND`

### Payment Errors (5xxx)
- `PAYMENT_FAILED`
- `PAYMENT_METHOD_NOT_FOUND`
- `INVALID_PAYMENT_DATA`
- `PAYMENT_TIMEOUT`

### Inventory Errors (6xxx)
- `INVENTORY_NOT_FOUND`
- `INSUFFICIENT_INVENTORY`
- `INVALID_INVENTORY_DATA`

### Shipping Errors (7xxx)
- `SHIPPING_NOT_FOUND`
- `INVALID_SHIPPING_DATA`
- `SHIPPING_FAILED`

### Shop Errors (8xxx)
- `SHOP_NOT_FOUND`
- `SHOP_ALREADY_EXISTS`
- `INVALID_SHOP_DATA`
- `SHOP_INACTIVE`
- `SHOP_STAFF_NOT_FOUND`

## Example Usage in Handler

```go
func (h *Handler) GetUser(c *gin.Context) {
    userID := c.Param("id")
    
    user, err := h.userRepo.FindByID(c.Request.Context(), userID)
    if err != nil {
        response.ErrorResponse(c, err)
        return
    }
    
    if user == nil {
        response.NotFound(c, "User")
        return
    }
    
    response.OK(c, user)
}
```

## Migration Guide

### Before

```go
c.JSON(http.StatusBadRequest, dto.ErrorResponse{
    Code:    "INVALID_REQUEST",
    Message: err.Error(),
})
```

### After

```go
response.BadRequest(c, "Invalid request")
// or
response.ErrorResponse(c, errors.NewInvalidRequestError("Invalid request"))
```

