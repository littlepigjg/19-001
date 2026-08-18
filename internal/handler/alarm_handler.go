package handler

import (
	"net/http"
)

// listAlarms 处理 GET /api/v1/alarms。
func (r *Router) listAlarms(w http.ResponseWriter, req *http.Request) {
	page := queryInt(req, "page", 1)
	size := queryInt(req, "size", 10)
	orderID := queryStr(req, "order_id")
	status := queryStr(req, "status")
	severity := queryStr(req, "severity")

	items, total, err := r.services.Alarm.ListAlarms(req.Context(), orderID, status, severity, page, size)
	if err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, map[string]interface{}{
		"items": items,
		"total": total,
		"page":  page,
		"size":  size,
	})
}

// getAlarm 处理 GET /api/v1/alarms/{id}。
func (r *Router) getAlarm(w http.ResponseWriter, req *http.Request) {
	alarm, err := r.services.Alarm.GetAlarm(req.Context(), pathParam(req, "id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, alarm)
}

// ackAlarm 处理 PATCH /api/v1/alarms/{id}/ack。
func (r *Router) ackAlarm(w http.ResponseWriter, req *http.Request) {
	var in struct {
		By string `json:"by"`
	}
	if err := decodeBody(w, req, &in); err != nil {
		return
	}
	alarm, err := r.services.Alarm.AcknowledgeAlarm(req.Context(), pathParam(req, "id"), in.By)
	if err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, alarm)
}
