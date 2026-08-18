package handler

import (
	"net/http"

	"coldchain/internal/service"
)

// listThresholds 处理 GET /api/v1/thresholds。
func (r *Router) listThresholds(w http.ResponseWriter, req *http.Request) {
	items, err := r.services.Threshold.ListThresholds(req.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, map[string]interface{}{"items": items, "total": len(items)})
}

// createThreshold 处理 POST /api/v1/thresholds。
func (r *Router) createThreshold(w http.ResponseWriter, req *http.Request) {
	var in service.CreateThresholdInput
	if err := decodeBody(w, req, &in); err != nil {
		return
	}
	rule, err := r.services.Threshold.CreateThreshold(req.Context(), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeCreated(w, rule)
}

// getThreshold 处理 GET /api/v1/thresholds/{id}。
func (r *Router) getThreshold(w http.ResponseWriter, req *http.Request) {
	rule, err := r.services.Threshold.GetThreshold(req.Context(), pathParam(req, "id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, rule)
}

// updateThreshold 处理 PUT /api/v1/thresholds/{id}。
func (r *Router) updateThreshold(w http.ResponseWriter, req *http.Request) {
	var in service.UpdateThresholdInput
	if err := decodeBody(w, req, &in); err != nil {
		return
	}
	rule, err := r.services.Threshold.UpdateThreshold(req.Context(), pathParam(req, "id"), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, rule)
}

// deleteThreshold 处理 DELETE /api/v1/thresholds/{id}。
func (r *Router) deleteThreshold(w http.ResponseWriter, req *http.Request) {
	if err := r.services.Threshold.DeleteThreshold(req.Context(), pathParam(req, "id")); err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, map[string]string{"status": "deleted"})
}
