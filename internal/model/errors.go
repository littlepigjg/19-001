package model

import "errors"

// 领域校验错误集合。服务层与存储层依赖这些错误进行语义判断，
// 避免直接比较错误字符串。
var (
	// ErrNotFound 表示目标资源不存在。
	ErrNotFound = errors.New("resource not found")
	// ErrDuplicateCode 表示业务编码重复。
	ErrDuplicateCode = errors.New("duplicate code")
	// ErrDuplicateOrderNo 表示运输单号重复。
	ErrDuplicateOrderNo = errors.New("duplicate order number")
	// ErrEmptyCode 表示编码为空。
	ErrEmptyCode = errors.New("code is empty")
	// ErrEmptyName 表示名称为空。
	ErrEmptyName = errors.New("name is empty")
	// ErrEmptyPlateNumber 表示车牌号为空。
	ErrEmptyPlateNumber = errors.New("plate number is empty")
	// ErrEmptyDeviceID 表示设备编号为空。
	ErrEmptyDeviceID = errors.New("device id is empty")
	// ErrInvalidLatitude 表示纬度非法。
	ErrInvalidLatitude = errors.New("invalid latitude")
	// ErrInvalidLongitude 表示经度非法。
	ErrInvalidLongitude = errors.New("invalid longitude")
	// ErrInvalidCapacity 表示载重非法。
	ErrInvalidCapacity = errors.New("invalid capacity")
	// ErrInvalidDistance 表示里程非法。
	ErrInvalidDistance = errors.New("invalid distance")
	// ErrRouteNeedTwoStations 表示线路至少需要两个站点。
	ErrRouteNeedTwoStations = errors.New("route requires at least two stations")
	// ErrInvalidOrderStatus 表示运输单状态非法。
	ErrInvalidOrderStatus = errors.New("invalid order status")
	// ErrInvalidStateTransition 表示非法的状态流转。
	ErrInvalidStateTransition = errors.New("invalid state transition")
	// ErrOrderNotInTransit 表示运输单不在运输中状态。
	ErrOrderNotInTransit = errors.New("order is not in transit")
	// ErrVehicleNotAvailable 表示车辆不可用。
	ErrVehicleNotAvailable = errors.New("vehicle is not available")
	// ErrRouteNotFound 表示线路不存在。
	ErrRouteNotFound = errors.New("route not found")
	// ErrVehicleNotFound 表示车辆不存在。
	ErrVehicleNotFound = errors.New("vehicle not found")
	// ErrSensorNotFound 表示传感器不存在。
	ErrSensorNotFound = errors.New("sensor not found")
	// ErrStationNotFound 表示站点不存在。
	ErrStationNotFound = errors.New("station not found")
	// ErrTemperatureOutOfRange 表示温度越界。
	ErrTemperatureOutOfRange = errors.New("temperature out of range")
)
