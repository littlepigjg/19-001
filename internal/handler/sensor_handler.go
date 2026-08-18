package handler

import (
	"net/http"

	"coldchain/internal/service"
)

// listSensors 处理 GET /api/v1/sensors。
func (r *Router) listSensors(w http.ResponseWriter, req *http.Request) {
	items, err := r.services.Sensor.ListSensors(req.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, map[string]interface{}{"items": items, "total": len(items)})
}

// createSensor 处理 POST /api/v1/sensors。
func (r *Router) createSensor(w http.ResponseWriter, req *http.Request) {
	var in service.CreateSensorInput
	if err := decodeBody(w, req, &in); err != nil {
		return
	}
	sensor, err := r.services.Sensor.CreateSensor(req.Context(), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeCreated(w, sensor)
}

// getSensor 处理 GET /api/v1/sensors/{id}。
func (r *Router) getSensor(w http.ResponseWriter, req *http.Request) {
	sensor, err := r.services.Sensor.GetSensor(req.Context(), pathParam(req, "id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, sensor)
}

// updateSensor 处理 PUT /api/v1/sensors/{id}。
func (r *Router) updateSensor(w http.ResponseWriter, req *http.Request) {
	var in service.UpdateSensorInput
	if err := decodeBody(w, req, &in); err != nil {
		return
	}
	sensor, err := r.services.Sensor.UpdateSensor(req.Context(), pathParam(req, "id"), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, sensor)
}

// deleteSensor 处理 DELETE /api/v1/sensors/{id}。
func (r *Router) deleteSensor(w http.ResponseWriter, req *http.Request) {
	if err := r.services.Sensor.DeleteSensor(req.Context(), pathParam(req, "id")); err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, map[string]string{"status": "deleted"})
}
