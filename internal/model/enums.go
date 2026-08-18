// Package model 定义冷链物流温控监控系统使用的全部数据模型与领域常量。
package model

// 运输单状态。
const (
	OrderStatusPending   = "pending"    // 待发运
	OrderStatusInTransit = "in_transit" // 运输中
	OrderStatusArrived   = "arrived"    // 已到达
	OrderStatusCancelled = "cancelled"  // 已取消
)

// 站点类型。
const (
	StationTypeOrigin      = "origin"      // 始发站
	StationTypeTransit     = "transit"     // 中转站
	StationTypeDestination = "destination" // 目的站
)

// 站点状态。
const (
	StationStatusActive   = "active"   // 启用
	StationStatusInactive = "inactive" // 停用
)

// 线路状态。
const (
	RouteStatusActive   = "active"   // 启用
	RouteStatusInactive = "inactive" // 停用
)

// 车辆类型。
const (
	VehicleTypeRefrigerated = "refrigerated" // 冷藏车
	VehicleTypeFrozen       = "frozen"       // 冷冻车
	VehicleTypeInsulated    = "insulated"    // 保温车
)

// 车辆状态。
const (
	VehicleStatusIdle        = "idle"        // 空闲
	VehicleStatusInTransit   = "in_transit"  // 运输中
	VehicleStatusMaintenance = "maintenance" // 维修中
)

// 传感器状态。
const (
	SensorStatusOnline  = "online"  // 在线
	SensorStatusOffline = "offline" // 离线
	SensorStatusFault   = "fault"   // 故障
)

// 告警类型。
const (
	AlarmTypeHighTemp = "high_temp" // 高温越界
	AlarmTypeLowTemp  = "low_temp"  // 低温越界
	AlarmTypeOffline  = "offline"   // 传感器离线
)

// 告警级别。
const (
	AlarmSeverityWarning  = "warning"  // 警告
	AlarmSeverityCritical = "critical" // 严重
)

// 告警状态。
const (
	AlarmStatusOpen         = "open"         // 未处理
	AlarmStatusAcknowledged = "acknowledged" // 已确认
	AlarmStatusResolved     = "resolved"     // 已解决
)

// 货物类型。
const (
	GoodsTypeVaccine   = "vaccine"    // 疫苗
	GoodsTypeFreshFood = "fresh_food" // 生鲜
	GoodsTypeMedicine  = "medicine"   // 药品
	GoodsTypeDairy     = "dairy"      // 乳制品
	GoodsTypeFrozen    = "frozen"     // 冷冻品
)
