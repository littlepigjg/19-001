package logger

import (
	"context"
)

// contextKey 用于在 context 中携带 trace 信息的私有键类型。
type contextKey string

// traceIDKey 为 trace id 在 context 中的键。
const traceIDKey contextKey = "trace_id"

// WithTraceID 将 trace id 写入 context。
func WithTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, traceIDKey, traceID)
}

// TraceIDFromContext 从 context 中提取 trace id。
func TraceIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v, ok := ctx.Value(traceIDKey).(string); ok {
		return v
	}
	return ""
}

// FromContext 返回携带 context 中 trace id 的日志器。
func FromContext(ctx context.Context) *Logger {
	traceID := TraceIDFromContext(ctx)
	if traceID == "" {
		return std
	}
	return std.WithField("trace_id", traceID)
}

// withTrace 在现有日志器上追加 context 中的 trace id。
func (l *Logger) withTrace(ctx context.Context) *Logger {
	traceID := TraceIDFromContext(ctx)
	if traceID == "" {
		return l
	}
	return l.WithField("trace_id", traceID)
}

// CtxDebug 在日志器上输出携带 trace id 的调试日志。
func (l *Logger) CtxDebug(ctx context.Context, msg string, kv ...interface{}) {
	l.withTrace(ctx).log(LevelDebug, msg, kv...)
}

// CtxInfo 在日志器上输出携带 trace id 的信息日志。
func (l *Logger) CtxInfo(ctx context.Context, msg string, kv ...interface{}) {
	l.withTrace(ctx).log(LevelInfo, msg, kv...)
}

// CtxWarn 在日志器上输出携带 trace id 的警告日志。
func (l *Logger) CtxWarn(ctx context.Context, msg string, kv ...interface{}) {
	l.withTrace(ctx).log(LevelWarn, msg, kv...)
}

// CtxError 在日志器上输出携带 trace id 的错误日志。
func (l *Logger) CtxError(ctx context.Context, msg string, kv ...interface{}) {
	l.withTrace(ctx).log(LevelError, msg, kv...)
}

// CtxInfo 输出携带 trace id 的信息日志。
func CtxInfo(ctx context.Context, msg string, kv ...interface{}) {
	FromContext(ctx).log(LevelInfo, msg, kv...)
}

// CtxWarn 输出携带 trace id 的警告日志。
func CtxWarn(ctx context.Context, msg string, kv ...interface{}) {
	FromContext(ctx).log(LevelWarn, msg, kv...)
}

// CtxError 输出携带 trace id 的错误日志。
func CtxError(ctx context.Context, msg string, kv ...interface{}) {
	FromContext(ctx).log(LevelError, msg, kv...)
}
