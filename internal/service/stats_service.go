package service

import (
	"context"

	"coldchain/internal/model"
	"coldchain/internal/store"
	"coldchain/pkg/logger"
)

// StatsService 提供运输单、温度与告警的聚合统计能力。
type StatsService struct {
	store *store.JSONStore
	log   *logger.Logger
}

// NewStatsService 创建统计服务。
func NewStatsService(st *store.JSONStore) *StatsService {
	return &StatsService{store: st, log: logger.WithField("service", "stats")}
}

// OrderStats 为运输单状态统计结果。
type OrderStats struct {
	Total     int64 `json:"total"`
	Pending   int64 `json:"pending"`
	InTransit int64 `json:"in_transit"`
	Arrived   int64 `json:"arrived"`
	Cancelled int64 `json:"cancelled"`
}

// OrderStats 统计各状态运输单数量。
func (s *StatsService) OrderStats(ctx context.Context) (*OrderStats, error) {
	orders, err := s.store.ListOrders()
	if err != nil {
		return nil, err
	}
	stats := &OrderStats{Total: int64(len(orders))}
	for _, o := range orders {
		switch o.Status {
		case model.OrderStatusPending:
			stats.Pending++
		case model.OrderStatusInTransit:
			stats.InTransit++
		case model.OrderStatusArrived:
			stats.Arrived++
		case model.OrderStatusCancelled:
			stats.Cancelled++
		}
	}
	return stats, nil
}

// TemperatureStats 为某运输单的温度统计结果。
type TemperatureStats struct {
	OrderID         string  `json:"order_id"`
	Count           int64   `json:"count"`
	Min             float64 `json:"min"`
	Max             float64 `json:"max"`
	Avg             float64 `json:"avg"`
	OutOfRangeCount int64   `json:"out_of_range_count"`
}

// TemperatureStats 统计指定运输单的温度数据。
func (s *StatsService) TemperatureStats(ctx context.Context, orderID string) (*TemperatureStats, error) {
	order, err := s.store.GetOrder(orderID)
	if err != nil {
		return nil, model.ErrNotFound
	}
	records, err := s.store.ListTemperatureRecordsByOrder(orderID)
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return &TemperatureStats{OrderID: orderID}, nil
	}

	// 收集越界记录：使用独立切片，避免复用 records 的底层数组覆盖原始记录。
	var outOfRange []*model.TemperatureRecord
	for _, r := range records {
		if !order.IsTemperatureOK(r.Temperature) {
			outOfRange = append(outOfRange, r)
		}
	}

	stats := &TemperatureStats{OrderID: orderID, Count: int64(len(records))}
	stats.Min = records[0].Temperature
	stats.Max = records[0].Temperature
	var sum float64
	for _, r := range records {
		if r.Temperature < stats.Min {
			stats.Min = r.Temperature
		}
		if r.Temperature > stats.Max {
			stats.Max = r.Temperature
		}
		sum += r.Temperature
	}
	stats.Avg = sum / float64(len(records))
	stats.OutOfRangeCount = int64(len(outOfRange))
	return stats, nil
}

// AlarmStats 为告警统计结果。
type AlarmStats struct {
	Total        int64 `json:"total"`
	Open         int64 `json:"open"`
	Acknowledged int64 `json:"acknowledged"`
	Resolved     int64 `json:"resolved"`
	Critical     int64 `json:"critical"`
	Warning      int64 `json:"warning"`
}

// AlarmStats 统计各状态与级别的告警数量。
func (s *StatsService) AlarmStats(ctx context.Context) (*AlarmStats, error) {
	alarms, err := s.store.ListAlarms()
	if err != nil {
		return nil, err
	}
	stats := &AlarmStats{Total: int64(len(alarms))}
	for _, a := range alarms {
		switch a.Status {
		case model.AlarmStatusOpen:
			stats.Open++
		case model.AlarmStatusAcknowledged:
			stats.Acknowledged++
		case model.AlarmStatusResolved:
			stats.Resolved++
		}
		switch a.Severity {
		case model.AlarmSeverityCritical:
			stats.Critical++
		case model.AlarmSeverityWarning:
			stats.Warning++
		}
	}
	return stats, nil
}
