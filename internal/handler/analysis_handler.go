package handler

import (
	"net/http"
)

// analyzeTemperature 处理 GET /api/v1/analysis/temperature?order_id=xxx。
func (r *Router) analyzeTemperature(w http.ResponseWriter, req *http.Request) {
	orderID := queryStr(req, "order_id")
	analysis, err := r.services.Analysis.AnalyzeTemperature(req.Context(), orderID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, analysis)
}
