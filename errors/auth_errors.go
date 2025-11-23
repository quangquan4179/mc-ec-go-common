package errors

// Auth-specific error constructors for convenience

// NewUserAlreadyExistsError creates a user already exists error
func NewUserAlreadyExistsError() *AppError {
	return NewAppError(ErrCodeUserAlreadyExists, "User already exists")
}

// NewInvalidCredentialsError creates an invalid credentials error
func NewInvalidCredentialsError() *AppError {
	return NewAppError(ErrCodeInvalidCredentials, "Invalid email or password")
}

// NewUserNotFoundError creates a user not found error
func NewUserNotFoundError() *AppError {
	return NewAppError(ErrCodeUserNotFound, "User not found")
}

// NewInvalidTokenError creates an invalid token error
func NewInvalidTokenError() *AppError {
	return NewAppError(ErrCodeInvalidToken, "Invalid or expired token")
}

// NewInvalidRefreshTokenError creates an invalid refresh token error
func NewInvalidRefreshTokenError() *AppError {
	return NewAppError(ErrCodeInvalidRefreshToken, "Invalid or expired refresh token")
}

// NewTokenExpiredError creates a token expired error
func NewTokenExpiredError() *AppError {
	return NewAppError(ErrCodeTokenExpired, "Token has expired")
}

// NewInvalidEmailError creates an invalid email error
func NewInvalidEmailError() *AppError {
	return NewAppError(ErrCodeInvalidEmail, "Invalid email format")
}

// NewInvalidPasswordError creates an invalid password error
func NewInvalidPasswordError() *AppError {
	return NewAppError(ErrCodeInvalidPassword, "Password must be at least 6 characters")
}

// NewInsufficientPermissionsError creates an insufficient permissions error
func NewInsufficientPermissionsError() *AppError {
	return NewAppError(ErrCodeInsufficientPermissions, "Insufficient permissions")
}
