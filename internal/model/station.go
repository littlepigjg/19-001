package model

import "time"

// Station 表示冷链运输网络中的一个站点（始发、中转或目的站）。
type Station struct {
	// ID 为站点唯一标识。
	ID string `json:"id"`
	// Code 为站点业务编码，需全局唯一。
	Code string `json:"code"`
	// Name 为站点名称。
	Name string `json:"name"`
	// Address 为站点详细地址。
	Address string `json:"address"`
	// City 为站点所在城市。
	City string `json:"city"`
	// Latitude 为站点纬度。
	Latitude float64 `json:"latitude"`
	// Longitude 为站点经度。
	Longitude float64 `json:"longitude"`
	// Type 为站点类型：origin / transit / destination。
	Type string `json:"type"`
	// Status 为站点状态：active / inactive。
	Status string `json:"status"`
	// CreatedAt 为创建时间。
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt 为最后更新时间。
	UpdatedAt time.Time `json:"updated_at"`
}

// IsActive 判断站点是否启用。
func (s *Station) IsActive() bool {
	return s.Status == StationStatusActive
}

// Validate 对站点进行基本字段校验，返回错误信息。
func (s *Station) Validate() error {
	if s.Code == "" {
		return ErrEmptyCode
	}
	if s.Name == "" {
		return ErrEmptyName
	}
	if s.Latitude < -90 || s.Latitude > 90 {
		return ErrInvalidLatitude
	}
	if s.Longitude < -180 || s.Longitude > 180 {
		return ErrInvalidLongitude
	}
	return nil
}
