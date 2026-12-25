package auth_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Triplebond1/secure-notes/internal/auth"
	"github.com/Triplebond1/secure-notes/internal/config"
	"github.com/Triplebond1/secure-notes/internal/users"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type userServiceAdapter struct {
	service *users.Service
}

func (a *userServiceAdapter) Login(
	ctx context.Context,
	email, password string,
) (*auth.AuthenticatedUser, error) {
	user, err := a.service.Login(ctx, email, password)

	if err != nil {
		switch {
		case errors.Is(err, users.ErrInvalidCredentials):
			return nil, auth.ErrInvalidCredentials

		case errors.Is(err, users.ErrInvalidEmail):
			return nil, auth.ErrInvalidEmail

		default:
			return nil, err
		}
	}

	return &auth.AuthenticatedUser{
		ID: user.ID,
	}, nil
}

////////////////////////////////////////////////
//INTEGRATED TEST
///////////////////////////////////////////////

func IntegratedDatabaseConnection(t *testing.T) (*pgxpool.Pool, int64, error) {
	databaseURL := os.Getenv("DATABASE_URL_TEST")
	if databaseURL == "" {
		t.Fatal("DATABASE_URL_TEST is not set")
	}

	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		t.Fatalf("failed to create connection pool: %v", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		pool.Close()
		t.Fatalf("failed to ping database: %v", err)
	}

	password := "password123"

	passwordHash, err := auth.HashPassword(password)

	if err != nil {
		t.Fatal(err)
	}

	var userID int64

	err = pool.QueryRow(
		context.Background(),
		`INSERT INTO users (email, password_hash)
	 VALUES ($1, $2)
	 RETURNING id`,
		"login-integration-test@example.com",
		passwordHash,
	).Scan(&userID)

	if err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}

	return pool, userID, nil
}
func TestAuthHandler_Login_Integration(t *testing.T) {
	pool, userID, err := IntegratedDatabaseConnection(t)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_, err := pool.Exec(
			context.Background(),
			`DELETE FROM users WHERE id = $1`,
			userID,
		)
		if err != nil {
			t.Errorf("failed to clean up test user: %v", err)
		}

		pool.Close()
	})
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	secret := []byte(cfg.JWTSecret)

	userRepo := users.NewPostgresRepository(pool)
	userService := users.NewService(userRepo)

	refreshRepo := auth.NewPostgresRefreshTokenRepository(pool)
	refreshService := auth.NewRefreshService(refreshRepo, secret)

	userAdapter := &userServiceAdapter{
		service: userService,
	}

	authService := auth.NewAuthService(
		userAdapter,
		refreshService,
		secret,
	)

	handler := auth.NewAuthHandler(authService)

	body := `{
    "email": "login-integration-test@example.com",
    "password": "password123"
}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/login",
		strings.NewReader(body),
	)

	req.Header.Set("User-Agent", "Integration Test Browser")
	req.Header.Set("X-Device-Name", "Integration Laptop")

	rec := httptest.NewRecorder()

	handler.Login(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var sessionCount int

	err = pool.QueryRow(
		context.Background(),
		`SELECT COUNT(*) FROM sessions WHERE user_id = $1`,
		userID,
	).Scan(&sessionCount)

	if err != nil {
		t.Fatal(err)
	}

	if sessionCount != 1 {
		t.Fatalf("expected 1 session, got %d", sessionCount)
	}

	var tokenCount int

	err = pool.QueryRow(
		context.Background(),
		`SELECT COUNT(*)
     FROM refresh_tokens rt
     JOIN sessions s ON s.id = rt.session_id
     WHERE s.user_id = $1`,
		userID,
	).Scan(&tokenCount)

	if err != nil {
		t.Fatal(err)
	}

	if tokenCount != 1 {
		t.Fatalf("expected 1 refresh token, got %d", tokenCount)
	}

	cookies := rec.Result().Cookies()

	var refreshCookie *http.Cookie

	for _, cookie := range cookies {
		if cookie.Name == "refresh_token" {
			refreshCookie = cookie
			break
		}
	}

	if refreshCookie == nil {
		t.Fatal("expected refresh_token cookie")
	}

	var storedHash string

	err = pool.QueryRow(
		context.Background(),
		`SELECT rt.token_hash
     FROM refresh_tokens rt
     JOIN sessions s ON s.id = rt.session_id
     WHERE s.user_id = $1`,
		userID,
	).Scan(&storedHash)

	if err != nil {
		t.Fatal(err)
	}

	if storedHash != auth.HashRefreshToken(refreshCookie.Value) {
		t.Fatal("the storedhash should be equal to the hashrefreshtoken")
	}

	if storedHash == refreshCookie.Value {
		t.Fatal("the storedhash should not be equal to the refreshcookie,value")
	}

	var response map[string]string

	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}

	accessToken := response["access_token"]

	if accessToken == "" {
		t.Fatal("expected access token")
	}

	claims, err := auth.ValidateAccessToken(accessToken, secret)
	if err != nil {
		t.Fatalf("expected valid access token, got: %v", err)
	}

	if claims.Subject != strconv.FormatInt(userID, 10) {
		t.Fatalf("expected subject %d, got %s", userID, claims.Subject)
	}

}

func TestInvalidCredentialsIntegration(t *testing.T) {
	pool, userID, err := IntegratedDatabaseConnection(t)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_, err := pool.Exec(
			context.Background(),
			`DELETE FROM users WHERE id = $1`,
			userID,
		)
		if err != nil {
			t.Errorf("failed to clean up test user: %v", err)
		}

		pool.Close()
	})
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	secret := []byte(cfg.JWTSecret)

	userRepo := users.NewPostgresRepository(pool)
	userService := users.NewService(userRepo)

	refreshRepo := auth.NewPostgresRefreshTokenRepository(pool)
	refreshService := auth.NewRefreshService(refreshRepo, secret)

	userAdapter := &userServiceAdapter{
		service: userService,
	}

	authService := auth.NewAuthService(
		userAdapter,
		refreshService,
		secret,
	)

	handler := auth.NewAuthHandler(authService)

	body := `{
    "email": "login-integration-test@example.com",
    "password": "wrong-password"
}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/login",
		strings.NewReader(body),
	)

	req.Header.Set("User-Agent", "Integration Test Browser")
	req.Header.Set("X-Device-Name", "Integration Laptop")

	rec := httptest.NewRecorder()

	handler.Login(rec, req)

	if rec.Code != 401 {
		t.Fatalf("expected 401 unauthorized, got %d: %s", rec.Code, rec.Body.String())
	}

	var sessionCount int

	err = pool.QueryRow(
		context.Background(),
		`SELECT COUNT(*) FROM sessions WHERE user_id = $1`,
		userID,
	).Scan(&sessionCount)

	if err != nil {
		t.Fatal(err)
	}

	if sessionCount != 0 {
		t.Fatalf("expected 0 session, got %d", sessionCount)
	}

	var tokenCount int

	err = pool.QueryRow(
		context.Background(),
		`SELECT COUNT(*)
     FROM refresh_tokens rt
     JOIN sessions s ON s.id = rt.session_id
     WHERE s.user_id = $1`,
		userID,
	).Scan(&tokenCount)

	if err != nil {
		t.Fatal(err)
	}

	if tokenCount != 0 {
		t.Fatalf("expected 0 refresh token, got %d", tokenCount)
	}

	cookies := rec.Result().Cookies()

	var refreshCookie *http.Cookie

	for _, cookie := range cookies {
		if cookie.Name == "refresh_token" {
			refreshCookie = cookie
			break
		}
	}

	if refreshCookie != nil {
		t.Fatal("expected no refresh_token cookie")
	}

	if !strings.Contains(rec.Body.String(), "invalid email or password") {
		t.Fatalf("expected invalid email or password, got: %s", rec.Body.String())
	}

}

