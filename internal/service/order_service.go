package service

import (
	"context"
	"sort"
	"time"

	"coldchain/internal/model"
	"coldchain/internal/store"
	"coldchain/pkg/logger"
)

// OrderService 提供运输单相关的业务能力。
type OrderService struct {
	store *store.JSONStore
	log   *logger.Logger
}

// NewOrderService 创建运输单服务。
func NewOrderService(st *store.JSONStore) *OrderService {
	return &OrderService{store: st, log: logger.WithField("service", "order")}
}

// CreateOrderInput 为创建运输单的入参。
type CreateOrderInput struct {
	OrderNo          string    `json:"order_no"`
	RouteID          string    `json:"route_id"`
	VehicleID        string    `json:"vehicle_id"`
	SensorID         string    `json:"sensor_id"`
	DriverName       string    `json:"driver_name"`
	DriverPhone      string    `json:"driver_phone"`
	GoodsName        string    `json:"goods_name"`
	GoodsType        string    `json:"goods_type"`
	MinTemp          *float64  `json:"min_temp,omitempty"`
	MaxTemp          *float64  `json:"max_temp,omitempty"`
	PlannedDeparture time.Time `json:"planned_departure"`
	PlannedArrival   time.Time `json:"planned_arrival"`
}

// CreateOrder 创建一张新的运输单。
func (s *OrderService) CreateOrder(ctx context.Context, in CreateOrderInput) (*model.TransportOrder, error) {
	if in.OrderNo == "" {
		return nil, model.ErrDuplicateOrderNo
	}
	if in.RouteID == "" || in.VehicleID == "" || in.SensorID == "" {
		return nil, model.ErrNotFound
	}

	route, err := s.store.GetRoute(in.RouteID)
	if err != nil {
		return nil, model.ErrRouteNotFound
	}
	if !route.IsActive() {
		return nil, model.ErrRouteNotFound
	}

	vehicle, err := s.store.GetVehicle(in.VehicleID)
	if err != nil {
		return nil, model.ErrVehicleNotFound
	}
	if !vehicle.IsAvailable() {
		return nil, model.ErrVehicleNotAvailable
	}

	if _, err := s.store.GetSensor(in.SensorID); err != nil {
		return nil, model.ErrSensorNotFound
	}

	now := time.Now()
	order := &model.TransportOrder{
		ID:               store.NewID("ord"),
		OrderNo:          in.OrderNo,
		RouteID:          in.RouteID,
		VehicleID:        in.VehicleID,
		SensorID:         in.SensorID,
		DriverName:       in.DriverName,
		DriverPhone:      in.DriverPhone,
		GoodsName:        in.GoodsName,
		GoodsType:        in.GoodsType,
		OriginStationID:  route.OriginStationID(),
		DestStationID:    route.DestinationStationID(),
		Status:           model.OrderStatusPending,
		PlannedDeparture: in.PlannedDeparture,
		PlannedArrival:   in.PlannedArrival,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	if err := s.applyThreshold(order, in); err != nil {
		return nil, err
	}

	if err := s.store.CreateOrder(order); err != nil {
		return nil, err
	}

	// 车辆进入运输待命状态，由发运操作进一步置为 in_transit。
	if err := s.store.UpdateVehicleStatus(in.VehicleID, model.VehicleStatusInTransit); err != nil {
		s.log.CtxWarn(ctx, "update vehicle status failed", "vehicle_id", in.VehicleID, "err", err)
	}

	s.log.CtxInfo(ctx, "order created", "order_id", order.ID, "order_no", order.OrderNo)
	return order, nil
}

// applyThreshold 根据显式入参或货物类型默认规则填充温度阈值。
func (s *OrderService) applyThreshold(order *model.TransportOrder, in CreateOrderInput) error {
	if in.MinTemp != nil && in.MaxTemp != nil {
		order.MinTemp = *in.MinTemp
		order.MaxTemp = *in.MaxTemp
		return nil
	}
	if in.GoodsType == "" {
		return model.ErrTemperatureOutOfRange
	}
	rule, err := s.store.FindThresholdByGoodsType(in.GoodsType)
	if err != nil {
		return model.ErrTemperatureOutOfRange
	}
	order.MinTemp = rule.MinTemp
	order.MaxTemp = rule.MaxTemp
	return nil
}

// GetOrder 查询运输单。
func (s *OrderService) GetOrder(ctx context.Context, id string) (*model.TransportOrder, error) {
	o, err := s.store.GetOrder(id)
	if err != nil {
		return nil, model.ErrNotFound
	}
	return o, nil
}

// OrderFilter 为运输单列表查询的过滤条件。
type OrderFilter struct {
	Status    string
	VehicleID string
	RouteID   string
	GoodsType string
}

// ListOrders 分页查询运输单，支持按状态、车辆、线路、货物类型过滤。
func (s *OrderService) ListOrders(ctx context.Context, page, size int, filter OrderFilter) ([]*model.TransportOrder, int64, error) {
	var (
		all []*model.TransportOrder
		err error
	)
	switch {
	case filter.VehicleID != "":
		all, err = s.store.ListOrdersByVehicle(filter.VehicleID)
	case filter.RouteID != "":
		all, err = s.store.ListOrdersByRoute(filter.RouteID)
	case filter.GoodsType != "":
		all, err = s.store.ListOrdersByGoodsType(filter.GoodsType)
	default:
		all, err = s.store.ListOrders()
	}
	if err != nil {
		return nil, 0, err
	}

	// 缺陷：排序被从 store 层（原在锁内）搬到 service 层（锁外），
	// 对共享运输单指针就地排序，读取 CreatedAt 字段时不受任何锁保护。
	sort.Slice(all, func(i, j int) bool {
		return all[i].CreatedAt.After(all[j].CreatedAt)
	})

	if filter.Status != "" {
		filtered := make([]*model.TransportOrder, 0, len(all))
		for _, o := range all {
			if o.Status == filter.Status {
				filtered = append(filtered, o)
			}
		}
		all = filtered
	}

	items, total := store.Paginate(all, page, size)
	return items, total, nil
}

// UpdateOrderInput 为更新运输单的入参。
type UpdateOrderInput struct {
	DriverName       string    `json:"driver_name"`
	DriverPhone      string    `json:"driver_phone"`
	GoodsName        string    `json:"goods_name"`
	GoodsType        string    `json:"goods_type"`
	MinTemp          *float64  `json:"min_temp,omitempty"`
	MaxTemp          *float64  `json:"max_temp,omitempty"`
	PlannedDeparture time.Time `json:"planned_departure"`
	PlannedArrival   time.Time `json:"planned_arrival"`
}

// UpdateOrder 更新运输单可编辑字段。
func (s *OrderService) UpdateOrder(ctx context.Context, id string, in UpdateOrderInput) (*model.TransportOrder, error) {
	order, err := s.store.GetOrder(id)
	if err != nil {
		return nil, model.ErrNotFound
	}
	if order.IsFinished() {
		return nil, model.ErrInvalidStateTransition
	}

	if in.DriverName != "" {
		order.DriverName = in.DriverName
	}
	if in.DriverPhone != "" {
		order.DriverPhone = in.DriverPhone
	}
	if in.GoodsName != "" {
		order.GoodsName = in.GoodsName
	}
	if in.GoodsType != "" {
		order.GoodsType = in.GoodsType
	}
	if in.MinTemp != nil {
		order.MinTemp = *in.MinTemp
	}
	if in.MaxTemp != nil {
		order.MaxTemp = *in.MaxTemp
	}
	if !in.PlannedDeparture.IsZero() {
		order.PlannedDeparture = in.PlannedDeparture
	}
	if !in.PlannedArrival.IsZero() {
		order.PlannedArrival = in.PlannedArrival
	}
	if order.MinTemp > order.MaxTemp {
		return nil, model.ErrTemperatureOutOfRange
	}
	order.UpdatedAt = time.Now()

	if err := s.store.UpdateOrder(order); err != nil {
		return nil, err
	}
	return order, nil
}

// UpdateOrderStatus 执行运输单状态流转并校验合法性。
func (s *OrderService) UpdateOrderStatus(ctx context.Context, id, status string) (*model.TransportOrder, error) {
	order, err := s.store.GetOrder(id)
	if err != nil {
		return nil, model.ErrNotFound
	}

	switch status {
	case model.OrderStatusInTransit:
		if order.Status != model.OrderStatusPending {
			return nil, model.ErrInvalidStateTransition
		}
		now := time.Now()
		order.ActualDeparture = &now
	case model.OrderStatusArrived:
		if order.Status != model.OrderStatusInTransit {
			return nil, model.ErrInvalidStateTransition
		}
		now := time.Now()
		order.ActualArrival = &now
		// 到达后释放车辆。
		_ = s.store.UpdateVehicleStatus(order.VehicleID, model.VehicleStatusIdle)
	case model.OrderStatusCancelled:
		if order.IsFinished() {
			return nil, model.ErrInvalidStateTransition
		}
		_ = s.store.UpdateVehicleStatus(order.VehicleID, model.VehicleStatusIdle)
	default:
		return nil, model.ErrInvalidOrderStatus
	}

	order.Status = status
	order.UpdatedAt = time.Now()
	if err := s.store.UpdateOrder(order); err != nil {
		return nil, err
	}
	return order, nil
}

// DeleteOrder 删除运输单，仅允许删除已结束的单据。
func (s *OrderService) DeleteOrder(ctx context.Context, id string) error {
	order, err := s.store.GetOrder(id)
	if err != nil {
		return model.ErrNotFound
	}
	if !order.IsFinished() {
		return model.ErrInvalidStateTransition
	}
	return s.store.DeleteOrder(id)
}
