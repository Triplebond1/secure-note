package users

import (
	"context"
	"errors"
	"testing"

	"github.com/Triplebond1/secure-notes/internal/auth"
)

type fakeRepository struct {
	createdEmail        string
	createdPasswordHash string
	err                 error
	credentials         *UserCredentials
	lookupEmail         string
	lookupErr           error
}

func (f *fakeRepository) Create(
	ctx context.Context,
	email string,
	passwordHash string,
) (*User, error) {

	if f.err != nil {
		return nil, f.err
	}

	f.createdEmail = email
	f.createdPasswordHash = passwordHash

	return &User{
		ID:    1,
		Email: email,
	}, nil
}

func TestService_Register(t *testing.T) {

	repo := &fakeRepository{}
	service := NewService(repo)

	user, err := service.Register(
		context.Background(),
		"USER@example.com",
		"StrongPassword123",
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if user.Email != "user@example.com" {
		t.Errorf("expected normalized email, got %q", user.Email)
	}

	if repo.createdEmail != "user@example.com" {
		t.Errorf("repository received unexpected email: %q", repo.createdEmail)
	}

	if repo.createdPasswordHash == "" {
		t.Fatal("expected password hash to be stored")
	}

	if repo.createdPasswordHash == "StrongPassword123" {
		t.Fatal("repository received plaintext password")
	}
}

func TestService_Register_InvalidPassword(t *testing.T) {
	repo := &fakeRepository{}
	service := NewService(repo)

	_, err := service.Register(
		context.Background(),
		"user@example.com",
		"short",
	)

	if !errors.Is(err, ErrInvalidPassword) {
		t.Fatalf("expected ErrInvalidPassword, got %v", err)
	}

	if repo.createdEmail != "" {
		t.Fatal("repository should not be called for an invalid password")
	}
}

func TestService_Register_InvalidEmail(t *testing.T) {
	repo := &fakeRepository{}
	service := NewService(repo)

	_, err := service.Register(
		context.Background(),
		"not-an-email",
		"StrongPassword123",
	)

	if !errors.Is(err, ErrInvalidEmail) {
		t.Fatalf("expected ErrInvalidEmail, got %v", err)
	}

	if repo.createdEmail != "" {
		t.Fatal("repository should not be called for an invalid email")
	}
}

func TestService_Register_EmailExists(t *testing.T) {
	repo := &fakeRepository{
		err: ErrEmailExists,
	}
	service := NewService(repo)

	_, err := service.Register(
		context.Background(),
		"user@example.com",
		"StrongPassword123",
	)

	if !errors.Is(err, ErrEmailExists) {
		t.Fatalf("expected ErrEmailExists, got %v", err)
	}
}

func (f *fakeRepository) GetByEmail(
	ctx context.Context,
	email string,
) (*UserCredentials, error) {
	f.lookupEmail = email

	if f.lookupErr != nil {
		return nil, f.lookupErr
	}

	return f.credentials, nil
}

func TestService_Login(t *testing.T) {
	password := "correct-password-123"

	passwordHash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	expectedUser := User{
		ID:    10,
		Email: "user@example.com",
	}

	repo := &fakeRepository{
		credentials: &UserCredentials{
			User:         expectedUser,
			PasswordHash: passwordHash,
		},
	}

	service := NewService(repo)

	user, err := service.Login(
		context.Background(),
		" USER@EXAMPLE.COM ",
		password,
	)
	if err != nil {
		t.Fatalf("expected successful login, got: %v", err)
	}

	if user.ID != expectedUser.ID {
		t.Errorf("expected ID %d, got %d", expectedUser.ID, user.ID)
	}

	if repo.lookupEmail != expectedUser.Email {
		t.Errorf("expected normalized email %q, got %q",
			expectedUser.Email, repo.lookupEmail)
	}
}

func TestService_Login_WrongPassword(t *testing.T) {
	passwordHash, err := auth.HashPassword("correct-password-123")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	repo := &fakeRepository{
		credentials: &UserCredentials{
			User: User{
				ID:    10,
				Email: "user@example.com",
			},
			PasswordHash: passwordHash,
		},
	}

	service := NewService(repo)

	_, err = service.Login(
		context.Background(),
		"user@example.com",
		"wrong-password-123",
	)

	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestService_Login_UserNotFound(t *testing.T) {
	repo := &fakeRepository{
		lookupErr: ErrUserNotFound,
	}

	service := NewService(repo)

	_, err := service.Login(
		context.Background(),
		"missing@example.com",
		"some-password",
	)

	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}
