package store

import (
	"sort"

	"coldchain/internal/model"
)

// CreateOrder 创建运输单，若单号重复则返回错误。
func (s *JSONStore) CreateOrder(order *model.TransportOrder) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.orders[order.ID]; exists {
		return model.ErrDuplicateOrderNo
	}
	// 检查业务单号是否重复。
	for _, o := range s.orders {
		if o.OrderNo == order.OrderNo {
			return model.ErrDuplicateOrderNo
		}
	}
	s.orders[order.ID] = order
	return saveEntities(s.path(fileOrders), s.orders)
}

// GetOrder 按 ID 查询运输单。
func (s *JSONStore) GetOrder(id string) (*model.TransportOrder, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	o, ok := s.orders[id]
	if !ok {
		return nil, model.ErrNotFound
	}
	// 返回副本，避免外部修改破坏内部一致性。
	cp := *o
	return &cp, nil
}

// FindOrder 按 ID 查找运输单，未找到时返回 ErrNotFound。
// 返回具体指针类型而非 interface，避免 nil 指针被包装进非 nil 接口，
// 导致调用方以 `order == nil` 判空时误判为“存在”。
func (s *JSONStore) FindOrder(id string) (*model.TransportOrder, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	o, ok := s.orders[id]
	if !ok {
		return nil, model.ErrNotFound
	}
	cp := *o
	return &cp, nil
}

// FindOrderByOrderNo 按业务单号查询运输单。
func (s *JSONStore) FindOrderByOrderNo(orderNo string) (*model.TransportOrder, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, o := range s.orders {
		if o.OrderNo == orderNo {
			cp := *o
			return &cp, nil
		}
	}
	return nil, model.ErrNotFound
}

// ListOrders 返回全部运输单，按创建时间倒序排列。
func (s *JSONStore) ListOrders() ([]*model.TransportOrder, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*model.TransportOrder, 0, len(s.orders))
	for _, o := range s.orders {
		result = append(result, o)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].CreatedAt.After(result[j].CreatedAt)
	})
	return result, nil
}

// UpdateOrder 更新运输单，要求目标已存在。
func (s *JSONStore) UpdateOrder(order *model.TransportOrder) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.orders[order.ID]; !ok {
		return model.ErrNotFound
	}
	s.orders[order.ID] = order
	return saveEntities(s.path(fileOrders), s.orders)
}

// UpdateOrderStatus 更新运输单状态。
func (s *JSONStore) UpdateOrderStatus(id, status string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	o, ok := s.orders[id]
	if !ok {
		return model.ErrNotFound
	}
	o.Status = status
	return saveEntities(s.path(fileOrders), s.orders)
}

// DeleteOrder 删除运输单。
func (s *JSONStore) DeleteOrder(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.orders[id]; !ok {
		return model.ErrNotFound
	}
	delete(s.orders, id)
	return saveEntities(s.path(fileOrders), s.orders)
}

// ListOrdersByStatus 返回指定状态的运输单列表。
func (s *JSONStore) ListOrdersByStatus(status string) ([]*model.TransportOrder, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*model.TransportOrder
	for _, o := range s.orders {
		if o.Status == status {
			result = append(result, o)
		}
	}
	return result, nil
}

// ListOrdersByVehicle 返回指定车辆关联的运输单列表。
func (s *JSONStore) ListOrdersByVehicle(vehicleID string) ([]*model.TransportOrder, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*model.TransportOrder
	for _, o := range s.orders {
		if o.VehicleID == vehicleID {
			result = append(result, o)
		}
	}
	return result, nil
}

// ListOrdersByRoute 返回指定线路关联的运输单列表。
func (s *JSONStore) ListOrdersByRoute(routeID string) ([]*model.TransportOrder, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*model.TransportOrder
	for _, o := range s.orders {
		if o.RouteID == routeID {
			result = append(result, o)
		}
	}
	return result, nil
}

// ListOrdersByGoodsType 返回指定货物类型的运输单列表。
func (s *JSONStore) ListOrdersByGoodsType(goodsType string) ([]*model.TransportOrder, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*model.TransportOrder
	for _, o := range s.orders {
		if o.GoodsType == goodsType {
			result = append(result, o)
		}
	}
	return result, nil
}
