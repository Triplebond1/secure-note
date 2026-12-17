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
