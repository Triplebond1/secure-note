package auth

import (
	"strings"
	"testing"
)

func TestHashPassword(t *testing.T) {
	password := "SecurePassword123!"

	encodedHash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}

	if encodedHash == "" {
		t.Fatal("expected a password hash, got empty string")
	}

	valid, err := VerifyPassword(password, encodedHash)
	if err != nil {
		t.Fatalf("VerifyPassword failed: %v", err)
	}

	if !valid {
		t.Fatal("expected password to be valid")
	}
}

func TestVerifyPasswordWrongPassword(t *testing.T) {
	encodedHash, err := HashPassword("SecurePassword123!")
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}

	valid, err := VerifyPassword("WrongPassword123!", encodedHash)
	if err != nil {
		t.Fatalf("VerifyPassword failed: %v", err)
	}

	if valid {
		t.Fatal("expected incorrect password to be rejected")
	}
}

func TestHashPasswordUsesRandomSalt(t *testing.T) {
	password := "SecurePassword123!"

	hash1, err := HashPassword(password)
	if err != nil {
		t.Fatalf("first HashPassword failed: %v", err)
	}

	hash2, err := HashPassword(password)
	if err != nil {
		t.Fatalf("second HashPassword failed: %v", err)
	}

	if hash1 == hash2 {
		t.Fatal("expected different hashes for the same password")
	}
}

func TestVerifyPasswordMalformedHash(t *testing.T) {
	_, err := VerifyPassword("SomePassword123!", "invalid-hash")

	if err == nil {
		t.Fatal("expected error for malformed password hash")
	}
}

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		want     bool
	}{
		{"valid password", "SecurePassword123!", true},
		{"too short", "abc123", false},
		{"exactly eight characters", "abcd1234", true},
		{"empty password", "", false},
		{"too long", strings.Repeat("a", 1025), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ValidatePassword(tt.password)

			if got != tt.want {
				t.Errorf("ValidatePassword() = %v, want %v", got, tt.want)
			}
		})
	}
}
