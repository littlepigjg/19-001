package handler

import (
	"net/http"

	"coldchain/internal/service"
)

// listStations 处理 GET /api/v1/stations。
func (r *Router) listStations(w http.ResponseWriter, req *http.Request) {
	items, err := r.services.Station.ListStations(req.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, map[string]interface{}{"items": items, "total": len(items)})
}

// createStation 处理 POST /api/v1/stations。
func (r *Router) createStation(w http.ResponseWriter, req *http.Request) {
	var in service.CreateStationInput
	if err := decodeBody(w, req, &in); err != nil {
		return
	}
	station, err := r.services.Station.CreateStation(req.Context(), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeCreated(w, station)
}

// getStation 处理 GET /api/v1/stations/{id}。
func (r *Router) getStation(w http.ResponseWriter, req *http.Request) {
	station, err := r.services.Station.GetStation(req.Context(), pathParam(req, "id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, station)
}

// updateStation 处理 PUT /api/v1/stations/{id}。
func (r *Router) updateStation(w http.ResponseWriter, req *http.Request) {
	var in service.UpdateStationInput
	if err := decodeBody(w, req, &in); err != nil {
		return
	}
	station, err := r.services.Station.UpdateStation(req.Context(), pathParam(req, "id"), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, station)
}

// deleteStation 处理 DELETE /api/v1/stations/{id}。
func (r *Router) deleteStation(w http.ResponseWriter, req *http.Request) {
	if err := r.services.Station.DeleteStation(req.Context(), pathParam(req, "id")); err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, map[string]string{"status": "deleted"})
}
