package users

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandler_Register(t *testing.T) {
	repo := &fakeRepository{}
	service := NewService(repo)
	handler := NewHandler(service, []byte("test-secret"))

	body := `{
        "email": "USER@example.com",
        "password": "StrongPassword123"
    }`

	req := httptest.NewRequest(
		http.MethodPost,
		"/register",
		strings.NewReader(body),
	)

	recorder := httptest.NewRecorder()

	handler.Register(recorder, req)

	if recorder.Code != http.StatusCreated {
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusCreated,
			recorder.Code,
			recorder.Body.String(),
		)
	}

	var user User

	if err := json.Unmarshal(recorder.Body.Bytes(), &user); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if user.Email != "user@example.com" {
		t.Errorf("unexpected email: %q", user.Email)
	}

	responseBody := recorder.Body.String()

	if strings.Contains(responseBody, "password_hash") {
		t.Fatal("response exposed password hash")
	}

	if strings.Contains(responseBody, "StrongPassword123") {
		t.Fatal("response exposed plaintext password")
	}
}

func TestHandler_Register_EmailExists(t *testing.T) {
	repo := &fakeRepository{
		err: ErrEmailExists,
	}

	service := NewService(repo)
	handler := NewHandler(service, []byte("test-secret"))

	body := `{
        "email": "user@example.com",
        "password": "StrongPassword123"
    }`

	req := httptest.NewRequest(
		http.MethodPost,
		"/register",
		strings.NewReader(body),
	)

	recorder := httptest.NewRecorder()

	handler.Register(recorder, req)

	if recorder.Code != http.StatusConflict {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusConflict,
			recorder.Code,
		)
	}
}

func TestHandler_Register_InvalidJSON(t *testing.T) {
	repo := &fakeRepository{}
	service := NewService(repo)
	handler := NewHandler(service, []byte("test-secret"))

	req := httptest.NewRequest(
		http.MethodPost,
		"/register",
		strings.NewReader(`{"email":`),
	)

	recorder := httptest.NewRecorder()

	handler.Register(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusBadRequest,
			recorder.Code,
		)
	}

	if repo.createdEmail != "" {
		t.Fatal("repository should not be called for invalid JSON")
	}
}

func TestHandler_Register_UnknownField(t *testing.T) {
	repo := &fakeRepository{}
	service := NewService(repo)
	handler := NewHandler(service, []byte("test-secret"))

	body := `{
        "email": "user@example.com",
        "password": "StrongPassword123",
        "is_admin": true
    }`

	req := httptest.NewRequest(
		http.MethodPost,
		"/register",
		strings.NewReader(body),
	)

	recorder := httptest.NewRecorder()

	handler.Register(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusBadRequest,
			recorder.Code,
		)
	}

	if repo.createdEmail != "" {
		t.Fatal("repository should not be called for unknown fields")
	}
}

func TestHandler_Register_MultipleJSONValues(t *testing.T) {
	repo := &fakeRepository{}
	service := NewService(repo)
	handler := NewHandler(service, []byte("test-secret"))

	body := `{"email":"user@example.com","password":"StrongPassword123"}
             {"email":"another@example.com","password":"AnotherPassword123"}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/register",
		strings.NewReader(body),
	)

	recorder := httptest.NewRecorder()

	handler.Register(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusBadRequest,
			recorder.Code,
		)
	}

	if repo.createdEmail != "" {
		t.Fatal("repository should not be called for multiple JSON values")
	}
}

func TestHandler_Register_OversizedBody(t *testing.T) {
	repo := &fakeRepository{}
	service := NewService(repo)
	handler := NewHandler(service, []byte("test-secret"))

	body := `{"email":"user@example.com","password":"StrongPassword123","extra":"` +
		strings.Repeat("a", 1<<20) + `"}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/register",
		strings.NewReader(body),
	)

	recorder := httptest.NewRecorder()

	handler.Register(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusBadRequest,
			recorder.Code,
		)
	}

	if repo.createdEmail != "" {
		t.Fatal("repository should not be called for oversized requests")
	}
}

func TestHandler_Register_InvalidEmail(t *testing.T) {
	repo := &fakeRepository{}
	service := NewService(repo)
	handler := NewHandler(service, []byte("test-secret"))

	body := `{
        "email": "not-an-email",
        "password": "StrongPassword123"
    }`

	req := httptest.NewRequest(
		http.MethodPost,
		"/register",
		strings.NewReader(body),
	)

	recorder := httptest.NewRecorder()

	handler.Register(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusBadRequest,
			recorder.Code,
		)
	}

	if repo.createdEmail != "" {
		t.Fatal("repository should not be called for invalid email")
	}
}

func TestHandler_Register_InvalidPassword(t *testing.T) {
	repo := &fakeRepository{}
	service := NewService(repo)
	handler := NewHandler(service, []byte("test-secret"))

	body := `{
        "email": "user@example.com",
        "password": "short"
    }`

	req := httptest.NewRequest(
		http.MethodPost,
		"/register",
		strings.NewReader(body),
	)

	recorder := httptest.NewRecorder()

	handler.Register(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusBadRequest,
			recorder.Code,
		)
	}

	if repo.createdEmail != "" {
		t.Fatal("repository should not be called for invalid password")
	}
}
