package logger

import "testing"

func TestLogger(t *testing.T) {
	logger := New()

	logger.Info("application started",
		"port", 8080,
		"environment", "development",
	)
}
