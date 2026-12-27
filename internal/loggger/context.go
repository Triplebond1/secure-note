package logger

import (
	"context"
	"log/slog"
)

type contextKey struct{}

func WithLogger(ctx context.Context, logger *slog.Logger) context.Context {
	return context.WithValue(ctx, contextKey{}, logger)
}

func FromContext(ctx context.Context) *slog.Logger {
	logger, ok := ctx.Value(contextKey{}).(*slog.Logger)

	if !ok || logger == nil {
		return slog.Default()
	}

	return logger
}

// func WithRequestID(ctx context.Context, base *slog.Logger) *slog.Logger {
// 	requestID, ok := middleware.GetRequestID(ctx)
// 	if !ok {
// 		return base
// 	}

// 	return base.With(
// 		slog.String("request_id", requestID),
// 	)
// }
