package logger

import (
	"context"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type loggerRequestID string
type loggerTraceID string

const (
	loggerRequestIDKey loggerRequestID = "x-request-id"
	loggerTraceIDKey   loggerTraceID   = "x-trace-id"
)

type Logger interface {
	Info(ctx context.Context, msg string, fields ...zap.Field)
	Error(ctx context.Context, msg string, fields ...zap.Field)
	Debug(ctx context.Context, msg string, fields ...zap.Field)
	Sync() error
}

type LoggerImpl struct {
	z *zap.Logger
}

func NewLogger(env string) (Logger, error) {
	var config zap.Config

	if env == "production" {
		config = zap.NewProductionConfig()
		config.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	} else {
		config = zap.NewDevelopmentConfig()
		config.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
		config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	}

	zapLogger, err := config.Build()
	if err != nil {
		return nil, err
	}

	zap.ReplaceGlobals(zapLogger)

	return &LoggerImpl{z: zapLogger}, nil
}

func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, loggerRequestIDKey, requestID)
}

func WithTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, loggerTraceIDKey, traceID)
}

func getRequestID(ctx context.Context) string {
	if id, ok := ctx.Value(loggerRequestIDKey).(string); ok {
		return id
	}
	return ""
}

func (l *LoggerImpl) Info(ctx context.Context, msg string, fields ...zap.Field) {
	requestID := getRequestID(ctx)
	if requestID != "" {
		fields = append(fields, zap.String(string(loggerRequestIDKey), requestID))
	}
	l.z.Info(msg, fields...)
}

func (l *LoggerImpl) Error(ctx context.Context, msg string, fields ...zap.Field) {
	requestID := getRequestID(ctx)
	if requestID != "" {
		fields = append(fields, zap.String(string(loggerRequestIDKey), requestID))
	}
	l.z.Error(msg, fields...)
}

func (l *LoggerImpl) Debug(ctx context.Context, msg string, fields ...zap.Field) {
	requestID := getRequestID(ctx)
	if requestID != "" {
		fields = append(fields, zap.String(string(loggerRequestIDKey), requestID))
	}
	l.z.Debug(msg, fields...)
}

func (l *LoggerImpl) Sync() error {
	return l.z.Sync()
}
