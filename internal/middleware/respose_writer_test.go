package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestStatusRecorder(t *testing.T) {
	rec := httptest.NewRecorder()

	recorder := &statusRecorder{
		ResponseWriter: rec,
	}

	recorder.WriteHeader(http.StatusNotFound)
	recorder.WriteHeader(http.StatusOK)

	if recorder.status != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", recorder.status)
	}

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected response status 404, got %d", rec.Code)
	}
}

func TestStatusRecorderDefaultsToOK(t *testing.T) {
	rec := httptest.NewRecorder()

	recorder := &statusRecorder{
		ResponseWriter: rec,
	}

	recorder.Write([]byte("Hello"))

	if recorder.status != http.StatusOK {
		t.Fatalf("expected status 200, got %d", recorder.status)
	}
}

func TestStatusRecorderKeepsExplicitStatus(t *testing.T) {
	rec := httptest.NewRecorder()
	recorder := &statusRecorder{
		ResponseWriter: rec,
	}

	recorder.WriteHeader(http.StatusNotFound)
	recorder.Write([]byte("Note not found"))

	if recorder.status != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", recorder.status)
	}

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected response status 404, got %d", rec.Code)
	}
}

func TestStatusRecorderKeepsExplicitStatusAfterChangingBody(t *testing.T) {
	rec := httptest.NewRecorder()
	recorder := &statusRecorder{
		ResponseWriter: rec,
	}

	recorder.WriteHeader(http.StatusNotFound)
	recorder.Write([]byte("Not found"))

	if recorder.status != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", recorder.status)
	}
}

// Add a test where the handler:
// 1. Calls WriteHeader(http.StatusNotFound).
// 2. Writes "Not found" to the response body.
// 3. Checks that the recorder still holds 404, not 200.
// go test ./internal/middleware -v
