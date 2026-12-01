package middleware

import (
	"log/slog"
	"net/http"
	"time"
)

func LoggingMiddleware(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		requestID, _ := GetRequestID(r.Context())

		logger.Info("request received",
			"request_id", requestID,
			"method", r.Method,
			"path", r.URL.Path,
		)

		recorder := &statusRecorder{
			ResponseWriter: w,
		}

		next.ServeHTTP(recorder, r)

		if recorder.status == 0 {
			recorder.status = http.StatusOK
		}

		duration := time.Since(start)

		logger.Info("request completed",
			"request_id", requestID,
			"status", recorder.status,
			"duration", duration,
		)
	})
}
