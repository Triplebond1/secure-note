package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
)

func GenerateRefreshToken() (string, error) {
	token := make([]byte, 32)

	if _, err := rand.Read(token); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(token), nil
}

func HashRefreshToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

func ValidateRefreshToken(token, storedHash string) (bool, error) {
	hashedToken := HashRefreshToken(token)

	if subtle.ConstantTimeCompare(
		[]byte(storedHash),
		[]byte(hashedToken),
	) != 1 {
		return false, errors.New("invalid refresh token")
	}

	return true, nil
}
