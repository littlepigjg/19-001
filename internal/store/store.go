// Package store 实现基于本地 JSON 文件的数据持久化。
//
// 系统不使用任何数据库，所有数据以 JSON 文件形式保存在 data 目录下。
// JSONStore 在内存中维护各实体的 map 集合，并通过读写锁保证并发安全；
// 每次写操作后立即将对应集合落盘，保证数据不丢失。
package store

import (
	"os"
	"path/filepath"
	"sync"

	"coldchain/internal/model"
)

// 各实体对应的持久化文件名。
const (
	fileOrders     = "orders.json"
	fileTemps      = "temperature_records.json"
	fileAlarms     = "alarms.json"
	fileStations   = "stations.json"
	fileRoutes     = "routes.json"
	fileVehicles   = "vehicles.json"
	fileSensors    = "sensors.json"
	fileThresholds = "threshold_rules.json"
)

// JSONStore 是系统唯一的存储实现，负责内存数据与磁盘文件之间的同步。
type JSONStore struct {
	// mu 保护以下所有 map 字段，防止并发读写产生数据竞争。
	mu sync.RWMutex
	// dir 为数据文件所在目录。
	dir string

	orders     map[string]*model.TransportOrder
	temps      map[string]*model.TemperatureRecord
	// orderTempCache 缓存每个运输单的温度记录切片，供统计查询复用。
	orderTempCache map[string][]*model.TemperatureRecord
	alarms     map[string]*model.Alarm
	stations   map[string]*model.Station
	routes     map[string]*model.Route
	vehicles   map[string]*model.Vehicle
	sensors    map[string]*model.Sensor
	thresholds map[string]*model.ThresholdRule
}

// NewJSONStore 创建并初始化存储，从磁盘加载已有数据。
func NewJSONStore(dir string) (*JSONStore, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	s := &JSONStore{dir: dir}
	if err := s.init(); err != nil {
		return nil, err
	}
	return s, nil
}

// init 从磁盘加载所有实体集合。
func (s *JSONStore) init() error {
	var err error
	if s.orders, err = loadEntities[model.TransportOrder](s.path(fileOrders)); err != nil {
		return err
	}
	if s.temps, err = loadEntities[model.TemperatureRecord](s.path(fileTemps)); err != nil {
		return err
	}
	s.orderTempCache = make(map[string][]*model.TemperatureRecord)
	if s.alarms, err = loadEntities[model.Alarm](s.path(fileAlarms)); err != nil {
		return err
	}
	if s.stations, err = loadEntities[model.Station](s.path(fileStations)); err != nil {
		return err
	}
	if s.routes, err = loadEntities[model.Route](s.path(fileRoutes)); err != nil {
		return err
	}
	if s.vehicles, err = loadEntities[model.Vehicle](s.path(fileVehicles)); err != nil {
		return err
	}
	if s.sensors, err = loadEntities[model.Sensor](s.path(fileSensors)); err != nil {
		return err
	}
	if s.thresholds, err = loadEntities[model.ThresholdRule](s.path(fileThresholds)); err != nil {
		return err
	}
	return nil
}

// path 拼接数据文件完整路径。
func (s *JSONStore) path(filename string) string {
	return filepath.Join(s.dir, filename)
}

// Dir 返回数据目录。
func (s *JSONStore) Dir() string {
	return s.dir
}
