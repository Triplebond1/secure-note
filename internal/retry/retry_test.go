package retry

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRetry_SucceedsAfterFailures(t *testing.T) {
	attempts := 0

	temporaryErr := errors.New("temporary failure")

	err := Retry(
		context.Background(),
		3,
		func(ctx context.Context) error {
			attempts++

			if attempts < 3 {
				return temporaryErr
			}

			return nil
		},
		func(err error) bool {
			return errors.Is(err, temporaryErr)
		},
	)

	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if attempts != 3 {
		t.Fatalf("expected 3 attempts, got %d", attempts)
	}
}

func TestRetry_DoesNotRetryNonRetryableError(t *testing.T) {
	attempts := 0
	invalidCredentials := errors.New("invalid credentials")

	err := Retry(
		context.Background(),
		3,
		func(ctx context.Context) error {
			attempts++
			return invalidCredentials
		},
		func(err error) bool {
			return false
		},
	)

	if !errors.Is(err, invalidCredentials) {
		t.Fatalf("expected invalid credentials error, got %v", err)
	}

	if attempts != 1 {
		t.Fatalf("expected 1 attempt, got %d", attempts)
	}
}

func TestRetry_ExhaustsMaxAttempts(t *testing.T) {
	attempts := 0
	temporaryErr := errors.New("temporary failure")

	err := Retry(
		context.Background(),
		3,
		func(ctx context.Context) error {
			attempts++
			return temporaryErr
		},
		func(err error) bool {
			return true
		},
	)

	if !errors.Is(err, temporaryErr) {
		t.Fatalf("expected temporary error, got %v", err)
	}

	if attempts != 3 {
		t.Fatalf("expected 3 attempts, got %d", attempts)
	}
}

func TestRetry_ContextCancelledDuringBackoff(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	attempts := 0
	temporaryErr := errors.New("temporary failure")

	go func() {
		time.Sleep(100 * time.Millisecond)
		cancel()
	}()

	start := time.Now()

	err := Retry(
		ctx,
		3,
		func(ctx context.Context) error {
			attempts++
			return temporaryErr
		},
		func(err error) bool {
			return true
		},
	)

	elapsed := time.Since(start)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	if attempts != 1 {
		t.Fatalf("expected 1 attempt, got %d", attempts)
	}

	if elapsed > time.Second {
		t.Fatalf("retry took too long after cancellation: %v", elapsed)
	}
}

func TestRetry_ContextAlreadyCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	attempts := 0

	err := Retry(
		ctx,
		3,
		func(ctx context.Context) error {
			attempts++
			return nil
		},
		func(err error) bool {
			return true
		},
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	if attempts != 0 {
		t.Fatalf("expected 0 attempts, got %d", attempts)
	}
}
