package apperror

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestAppErrorWithoutUnderlyingError(t *testing.T) {
	err := &AppError{
		Code:    CodeInvalidInput,
		Message: "invalid note title",
	}

	got := err.Error()
	want := "invalid note title"

	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestAppErrorWithUnderlyingError(t *testing.T) {
	cause := errors.New("database connection failed")

	err := &AppError{
		Code:    CodeInternal,
		Message: "could not create note",
		Err:     cause,
	}

	got := err.Error()

	if !strings.Contains(got, "could not create note") {
		t.Errorf("expected error to contain application message, got %q", got)
	}

	if !strings.Contains(got, "database connection failed") {
		t.Errorf("expected error to contain underlying cause, got %q", got)
	}
}

func TestAppErrorUnwrap(t *testing.T) {
	cause := errors.New("record not found")

	err := &AppError{
		Code:    CodeNotFound,
		Message: "note not found",
		Err:     cause,
	}

	if !errors.Is(err, cause) {
		t.Fatal("expected errors.Is to identify the underlying error")
	}
}

func TestErrorsAsFindsAppError(t *testing.T) {
	appErr := &AppError{
		Code:    CodeInternal,
		Message: "could not retrieve notes",
		Err:     errors.New("database failure"),
	}

	// Simulate another application layer wrapping the error.
	err := fmt.Errorf("service operation failed: %w", appErr)

	var target *AppError

	if !errors.As(err, &target) {
		t.Fatal("expected errors.As to find AppError")
	}

	if target.Code != CodeInternal {
		t.Errorf("expected code %q, got %q", CodeInternal, target.Code)
	}

	if target.Message != "could not retrieve notes" {
		t.Errorf("unexpected message: %q", target.Message)
	}
}

// 1. TestNew — verify that the code and message are
// correctly assigned and Err is nil.
// 2. TestWrap — verify that the code, message and underlying
//  error are correctly assigned, and errors.Is can identify the cause.

func TestNew(t *testing.T) {
	newErr := New(CodeInternal, "could not retrieve notes")

	if newErr.Code != CodeInternal {
		t.Errorf("expected code %q, got %q", CodeInternal, newErr.Code)
	}

	if newErr.Err != nil {
		t.Errorf("expected no underlying error, got %v", newErr.Err)
	}

	if newErr.Err != nil {
		t.Errorf("expected no err but, got %q", newErr.Err)
	}

}

func TestWrap(t *testing.T) {
	cause := errors.New("database connection failed")

	wrappedErr := Wrap(
		CodeInternal,
		"could not retrieve notes",
		cause,
	)

	if wrappedErr.Code != CodeInternal {
		t.Errorf("expected code %q, got %q", CodeInternal, wrappedErr.Code)
	}

	if wrappedErr.Message != "could not retrieve notes" {
		t.Errorf("expected message %q, got %q",
			"could not retrieve notes", wrappedErr.Message)
	}

	if wrappedErr.Err != cause {
		t.Errorf("expected underlying error %v, got %v",
			cause, wrappedErr.Err)
	}

	if !errors.Is(wrappedErr, cause) {
		t.Error("expected errors.Is to identify the underlying cause")
	}
}
