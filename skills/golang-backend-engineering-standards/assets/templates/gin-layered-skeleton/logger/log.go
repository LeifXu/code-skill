package logger

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"

	"gin-layered-skeleton/global"

	"go.uber.org/zap"
)

const (
	// RequestIDKey is the Gin context key for request ids.
	RequestIDKey = "request_id"
	// RequestIDHeader is the standard request id header.
	RequestIDHeader = "X-Request-Id"
)

// requestIDContextKey is an unexported key type so context values set here
// cannot collide with keys from other packages.
type requestIDContextKey struct{}

// InitLogger creates a zap logger.
func InitLogger(appName, level, format string) (*zap.Logger, error) {
	cfg := zap.NewProductionConfig()
	if err := cfg.Level.UnmarshalText([]byte(level)); err != nil {
		return nil, fmt.Errorf("invalid log level: %w", err)
	}
	cfg.Encoding = format
	log, err := cfg.Build()
	if err != nil {
		return nil, fmt.Errorf("initialize logger: %w", err)
	}
	return log.With(zap.String("app", appName)), nil
}

// WithRequestID stores request id in context.
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDContextKey{}, requestID)
}

// RequestIDFromContext extracts request id from context.
func RequestIDFromContext(ctx context.Context) string {
	value, _ := ctx.Value(requestIDContextKey{}).(string)
	return value
}

// Info logs an info entry.
func Info(ctx context.Context, module string, layer string, action string, message string, kv ...any) {
	log(ctx, global.Log, module, layer, action, message, kv...)
}

// Error logs an error entry.
func Error(ctx context.Context, module string, layer string, action string, message string, kv ...any) {
	logError(ctx, global.Log, module, layer, action, message, kv...)
}

func log(ctx context.Context, log *zap.Logger, module string, layer string, action string, message string, kv ...any) {
	if log == nil {
		return
	}

	fields := []zap.Field{
		zap.String("module", module),
		zap.String("layer", layer),
		zap.String("action", action),
	}
	if requestID := RequestIDFromContext(ctx); requestID != "" {
		fields = append(fields, zap.String("request_id", requestID))
	}
	fields = append(fields, toFields(kv...)...)
	log.Info(message, fields...)
}

func logError(ctx context.Context, log *zap.Logger, module string, layer string, action string, message string, kv ...any) {
	if log == nil {
		return
	}

	fields := []zap.Field{
		zap.String("module", module),
		zap.String("layer", layer),
		zap.String("action", action),
	}
	if requestID := RequestIDFromContext(ctx); requestID != "" {
		fields = append(fields, zap.String("request_id", requestID))
	}
	fields = append(fields, toFields(kv...)...)
	log.Error(message, fields...)
}

func toFields(kv ...any) []zap.Field {
	fields := make([]zap.Field, 0, len(kv)/2)
	for i := 0; i+1 < len(kv); i += 2 {
		key, _ := kv[i].(string)
		fields = append(fields, zap.Any(key, kv[i+1]))
	}
	return fields
}

// ErrorSummary classifies causes without logging untrusted driver or SDK messages.
func ErrorSummary(err error) string {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "deadline exceeded"
	case errors.Is(err, context.Canceled):
		return "request canceled"
	case errors.Is(err, driver.ErrBadConn), errors.Is(err, sql.ErrConnDone):
		return "db unavailable"
	default:
		return fmt.Sprintf("failure (%T)", err)
	}
}