func TestUnknownEmailIntegration(t *testing.T) {
	pool, userID, err := IntegratedDatabaseConnection(t)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_, err := pool.Exec(
			context.Background(),
			`DELETE FROM users WHERE id = $1`,
			userID,
		)
		if err != nil {
			t.Errorf("failed to clean up test user: %v", err)
		}

		pool.Close()
	})

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	secret := []byte(cfg.JWTSecret)

	userRepo := users.NewPostgresRepository(pool)
	userService := users.NewService(userRepo)

	refreshRepo := auth.NewPostgresRefreshTokenRepository(pool)
	refreshService := auth.NewRefreshService(refreshRepo, secret)

	userAdapter := &userServiceAdapter{
		service: userService,
	}

	authService := auth.NewAuthService(
		userAdapter,
		refreshService,
		secret,
	)

	handler := auth.NewAuthHandler(authService)

	body := `{
    "email": "nonexistent@example.com",
    "password": "password123"
}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/login",
		strings.NewReader(body),
	)

	req.Header.Set("User-Agent", "Integration Test Browser")
	req.Header.Set("X-Device-Name", "Integration Laptop")

	rec := httptest.NewRecorder()

	handler.Login(rec, req)

	if rec.Code != 401 {
		t.Fatalf("expected 401 unauthorized, got %d: %s", rec.Code, rec.Body.String())
	}

	var sessionCount int

	err = pool.QueryRow(
		context.Background(),
		`SELECT COUNT(*) FROM sessions WHERE user_id = $1`,
		userID,
	).Scan(&sessionCount)

	if err != nil {
		t.Fatal(err)
	}

	if sessionCount != 0 {
		t.Fatalf("expected 0 session, got %d", sessionCount)
	}

	var tokenCount int

	err = pool.QueryRow(
		context.Background(),
		`SELECT COUNT(*)
     FROM refresh_tokens rt
     JOIN sessions s ON s.id = rt.session_id
     WHERE s.user_id = $1`,
		userID,
	).Scan(&tokenCount)

	if err != nil {
		t.Fatal(err)
	}

	if tokenCount != 0 {
		t.Fatalf("expected 0 refresh token, got %d", tokenCount)
	}

	cookies := rec.Result().Cookies()

	var refreshCookie *http.Cookie

	for _, cookie := range cookies {
		if cookie.Name == "refresh_token" {
			refreshCookie = cookie
			break
		}
	}

	if refreshCookie != nil {
		t.Fatal("expected no refresh_token cookie")
	}

	if !strings.Contains(rec.Body.String(), "invalid email or password") {
		t.Fatalf("expected invalid email or password, got: %s", rec.Body.String())
	}

}

func TestRegisterIntegration(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL_TEST")
	if databaseURL == "" {
		t.Fatal("DATABASE_URL_TEST is not set")
	}

	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		t.Fatalf("failed to create connection pool: %v", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		pool.Close()
		t.Fatalf("failed to ping database: %v", err)
	}

	email := "register-integration-test@example.com"

	t.Cleanup(func() {

		_, err := pool.Exec(
			context.Background(),
			`DELETE FROM users WHERE email = $1`,
			email,
		)
		if err != nil {
			t.Errorf("failed to clean up test user: %v", err)
		}

		pool.Close()
	})

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	secret := []byte(cfg.JWTSecret)

	userRepo := users.NewPostgresRepository(pool)
	userService := users.NewService(userRepo)
	userHandler := users.NewHandler(userService, secret)

	body := `{
    "email": "register-integration-test@example.com",
    "password": "password123"
}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/register",
		strings.NewReader(body),
	)

	req.Header.Set("User-Agent", "Integration Test Browser")
	req.Header.Set("X-Device-Name", "Integration Laptop")

	rec := httptest.NewRecorder()

	userHandler.Register(rec, req)

	if rec.Code != 201 {
		t.Fatalf("expected 201 succesful operation, got %d: %s", rec.Code, rec.Body.String())
	}

	var userId int64
	var userEmail string
	var passwordHash string
	var createdAt time.Time

	err = pool.QueryRow(
		context.Background(),
		`SELECT id, email, password_hash, created_at
         FROM users
         WHERE email = $1`,
		email,
	).Scan(
		&userId,
		&userEmail,
		&passwordHash,
		&createdAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			t.Fatal("expected registered user to exist, but no user was found")
		}

		t.Fatalf("failed to retrieve registered user: %v", err)
	}

	password := "password123"

	valid, err := auth.VerifyPassword(password, passwordHash)
	if err != nil {
		t.Fatal(err)
	}

	if !valid {
		t.Fatal("stored password hash does not match the original password")
	}

	var response map[string]json.RawMessage

	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}

	if _, exists := response["password_hash"]; exists {
		t.Fatal("password hash should not be exposed")
	}

	if userId <= 0 {
		t.Fatal("expected a valid user ID")
	}

	if userEmail != email {
		t.Fatalf("expected email %q, got %q", email, userEmail)
	}

	if createdAt.IsZero() {
		t.Fatal("expected created_at to be populated")
	}

}

