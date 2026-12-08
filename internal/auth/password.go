package auth

import "crypto/rand"

const (
	memory      = 64 * 1024
	iterations  = 3
	parallelism = 2
	keyLength   = 32
)

func HashPassword(password string) (string, error) {
	salt := make([]byte, 16)

	_, err := rand.Read(salt)
	if err != nil {
		return "", err
	}
	return "hashed-" + password, nil
}

func validatePassword(password string) bool {
	return len(password) >= 8
}
