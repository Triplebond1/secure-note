package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"unicode/utf8"

	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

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

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		iterations,
		memory,
		parallelism,
		keyLength,
	)

	encodedSalt := base64.RawStdEncoding.EncodeToString(salt)
	encodedHash := base64.RawStdEncoding.EncodeToString(hash)

	result := fmt.Sprintf(
		"$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
		memory,
		iterations,
		parallelism,
		encodedSalt,
		encodedHash,
	)

	return result, nil

}

func ValidatePassword(password string) bool {
	characterCount := utf8.RuneCountInString(password)

	return characterCount >= 8 && len(password) <= 1024
}

func VerifyPassword(password, encodedHash string) (bool, error) {
	parts := strings.Split(encodedHash, "$")

	if len(parts) != 6 {
		return false, errors.New("invalid password hash format")
	}

	if parts[1] != "argon2id" {
		return false, errors.New("unsupported password hashing algorithm")
	}

	if parts[2] != "v=19" {
		return false, errors.New("unsupported argon2 version")
	}

	params := strings.Split(parts[3], ",")

	if len(params) != 3 {
		return false, errors.New("invalid argon2 parameters")
	}

	if !strings.HasPrefix(params[0], "m=") ||
		!strings.HasPrefix(params[1], "t=") ||
		!strings.HasPrefix(params[2], "p=") {
		return false, errors.New("invalid argon2 parameter format")
	}

	memoryCost, err := strconv.ParseUint(
		strings.TrimPrefix(params[0], "m="), 10, 32,
	)

	if err != nil {
		return false, errors.New("invalid memory parameter")
	}

	timeCost, err := strconv.ParseUint(
		strings.TrimPrefix(params[1], "t="), 10, 32,
	)

	if err != nil {
		return false, errors.New("invalid iteration parameter")
	}

	parallelismCost, err := strconv.ParseUint(
		strings.TrimPrefix(params[2], "p="), 10, 8,
	)

	if err != nil {
		return false, errors.New("invalid parallelism parameter")
	}

	if memoryCost < 8*parallelismCost ||
		memoryCost > 256*1024 {
		return false, errors.New("argon2 memory cost out of range")
	}

	if timeCost < 1 || timeCost > 10 {
		return false, errors.New("argon2 iteration cost out of range")
	}

	if parallelismCost < 1 || parallelismCost > 8 {
		return false, errors.New("argon2 parallelism out of range")
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, errors.New("invalid password salt")
	}

	if len(salt) < 16 || len(salt) > 64 {
		return false, errors.New("invalid salt length")
	}

	originalHash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, errors.New("invalid password hash")
	}

	if len(originalHash) < 16 || len(originalHash) > 64 {
		return false, errors.New("invalid hash length")
	}

	comparisonHash := argon2.IDKey(
		[]byte(password),
		salt,
		uint32(timeCost),
		uint32(memoryCost),
		uint8(parallelismCost),
		uint32(len(originalHash)),
	)

	return subtle.ConstantTimeCompare(originalHash, comparisonHash) == 1, nil

}
