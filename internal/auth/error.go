package auth

import "errors"

var (
	ErrRefreshTokenExpired  = errors.New("refresh token expired")
	ErrRefreshTokenReused   = errors.New("refresh token reused")
	ErrRefreshTokenRevoked  = errors.New("refresh token revoked")
	ErrSessionRevoked       = errors.New("session revoked")
	ErrSessionExpired       = errors.New("session expired")
	ErrRefreshTokenNotFound = errors.New("refresh token not found")
)

var (
	ErrInvalidEmail             = errors.New("invalid email")
	ErrInvalidPassword          = errors.New("invalid password")
	ErrEmailExists              = errors.New("email already exists")
	ErrUserNotFound             = errors.New("user not found")
	ErrInvalidCredentials       = errors.New("invalid email or password")
	ErrDatabaseConnectionFailed = errors.New("database connection failed")
	ErrInvalidRequest           = errors.New("invalid request")
)
