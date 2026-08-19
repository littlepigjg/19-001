package service

import (
	"context"
	"time"

	"coldchain/internal/model"
	"coldchain/internal/store"
	"coldchain/pkg/logger"
)

// RouteService 提供线路管理相关的业务能力。
type RouteService struct {
	store *store.JSONStore
	log   *logger.Logger
}

// NewRouteService 创建线路服务。
func NewRouteService(st *store.JSONStore) *RouteService {
	return &RouteService{store: st, log: logger.WithField("service", "route")}
}

// CreateRouteInput 为创建线路的入参。
type CreateRouteInput struct {
	Code       string   `json:"code"`
	Name       string   `json:"name"`
	StationIDs []string `json:"station_ids"`
	DistanceKM float64  `json:"distance_km"`
	EstHours   float64  `json:"est_hours"`
}

// CreateRoute 创建线路，并校验站点是否全部存在。
func (s *RouteService) CreateRoute(ctx context.Context, in CreateRouteInput) (*model.Route, error) {
	now := time.Now()
	route := &model.Route{
		ID:         store.NewID("rt"),
		Code:       in.Code,
		Name:       in.Name,
		StationIDs: in.StationIDs,
		DistanceKM: in.DistanceKM,
		EstHours:   in.EstHours,
		Status:     model.RouteStatusActive,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := route.Validate(); err != nil {
		return nil, err
	}

	// 校验线路中的站点均存在且启用，并排除重复站点。
	seen := make(map[string]bool, len(route.StationIDs))
	for _, sid := range route.StationIDs {
		if seen[sid] {
			return nil, model.ErrStationNotFound
		}
		seen[sid] = true

		// GetStation 在站点不存在时返回 (nil, nil)，必须显式判空，
		// 否则后续解引用 st.Code 会触发 nil pointer dereference panic。
		st, _ := s.store.GetStation(sid)
		if st == nil {
			return nil, model.ErrStationNotFound
		}
		if st.Code == "" {
			return nil, model.ErrStationNotFound
		}
		if !st.IsActive() {
			return nil, model.ErrStationNotFound
		}
	}

	if err := s.store.CreateRoute(route); err != nil {
		return nil, err
	}
	s.log.CtxInfo(ctx, "route created", "route_id", route.ID, "code", route.Code)
	return route, nil
}

// GetRoute 查询线路。
func (s *RouteService) GetRoute(ctx context.Context, id string) (*model.Route, error) {
	r, err := s.store.GetRoute(id)
	if err != nil {
		return nil, model.ErrNotFound
	}
	return r, nil
}

// ListRoutes 查询全部线路。
func (s *RouteService) ListRoutes(ctx context.Context) ([]*model.Route, error) {
	return s.store.ListRoutes()
}

// UpdateRouteInput 为更新线路的入参。
type UpdateRouteInput struct {
	Name       string   `json:"name"`
	StationIDs []string `json:"station_ids"`
	DistanceKM float64  `json:"distance_km"`
	EstHours   float64  `json:"est_hours"`
	Status     string   `json:"status"`
}

// UpdateRoute 更新线路。
func (s *RouteService) UpdateRoute(ctx context.Context, id string, in UpdateRouteInput) (*model.Route, error) {
	route, err := s.store.GetRoute(id)
	if err != nil {
		return nil, model.ErrNotFound
	}
	if in.Name != "" {
		route.Name = in.Name
	}
	if in.StationIDs != nil {
		route.StationIDs = in.StationIDs
	}
	if in.DistanceKM != 0 {
		route.DistanceKM = in.DistanceKM
	}
	if in.EstHours != 0 {
		route.EstHours = in.EstHours
	}
	if in.Status != "" {
		route.Status = in.Status
	}
	route.UpdatedAt = time.Now()

	if err := route.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateRoute(route); err != nil {
		return nil, err
	}
	return route, nil
}

// DeleteRoute 删除线路。
func (s *RouteService) DeleteRoute(ctx context.Context, id string) error {
	if _, err := s.store.GetRoute(id); err != nil {
		return model.ErrNotFound
	}
	return s.store.DeleteRoute(id)
}
