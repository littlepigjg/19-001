package service

import (
	"context"
	"time"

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
	// ActualDeparture 为实际发运时间的字符串表示。
	ActualDeparture string `json:"actual_departure,omitempty"`
	// ActualArrival 为实际到达时间的字符串表示。
	ActualArrival string `json:"actual_arrival,omitempty"`
	// Analysis 为温度越界分析结果。
	Analysis *TemperatureAnalysis `json:"analysis"`
}

// OrderTimeline 聚合查询某运输单及其关联的线路、车辆、温度与告警。
func (s *ReportService) OrderTimeline(ctx context.Context, orderID string) (*OrderTimeline, error) {
	order, err := s.store.GetOrder(orderID)
	if err != nil {
		return nil, model.ErrNotFound
	}

	timeline := &OrderTimeline{Order: order}

	// 跨文件协同：委托分析服务计算温度越界分析。
	analysis, err := NewAnalysisService(s.store).AnalyzeTemperature(ctx, orderID)
	if err != nil {
		return nil, err
	}
	timeline.Analysis = analysis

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

	// 实际发运/到达时间在运输单尚未发运时为 nil，需逐个判空后再格式化，
	// 否则对 nil 指针调用方法会触发 panic。
	if order.ActualDeparture != nil {
		timeline.ActualDeparture = order.ActualDeparture.Format(time.RFC3339)
	}
	if order.ActualArrival != nil {
		timeline.ActualArrival = order.ActualArrival.Format(time.RFC3339)
	}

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