func TestDuplicateRegistrationIntegration(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL_TEST")
	if databaseURL == "" {
		t.Fatal("DATABASE_URL_TEST is not set")
	}

	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		t.Fatalf("failed to create connection pool: %v", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		pool.Close()
		t.Fatalf("failed to ping database: %v", err)
	}

	email := "register-integration-test@example.com"

	t.Cleanup(func() {

		_, err := pool.Exec(
			context.Background(),
			`DELETE FROM users WHERE email = $1`,
			email,
		)
		if err != nil {
			t.Errorf("failed to clean up test user: %v", err)
		}

		pool.Close()
	})

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	secret := []byte(cfg.JWTSecret)

	userRepo := users.NewPostgresRepository(pool)
	userService := users.NewService(userRepo)
	userHandler := users.NewHandler(userService, secret)

	body := `{
    "email": "register-integration-test@example.com",
    "password": "password123"
}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/register",
		strings.NewReader(body),
	)

	req.Header.Set("User-Agent", "Integration Test Browser")
	req.Header.Set("X-Device-Name", "Integration Laptop")

	rec := httptest.NewRecorder()

	userHandler.Register(rec, req)

	if rec.Code != 201 {
		t.Fatalf("expected 201 succesful operation, got %d: %s", rec.Code, rec.Body.String())
	}

	req2 := httptest.NewRequest(
		http.MethodPost,
		"/register",
		strings.NewReader(body),
	)

	rec2 := httptest.NewRecorder()

	userHandler.Register(rec2, req2)

	if rec2.Code != http.StatusConflict {
		t.Fatalf(
			"expected 409 conflict, got %d: %s",
			rec2.Code,
			rec2.Body.String(),
		)
	}

	var userId int64
	var userEmail string
	var passwordHash string
	var createdAt time.Time

	err = pool.QueryRow(
		context.Background(),
		`SELECT id, email, password_hash, created_at
         FROM users
         WHERE email = $1`,
		email,
	).Scan(
		&userId,
		&userEmail,
		&passwordHash,
		&createdAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			t.Fatal("expected registered user to exist, but no user was found")
		}

		t.Fatalf("failed to retrieve registered user: %v", err)
	}

	password := "password123"

	valid, err := auth.VerifyPassword(password, passwordHash)
	if err != nil {
		t.Fatal(err)
	}

	if !valid {
		t.Fatal("stored password hash does not match the original password")
	}

	var response map[string]json.RawMessage

	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}

	if _, exists := response["password_hash"]; exists {
		t.Fatal("password hash should not be exposed")
	}

	if userId <= 0 {
		t.Fatal("expected a valid user ID")
	}

	if userEmail != email {
		t.Fatalf("expected email %q, got %q", email, userEmail)
	}

	if createdAt.IsZero() {
		t.Fatal("expected created_at to be populated")
	}

}

func TestInvalidEmailRegistrationIntegration(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL_TEST")
	if databaseURL == "" {
		t.Fatal("DATABASE_URL_TEST is not set")
	}

	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		t.Fatalf("failed to create connection pool: %v", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		pool.Close()
		t.Fatalf("failed to ping database: %v", err)
	}

	email := "register-integration-test@.com"

	t.Cleanup(func() {

		_, err := pool.Exec(
			context.Background(),
			`DELETE FROM users WHERE email = $1`,
			email,
		)
		if err != nil {
			t.Errorf("failed to clean up test user: %v", err)
		}

		pool.Close()
	})

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	secret := []byte(cfg.JWTSecret)

	userRepo := users.NewPostgresRepository(pool)
	userService := users.NewService(userRepo)
	userHandler := users.NewHandler(userService, secret)

	body := `{
    "email": "register-integration-test@.com",
    "password": "password123"
}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/register",
		strings.NewReader(body),
	)

	req.Header.Set("User-Agent", "Integration Test Browser")
	req.Header.Set("X-Device-Name", "Integration Laptop")

	rec := httptest.NewRecorder()

	userHandler.Register(rec, req)

	if rec.Code != 400 {
		t.Fatalf("expected 400  invalid email, got %d: %s", rec.Code, rec.Body.String())
	}

	var userId int64
	var userEmail string
	var passwordHash string
	var createdAt time.Time

	err = pool.QueryRow(
		context.Background(),
		`SELECT id, email, password_hash, created_at
         FROM users
         WHERE email = $1`,
		email,
	).Scan(
		&userId,
		&userEmail,
		&passwordHash,
		&createdAt,
	)

	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("expected registered user to not exist, but a user was found")
	}

}

