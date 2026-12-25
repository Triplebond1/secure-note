package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

type MockRefreshService struct {
	ReceivedToken    string
	ReplacementToken string
	AccessToken      string
	ReturnError      error
}

func (m *MockRefreshService) Refresh(
	ctx context.Context,
	token string,
) (RefreshResult, error) {
	m.ReceivedToken = token
	return RefreshResult{
		RefreshToken: m.ReplacementToken,
		AccessToken:  m.AccessToken,
	}, m.ReturnError
}

func TestRefreshHandler_MissingCookie(t *testing.T) {
	handler := NewRefreshHandler(nil)

	req := httptest.NewRequest(http.MethodPost, "/refresh", nil)
	rec := httptest.NewRecorder()

	handler.Refresh(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d",
			http.StatusUnauthorized, rec.Code)
	}
}

func TestRefreshHandler_Success(t *testing.T) {
	mockService := &MockRefreshService{
		ReplacementToken: "new_refresh_token",
		AccessToken:      "new_access_token",
	}

	handler := NewRefreshHandler(mockService)

	req := httptest.NewRequest(http.MethodPost, "/refresh", nil)
	req.AddCookie(&http.Cookie{
		Name:  "refresh_token",
		Value: "old_refresh_token",
	})
	rec := httptest.NewRecorder()

	handler.Refresh(rec, req)

	// if rec.Body.String() != "{\"access_token\":\"new_access_token\"}\n" {
	// 	t.Fatalf("unexpected response body: %s", rec.Body.String())
	// }

	var response map[string]string

	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response["access_token"] != "new_access_token" {
		t.Fatalf("expected new_access_token, got %q",
			response["access_token"])
	}

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d",
			http.StatusOK, rec.Code)
	}

	if mockService.ReceivedToken != "old_refresh_token" {
		t.Fatalf("expected service to receive old_refresh_token, got %q",
			mockService.ReceivedToken)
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
		t.Fatal("refresh_token cookie not found")
	}
	if len(cookies) == 0 {
		t.Fatalf("expected HttpOnly cookie, got none")
	}

	if refreshCookie.Name != "refresh_token" || refreshCookie.Value != "new_refresh_token" {
		t.Fatalf("expected HttpOnly cookie with new_refresh_token, got %v", refreshCookie)
	}

	if !refreshCookie.HttpOnly {
		t.Fatalf("expected HttpOnly cookie, got %v", refreshCookie)
	}

	if !refreshCookie.Secure {
		t.Fatalf("expected Secure cookie, got %v", refreshCookie)
	}

}

func TestRefreshHandler_RefreshFailed(t *testing.T) {
	mockService := &MockRefreshService{
		ReturnError: ErrRefreshTokenReused,
	}
	handler := NewRefreshHandler(mockService)

	req := httptest.NewRequest(http.MethodPost, "/refresh", nil)
	req.AddCookie(&http.Cookie{
		Name:  "refresh_token",
		Value: "old_refresh_token",
	})

	rec := httptest.NewRecorder()

	handler.Refresh(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d",
			http.StatusUnauthorized, rec.Code)
	}

	if mockService.ReceivedToken != "old_refresh_token" {
		t.Fatalf("expected service to receive old_refresh_token, got %q",
			mockService.ReceivedToken)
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
		t.Fatal("refresh_token cookie not found")
	}

	if refreshCookie.MaxAge != -1 {
		t.Fatalf("expected cookie to be deleted, got MaxAge %d", refreshCookie.MaxAge)
	}
}

//go test ./internal/auth -run TestRefreshHandler_Success -v
