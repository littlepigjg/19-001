package model

import "time"

// Vehicle 表示执行冷链运输任务的冷藏车辆。
type Vehicle struct {
	// ID 为车辆唯一标识。
	ID string `json:"id"`
	// PlateNumber 为车牌号。
	PlateNumber string `json:"plate_number"`
	// Type 为车辆类型：refrigerated / frozen / insulated。
	Type string `json:"type"`
	// MaxCapacity 为最大载重（吨）。
	MaxCapacity float64 `json:"max_capacity"`
	// Status 为车辆状态：idle / in_transit / maintenance。
	Status string `json:"status"`
	// CreatedAt 为创建时间。
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt 为最后更新时间。
	UpdatedAt time.Time `json:"updated_at"`
}

// IsAvailable 判断车辆当前是否可被调度。
func (v *Vehicle) IsAvailable() bool {
	return v.Status == VehicleStatusIdle
}

// Validate 对车辆进行基本字段校验。
func (v *Vehicle) Validate() error {
	if v.PlateNumber == "" {
		return ErrEmptyPlateNumber
	}
	if v.MaxCapacity <= 0 {
		return ErrInvalidCapacity
	}
	return nil
}
