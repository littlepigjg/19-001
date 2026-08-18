package service

import (
	"context"
	"time"

	"coldchain/internal/model"
	"coldchain/internal/store"
	"coldchain/pkg/logger"
)

// StationService 提供站点管理相关的业务能力。
type StationService struct {
	store *store.JSONStore
	log   *logger.Logger
}

// NewStationService 创建站点服务。
func NewStationService(st *store.JSONStore) *StationService {
	return &StationService{store: st, log: logger.WithField("service", "station")}
}

// CreateStationInput 为创建站点的入参。
type CreateStationInput struct {
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	Address   string  `json:"address"`
	City      string  `json:"city"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Type      string  `json:"type"`
}

// CreateStation 创建站点。
func (s *StationService) CreateStation(ctx context.Context, in CreateStationInput) (*model.Station, error) {
	now := time.Now()
	station := &model.Station{
		ID:        store.NewID("stn"),
		Code:      in.Code,
		Name:      in.Name,
		Address:   in.Address,
		City:      in.City,
		Latitude:  in.Latitude,
		Longitude: in.Longitude,
		Type:      in.Type,
		Status:    model.StationStatusActive,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := station.Validate(); err != nil {
		return nil, err
	}
	if station.Type == "" {
		station.Type = model.StationTypeTransit
	}
	if err := s.store.CreateStation(station); err != nil {
		return nil, err
	}
	s.log.CtxInfo(ctx, "station created", "station_id", station.ID, "code", station.Code)
	return station, nil
}

// GetStation 查询站点。
func (s *StationService) GetStation(ctx context.Context, id string) (*model.Station, error) {
	st, err := s.store.GetStation(id)
	if err != nil {
		return nil, model.ErrNotFound
	}
	return st, nil
}

// ListStations 查询全部站点。
func (s *StationService) ListStations(ctx context.Context) ([]*model.Station, error) {
	return s.store.ListStations()
}

// UpdateStationInput 为更新站点的入参。
type UpdateStationInput struct {
	Name      string  `json:"name"`
	Address   string  `json:"address"`
	City      string  `json:"city"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Type      string  `json:"type"`
	Status    string  `json:"status"`
}

// UpdateStation 更新站点。
func (s *StationService) UpdateStation(ctx context.Context, id string, in UpdateStationInput) (*model.Station, error) {
	station, err := s.store.GetStation(id)
	if err != nil {
		return nil, model.ErrNotFound
	}
	if in.Name != "" {
		station.Name = in.Name
	}
	if in.Address != "" {
		station.Address = in.Address
	}
	if in.City != "" {
		station.City = in.City
	}
	if in.Latitude != 0 {
		station.Latitude = in.Latitude
	}
	if in.Longitude != 0 {
		station.Longitude = in.Longitude
	}
	if in.Type != "" {
		station.Type = in.Type
	}
	if in.Status != "" {
		station.Status = in.Status
	}
	station.UpdatedAt = time.Now()

	if err := station.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateStation(station); err != nil {
		return nil, err
	}
	return station, nil
}

// DeleteStation 删除站点。
func (s *StationService) DeleteStation(ctx context.Context, id string) error {
	if _, err := s.store.GetStation(id); err != nil {
		return model.ErrNotFound
	}
	return s.store.DeleteStation(id)
}
