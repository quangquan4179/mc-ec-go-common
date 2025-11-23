package errors

// ErrorCode represents a standardized error code
type ErrorCode string

// Standard Error Codes for all services
const (
	// Common errors (0xxx)
	ErrCodeInternalError      ErrorCode = "INTERNAL_ERROR"
	ErrCodeInvalidRequest     ErrorCode = "INVALID_REQUEST"
	ErrCodeValidationFailed   ErrorCode = "VALIDATION_FAILED"
	ErrCodeNotFound           ErrorCode = "NOT_FOUND"
	ErrCodeUnauthorized       ErrorCode = "UNAUTHORIZED"
	ErrCodeForbidden          ErrorCode = "FORBIDDEN"
	ErrCodeConflict           ErrorCode = "CONFLICT"
	ErrCodeTooManyRequests    ErrorCode = "TOO_MANY_REQUESTS"
	ErrCodeServiceUnavailable ErrorCode = "SERVICE_UNAVAILABLE"

	// Auth errors (1xxx)
	ErrCodeUserAlreadyExists       ErrorCode = "USER_ALREADY_EXISTS"
	ErrCodeInvalidCredentials      ErrorCode = "INVALID_CREDENTIALS"
	ErrCodeUserNotFound            ErrorCode = "USER_NOT_FOUND"
	ErrCodeInvalidToken            ErrorCode = "INVALID_TOKEN"
	ErrCodeInvalidRefreshToken     ErrorCode = "INVALID_REFRESH_TOKEN"
	ErrCodeTokenExpired            ErrorCode = "TOKEN_EXPIRED"
	ErrCodeInvalidEmail            ErrorCode = "INVALID_EMAIL"
	ErrCodeInvalidPassword         ErrorCode = "INVALID_PASSWORD"
	ErrCodeInsufficientPermissions ErrorCode = "INSUFFICIENT_PERMISSIONS"

	// Product errors (2xxx)
	ErrCodeProductNotFound    ErrorCode = "PRODUCT_NOT_FOUND"
	ErrCodeProductUnavailable ErrorCode = "PRODUCT_UNAVAILABLE"
	ErrCodeInvalidProductData ErrorCode = "INVALID_PRODUCT_DATA"
	ErrCodeCategoryNotFound   ErrorCode = "CATEGORY_NOT_FOUND"

	// Cart errors (3xxx)
	ErrCodeCartNotFound     ErrorCode = "CART_NOT_FOUND"
	ErrCodeCartItemNotFound ErrorCode = "CART_ITEM_NOT_FOUND"
	ErrCodeInvalidCartItem  ErrorCode = "INVALID_CART_ITEM"
	ErrCodeCartEmpty        ErrorCode = "CART_EMPTY"

	// Checkout errors (4xxx)
	ErrCodeCheckoutFailed         ErrorCode = "CHECKOUT_FAILED"
	ErrCodeInvalidShippingAddress ErrorCode = "INVALID_SHIPPING_ADDRESS"
	ErrCodeInvalidPaymentMethod   ErrorCode = "INVALID_PAYMENT_METHOD"
	ErrCodeInsufficientStock      ErrorCode = "INSUFFICIENT_STOCK"
	ErrCodeOrderNotFound          ErrorCode = "ORDER_NOT_FOUND"

	// Payment errors (5xxx)
	ErrCodePaymentFailed         ErrorCode = "PAYMENT_FAILED"
	ErrCodePaymentMethodNotFound ErrorCode = "PAYMENT_METHOD_NOT_FOUND"
	ErrCodeInvalidPaymentData    ErrorCode = "INVALID_PAYMENT_DATA"
	ErrCodePaymentTimeout        ErrorCode = "PAYMENT_TIMEOUT"

	// Inventory errors (6xxx)
	ErrCodeInventoryNotFound     ErrorCode = "INVENTORY_NOT_FOUND"
	ErrCodeInsufficientInventory ErrorCode = "INSUFFICIENT_INVENTORY"
	ErrCodeInvalidInventoryData  ErrorCode = "INVALID_INVENTORY_DATA"

	// Shipping errors (7xxx)
	ErrCodeShippingNotFound    ErrorCode = "SHIPPING_NOT_FOUND"
	ErrCodeInvalidShippingData ErrorCode = "INVALID_SHIPPING_DATA"
	ErrCodeShippingFailed      ErrorCode = "SHIPPING_FAILED"

	// Shop errors (8xxx)
	ErrCodeShopNotFound      ErrorCode = "SHOP_NOT_FOUND"
	ErrCodeShopAlreadyExists ErrorCode = "SHOP_ALREADY_EXISTS"
	ErrCodeInvalidShopData   ErrorCode = "INVALID_SHOP_DATA"
	ErrCodeShopInactive      ErrorCode = "SHOP_INACTIVE"
	ErrCodeShopStaffNotFound ErrorCode = "SHOP_STAFF_NOT_FOUND"
)

// GetHTTPStatus returns the HTTP status code for an error code
func (ec ErrorCode) GetHTTPStatus() int {
	switch ec {
	// Common errors
	case ErrCodeInternalError:
		return 500
	case ErrCodeInvalidRequest, ErrCodeValidationFailed:
		return 400
	case ErrCodeNotFound:
		return 404
	case ErrCodeUnauthorized:
		return 401
	case ErrCodeForbidden:
		return 403
	case ErrCodeConflict:
		return 409
	case ErrCodeTooManyRequests:
		return 429
	case ErrCodeServiceUnavailable:
		return 503

	// Auth errors
	case ErrCodeUserAlreadyExists:
		return 409
	case ErrCodeInvalidCredentials, ErrCodeInvalidToken, ErrCodeInvalidRefreshToken, ErrCodeTokenExpired:
		return 401
	case ErrCodeUserNotFound:
		return 404
	case ErrCodeInvalidEmail, ErrCodeInvalidPassword:
		return 400
	case ErrCodeInsufficientPermissions:
		return 403

	// Product errors
	case ErrCodeProductNotFound, ErrCodeCategoryNotFound:
		return 404
	case ErrCodeProductUnavailable:
		return 410
	case ErrCodeInvalidProductData:
		return 400

	// Cart errors
	case ErrCodeCartNotFound, ErrCodeCartItemNotFound:
		return 404
	case ErrCodeInvalidCartItem:
		return 400
	case ErrCodeCartEmpty:
		return 400

	// Checkout errors
	case ErrCodeCheckoutFailed, ErrCodeInvalidShippingAddress, ErrCodeInvalidPaymentMethod:
		return 400
	case ErrCodeInsufficientStock:
		return 409
	case ErrCodeOrderNotFound:
		return 404

	// Payment errors
	case ErrCodePaymentFailed, ErrCodeInvalidPaymentData:
		return 400
	case ErrCodePaymentMethodNotFound:
		return 404
	case ErrCodePaymentTimeout:
		return 408

	// Inventory errors
	case ErrCodeInventoryNotFound:
		return 404
	case ErrCodeInsufficientInventory:
		return 409
	case ErrCodeInvalidInventoryData:
		return 400

	// Shipping errors
	case ErrCodeShippingNotFound:
		return 404
	case ErrCodeInvalidShippingData:
		return 400
	case ErrCodeShippingFailed:
		return 500

	// Shop errors
	case ErrCodeShopNotFound, ErrCodeShopStaffNotFound:
		return 404
	case ErrCodeShopAlreadyExists:
		return 409
	case ErrCodeInvalidShopData:
		return 400
	case ErrCodeShopInactive:
		return 403

	default:
		return 500
	}
}
