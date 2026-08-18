package model

import "time"

// TemperatureRecord 表示传感器上报的一条温度采集记录。
type TemperatureRecord struct {
	// ID 为记录唯一标识。
	ID string `json:"id"`
	// OrderID 为关联运输单 ID。
	OrderID string `json:"order_id"`
	// SensorID 为上报传感器 ID。
	SensorID string `json:"sensor_id"`
	// StationID 为可选的上报站点 ID。
	StationID string `json:"station_id,omitempty"`
	// Temperature 为温度值（摄氏度）。
	Temperature float64 `json:"temperature"`
	// Humidity 为湿度值（百分比）。
	Humidity float64 `json:"humidity"`
	// Battery 为传感器电量百分比。
	Battery float64 `json:"battery,omitempty"`
	// Latitude 为上报位置纬度。
	Latitude float64 `json:"latitude,omitempty"`
	// Longitude 为上报位置经度。
	Longitude float64 `json:"longitude,omitempty"`
	// RecordedAt 为采集发生时间。
	RecordedAt time.Time `json:"recorded_at"`
	// CreatedAt 为记录写入系统时间。
	CreatedAt time.Time `json:"created_at"`
}

// IsOutOfRange 基于给定的最小/最大温度判断是否越界。
func (t *TemperatureRecord) IsOutOfRange(minTemp, maxTemp float64) bool {
	return t.Temperature < minTemp || t.Temperature > maxTemp
}

// Validate 对温度记录进行基本字段校验。
func (t *TemperatureRecord) Validate() error {
	if t.OrderID == "" {
		return ErrNotFound
	}
	if t.SensorID == "" {
		return ErrSensorNotFound
	}
	if t.Humidity < 0 || t.Humidity > 100 {
		return ErrInvalidHumidity
	}
	return nil
}
