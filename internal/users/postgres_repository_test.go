package users

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/Triplebond1/secure-notes/internal/config"
	"github.com/Triplebond1/secure-notes/internal/database"
	"github.com/joho/godotenv"
)

func setupTestRepository(t *testing.T) *PostgresRepository {
	t.Helper()

	if err := godotenv.Load("../../.env"); err != nil {
		t.Fatalf("load .env: %v", err)
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := database.NewPostgresPool(ctx, cfg.DatabaseURL)
	if err != nil {
		t.Fatalf("connect to database: %v", err)
	}

	t.Cleanup(pool.Close)

	return NewPostgresRepository(pool)
}

func TestPostgresRepository_Create(t *testing.T) {
	repo := setupTestRepository(t)
	ctx := context.Background()

	email := fmt.Sprintf("test-%d@example.com", time.Now().UnixNano())

	user, err := repo.Create(ctx, email, "test-password-hash")
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	if user.ID == 0 {
		t.Fatal("expected a generated user ID")
	}

	if user.Email != email {
		t.Errorf("expected email %q, got %q", email, user.Email)
	}

	if user.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be populated")
	}

	t.Cleanup(func() {
		_, err := repo.pool.Exec(ctx, "DELETE FROM users WHERE id = $1", user.ID)
		if err != nil {
			t.Errorf("cleanup user: %v", err)
		}
	})
}

func TestPostgresRepository_CreateDuplicateEmail(t *testing.T) {
	repo := setupTestRepository(t)
	ctx := context.Background()

	email := fmt.Sprintf("duplicate-%d@example.com", time.Now().UnixNano())

	user, err := repo.Create(ctx, email, "test-hash")
	if err != nil {
		t.Fatalf("create first user: %v", err)
	}

	t.Cleanup(func() {
		_, err := repo.pool.Exec(ctx, "DELETE FROM users WHERE id = $1", user.ID)
		if err != nil {
			t.Errorf("cleanup user: %v", err)
		}
	})

	_, err = repo.Create(ctx, email, "another-test-hash")

	if !errors.Is(err, ErrEmailExists) {
		t.Fatalf("expected ErrEmailExists, got %v", err)
	}
}

func TestPostgresRepository_GetByEmail(t *testing.T) {
	repo := setupTestRepository(t)
	ctx := context.Background()

	email := fmt.Sprintf("lookup-%d@example.com", time.Now().UnixNano())
	passwordHash := "test-argon2id-hash"

	created, err := repo.Create(ctx, email, passwordHash)
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	t.Cleanup(func() {
		_, err := repo.pool.Exec(ctx, "DELETE FROM users WHERE id = $1", created.ID)
		if err != nil {
			t.Errorf("cleanup user: %v", err)
		}
	})

	credentials, err := repo.GetByEmail(ctx, email)
	if err != nil {
		t.Fatalf("get user by email: %v", err)
	}

	if credentials.User.ID != created.ID {
		t.Errorf("expected ID %d, got %d", created.ID, credentials.User.ID)
	}

	if credentials.User.Email != email {
		t.Errorf("expected email %q, got %q", email, credentials.User.Email)
	}

	if credentials.PasswordHash != passwordHash {
		t.Error("retrieved password hash does not match")
	}
}

func TestPostgresRepository_GetByEmail_NotFound(t *testing.T) {
	repo := setupTestRepository(t)
	ctx := context.Background()

	_, err := repo.GetByEmail(ctx, "missing-user@example.com")

	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}
}
