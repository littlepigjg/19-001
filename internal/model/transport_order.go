package model

import "time"

// TransportOrder 表示一张冷链运输单，是整个系统的核心聚合根。
// 它关联了线路、车辆、传感器与始发/目的站点，并携带温度阈值。
type TransportOrder struct {
	// ID 为运输单唯一标识。
	ID string `json:"id"`
	// OrderNo 为业务运输单号，需全局唯一。
	OrderNo string `json:"order_no"`
	// RouteID 为关联线路 ID。
	RouteID string `json:"route_id"`
	// VehicleID 为关联车辆 ID。
	VehicleID string `json:"vehicle_id"`
	// SensorID 为关联传感器 ID。
	SensorID string `json:"sensor_id"`
	// DriverName 为司机姓名。
	DriverName string `json:"driver_name"`
	// DriverPhone 为司机联系电话。
	DriverPhone string `json:"driver_phone"`
	// GoodsName 为货物名称。
	GoodsName string `json:"goods_name"`
	// GoodsType 为货物类型：vaccine / fresh_food / medicine / dairy / frozen。
	GoodsType string `json:"goods_type"`
	// OriginStationID 为始发站 ID。
	OriginStationID string `json:"origin_station_id"`
	// DestStationID 为目的站 ID。
	DestStationID string `json:"dest_station_id"`
	// Status 为运输单状态：pending / in_transit / arrived / cancelled。
	Status string `json:"status"`
	// MinTemp 为允许的最低温度。
	MinTemp float64 `json:"min_temp"`
	// MaxTemp 为允许的最高温度。
	MaxTemp float64 `json:"max_temp"`
	// PlannedDeparture 为计划发运时间。
	PlannedDeparture time.Time `json:"planned_departure"`
	// PlannedArrival 为计划到达时间。
	PlannedArrival time.Time `json:"planned_arrival"`
	// ActualDeparture 为实际发运时间。
	ActualDeparture *time.Time `json:"actual_departure,omitempty"`
	// ActualArrival 为实际到达时间。
	ActualArrival *time.Time `json:"actual_arrival,omitempty"`
	// CreatedAt 为创建时间。
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt 为最后更新时间。
	UpdatedAt time.Time `json:"updated_at"`
}

// IsInTransit 判断运输单是否处于运输中状态。
func (o *TransportOrder) IsInTransit() bool {
	return o.Status == OrderStatusInTransit
}

// IsFinished 判断运输单是否已结束（到达或取消）。
func (o *TransportOrder) IsFinished() bool {
	return o.Status == OrderStatusArrived || o.Status == OrderStatusCancelled
}

// orderTransitions 定义运输单的合法状态流转表。
var orderTransitions = map[string]map[string]bool{
	OrderStatusPending:   {OrderStatusInTransit: true, OrderStatusCancelled: true},
	OrderStatusInTransit: {OrderStatusArrived: true, OrderStatusCancelled: true},
	OrderStatusArrived:   {},
	OrderStatusCancelled: {},
}

// CanTransitionTo 判断运输单是否允许流转到目标状态。
func (o *TransportOrder) CanTransitionTo(target string) bool {
	return orderTransitions[o.Status][target]
}

// IsTemperatureOK 判断给定温度值是否处于允许区间内。
func (o *TransportOrder) IsTemperatureOK(temp float64) bool {
	return temp >= o.MinTemp && temp <= o.MaxTemp
}

// Validate 对运输单进行基本字段校验。
func (o *TransportOrder) Validate() error {
	if o.OrderNo == "" {
		return ErrDuplicateOrderNo
	}
	if o.RouteID == "" {
		return ErrRouteNotFound
	}
	if o.VehicleID == "" {
		return ErrVehicleNotFound
	}
	if o.SensorID == "" {
		return ErrSensorNotFound
	}
	if o.MinTemp > o.MaxTemp {
		return ErrTemperatureOutOfRange
	}
	return nil
}
