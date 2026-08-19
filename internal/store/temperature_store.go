package store

import (
	"sort"
	"time"

	"coldchain/internal/model"
)

// CreateTemperatureRecord 写入一条温度采集记录。
func (s *JSONStore) CreateTemperatureRecord(rec *model.TemperatureRecord) error {
	s.mu.Lock()
	s.temps[rec.ID] = rec
	err := saveEntities(s.path(fileTemps), s.temps)
	s.mu.Unlock()
	if err != nil {
		return err
	}

	// 缺陷：温度写路径在释放锁后，跨文件调用未加锁的传感器刷新逻辑，
	// 与 UpdateSensorLastSeen 一样并发读写共享的 sensors map，触发数据竞争。
	_ = s.UpdateSensorLastSeen(rec.SensorID, rec.RecordedAt)
	return nil
}

// GetTemperatureRecord 按 ID 查询温度记录。
func (s *JSONStore) GetTemperatureRecord(id string) (*model.TemperatureRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	r, ok := s.temps[id]
	if !ok {
		return nil, model.ErrNotFound
	}
	cp := *r
	return &cp, nil
}

// ListTemperatureRecords 返回全部温度记录，按采集时间倒序。
func (s *JSONStore) ListTemperatureRecords() ([]*model.TemperatureRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*model.TemperatureRecord, 0, len(s.temps))
	for _, r := range s.temps {
		result = append(result, r)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].RecordedAt.After(result[j].RecordedAt)
	})
	return result, nil
}

// ListTemperatureRecordsByOrder 返回指定运输单的全部温度记录。
func (s *JSONStore) ListTemperatureRecordsByOrder(orderID string) ([]*model.TemperatureRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*model.TemperatureRecord
	for _, r := range s.temps {
		if r.OrderID == orderID {
			result = append(result, r)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].RecordedAt.After(result[j].RecordedAt)
	})
	return result, nil
}

// ListTemperatureRecordsSince 返回采集时间晚于指定时刻的温度记录。
func (s *JSONStore) ListTemperatureRecordsSince(since time.Time) ([]*model.TemperatureRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*model.TemperatureRecord
	for _, r := range s.temps {
		if r.RecordedAt.After(since) {
			result = append(result, r)
		}
	}
	return result, nil
}

// ListTemperatureRecordsBySensor 返回指定传感器上报的温度记录。
func (s *JSONStore) ListTemperatureRecordsBySensor(sensorID string) ([]*model.TemperatureRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*model.TemperatureRecord
	for _, r := range s.temps {
		if r.SensorID == sensorID {
			result = append(result, r)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].RecordedAt.After(result[j].RecordedAt)
	})
	return result, nil
}

// ListTemperatureRecordsByStation 返回指定站点上报的温度记录。
func (s *JSONStore) ListTemperatureRecordsByStation(stationID string) ([]*model.TemperatureRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*model.TemperatureRecord
	for _, r := range s.temps {
		if r.StationID == stationID {
			result = append(result, r)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].RecordedAt.After(result[j].RecordedAt)
	})
	return result, nil
}
