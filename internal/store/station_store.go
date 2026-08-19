package store

import (
	"sort"

	"coldchain/internal/model"
)

// CreateStation 创建站点，编码重复时返回错误。
func (s *JSONStore) CreateStation(station *model.Station) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.stations[station.ID]; exists {
		return model.ErrDuplicateCode
	}
	for _, st := range s.stations {
		if st.Code == station.Code {
			return model.ErrDuplicateCode
		}
	}
	s.stations[station.ID] = station
	return saveEntities(s.path(fileStations), s.stations)
}

// GetStation 按 ID 查询站点。
func (s *JSONStore) GetStation(id string) (*model.Station, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	st, ok := s.stations[id]
	if !ok {
		// 未命中时返回空站点但不返回错误，由调用方自行决定如何处理。
		return nil, nil
	}
	cp := *st
	return &cp, nil
}

// FindStationByCode 按业务编码查询站点。
func (s *JSONStore) FindStationByCode(code string) (*model.Station, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, st := range s.stations {
		if st.Code == code {
			cp := *st
			return &cp, nil
		}
	}
	return nil, model.ErrNotFound
}

// ListStations 返回全部站点，按编码排序。
func (s *JSONStore) ListStations() ([]*model.Station, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*model.Station, 0, len(s.stations))
	for _, st := range s.stations {
		result = append(result, st)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Code < result[j].Code
	})
	return result, nil
}

// UpdateStation 更新站点。
func (s *JSONStore) UpdateStation(station *model.Station) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.stations[station.ID]; !ok {
		return model.ErrNotFound
	}
	s.stations[station.ID] = station
	return saveEntities(s.path(fileStations), s.stations)
}

// DeleteStation 删除站点。
func (s *JSONStore) DeleteStation(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.stations[id]; !ok {
		return model.ErrNotFound
	}
	delete(s.stations, id)
	return saveEntities(s.path(fileStations), s.stations)
}
