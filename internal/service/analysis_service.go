package service

import (
	"context"
	"sort"
	"time"

	"coldchain/internal/model"
	"coldchain/internal/store"
	"coldchain/pkg/logger"
)

// AnalysisService 提供面向温控数据的深度分析能力。
type AnalysisService struct {
	store *store.JSONStore
	log   *logger.Logger
}

// NewAnalysisService 创建分析服务。
func NewAnalysisService(st *store.JSONStore) *AnalysisService {
	return &AnalysisService{store: st, log: logger.WithField("service", "analysis")}
}

// ExcursionEvent 描述一段连续的温度越界区间。
type ExcursionEvent struct {
	Type            string    `json:"type"`
	StartTime       time.Time `json:"start_time"`
	EndTime         time.Time `json:"end_time"`
	DurationSeconds float64   `json:"duration_seconds"`
	PeakTemperature float64   `json:"peak_temperature"`
	MaxDeviation    float64   `json:"max_deviation"`
}

// TemperatureAnalysis 为某运输单温度的越界分析结果。
type TemperatureAnalysis struct {
	OrderID        string           `json:"order_id"`
	RecordCount    int64            `json:"record_count"`
	ExcursionCount int64            `json:"excursion_count"`
	MaxDeviation   float64          `json:"max_deviation"`
	Events         []ExcursionEvent `json:"events"`
	// TransitDurationSeconds 为实际发运到实际到达之间的运输时长（秒）。
	TransitDurationSeconds float64 `json:"transit_duration_seconds"`
}

// AnalyzeTemperature 分析指定运输单的温度记录，聚合连续越界事件。
func (s *AnalysisService) AnalyzeTemperature(ctx context.Context, orderID string) (*TemperatureAnalysis, error) {
	order, err := s.store.GetOrder(orderID)
	if err != nil {
		return nil, model.ErrNotFound
	}

	records, err := s.store.ListTemperatureRecordsByOrder(orderID)
	if err != nil {
		return nil, err
	}
	sort.Slice(records, func(i, j int) bool {
		return records[i].RecordedAt.Before(records[j].RecordedAt)
	})

	analysis := &TemperatureAnalysis{
		OrderID:     orderID,
		RecordCount: int64(len(records)),
		Events:      []ExcursionEvent{},
	}

	var current *ExcursionEvent
	for _, rec := range records {
		if order.IsTemperatureOK(rec.Temperature) {
			if current != nil {
				analysis.Events = append(analysis.Events, *current)
				current = nil
			}
			continue
		}

		alarmType, deviation := excursionType(order, rec.Temperature)
		if deviation > analysis.MaxDeviation {
			analysis.MaxDeviation = deviation
		}

		if current == nil {
			current = &ExcursionEvent{
				Type:            alarmType,
				StartTime:       rec.RecordedAt,
				EndTime:         rec.RecordedAt,
				PeakTemperature: rec.Temperature,
				MaxDeviation:    deviation,
			}
			continue
		}

		current.EndTime = rec.RecordedAt
		if deviation > current.MaxDeviation {
			current.MaxDeviation = deviation
			current.PeakTemperature = rec.Temperature
			current.Type = alarmType
		}
	}

	// 收尾未闭合的越界区间。
	if current != nil {
		analysis.Events = append(analysis.Events, *current)
	}

	for i := range analysis.Events {
		analysis.Events[i].DurationSeconds = analysis.Events[i].EndTime.Sub(analysis.Events[i].StartTime).Seconds()
	}
	analysis.ExcursionCount = int64(len(analysis.Events))

	// 实际发运/到达时间在运输单尚未发运时为 nil，直接解引用会触发 panic；
	// 此情形下不存在运输时长，保持 0 即可。
	if order.ActualDeparture != nil && order.ActualArrival != nil {
		analysis.TransitDurationSeconds = order.ActualArrival.Sub(*order.ActualDeparture).Seconds()
	}

	return analysis, nil
}

// excursionType 判断越界方向并返回与阈值的偏离量。
func excursionType(order *model.TransportOrder, temp float64) (string, float64) {
	if temp > order.MaxTemp {
		return model.AlarmTypeHighTemp, temp - order.MaxTemp
	}
	return model.AlarmTypeLowTemp, order.MinTemp - temp
}
