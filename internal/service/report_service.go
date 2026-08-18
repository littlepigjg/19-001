package service

import (
	"context"

	"coldchain/internal/model"
	"coldchain/internal/store"
	"coldchain/pkg/logger"
)

// ReportService 提供跨实体的聚合查询与报告能力。
// 其方法会联动运输单、线路、车辆、站点、温度记录与告警等多个实体。
type ReportService struct {
	store *store.JSONStore
	log   *logger.Logger
}

// NewReportService 创建报告服务。
func NewReportService(st *store.JSONStore) *ReportService {
	return &ReportService{store: st, log: logger.WithField("service", "report")}
}

// OrderTimeline 为运输单的完整时间线视图。
type OrderTimeline struct {
	Order   *model.TransportOrder      `json:"order"`
	Route   *model.Route               `json:"route"`
	Vehicle *model.Vehicle             `json:"vehicle"`
	Sensor  *model.Sensor              `json:"sensor"`
	Records []*model.TemperatureRecord `json:"records"`
	Alarms  []*model.Alarm             `json:"alarms"`
}

// OrderTimeline 聚合查询某运输单及其关联的线路、车辆、温度与告警。
func (s *ReportService) OrderTimeline(ctx context.Context, orderID string) (*OrderTimeline, error) {
	order, err := s.store.GetOrder(orderID)
	if err != nil {
		return nil, model.ErrNotFound
	}

	timeline := &OrderTimeline{Order: order}

	if route, err := s.store.GetRoute(order.RouteID); err == nil {
		timeline.Route = route
	}
	if vehicle, err := s.store.GetVehicle(order.VehicleID); err == nil {
		timeline.Vehicle = vehicle
	}
	if sensor, err := s.store.GetSensor(order.SensorID); err == nil {
		timeline.Sensor = sensor
	}

	records, err := s.store.ListTemperatureRecordsByOrder(orderID)
	if err != nil {
		return nil, err
	}
	timeline.Records = records

	alarms, err := s.store.ListAlarmsByOrder(orderID)
	if err != nil {
		return nil, err
	}
	timeline.Alarms = alarms

	return timeline, nil
}

// RouteOverview 为线路的总体视图。
type RouteOverview struct {
	Route            *model.Route     `json:"route"`
	Stations         []*model.Station `json:"stations"`
	OrderCount       int64            `json:"order_count"`
	ActiveOrderCount int64            `json:"active_order_count"`
}

// RouteOverview 聚合查询线路及其站点、关联运输单数量。
func (s *ReportService) RouteOverview(ctx context.Context, routeID string) (*RouteOverview, error) {
	route, err := s.store.GetRoute(routeID)
	if err != nil {
		return nil, model.ErrNotFound
	}

	overview := &RouteOverview{Route: route}

	for _, sid := range route.StationIDs {
		if station, err := s.store.GetStation(sid); err == nil {
			overview.Stations = append(overview.Stations, station)
		}
	}

	orders, err := s.store.ListOrders()
	if err != nil {
		return nil, err
	}
	for _, o := range orders {
		if o.RouteID != routeID {
			continue
		}
		overview.OrderCount++
		if o.IsInTransit() {
			overview.ActiveOrderCount++
		}
	}
	return overview, nil
}