func TestInvalidPasswordRegistrationIntegration(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL_TEST")
	if databaseURL == "" {
		t.Fatal("DATABASE_URL_TEST is not set")
	}

	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		t.Fatalf("failed to create connection pool: %v", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		pool.Close()
		t.Fatalf("failed to ping database: %v", err)
	}

	email := "register-integration-test@example.com"

	t.Cleanup(func() {

		_, err := pool.Exec(
			context.Background(),
			`DELETE FROM users WHERE email = $1`,
			email,
		)
		if err != nil {
			t.Errorf("failed to clean up test user: %v", err)
		}

		pool.Close()
	})

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	secret := []byte(cfg.JWTSecret)

	userRepo := users.NewPostgresRepository(pool)
	userService := users.NewService(userRepo)
	userHandler := users.NewHandler(userService, secret)

	body := `{
    "email": "register-integration-test@example.com",
    "password": "passwo"
}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/register",
		strings.NewReader(body),
	)

	req.Header.Set("User-Agent", "Integration Test Browser")
	req.Header.Set("X-Device-Name", "Integration Laptop")

	rec := httptest.NewRecorder()

	userHandler.Register(rec, req)

	if rec.Code != 400 {
		t.Fatalf("expected 400  invalid password, got %d: %s", rec.Code, rec.Body.String())
	}

	var userId int64
	var userEmail string
	var passwordHash string
	var createdAt time.Time

	err = pool.QueryRow(
		context.Background(),
		`SELECT id, email, password_hash, created_at
         FROM users
         WHERE email = $1`,
		email,
	).Scan(
		&userId,
		&userEmail,
		&passwordHash,
		&createdAt,
	)

	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("expected registered user to not exist, but a user was found")
	}

}

//go test ./internal/auth -run TestAuthHandler_Login_Integration -v

// go test ./internal/auth -run TestInvalidCredentialsIntegration -v

// go test ./internal/auth -run TestUnknownEmailIntegration -v

// go test ./internal/auth -run  TestRegisterIntegration -v

// go test ./internal/auth -run  TestDuplicateRegistrationIntegration -v

// go test ./internal/auth -run  TestInvalidEmailRegistrationIntegration -v

// go test ./internal/auth -run  TestInvalidPasswordRegistrationIntegration -v
