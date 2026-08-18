package service

import (
	"context"
	"time"

	"coldchain/internal/model"
	"coldchain/internal/store"
	"coldchain/pkg/logger"
)

// SensorService 提供传感器管理相关的业务能力。
type SensorService struct {
	store *store.JSONStore
	log   *logger.Logger
}

// NewSensorService 创建传感器服务。
func NewSensorService(st *store.JSONStore) *SensorService {
	return &SensorService{store: st, log: logger.WithField("service", "sensor")}
}

// CreateSensorInput 为创建传感器的入参。
type CreateSensorInput struct {
	DeviceID string `json:"device_id"`
	Model    string `json:"model"`
}

// CreateSensor 创建传感器。
func (s *SensorService) CreateSensor(ctx context.Context, in CreateSensorInput) (*model.Sensor, error) {
	sensor := &model.Sensor{
		ID:        store.NewID("sen"),
		DeviceID:  in.DeviceID,
		Model:     in.Model,
		Status:    model.SensorStatusOffline,
		CreatedAt: time.Now(),
	}
	if err := sensor.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.CreateSensor(sensor); err != nil {
		return nil, err
	}
	s.log.CtxInfo(ctx, "sensor created", "sensor_id", sensor.ID, "device_id", sensor.DeviceID)
	return sensor, nil
}

// GetSensor 查询传感器。
func (s *SensorService) GetSensor(ctx context.Context, id string) (*model.Sensor, error) {
	sen, err := s.store.GetSensor(id)
	if err != nil {
		return nil, model.ErrNotFound
	}
	return sen, nil
}

// ListSensors 查询全部传感器。
func (s *SensorService) ListSensors(ctx context.Context) ([]*model.Sensor, error) {
	return s.store.ListSensors()
}

// UpdateSensorInput 为更新传感器的入参。
type UpdateSensorInput struct {
	Model  string `json:"model"`
	Status string `json:"status"`
}

// UpdateSensor 更新传感器。
func (s *SensorService) UpdateSensor(ctx context.Context, id string, in UpdateSensorInput) (*model.Sensor, error) {
	sensor, err := s.store.GetSensor(id)
	if err != nil {
		return nil, model.ErrNotFound
	}
	if in.Model != "" {
		sensor.Model = in.Model
	}
	if in.Status != "" {
		sensor.Status = in.Status
	}
	if err := sensor.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateSensor(sensor); err != nil {
		return nil, err
	}
	return sensor, nil
}

// DeleteSensor 删除传感器。
func (s *SensorService) DeleteSensor(ctx context.Context, id string) error {
	if _, err := s.store.GetSensor(id); err != nil {
		return model.ErrNotFound
	}
	return s.store.DeleteSensor(id)
}
