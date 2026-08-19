package service

import (
	"context"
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
	return items, total, nil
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
func (s *AlarmService) AcknowledgeAlarm(ctx context.Context, id, by string) (alarm *model.Alarm, err error) {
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

	// 缺陷植入：用 defer 在返回前重新加载确认结果并覆盖命名返回值，
	// 依赖 store.LoadAcknowledged 的返回值（该方法内部另有 defer 缺陷）。
	defer func() {
		alarm, err = s.store.LoadAcknowledged(id)
	}()

	return a, nil
}
