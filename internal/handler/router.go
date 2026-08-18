// Package handler 负责将 HTTP 请求转换为业务调用，并输出统一响应。
//
// 本包基于 net/http 标准库与 Go 1.22 的增强路由能力，
// 通过 Router 集中注册全部 RESTful API。
package handler

import (
	"net/http"

	"coldchain/internal/service"
	"coldchain/internal/store"
)

// Router 是 HTTP 路由的聚合器，持有各业务服务引用。
type Router struct {
	mux      *http.ServeMux
	services *service.Services
	store    *store.JSONStore
}

// NewRouter 创建路由并完成全部端点注册。
func NewRouter(svcs *service.Services, st *store.JSONStore) *Router {
	r := &Router{
		mux:      http.NewServeMux(),
		services: svcs,
		store:    st,
	}
	r.registerRoutes()
	return r
}

// ServeHTTP 实现 http.Handler 接口，将请求经中间件处理后转发到路由。
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.middleware(r.mux).ServeHTTP(w, req)
}

// registerRoutes 注册全部 RESTful 端点。
func (r *Router) registerRoutes() {
	// 健康检查。
	r.mux.HandleFunc("GET /health", r.health)
	r.mux.HandleFunc("GET /ready", r.ready)

	// 运输单。
	r.mux.HandleFunc("GET /api/v1/orders", r.listOrders)
	r.mux.HandleFunc("POST /api/v1/orders", r.createOrder)
	r.mux.HandleFunc("GET /api/v1/orders/{id}", r.getOrder)
	r.mux.HandleFunc("PUT /api/v1/orders/{id}", r.updateOrder)
	r.mux.HandleFunc("PATCH /api/v1/orders/{id}/status", r.updateOrderStatus)
	r.mux.HandleFunc("DELETE /api/v1/orders/{id}", r.deleteOrder)

	// 温度采集记录。
	r.mux.HandleFunc("POST /api/v1/temperature-records", r.recordTemperature)
	r.mux.HandleFunc("POST /api/v1/temperature-records/batch", r.batchRecordTemperature)
	r.mux.HandleFunc("GET /api/v1/temperature-records", r.listTemperatureRecords)
	r.mux.HandleFunc("GET /api/v1/temperature-records/export", r.exportTemperatureRecords)
	r.mux.HandleFunc("GET /api/v1/temperature-records/{id}", r.getTemperatureRecord)

	// 越界告警。
	r.mux.HandleFunc("GET /api/v1/alarms", r.listAlarms)
	r.mux.HandleFunc("GET /api/v1/alarms/{id}", r.getAlarm)
	r.mux.HandleFunc("PATCH /api/v1/alarms/{id}/ack", r.ackAlarm)

	// 站点。
	r.mux.HandleFunc("GET /api/v1/stations", r.listStations)
	r.mux.HandleFunc("POST /api/v1/stations", r.createStation)
	r.mux.HandleFunc("GET /api/v1/stations/{id}", r.getStation)
	r.mux.HandleFunc("PUT /api/v1/stations/{id}", r.updateStation)
	r.mux.HandleFunc("DELETE /api/v1/stations/{id}", r.deleteStation)

	// 线路。
	r.mux.HandleFunc("GET /api/v1/routes", r.listRoutes)
	r.mux.HandleFunc("POST /api/v1/routes", r.createRoute)
	r.mux.HandleFunc("GET /api/v1/routes/{id}", r.getRoute)
	r.mux.HandleFunc("PUT /api/v1/routes/{id}", r.updateRoute)
	r.mux.HandleFunc("DELETE /api/v1/routes/{id}", r.deleteRoute)

	// 车辆。
	r.mux.HandleFunc("GET /api/v1/vehicles", r.listVehicles)
	r.mux.HandleFunc("POST /api/v1/vehicles", r.createVehicle)
	r.mux.HandleFunc("GET /api/v1/vehicles/{id}", r.getVehicle)
	r.mux.HandleFunc("PUT /api/v1/vehicles/{id}", r.updateVehicle)
	r.mux.HandleFunc("DELETE /api/v1/vehicles/{id}", r.deleteVehicle)

	// 传感器。
	r.mux.HandleFunc("GET /api/v1/sensors", r.listSensors)
	r.mux.HandleFunc("POST /api/v1/sensors", r.createSensor)
	r.mux.HandleFunc("GET /api/v1/sensors/{id}", r.getSensor)
	r.mux.HandleFunc("PUT /api/v1/sensors/{id}", r.updateSensor)
	r.mux.HandleFunc("DELETE /api/v1/sensors/{id}", r.deleteSensor)

	// 阈值规则。
	r.mux.HandleFunc("GET /api/v1/thresholds", r.listThresholds)
	r.mux.HandleFunc("POST /api/v1/thresholds", r.createThreshold)
	r.mux.HandleFunc("GET /api/v1/thresholds/{id}", r.getThreshold)
	r.mux.HandleFunc("PUT /api/v1/thresholds/{id}", r.updateThreshold)
	r.mux.HandleFunc("DELETE /api/v1/thresholds/{id}", r.deleteThreshold)

	// 统计。
	r.mux.HandleFunc("GET /api/v1/stats/orders", r.orderStats)
	r.mux.HandleFunc("GET /api/v1/stats/temperature", r.temperatureStats)
	r.mux.HandleFunc("GET /api/v1/stats/alarms", r.alarmStats)

	// 报告。
	r.mux.HandleFunc("GET /api/v1/reports/orders/{id}/timeline", r.orderTimeline)
	r.mux.HandleFunc("GET /api/v1/reports/routes/{id}/overview", r.routeOverview)

	// 分析。
	r.mux.HandleFunc("GET /api/v1/analysis/temperature", r.analyzeTemperature)

	// 前端静态资源（兜底路由，置于最后）。
	r.mux.Handle("/", http.FileServer(http.Dir("web")))
}
