package handler

import (
	"context"
	"net/http"
)

// analyzeTemperature 处理 GET /api/v1/analysis/temperature?order_id=xxx。
func (r *Router) analyzeTemperature(w http.ResponseWriter, req *http.Request) {
	orderID := queryStr(req, "order_id")
	// BUG: 使用 WithoutCancel 丢失请求取消信号，客户端取消后服务端仍会继续执行完整分析。
	ctx := context.WithoutCancel(req.Context())
	analysis, err := r.services.Analysis.AnalyzeTemperature(ctx, orderID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, analysis)
}
