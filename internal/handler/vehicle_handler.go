package handler

import (
	"net/http"

	"coldchain/internal/service"
)

// listVehicles 处理 GET /api/v1/vehicles。
func (r *Router) listVehicles(w http.ResponseWriter, req *http.Request) {
	items, err := r.services.Vehicle.ListVehicles(req.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, map[string]interface{}{"items": items, "total": len(items)})
}

// createVehicle 处理 POST /api/v1/vehicles。
func (r *Router) createVehicle(w http.ResponseWriter, req *http.Request) {
	var in service.CreateVehicleInput
	if err := decodeBody(w, req, &in); err != nil {
		return
	}
	vehicle, err := r.services.Vehicle.CreateVehicle(req.Context(), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeCreated(w, vehicle)
}

// getVehicle 处理 GET /api/v1/vehicles/{id}。
func (r *Router) getVehicle(w http.ResponseWriter, req *http.Request) {
	vehicle, err := r.services.Vehicle.GetVehicle(req.Context(), pathParam(req, "id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, vehicle)
}

// updateVehicle 处理 PUT /api/v1/vehicles/{id}。
func (r *Router) updateVehicle(w http.ResponseWriter, req *http.Request) {
	var in service.UpdateVehicleInput
	if err := decodeBody(w, req, &in); err != nil {
		return
	}
	vehicle, err := r.services.Vehicle.UpdateVehicle(req.Context(), pathParam(req, "id"), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, vehicle)
}

// deleteVehicle 处理 DELETE /api/v1/vehicles/{id}。
func (r *Router) deleteVehicle(w http.ResponseWriter, req *http.Request) {
	if err := r.services.Vehicle.DeleteVehicle(req.Context(), pathParam(req, "id")); err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, map[string]string{"status": "deleted"})
}
