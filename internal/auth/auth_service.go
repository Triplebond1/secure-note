package auth

import (
	"context"
	"strconv"
)

type AuthServiceInterface interface {
	Login(
		ctx context.Context,
		email, password, deviceName, userAgent, ipAddress string,
	) (RefreshResult, error)
}

type AuthenticatedUser struct {
	ID int64
}

type UserService interface {
	Login(ctx context.Context, email, password string) (*AuthenticatedUser, error)
}

type AuthService struct {
	users   UserService
	refresh *RefreshService
	secret  []byte
}

func NewAuthService(
	users UserService,
	refresh *RefreshService,
	secret []byte,
) *AuthService {
	return &AuthService{
		users:   users,
		refresh: refresh,
		secret:  secret,
	}
}

func (s *AuthService) Login(
	ctx context.Context,
	email string,
	password string,
	deviceName string,
	userAgent string,
	ipAddress string,
) (RefreshResult, error) {
	user, err := s.users.Login(ctx, email, password)
	if err != nil {
		return RefreshResult{}, err
	}

	refreshToken, err := s.refresh.CreateSession(
		ctx,
		user.ID,
		deviceName,
		userAgent,
		ipAddress,
	)

	if err != nil {
		return RefreshResult{}, err
	}

	userID := strconv.FormatInt(user.ID, 10)

	accessToken, err := GenerateAccessToken(userID, s.secret)

	if err != nil {
		return RefreshResult{}, err
	}

	return RefreshResult{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}
