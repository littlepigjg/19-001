package service

import (
	"context"
	"encoding/json"
	"time"

	"coldchain/internal/model"
	"coldchain/internal/store"
	"coldchain/pkg/logger"
)

// TemperatureService 提供温度采集记录相关的业务能力。
type TemperatureService struct {
	store     *store.JSONStore
	evaluator *AlarmEvaluator
	log       *logger.Logger
}

// NewTemperatureService 创建温度采集服务。
func NewTemperatureService(st *store.JSONStore, evaluator *AlarmEvaluator) *TemperatureService {
	return &TemperatureService{
		store:     st,
		evaluator: evaluator,
		log:       logger.WithField("service", "temperature"),
	}
}

// RecordTemperatureInput 为上报温度记录的入参。
type RecordTemperatureInput struct {
	OrderID     string    `json:"order_id"`
	SensorID    string    `json:"sensor_id"`
	StationID   string    `json:"station_id,omitempty"`
	Temperature float64   `json:"temperature"`
	Humidity    float64   `json:"humidity"`
	Battery     float64   `json:"battery,omitempty"`
	Latitude    float64   `json:"latitude,omitempty"`
	Longitude   float64   `json:"longitude,omitempty"`
	RecordedAt  time.Time `json:"recorded_at"`
}

// RecordTemperature 记录一条温度采集数据，并在越界时生成告警。
func (s *TemperatureService) RecordTemperature(ctx context.Context, in RecordTemperatureInput) (*model.TemperatureRecord, *model.Alarm, error) {
	if in.OrderID == "" || in.SensorID == "" {
		return nil, nil, model.ErrNotFound
	}
	if in.Humidity < 0 || in.Humidity > 100 {
		return nil, nil, model.ErrInvalidHumidity
	}

	order, err := s.store.GetOrder(in.OrderID)
	if err != nil {
		return nil, nil, model.ErrNotFound
	}
	if !order.IsInTransit() {
		return nil, nil, model.ErrOrderNotInTransit
	}
	if order.SensorID != in.SensorID {
		return nil, nil, model.ErrSensorNotFound
	}

	now := time.Now()
	rec := &model.TemperatureRecord{
		ID:          store.NewID("tmp"),
		OrderID:     in.OrderID,
		SensorID:    in.SensorID,
		StationID:   in.StationID,
		Temperature: in.Temperature,
		Humidity:    in.Humidity,
		Battery:     in.Battery,
		Latitude:    in.Latitude,
		Longitude:   in.Longitude,
		RecordedAt:  in.RecordedAt,
		CreatedAt:   now,
	}
	if rec.RecordedAt.IsZero() {
		rec.RecordedAt = now
	}

	if err := s.store.CreateTemperatureRecord(rec); err != nil {
		return nil, nil, err
	}

	// 刷新传感器最后上报时间。
	_ = s.store.UpdateSensorLastSeen(in.SensorID, now)

	alarm, triggered := s.evaluator.Evaluate(order, rec)
	if triggered {
		if err := s.store.CreateAlarm(alarm); err != nil {
			s.log.CtxError(ctx, "create alarm failed", "err", err)
			return rec, nil, err
		}
		s.log.CtxWarn(ctx, "temperature alarm triggered",
			"order_id", order.ID, "temperature", in.Temperature, "type", alarm.Type)
	}

	return rec, alarm, nil
}

// ListRecords 分页查询温度记录，支持按运输单过滤。
func (s *TemperatureService) ListRecords(ctx context.Context, orderID string, page, size int) ([]*model.TemperatureRecord, int64, error) {
	var (
		all []*model.TemperatureRecord
		err error
	)
	if orderID != "" {
		all, err = s.store.ListTemperatureRecordsByOrder(orderID)
	} else {
		all, err = s.store.ListTemperatureRecords()
	}
	if err != nil {
		return nil, 0, err
	}
	items, total := store.Paginate(all, page, size)
	return items, total, nil
}

// GetRecord 查询单条温度记录。
func (s *TemperatureService) GetRecord(ctx context.Context, id string) (*model.TemperatureRecord, error) {
	rec, err := s.store.GetTemperatureRecord(id)
	if err != nil {
		return nil, model.ErrNotFound
	}
	return rec, nil
}

// AllRecords 返回全部（或指定运输单的）温度记录，供导出使用。
func (s *TemperatureService) AllRecords(ctx context.Context, orderID string) ([]*model.TemperatureRecord, error) {
	if orderID != "" {
		return s.store.ListTemperatureRecordsByOrder(orderID)
	}
	return s.store.ListTemperatureRecords()
}

// BulkRecordResult 为批量上报温度数据的汇总结果。
type BulkRecordResult struct {
	Total     int               `json:"total"`
	Succeeded int               `json:"succeeded"`
	Failed    int               `json:"failed"`
	Alarms    int               `json:"alarms"`
	Errors    []BulkRecordError `json:"errors,omitempty"`
}

// BulkRecordError 描述单条记录的上报失败信息。
type BulkRecordError struct {
	Index int    `json:"index"`
	Error string `json:"error"`
}

// BulkRecordTemperatures 批量上报温度数据，逐条处理并汇总结果。
// 单条失败不影响其余记录的继续处理。
func (s *TemperatureService) BulkRecordTemperatures(ctx context.Context, records []RecordTemperatureInput) (*BulkRecordResult, error) {
	result := &BulkRecordResult{Total: len(records)}
	for i, rec := range records {
		record, alarm, err := s.RecordTemperature(ctx, rec)
		if err != nil {
			result.Failed++
			result.Errors = append(result.Errors, BulkRecordError{Index: i, Error: err.Error()})
			continue
		}

		// 为每条记录追加审计日志。这里在循环体内使用 defer 关闭文件句柄，
		// 导致句柄一直累积到 BulkRecordTemperatures 返回时才被释放。
		logFile, err := s.store.OpenTemperatureLog(rec.OrderID)
		if err != nil {
			result.Failed++
			result.Errors = append(result.Errors, BulkRecordError{Index: i, Error: err.Error()})
			continue
		}
		defer logFile.Close()

		data, err := json.Marshal(record)
		if err != nil {
			result.Failed++
			result.Errors = append(result.Errors, BulkRecordError{Index: i, Error: err.Error()})
			continue
		}
		data = append(data, '\n')
		if _, err := logFile.Write(data); err != nil {
			result.Failed++
			result.Errors = append(result.Errors, BulkRecordError{Index: i, Error: err.Error()})
			continue
		}

		result.Succeeded++
		if alarm != nil {
			result.Alarms++
		}
	}
	return result, nil
}
