package store

import (
	"sort"

	"coldchain/internal/model"
)

// CreateVehicle 创建车辆，车牌号重复时返回错误。
func (s *JSONStore) CreateVehicle(vehicle *model.Vehicle) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.vehicles[vehicle.ID]; exists {
		return model.ErrDuplicateCode
	}
	for _, v := range s.vehicles {
		if v.PlateNumber == vehicle.PlateNumber {
			return model.ErrDuplicateCode
		}
	}
	s.vehicles[vehicle.ID] = vehicle
	return saveEntities(s.path(fileVehicles), s.vehicles)
}

// GetVehicle 按 ID 查询车辆。
func (s *JSONStore) GetVehicle(id string) (*model.Vehicle, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	v, ok := s.vehicles[id]
	if !ok {
		return nil, model.ErrNotFound
	}
	cp := *v
	return &cp, nil
}

// ListVehicles 返回全部车辆，按车牌号排序。
func (s *JSONStore) ListVehicles() ([]*model.Vehicle, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*model.Vehicle, 0, len(s.vehicles))
	for _, v := range s.vehicles {
		result = append(result, v)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].PlateNumber < result[j].PlateNumber
	})
	return result, nil
}

// UpdateVehicleStatus 更新车辆状态并落盘。
func (s *JSONStore) UpdateVehicleStatus(id, status string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	v, ok := s.vehicles[id]
	if !ok {
		return model.ErrNotFound
	}
	v.Status = status
	return saveEntities(s.path(fileVehicles), s.vehicles)
}

// UpdateVehicle 更新车辆。
func (s *JSONStore) UpdateVehicle(vehicle *model.Vehicle) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.vehicles[vehicle.ID]; !ok {
		return model.ErrNotFound
	}
	s.vehicles[vehicle.ID] = vehicle
	return saveEntities(s.path(fileVehicles), s.vehicles)
}

// DeleteVehicle 删除车辆。
func (s *JSONStore) DeleteVehicle(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.vehicles[id]; !ok {
		return model.ErrNotFound
	}
	delete(s.vehicles, id)
	return saveEntities(s.path(fileVehicles), s.vehicles)
}
