package model

import "time"

// Sensor 表示安装在冷藏车厢内的温度传感器设备。
type Sensor struct {
	// ID 为传感器唯一标识。
	ID string `json:"id"`
	// DeviceID 为设备物理编号。
	DeviceID string `json:"device_id"`
	// Model 为设备型号。
	Model string `json:"model"`
	// Status 为设备状态：online / offline / fault。
	Status string `json:"status"`
	// LastSeenAt 为设备最后一次上报时间。
	LastSeenAt *time.Time `json:"last_seen_at,omitempty"`
	// CreatedAt 为创建时间。
	CreatedAt time.Time `json:"created_at"`
}

// IsOnline 判断传感器是否在线。
func (s *Sensor) IsOnline() bool {
	return s.Status == SensorStatusOnline
}

// Validate 对传感器进行基本字段校验。
func (s *Sensor) Validate() error {
	if s.DeviceID == "" {
		return ErrEmptyDeviceID
	}
	return nil
}
