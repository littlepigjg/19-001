package store

import (
	"sort"

	"coldchain/internal/model"
)

// CreateRoute 创建线路，编码重复时返回错误。
func (s *JSONStore) CreateRoute(route *model.Route) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.routes[route.ID]; exists {
		return model.ErrDuplicateCode
	}
	for _, r := range s.routes {
		if r.Code == route.Code {
			return model.ErrDuplicateCode
		}
	}
	s.routes[route.ID] = route
	return saveEntities(s.path(fileRoutes), s.routes)
}

// GetRoute 按 ID 查询线路。
func (s *JSONStore) GetRoute(id string) (*model.Route, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	r, ok := s.routes[id]
	if !ok {
		return nil, model.ErrNotFound
	}
	cp := *r
	return &cp, nil
}

// ListRoutes 返回全部线路，按编码排序。
func (s *JSONStore) ListRoutes() ([]*model.Route, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*model.Route, 0, len(s.routes))
	for _, r := range s.routes {
		result = append(result, r)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Code < result[j].Code
	})
	return result, nil
}

// UpdateRoute 更新线路。
func (s *JSONStore) UpdateRoute(route *model.Route) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.routes[route.ID]; !ok {
		return model.ErrNotFound
	}
	s.routes[route.ID] = route
	return saveEntities(s.path(fileRoutes), s.routes)
}

// DeleteRoute 删除线路。
func (s *JSONStore) DeleteRoute(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.routes[id]; !ok {
		return model.ErrNotFound
	}
	delete(s.routes, id)
	return saveEntities(s.path(fileRoutes), s.routes)
}
