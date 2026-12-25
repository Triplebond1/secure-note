package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type MockAuthService struct {
	ReceivedEmail    string
	ReceivedPassword string
	ReceivedDevice   string
	ReceivedAgent    string
	ReceivedIP       string

	Result RefreshResult
	Err    error
	Calls  int
}

func (m *MockAuthService) Login(
	ctx context.Context,
	email, password, deviceName, userAgent, ipAddress string,
) (RefreshResult, error) {
	m.ReceivedEmail = email
	m.ReceivedPassword = password
	m.ReceivedDevice = deviceName
	m.ReceivedAgent = userAgent
	m.ReceivedIP = ipAddress
	m.Calls++

	return m.Result, m.Err
}

func TestAuthHandler_Login_Success(t *testing.T) {
	mock := &MockAuthService{
		Result: RefreshResult{
			AccessToken:  "test-access-token",
			RefreshToken: "test-refresh-token",
		},
	}

	handler := NewAuthHandler(mock)

	body := `{
        "email": "test@example.com",
        "password": "password123"
    }`

	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(body))
	req.Header.Set("User-Agent", "Test Browser")
	req.Header.Set("X-Device-Name", "Laptop")

	rec := httptest.NewRecorder()

	handler.Login(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var response map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}

	if response["access_token"] != "test-access-token" {
		t.Fatal("unexpected access token")
	}

	if response["refresh_token"] != "" {
		t.Fatal("refresh token must not appear in JSON response")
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

	if !refreshCookie.HttpOnly {
		t.Error("expected refresh token cookie to be HttpOnly")
	}

	if !refreshCookie.Secure {
		t.Error("expected Secure cookie")
	}

	if refreshCookie.Path != "/" {
		t.Errorf("expected cookie path '/', got %q", refreshCookie.Path)
	}

	if refreshCookie.SameSite != http.SameSiteStrictMode {
		t.Errorf("expected SameSite Strict, got %v", refreshCookie.SameSite)
	}

	if refreshCookie.Expires.IsZero() {
		t.Error("expected cookie expiration to be set")
	}
}

func TestInvalidCredentials(t *testing.T) {
	mock := &MockAuthService{
		Result: RefreshResult{},
		Err:    ErrInvalidCredentials,
	}

	handler := NewAuthHandler(mock)

	body := `{
        "email": "test@example.com",
        "password": "password123"
    }`

	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(body))
	req.Header.Set("User-Agent", "Test Browser")
	req.Header.Set("X-Device-Name", "Laptop")

	rec := httptest.NewRecorder()

	handler.Login(rec, req)

	if rec.Code != 401 {
		t.Fatalf("expected status 401 unauthorized, got %d", rec.Code)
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
		t.Fatalf("expected invalid credentials message got :%v", rec.Body.String())
	}

}

func TestLoginInternalError(t *testing.T) {
	mock := &MockAuthService{
		Result: RefreshResult{},
		Err:    ErrDatabaseConnectionFailed,
	}

	handler := NewAuthHandler(mock)

	body := `{
        "email": "test@example.com",
        "password": "password123"
    }`

	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(body))
	req.Header.Set("User-Agent", "Test Browser")
	req.Header.Set("X-Device-Name", "Laptop")

	rec := httptest.NewRecorder()

	handler.Login(rec, req)

	if rec.Code != 500 {
		t.Fatalf("expected status 500 database connection failed, got %d", rec.Code)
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

	if !strings.Contains(rec.Body.String(), "internal server error") {

		t.Fatalf("expectedinternal server error message got :%v", rec.Body.String())
	}
}

func TestLoginInvalidJSON(t *testing.T) {
	mock := &MockAuthService{
		Result: RefreshResult{},
		Err:    ErrInvalidRequest,
	}

	handler := NewAuthHandler(mock)

	body := `{
        "email": "test@example.com",
        "password":
    }`

	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(body))
	req.Header.Set("User-Agent", "Test Browser")
	req.Header.Set("X-Device-Name", "Laptop")

	rec := httptest.NewRecorder()

	handler.Login(rec, req)

	if mock.Calls != 0 {
		t.Fatalf("expected service not to be called, got %d calls", mock.Calls)
	}

	if rec.Code != 400 {
		t.Fatalf("expected status 400 invalid request error, got %d", rec.Code)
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

	if !strings.Contains(rec.Body.String(), "invalid request body") {
		t.Fatalf("expected invalid request body got :%v", rec.Body.String())
	}

}

func TestLoginUnknownFields(t *testing.T) {
	mock := &MockAuthService{
		Result: RefreshResult{},
		Err:    ErrInvalidRequest,
	}

	handler := NewAuthHandler(mock)

	body := `{
    "email": "test@example.com",
    "password": "password123",
    "is_admin": true
	}`

	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(body))
	req.Header.Set("User-Agent", "Test Browser")
	req.Header.Set("X-Device-Name", "Laptop")

	rec := httptest.NewRecorder()

	handler.Login(rec, req)

	if mock.Calls != 0 {
		t.Fatalf("expected service not to be called, got %d calls", mock.Calls)
	}

	if rec.Code != 400 {
		t.Fatalf("expected status 400 invalid request error, got %d", rec.Code)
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

	if !strings.Contains(rec.Body.String(), "invalid request body") {
		t.Fatalf("expected invalid request body got :%v", rec.Body.String())
	}
}
func TestLoginMultipleJSONFields(t *testing.T) {
	mock := &MockAuthService{
		Result: RefreshResult{},
		Err:    ErrInvalidRequest,
	}

	handler := NewAuthHandler(mock)

	body := `{"email":"test@example.com","password":"password123"} 
			{"is_admin":true}`

	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(body))
	req.Header.Set("User-Agent", "Test Browser")
	req.Header.Set("X-Device-Name", "Laptop")

	rec := httptest.NewRecorder()

	handler.Login(rec, req)

	if mock.Calls != 0 {
		t.Fatalf("expected service not to be called, got %d calls", mock.Calls)
	}

	if rec.Code != 400 {
		t.Fatalf("expected status 400 invalid request error, got %d", rec.Code)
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

	if !strings.Contains(rec.Body.String(), "request must contain only one JSON value") {
		t.Fatalf("expected request must contain only one JSON value :%v", rec.Body.String())
	}
}

func TestLoginBodyTooLarge(t *testing.T) {
	mock := &MockAuthService{
		Result: RefreshResult{},
		Err:    ErrInvalidRequest,
	}

	handler := NewAuthHandler(mock)

	body := `{"email":"test@example.com","password":"` +
		strings.Repeat("a", 1<<20) +
		`"}`

	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(body))
	req.Header.Set("User-Agent", "Test Browser")
	req.Header.Set("X-Device-Name", "Laptop")

	rec := httptest.NewRecorder()

	handler.Login(rec, req)

	if mock.Calls != 0 {
		t.Fatalf("expected service not to be called, got %d calls", mock.Calls)
	}

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected status 413, got %d; body: %s", rec.Code, rec.Body.String())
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

	if !strings.Contains(rec.Body.String(), "request body too large") {
		t.Fatalf("expected request body too large, got: %s", rec.Body.String())
	}
}

//go test ./internal/auth -run TestLoginBodyTooLarge -v
