package handler

import (
	"net/http"

	"coldchain/internal/model"
	"coldchain/internal/service"
)

// listOrders 处理 GET /api/v1/orders。
func (r *Router) listOrders(w http.ResponseWriter, req *http.Request) {
	page := queryInt(req, "page", 1)
	size := queryInt(req, "size", 10)

	filter := service.OrderFilter{
		Status:    queryStr(req, "status"),
		VehicleID: queryStr(req, "vehicle_id"),
		RouteID:   queryStr(req, "route_id"),
		GoodsType: queryStr(req, "goods_type"),
	}

	items, total, err := r.services.Order.ListOrders(req.Context(), page, size, filter)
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

// createOrder 处理 POST /api/v1/orders。
func (r *Router) createOrder(w http.ResponseWriter, req *http.Request) {
	var in service.CreateOrderInput
	if err := decodeBody(w, req, &in); err != nil {
		return
	}
	order, err := r.services.Order.CreateOrder(req.Context(), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeCreated(w, order)
}

// getOrder 处理 GET /api/v1/orders/{id}。
func (r *Router) getOrder(w http.ResponseWriter, req *http.Request) {
	order, err := r.services.Order.GetOrder(req.Context(), pathParam(req, "id"))
	if err != nil {
		writeError(w, err)
		return
	}
	if order == nil {
		writeError(w, model.ErrNotFound)
		return
	}
	writeOK(w, order)
}

// updateOrder 处理 PUT /api/v1/orders/{id}。
func (r *Router) updateOrder(w http.ResponseWriter, req *http.Request) {
	var in service.UpdateOrderInput
	if err := decodeBody(w, req, &in); err != nil {
		return
	}
	order, err := r.services.Order.UpdateOrder(req.Context(), pathParam(req, "id"), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, order)
}

// updateOrderStatus 处理 PATCH /api/v1/orders/{id}/status。
func (r *Router) updateOrderStatus(w http.ResponseWriter, req *http.Request) {
	var in struct {
		Status string `json:"status"`
	}
	if err := decodeBody(w, req, &in); err != nil {
		return
	}
	order, err := r.services.Order.UpdateOrderStatus(req.Context(), pathParam(req, "id"), in.Status)
	if err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, order)
}

// deleteOrder 处理 DELETE /api/v1/orders/{id}。
func (r *Router) deleteOrder(w http.ResponseWriter, req *http.Request) {
	if err := r.services.Order.DeleteOrder(req.Context(), pathParam(req, "id")); err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, map[string]string{"status": "deleted"})
}
