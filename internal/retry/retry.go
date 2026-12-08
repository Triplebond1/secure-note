package retry

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"
)

func Retry(
	ctx context.Context,
	maxAttempts int,
	operation func(context.Context) error,
	shouldRetry func(error) bool,
) error {
	if maxAttempts <= 0 {
		return errors.New("maxAttempts must be greater than zero")
	}

	if operation == nil {
		return errors.New("operation cannot be nil")
	}

	if shouldRetry == nil {
		return errors.New("shouldRetry cannot be nil")
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	const (
		baseDelay = time.Second
		maxDelay  = 30 * time.Second
	)

	for attempt := 1; attempt <= maxAttempts; attempt++ {

		// Check whether the context has been cancelled.
		if err := ctx.Err(); err != nil {
			return err
		}

		// Execute the operation.
		err := operation(ctx)

		if ctx.Err() != nil {
			return ctx.Err()
		}

		// Operation succeeded.
		if err == nil {
			return nil
		}

		// Stop if there are no attempts remaining
		// or the error is not retryable.
		if attempt == maxAttempts || !shouldRetry(err) {
			return fmt.Errorf("operation failed: %w", err)
		}

		// Calculate exponential backoff.
		delay := baseDelay * time.Duration(1<<uint(attempt-1))

		// Enforce maximum delay.
		if delay > maxDelay {
			delay = maxDelay
		}

		jitter := time.Duration(rand.Int63n(int64(delay)))

		// Wait, but allow context cancellation.
		timer := time.NewTimer(jitter)

		select {
		case <-timer.C:
			// Continue to the next attempt.

		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		}
	}

	return errors.New("retry attempts exhausted")
}
