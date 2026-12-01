package middleware

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLoggingMiddleware(t *testing.T) {
	var logOutput bytes.Buffer

	logger := slog.New(slog.NewJSONHandler(&logOutput, nil))

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})

	handler := LoggingMiddleware(logger, next)

	ctx := context.WithValue(context.Background(), RequestIDKey, "test-request-123")

	req := httptest.NewRequest(http.MethodGet, "/notes", nil)
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if !strings.Contains(logOutput.String(), `"status":404`) {
		t.Fatal("expected log to contain status 404")
	}

	if !strings.Contains(logOutput.String(), "request completed") {
		t.Fatal("expected completion log")
	}

	if !strings.Contains(logOutput.String(), `"duration"`) {
		t.Fatal("expected log to contain request duration")
	}

	if !strings.Contains(logOutput.String(), "test-request-123") {
		t.Fatal("expected log to contain request ID")
	}

	if !strings.Contains(logOutput.String(), `"path":"/notes"`) {
		t.Fatal("expected log to contain request path")
	}
}
