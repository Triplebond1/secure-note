package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"

	logger "github.com/Triplebond1/secure-notes/internal/loggger"
)

type contextKey string

const RequestIDKey contextKey = "requestID"

func generateRequestID() (string, error) {
	bytes := make([]byte, 16)

	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}

	return hex.EncodeToString(bytes), nil
}

// func RequestIDMiddleware(next http.Handler) http.Handler {
// 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		requestID, err := generateRequestID()
// 		if err != nil {
// 			http.Error(w, "Internal server error", http.StatusInternalServerError)
// 			return
// 		}

// 		ctx := context.WithValue(r.Context(), RequestIDKey, requestID)
// 		r = r.WithContext(ctx)

// 		w.Header().Set("X-Request-ID", requestID)

// 		next.ServeHTTP(w, r)
// 	})
// }

func RequestIDMiddleware(next http.Handler, baseLogger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID, err := generateRequestID()
		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		requestLogger := baseLogger.With(
			"request_id", requestID,
		)

		ctx := context.WithValue(r.Context(), RequestIDKey, requestID)
		ctx = logger.WithLogger(ctx, requestLogger)

		r = r.WithContext(ctx)

		w.Header().Set("X-Request-ID", requestID)

		next.ServeHTTP(w, r)
	})
}

func GetRequestID(ctx context.Context) (string, bool) {
	requestID, ok := ctx.Value(RequestIDKey).(string)
	if !ok {
		return "", false
	}

	return requestID, true
}
