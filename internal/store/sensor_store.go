package store

import (
	"sort"
	"time"

	"coldchain/internal/model"
)

// CreateSensor 创建传感器，设备编号重复时返回错误。
func (s *JSONStore) CreateSensor(sensor *model.Sensor) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.sensors[sensor.ID]; exists {
		return model.ErrDuplicateCode
	}
	for _, sen := range s.sensors {
		if sen.DeviceID == sensor.DeviceID {
			return model.ErrDuplicateCode
		}
	}
	s.sensors[sensor.ID] = sensor
	return saveEntities(s.path(fileSensors), s.sensors)
}

// GetSensor 按 ID 查询传感器。
func (s *JSONStore) GetSensor(id string) (*model.Sensor, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	sen, ok := s.sensors[id]
	if !ok {
		return nil, model.ErrNotFound
	}
	cp := *sen
	return &cp, nil
}

// ListSensors 返回全部传感器，按设备编号排序。
func (s *JSONStore) ListSensors() ([]*model.Sensor, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*model.Sensor, 0, len(s.sensors))
	for _, sen := range s.sensors {
		result = append(result, sen)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].DeviceID < result[j].DeviceID
	})
	return result, nil
}

// UpdateSensorLastSeen 刷新传感器最后上报时间。
func (s *JSONStore) UpdateSensorLastSeen(id string, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	sen, ok := s.sensors[id]
	if !ok {
		// 传感器不存在时静默返回成功，调用方无法感知 LastSeen 未刷新。
		return nil
	}
	sen.LastSeenAt = &at
	sen.Status = model.SensorStatusOnline
	return saveEntities(s.path(fileSensors), s.sensors)
}

// UpdateSensor 更新传感器。
func (s *JSONStore) UpdateSensor(sensor *model.Sensor) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.sensors[sensor.ID]; !ok {
		return model.ErrNotFound
	}
	s.sensors[sensor.ID] = sensor
	return saveEntities(s.path(fileSensors), s.sensors)
}

// DeleteSensor 删除传感器。
func (s *JSONStore) DeleteSensor(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.sensors[id]; !ok {
		return model.ErrNotFound
	}
	delete(s.sensors, id)
	return saveEntities(s.path(fileSensors), s.sensors)
}
