package auth

import (
	"fmt"
	"testing"
)

func TestGenerateRefereshToken(t *testing.T) {
	token, err := GenerateRefreshToken()
	if err != nil {
		t.Fatal(err)
	}

	fmt.Println("Characters:", len(token))
	if len(token) != 43 {
		t.Fatalf("expected token length of 43, got %d", len(token))
	}
}

func TestHashRefreshToken(t *testing.T) {
	token, err := GenerateRefreshToken()
	if err != nil {
		t.Fatal(err)
	}

	hash := HashRefreshToken(token)

	if len(hash) != 64 {
		t.Fatalf("expected hash length of 64, got %d", len(hash))
	}
}

func TestHashRefreshTokenProducesDifferentHashes(t *testing.T) {
	token1, err := GenerateRefreshToken()
	if err != nil {
		t.Fatal(err)
	}

	token2, err := GenerateRefreshToken()
	if err != nil {
		t.Fatal(err)
	}

	hash1 := HashRefreshToken(token1)
	hash2 := HashRefreshToken(token2)

	if hash1 == hash2 {
		t.Fatal("expected different tokens to produce different hashes")
	}
}

func TestHashRefreshTokenProducesSameHashForSameToken(t *testing.T) {
	token, err := GenerateRefreshToken()
	if err != nil {
		t.Fatal(err)
	}

	hash1 := HashRefreshToken(token)
	hash2 := HashRefreshToken(token)
	if hash1 != hash2 {
		t.Fatal("expected same token to produce same hash")
	}
}

func TestValidateRefreshToken(t *testing.T) {
	token, err := GenerateRefreshToken()
	if err != nil {
		t.Fatal(err)
	}

	hash := HashRefreshToken(token)

	valid, err := ValidateRefreshToken(token, hash)
	if err != nil {
		t.Fatal(err)
	}

	if !valid {
		t.Fatal("expected valid refresh token to be accepted")
	}
}

func TestValidateRefreshTokenRejectsInvalidToken(t *testing.T) {
	token, err := GenerateRefreshToken()
	if err != nil {
		t.Fatal(err)
	}

	hash := HashRefreshToken(token)

	valid, err := ValidateRefreshToken("invalid-token", hash)

	if valid {
		t.Fatal("expected invalid refresh token to be rejected")
	}
}
