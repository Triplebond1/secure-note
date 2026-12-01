package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetUserID(t *testing.T) {
	ctx := context.WithValue(context.Background(), UserIDKey, "user-123")

	userID, ok := GetUserID(ctx)

	if !ok {
		t.Fatal("expected user ID to exist")
	}

	if userID != "user-123" {
		t.Fatalf("expected user-123, got %s", userID)
	}
}
func TestAuthMiddleware(t *testing.T) {
	secret := []byte("a-very-long-secret-key-for-testing")

	token, err := GenerateAccessToken("user-123", secret)
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodGet, "/notes", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	rec := httptest.NewRecorder()

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, ok := GetUserID(r.Context())
		if !ok {
			t.Error("expected user ID in request context")
			return
		}

		if userID != "user-123" {
			t.Errorf("expected user-123, got %s", userID)
			return
		}

		w.WriteHeader(http.StatusOK)
	})

	handler := AuthMiddleware(secret, next)

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

}

func TestAuthMiddlewareRejectsInvalidToken(t *testing.T) {
	secret := []byte("a-very-long-secret-key-for-testing")

	// token, err := GenerateAccessToken("user-123", secret)
	// if err != nil {
	// 	t.Fatal(err)
	// }

	req := httptest.NewRequest(http.MethodGet, "/notes", nil)
	req.Header.Set("Authorization", "Bearer "+"invalid-token")

	rec := httptest.NewRecorder()

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, ok := GetUserID(r.Context())
		if !ok {
			t.Error("expected user ID in request context")
			return
		}

		if userID != "user-123" {
			t.Errorf("expected user-123, got %s", userID)
			return
		}

		w.WriteHeader(http.StatusOK)
	})

	handler := AuthMiddleware(secret, next)

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", rec.Code)
	}

}

func TestAuthMiddlewareRejectsInvalidHeader(t *testing.T) {
	secret := []byte("a-very-long-secret-key-for-testing")

	// token, err := GenerateAccessToken("user-123", secret)
	// if err != nil {
	// 	t.Fatal(err)
	// }

	req := httptest.NewRequest(http.MethodGet, "/notes", nil)
	// req.Header.Set("Authorization", "Bearer "+"invalid-token")

	rec := httptest.NewRecorder()

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, ok := GetUserID(r.Context())
		if !ok {
			t.Error("expected user ID in request context")
			return
		}

		if userID != "user-123" {
			t.Errorf("expected user-123, got %s", userID)
			return
		}

		w.WriteHeader(http.StatusOK)
	})

	handler := AuthMiddleware(secret, next)

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", rec.Code)
	}
}
