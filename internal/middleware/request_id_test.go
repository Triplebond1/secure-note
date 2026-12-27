package middleware

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequestIDMiddleware(t *testing.T) {
	var contextRequestID string

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID, ok := r.Context().Value(RequestIDKey).(string)

		if !ok || requestID == "" {
			t.Error("expected request ID in context")
			return
		}

		contextRequestID = requestID

		w.WriteHeader(http.StatusOK)
	})

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	handler := RequestIDMiddleware(next, logger)

	req := httptest.NewRequest(http.MethodGet, "/notes", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	headerRequestID := rec.Header().Get("X-Request-ID")

	if contextRequestID != headerRequestID {
		t.Fatal("request ID in context does not match response header")
	}

	requestID := rec.Header().Get("X-Request-ID")

	if requestID == "" {
		t.Fatal("expected X-Request-ID response header")
	}

}

func TestGetRequestIDWithoutValue(t *testing.T) {
	requestID, ok := GetRequestID(context.Background())

	if ok {
		t.Fatal("expected request ID not to exist")
	}

	if requestID != "" {
		t.Fatalf("expected empty request ID, got %q", requestID)
	}
}
