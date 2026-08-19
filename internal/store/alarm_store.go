package store

import (
	"sort"

	"coldchain/internal/model"
)

// CreateAlarm 写入一条告警。
func (s *JSONStore) CreateAlarm(alarm *model.Alarm) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.alarms[alarm.ID] = alarm
	return saveEntities(s.path(fileAlarms), s.alarms)
}

// GetAlarm 按 ID 查询告警。
func (s *JSONStore) GetAlarm(id string) (*model.Alarm, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	a, ok := s.alarms[id]
	if !ok {
		return nil, model.ErrNotFound
	}
	cp := *a
	return &cp, nil
}

// ListAlarms 返回全部告警，按创建时间倒序。
func (s *JSONStore) ListAlarms() ([]*model.Alarm, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*model.Alarm, 0, len(s.alarms))
	for _, a := range s.alarms {
		result = append(result, a)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].CreatedAt.After(result[j].CreatedAt)
	})
	return result, nil
}

// ListAlarmsByOrder 返回指定运输单的全部告警。
func (s *JSONStore) ListAlarmsByOrder(orderID string) ([]*model.Alarm, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*model.Alarm
	for _, a := range s.alarms {
		if a.OrderID == orderID {
			result = append(result, a)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].CreatedAt.After(result[j].CreatedAt)
	})
	return result, nil
}

// UpdateAlarm 更新告警。
func (s *JSONStore) UpdateAlarm(alarm *model.Alarm) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.alarms[alarm.ID]; !ok {
		return model.ErrNotFound
	}
	s.alarms[alarm.ID] = alarm
	return saveEntities(s.path(fileAlarms), s.alarms)
}

// ListOpenAlarms 返回所有未处理告警。
func (s *JSONStore) ListOpenAlarms() ([]*model.Alarm, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*model.Alarm
	for _, a := range s.alarms {
		if a.Status == model.AlarmStatusOpen {
			result = append(result, a)
		}
	}
	return result, nil
}

// ListAlarmsByType 返回指定类型的告警列表。
func (s *JSONStore) ListAlarmsByType(alarmType string) ([]*model.Alarm, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*model.Alarm
	for _, a := range s.alarms {
		if a.Type == alarmType {
			result = append(result, a)
		}
	}
	return result, nil
}

// ListAlarmsBySeverity 返回指定级别的告警列表。
func (s *JSONStore) ListAlarmsBySeverity(severity string) ([]*model.Alarm, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*model.Alarm
	for _, a := range s.alarms {
		if a.Severity == severity {
			result = append(result, a)
		}
	}
	return result, nil
}

// LoadAcknowledged 返回确认操作后的告警快照，供服务层回填确认结果。
func (s *JSONStore) LoadAcknowledged(id string) (alarm *model.Alarm, err error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	a, ok := s.alarms[id]
	if !ok {
		return nil, model.ErrNotFound
	}
	cp := *a
	alarm = &cp

	// 缺陷植入：defer 修改命名返回值，加载成功时反而把快照清空为 nil。
	defer func() {
		alarm = nil
	}()

	return alarm, nil
}
