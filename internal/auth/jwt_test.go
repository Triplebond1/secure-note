package auth

import (
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestGenerateAccessToken(t *testing.T) {
	secret := []byte("01234567890123456789012345678901")

	token, err := GenerateAccessToken("user-123", secret)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if token == "" {
		t.Fatal("expected a signed token, got an empty string")
	}
	parsedToken, _, err := new(jwt.Parser).ParseUnverified(token, &Claims{})
	if err != nil {
		t.Fatalf("failed to parse token: %v", err)
	}

	claims, ok := parsedToken.Claims.(*Claims)
	if !ok {
		t.Fatal("could not extract claims")
	}

	if claims.Subject != "user-123" {
		t.Errorf("expected subject user-123, got %s", claims.Subject)
	}

	if claims.ExpiresAt == nil {
		t.Fatal("expected expiration claim")
	}

	if !claims.ExpiresAt.Time.After(time.Now()) {
		t.Error("expected expiration to be in the future")
	}
}

func TestValidateAccessTokenRejectsTamperedToken(t *testing.T) {
	secret := []byte("01234567890123456789012345678901")

	token, err := GenerateAccessToken("user-123", secret)
	if err != nil {
		t.Fatal(err)
	}

	tamperedToken := token + "tampered"

	_, err = ValidateAccessToken(tamperedToken, secret)
	if err == nil {
		t.Fatal("expected tampered token to be rejected")
	}
}

func TestValidateAccessTokenRejectsWrongSecret(t *testing.T) {
	secret := []byte("01234567890123456789012345678901")
	wrongSecret := []byte("abcdefghijklmnopqrstuvwxyz123456")

	token, err := GenerateAccessToken("user-123", secret)
	if err != nil {
		t.Fatal(err)
	}

	_, err = ValidateAccessToken(token, wrongSecret)
	if err == nil {
		t.Fatal("expected token signed with another secret to be rejected")
	}
}

func TestValidateAccessTokenRejectsExpiredToken(t *testing.T) {
	secret := []byte("01234567890123456789012345678901")

	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "user-123",
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString(secret)
	if err != nil {
		t.Fatal(err)
	}

	_, err = ValidateAccessToken(signedToken, secret)
	if err == nil {
		t.Fatal("expected expired token to be rejected")
	}
}

func TestValidateAccessTokenRejectsMissingExpiration(t *testing.T) {
	secret := []byte("01234567890123456789012345678901")

	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:  "user-123",
			IssuedAt: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString(secret)
	if err != nil {
		t.Fatal(err)
	}

	_, err = ValidateAccessToken(signedToken, secret)
	if err == nil {
		t.Fatal("expected token without expiration to be rejected")
	}
}

func TestValidateAccessTokenRejectsMissingSubject(t *testing.T) {
	secret := []byte("01234567890123456789012345678901")

	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString(secret)
	if err != nil {
		t.Fatal(err)
	}

	_, err = ValidateAccessToken(signedToken, secret)
	if err == nil {
		t.Fatal("expected token without subject to be rejected")
	}
}

func TestValidateAccessTokenRejectsExpiredTokenII(t *testing.T) {
	secret := []byte("01234567890123456789012345678901")

	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "user-123",
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString(secret)
	if err != nil {
		t.Fatal(err)
	}

	_, err = ValidateAccessToken(signedToken, secret)

	if err == nil {
		t.Fatal("expected expired token to be rejected")
	}

	if !errors.Is(err, jwt.ErrTokenExpired) {
		t.Fatalf("expected expiration error, got: %v", err)
	}

	if !errors.Is(err, jwt.ErrTokenExpired) {
		t.Fatalf("expected expiration error, got: %v", err)
	}

}
