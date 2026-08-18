// Package service 承载冷链物流温控监控系统的核心业务逻辑。
//
// 服务层位于 HTTP handler 与存储层之间，负责参数校验、领域规则校验、
// 跨实体编排以及错误转换，不直接处理 HTTP 细节。
package service

import (
	"coldchain/internal/config"
	"coldchain/internal/store"
)

// Services 是各领域服务的聚合容器，便于统一注入与生命周期管理。
type Services struct {
	Order       *OrderService
	Temperature *TemperatureService
	Alarm       *AlarmService
	Station     *StationService
	Route       *RouteService
	Vehicle     *VehicleService
	Sensor      *SensorService
	Threshold   *ThresholdService
	Stats       *StatsService
	Report      *ReportService
	Analysis    *AnalysisService
	Engine      *AlertEngine
}

// NewServices 创建全部领域服务并完成依赖注入。
func NewServices(st *store.JSONStore, alertCfg config.AlertConfig) *Services {
	evaluator := NewAlarmEvaluator()

	order := NewOrderService(st)
	temperature := NewTemperatureService(st, evaluator)
	alarm := NewAlarmService(st)
	station := NewStationService(st)
	route := NewRouteService(st)
	vehicle := NewVehicleService(st)
	sensor := NewSensorService(st)
	threshold := NewThresholdService(st)
	stats := NewStatsService(st)
	report := NewReportService(st)
	analysis := NewAnalysisService(st)
	engine := NewAlertEngine(st, evaluator, alertCfg)

	return &Services{
		Order:       order,
		Temperature: temperature,
		Alarm:       alarm,
		Station:     station,
		Route:       route,
		Vehicle:     vehicle,
		Sensor:      sensor,
		Threshold:   threshold,
		Stats:       stats,
		Report:      report,
		Analysis:    analysis,
		Engine:      engine,
	}
}
