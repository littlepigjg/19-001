// Package seed 提供演示数据的初始化能力。
//
// 系统首次启动时可选择注入一组基础站点、线路、车辆、传感器与阈值规则，
// 便于快速体验运输单创建与温度采集告警的完整流程。
package seed

import (
	"coldchain/internal/model"
	"coldchain/internal/store"
	"coldchain/pkg/logger"
)

// Data 是一组可注入的基础数据集合。
type Data struct {
	Stations   []model.Station
	Routes     []model.Route
	Vehicles   []model.Vehicle
	Sensors    []model.Sensor
	Thresholds []model.ThresholdRule
}

// Stats 记录本次注入各类实体的数量。
type Stats struct {
	Stations   int `json:"stations"`
	Routes     int `json:"routes"`
	Vehicles   int `json:"vehicles"`
	Sensors    int `json:"sensors"`
	Thresholds int `json:"thresholds"`
}

// Apply 将演示数据写入存储。若任一步骤失败则返回错误。
func Apply(st *store.JSONStore) (Stats, error) {
	data := Demo()
	var stats Stats

	for i := range data.Stations {
		if err := st.CreateStation(&data.Stations[i]); err != nil {
			return stats, err
		}
		stats.Stations++
	}
	for i := range data.Routes {
		if err := st.CreateRoute(&data.Routes[i]); err != nil {
			return stats, err
		}
		stats.Routes++
	}
	for i := range data.Vehicles {
		if err := st.CreateVehicle(&data.Vehicles[i]); err != nil {
			return stats, err
		}
		stats.Vehicles++
	}
	for i := range data.Sensors {
		if err := st.CreateSensor(&data.Sensors[i]); err != nil {
			return stats, err
		}
		stats.Sensors++
	}
	for i := range data.Thresholds {
		if err := st.CreateThresholdRule(&data.Thresholds[i]); err != nil {
			return stats, err
		}
		stats.Thresholds++
	}
	return stats, nil
}

// SeedIfEmpty 仅在存储无站点数据时执行注入，避免重复灌入。
// 返回注入统计、是否执行了注入以及可能的错误。
func SeedIfEmpty(st *store.JSONStore) (Stats, bool, error) {
	existing, err := st.ListStations()
	if err != nil {
		return Stats{}, false, err
	}
	if len(existing) > 0 {
		return Stats{}, false, nil
	}
	stats, err := Apply(st)
	if err != nil {
		return stats, true, err
	}
	logger.Info("demo data seeded",
		"stations", stats.Stations,
		"routes", stats.Routes,
		"vehicles", stats.Vehicles,
		"sensors", stats.Sensors,
		"thresholds", stats.Thresholds,
	)
	return stats, true, nil
}
