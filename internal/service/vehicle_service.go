package service

import (
	"context"
	"time"

	"coldchain/internal/model"
	"coldchain/internal/store"
	"coldchain/pkg/logger"
)

// VehicleService 提供车辆管理相关的业务能力。
type VehicleService struct {
	store *store.JSONStore
	log   *logger.Logger
}

// NewVehicleService 创建车辆服务。
func NewVehicleService(st *store.JSONStore) *VehicleService {
	return &VehicleService{store: st, log: logger.WithField("service", "vehicle")}
}

// CreateVehicleInput 为创建车辆的入参。
type CreateVehicleInput struct {
	PlateNumber string  `json:"plate_number"`
	Type        string  `json:"type"`
	MaxCapacity float64 `json:"max_capacity"`
}

// CreateVehicle 创建车辆。
func (s *VehicleService) CreateVehicle(ctx context.Context, in CreateVehicleInput) (*model.Vehicle, error) {
	now := time.Now()
	vehicle := &model.Vehicle{
		ID:          store.NewID("vh"),
		PlateNumber: in.PlateNumber,
		Type:        in.Type,
		MaxCapacity: in.MaxCapacity,
		Status:      model.VehicleStatusIdle,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := vehicle.Validate(); err != nil {
		return nil, err
	}
	if vehicle.Type == "" {
		vehicle.Type = model.VehicleTypeRefrigerated
	}
	if err := s.store.CreateVehicle(vehicle); err != nil {
		return nil, err
	}
	s.log.CtxInfo(ctx, "vehicle created", "vehicle_id", vehicle.ID, "plate", vehicle.PlateNumber)
	return vehicle, nil
}

// GetVehicle 查询车辆。
func (s *VehicleService) GetVehicle(ctx context.Context, id string) (*model.Vehicle, error) {
	v, err := s.store.GetVehicle(id)
	if err != nil {
		return nil, model.ErrNotFound
	}
	return v, nil
}

// ListVehicles 查询全部车辆。
func (s *VehicleService) ListVehicles(ctx context.Context) ([]*model.Vehicle, error) {
	return s.store.ListVehicles()
}

// UpdateVehicleInput 为更新车辆的入参。
type UpdateVehicleInput struct {
	Type        string  `json:"type"`
	MaxCapacity float64 `json:"max_capacity"`
	Status      string  `json:"status"`
}

// UpdateVehicle 更新车辆。
func (s *VehicleService) UpdateVehicle(ctx context.Context, id string, in UpdateVehicleInput) (*model.Vehicle, error) {
	vehicle, err := s.store.GetVehicle(id)
	if err != nil {
		return nil, model.ErrNotFound
	}
	if in.Type != "" {
		vehicle.Type = in.Type
	}
	if in.MaxCapacity != 0 {
		vehicle.MaxCapacity = in.MaxCapacity
	}
	if in.Status != "" {
		vehicle.Status = in.Status
	}
	vehicle.UpdatedAt = time.Now()

	if err := vehicle.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateVehicle(vehicle); err != nil {
		return nil, err
	}
	return vehicle, nil
}

// DeleteVehicle 删除车辆。
func (s *VehicleService) DeleteVehicle(ctx context.Context, id string) error {
	if _, err := s.store.GetVehicle(id); err != nil {
		return model.ErrNotFound
	}
	return s.store.DeleteVehicle(id)
}
