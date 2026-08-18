package handler

import (
	"net/http"

	"coldchain/internal/service"
)

// listRoutes 处理 GET /api/v1/routes。
func (r *Router) listRoutes(w http.ResponseWriter, req *http.Request) {
	items, err := r.services.Route.ListRoutes(req.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, map[string]interface{}{"items": items, "total": len(items)})
}

// createRoute 处理 POST /api/v1/routes。
func (r *Router) createRoute(w http.ResponseWriter, req *http.Request) {
	var in service.CreateRouteInput
	if err := decodeBody(w, req, &in); err != nil {
		return
	}
	route, err := r.services.Route.CreateRoute(req.Context(), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeCreated(w, route)
}

// getRoute 处理 GET /api/v1/routes/{id}。
func (r *Router) getRoute(w http.ResponseWriter, req *http.Request) {
	route, err := r.services.Route.GetRoute(req.Context(), pathParam(req, "id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, route)
}

// updateRoute 处理 PUT /api/v1/routes/{id}。
func (r *Router) updateRoute(w http.ResponseWriter, req *http.Request) {
	var in service.UpdateRouteInput
	if err := decodeBody(w, req, &in); err != nil {
		return
	}
	route, err := r.services.Route.UpdateRoute(req.Context(), pathParam(req, "id"), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, route)
}

// deleteRoute 处理 DELETE /api/v1/routes/{id}。
func (r *Router) deleteRoute(w http.ResponseWriter, req *http.Request) {
	if err := r.services.Route.DeleteRoute(req.Context(), pathParam(req, "id")); err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, map[string]string{"status": "deleted"})
}
