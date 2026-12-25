package auth

import (
	"context"
	"errors"
	"testing"
)

type MockRefreshResult struct {
	AccessToken  string
	RefreshToken string
}

type MockRefreshTokenRepository struct {
	ReceivedTokenHash       string
	ReceivedReplacementHash string
	ReturnUserID            int64
	ReturnError             error
}

func (m *MockRefreshTokenRepository) Rotate(
	ctx context.Context,
	tokenHash string,
	replacementHash string,
) (int64, error) {
	m.ReceivedTokenHash = tokenHash
	m.ReceivedReplacementHash = replacementHash
	return 0, m.ReturnError
}

func (m *MockRefreshTokenRepository) CreateSession(
	ctx context.Context,
	userID int64,
	deviceName string,
	userAgent string,
	ipAddress string,
	tokenHash string,
) error {
	m.ReceivedTokenHash = tokenHash
	return m.ReturnError
}

func TestRefreshService_Refresh(t *testing.T) {
	mockRepo := &MockRefreshTokenRepository{}

	service := NewRefreshService(mockRepo, []byte("test-secret"))

	originalToken := "old-refresh-token"

	result, err := service.Refresh(
		context.Background(),
		originalToken,
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.RefreshToken == "" {
		t.Fatal("expected a replacement token")
	}

	if mockRepo.ReceivedTokenHash != HashRefreshToken(originalToken) {
		t.Fatal("repository received incorrect original token hash")
	}

	if mockRepo.ReceivedReplacementHash != HashRefreshToken(result.RefreshToken) {
		t.Fatal("repository received incorrect replacement token hash")
	}
}

func TestRefreshService_Refresh_ReusedToken(t *testing.T) {
	mockRepo := &MockRefreshTokenRepository{
		ReturnError: ErrRefreshTokenReused,
	}

	service := NewRefreshService(mockRepo, []byte("test-secret"))

	result, err := service.Refresh(
		context.Background(),
		"old-refresh-token",
	)

	if !errors.Is(err, ErrRefreshTokenReused) {
		t.Fatalf("expected ErrRefreshTokenReused, got %v", err)
	}

	if result.RefreshToken != "" {
		t.Fatal("expected no replacement token on failure")
	}
}

func TestRefreshService_Refresh_EmptyToken(t *testing.T) {
	mockRepo := &MockRefreshTokenRepository{}

	service := NewRefreshService(mockRepo, []byte("test-secret"))

	result, err := service.Refresh(
		context.Background(),
		"",
	)

	if !errors.Is(err, ErrRefreshTokenNotFound) {
		t.Fatalf("expected ErrRefreshTokenNotFound, got %v", err)
	}

	if result.RefreshToken != "" {
		t.Fatal("expected empty replacement token")
	}

	if mockRepo.ReceivedTokenHash != "" {
		t.Fatal("repository should not have been called")
	}
}

//go test -run TestRefreshService_Refresh_EmptyToken -v
