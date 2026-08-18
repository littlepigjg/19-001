package handler

import (
	"net/http"
)

// orderStats 处理 GET /api/v1/stats/orders。
func (r *Router) orderStats(w http.ResponseWriter, req *http.Request) {
	stats, err := r.services.Stats.OrderStats(req.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, stats)
}

// temperatureStats 处理 GET /api/v1/stats/temperature?order_id=xxx。
func (r *Router) temperatureStats(w http.ResponseWriter, req *http.Request) {
	orderID := queryStr(req, "order_id")
	stats, err := r.services.Stats.TemperatureStats(req.Context(), orderID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, stats)
}

// alarmStats 处理 GET /api/v1/stats/alarms。
func (r *Router) alarmStats(w http.ResponseWriter, req *http.Request) {
	stats, err := r.services.Stats.AlarmStats(req.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, stats)
}
