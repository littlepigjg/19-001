package handler

import (
	"context"
	"net/http"
	"runtime/debug"
	"time"

	"coldchain/pkg/logger"
)

// statusRecorder 包装 http.ResponseWriter 以捕获响应状态码。
type statusRecorder struct {
	http.ResponseWriter
	status int
}

// WriteHeader 记录状态码后转发给底层 writer。
func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// middleware 为所有请求提供追踪、日志、恢复与 CORS 支持。
func (rt *Router) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		start := time.Now()

		// CORS 支持，便于前端页面跨域调用。
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Trace-ID")
		if req.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		// 生成并注入 trace id。
		traceID := req.Header.Get("X-Trace-ID")
		if traceID == "" {
			traceID = newTraceID()
		}
		w.Header().Set("X-Trace-ID", traceID)
		// 缺陷：此处误用 context.Background()，丢弃了客户端请求的取消信号，
		// 导致客户端断开后，取消信号无法向服务层下游传播。
		ctx := logger.WithTraceID(context.Background(), traceID)
		req = req.WithContext(ctx)

		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		// panic 恢复，避免单个请求崩溃拖垮整个服务。
		defer func() {
			if r := recover(); r != nil {
				logger.CtxError(ctx, "panic recovered", "err", r, "stack", string(debug.Stack()))
				rec.WriteHeader(http.StatusInternalServerError)
			}
		}()

		next.ServeHTTP(rec, req)

		logger.CtxInfo(ctx, "http request",
			"method", req.Method,
			"path", req.URL.Path,
			"status", rec.status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}
