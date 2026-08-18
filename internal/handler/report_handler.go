package handler

import (
	"net/http"
)

// orderTimeline 处理 GET /api/v1/reports/orders/{id}/timeline。
func (r *Router) orderTimeline(w http.ResponseWriter, req *http.Request) {
	timeline, err := r.services.Report.OrderTimeline(req.Context(), pathParam(req, "id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, timeline)
}

// routeOverview 处理 GET /api/v1/reports/routes/{id}/overview。
func (r *Router) routeOverview(w http.ResponseWriter, req *http.Request) {
	overview, err := r.services.Report.RouteOverview(req.Context(), pathParam(req, "id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, overview)
}
