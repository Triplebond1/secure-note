package users

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"github.com/Triplebond1/secure-notes/internal/auth"
)

func validateEmail(email string) bool {
	address, err := mail.ParseAddress(email)
	return err == nil && address.Address == email
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) Register(
	ctx context.Context,
	email string,
	password string,
) (*User, error) {

	email = strings.ToLower(strings.TrimSpace(email))

	if !validateEmail(email) {
		return nil, ErrInvalidEmail
	}

	if !auth.ValidatePassword(password) {
		return nil, ErrInvalidPassword
	}

	passwordHash, err := auth.HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user, err := s.repo.Create(ctx, email, passwordHash)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *Service) Login(
	ctx context.Context,
	email string,
	password string,
) (*User, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	if !validateEmail(email) {
		return nil, ErrInvalidEmail
	}

	credentials, err := s.repo.GetByEmail(ctx, email)
	if errors.Is(err, ErrUserNotFound) {
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, fmt.Errorf("get user credentials: %w", err)
	}

	result, err := auth.VerifyPassword(password, credentials.PasswordHash)
	if err != nil {
		return nil, fmt.Errorf("verify password: %w", err)
	}
	if !result {
		return nil, ErrInvalidCredentials
	}
	return &credentials.User, nil
}
