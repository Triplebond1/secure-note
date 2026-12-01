package config

import "testing"

func TestLoadRejectsMissingJWTSecret(t *testing.T) {
	t.Setenv("JWT_SECRET", "")

	_, err := Load()

	if err == nil {
		t.Fatal("expected error when JWT_SECRET is empty")
	}
}

func TestLoadWithValidJWTSecret(t *testing.T) {
	t.Setenv("JWT_SECRET", "12345678901234567890123456789012")
	t.Setenv("DATABASE_URL", "postgres://admin:password@localhost:5432/secure_notes")

	cfg, err := Load()

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(cfg.JWTSecret) < 32 {
		t.Fatalf("expected JWT secret to be at least 32 byte, got %q", cfg.JWTSecret)
	}

	// if cfg.JWTSecret != "my-super-secret" {
	// 	t.Fatalf("expected JWT secret to match, got %q", cfg.JWTSecret)
	// }
}

func TestLoadRejectsShortJWTSecret(t *testing.T) {
	t.Setenv("JWT_SECRET", "short")

	_, err := Load()

	if err == nil {
		t.Fatal("expected error for JWT secret shorter than 32 bytes")
	}
}

func TestValidateDatabaseURLRejectsIncompleteURL(t *testing.T) {
	err := validateDatabaseURL("postgres://admin:password@localhost:5432/")

	if err == nil {
		t.Fatal("expected error for incomplete database URL")
	}
}

func TestWithInvalidConfig(t *testing.T) {
	t.Setenv("JWT_SECRET", "12345678901234567890123456789012")
	t.Setenv("DATABASE_URL", "postgres://")

	_, err := Load()

	if err == nil {
		t.Fatal("expected database URL validation error")
	}

	if err.Error() != "DATABASE_URL must contain a hostname" {
		t.Fatalf("unexpected error: %v", err)
	}

}

func TestLoadWithValidConfig(t *testing.T) {
	t.Setenv("JWT_SECRET", "12345678901234567890123456789012")
	t.Setenv("DATABASE_URL", "postgres://admin:password@localhost:5432/secure_notes")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.DatabaseURL == "" {
		t.Fatal("expected database URL to be set")
	}

	if cfg.JWTSecret == "" {
		t.Fatal("expected JWT secret to be set")
	}
}

func TestLoadDefaultConfig(t *testing.T) {
	t.Setenv("JWT_SECRET", "12345678901234567890123456789012")
	t.Setenv("DATABASE_URL", "postgres://admin:password@localhost:5432/secure_notes")
	t.Setenv("PORT", "9090")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Port != "9090" {
		t.Fatal("expect port to be 8080")
	}
	if cfg.DatabaseURL == "" {
		t.Fatal("expected database URL to be set")
	}

	if cfg.JWTSecret == "" {
		t.Fatal("expected JWT secret to be set")
	}
}
