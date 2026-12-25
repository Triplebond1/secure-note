package auth

import (
	"context"
	"strconv"
)

type RefreshResult struct {
	AccessToken  string
	RefreshToken string
}

type RefreshService struct {
	repo   RefreshTokenRepository
	secret []byte
}

func NewRefreshService(repo RefreshTokenRepository, secret []byte) *RefreshService {
	return &RefreshService{
		repo:   repo,
		secret: secret,
	}
}

func (s *RefreshService) Refresh(ctx context.Context, token string) (RefreshResult, error) {
	if token == "" {
		return RefreshResult{}, ErrRefreshTokenNotFound
	}

	replacementToken, err := GenerateRefreshToken()
	if err != nil {
		return RefreshResult{}, err
	}

	replacementHash := HashRefreshToken(replacementToken)

	userID, err := s.repo.Rotate(
		ctx,
		HashRefreshToken(token),
		replacementHash,
	)

	if err != nil {
		return RefreshResult{}, err
	}

	userIDString := strconv.FormatInt(userID, 10)

	accessToken, err := GenerateAccessToken(userIDString, s.secret)

	if err != nil {
		return RefreshResult{}, err
	}

	return RefreshResult{
		AccessToken:  accessToken,
		RefreshToken: replacementToken,
	}, nil
}

func (s *RefreshService) CreateSession(
	ctx context.Context,
	userID int64,
	deviceName string,
	userAgent string,
	ipAddress string,
) (string, error) {

	token, err := GenerateRefreshToken()
	if err != nil {
		return "", err
	}

	tokenHash := HashRefreshToken(token)

	err = s.repo.CreateSession(
		ctx,
		userID,
		deviceName,
		userAgent,
		ipAddress,
		tokenHash,
	)

	if err != nil {
		return "", err
	}

	return token, nil
}
