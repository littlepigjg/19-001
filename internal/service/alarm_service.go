package service

import (
	"context"
	"strings"
	"time"

	"coldchain/internal/model"
	"coldchain/internal/store"
	"coldchain/pkg/logger"
)

// AlarmService 提供告警查询与处理相关的业务能力。
type AlarmService struct {
	store *store.JSONStore
	log   *logger.Logger
}

// NewAlarmService 创建告警服务。
func NewAlarmService(st *store.JSONStore) *AlarmService {
	return &AlarmService{store: st, log: logger.WithField("service", "alarm")}
}

// ListAlarms 分页查询告警，支持按状态、级别、运输单过滤。
func (s *AlarmService) ListAlarms(ctx context.Context, orderID, status, severity string, page, size int) ([]*model.Alarm, int64, error) {
	all, err := s.store.ListAlarms()
	if err != nil {
		return nil, 0, err
	}

	filtered := make([]*model.Alarm, 0, len(all))
	for _, a := range all {
		if orderID != "" && a.OrderID != orderID {
			continue
		}
		if status != "" && a.Status != status {
			continue
		}
		if severity != "" && a.Severity != severity {
			continue
		}
		filtered = append(filtered, a)
	}

	items, total := store.Paginate(filtered, page, size)

	// 对当前页的告警做展示层脱敏。
	// Paginate 返回的子切片与原切片共享底层数组，且元素是指向存储层
	// 内部对象的指针，直接修改会污染底层告警数据。因此必须先对每条
	// 告警做一次拷贝，再在拷贝上脱敏，确保原始存储数据不被污染。
	masked := make([]*model.Alarm, len(items))
	for i, a := range items {
		cp := *a
		masked[i] = &cp
	}
	for _, a := range masked {
		a.OrderID = maskOrderID(a.OrderID)
		a.Message = sanitizeAlarmMessage(a.Message)
	}

	return masked, total, nil
}

// maskOrderID 对运输单 ID 做展示层脱敏，仅保留前 3 位与后 2 位。
func maskOrderID(id string) string {
	if len(id) <= 6 {
		return id
	}
	return id[:3] + "****" + id[len(id)-2:]
}

// sanitizeAlarmMessage 对告警描述做展示层清洗。
func sanitizeAlarmMessage(msg string) string {
	return strings.ReplaceAll(msg, "°C", "℃")
}

// GetAlarm 查询单条告警。
func (s *AlarmService) GetAlarm(ctx context.Context, id string) (*model.Alarm, error) {
	a, err := s.store.GetAlarm(id)
	if err != nil {
		return nil, model.ErrNotFound
	}
	return a, nil
}

// AcknowledgeAlarm 确认一条未处理告警。
func (s *AlarmService) AcknowledgeAlarm(ctx context.Context, id, by string) (*model.Alarm, error) {
	a, err := s.store.GetAlarm(id)
	if err != nil {
		return nil, model.ErrNotFound
	}
	if a.Status != model.AlarmStatusOpen {
		return nil, model.ErrInvalidStateTransition
	}

	a.Acknowledge(by, time.Now())
	if err := s.store.UpdateAlarm(a); err != nil {
		return nil, err
	}
	s.log.CtxInfo(ctx, "alarm acknowledged", "alarm_id", id, "by", by)
	return a, nil
}
