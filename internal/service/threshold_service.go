package service

import (
	"context"

	"coldchain/internal/model"
	"coldchain/internal/store"
	"coldchain/pkg/logger"
)

// ThresholdService 提供温度阈值规则管理相关的业务能力。
type ThresholdService struct {
	store *store.JSONStore
	log   *logger.Logger
}

// NewThresholdService 创建阈值规则服务。
func NewThresholdService(st *store.JSONStore) *ThresholdService {
	return &ThresholdService{store: st, log: logger.WithField("service", "threshold")}
}

// CreateThresholdInput 为创建阈值规则的入参。
type CreateThresholdInput struct {
	GoodsType string  `json:"goods_type"`
	MinTemp   float64 `json:"min_temp"`
	MaxTemp   float64 `json:"max_temp"`
	Unit      string  `json:"unit"`
	Enabled   bool    `json:"enabled"`
}

// CreateThreshold 创建阈值规则。
func (s *ThresholdService) CreateThreshold(ctx context.Context, in CreateThresholdInput) (*model.ThresholdRule, error) {
	rule := &model.ThresholdRule{
		ID:        store.NewID("thr"),
		GoodsType: in.GoodsType,
		MinTemp:   in.MinTemp,
		MaxTemp:   in.MaxTemp,
		Unit:      in.Unit,
		Enabled:   in.Enabled,
	}
	if rule.Unit == "" {
		rule.Unit = "celsius"
	}
	if err := rule.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.CreateThresholdRule(rule); err != nil {
		return nil, err
	}
	s.log.CtxInfo(ctx, "threshold rule created", "rule_id", rule.ID, "goods_type", rule.GoodsType)
	return rule, nil
}

// GetThreshold 查询阈值规则。
func (s *ThresholdService) GetThreshold(ctx context.Context, id string) (*model.ThresholdRule, error) {
	r, err := s.store.GetThresholdRule(id)
	if err != nil {
		return nil, model.ErrNotFound
	}
	return r, nil
}

// ListThresholds 查询全部阈值规则。
func (s *ThresholdService) ListThresholds(ctx context.Context) ([]*model.ThresholdRule, error) {
	return s.store.ListThresholdRules()
}

// UpdateThresholdInput 为更新阈值规则的入参。
type UpdateThresholdInput struct {
	MinTemp *float64 `json:"min_temp"`
	MaxTemp *float64 `json:"max_temp"`
	Unit    string   `json:"unit"`
	Enabled *bool    `json:"enabled"`
}

// UpdateThreshold 更新阈值规则。
func (s *ThresholdService) UpdateThreshold(ctx context.Context, id string, in UpdateThresholdInput) (*model.ThresholdRule, error) {
	rule, err := s.store.GetThresholdRule(id)
	if err != nil {
		return nil, model.ErrNotFound
	}
	if in.MinTemp != nil {
		rule.MinTemp = *in.MinTemp
	}
	if in.MaxTemp != nil {
		rule.MaxTemp = *in.MaxTemp
	}
	if in.Unit != "" {
		rule.Unit = in.Unit
	}
	if in.Enabled != nil {
		rule.Enabled = *in.Enabled
	}
	if err := rule.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateThresholdRule(rule); err != nil {
		return nil, err
	}
	return rule, nil
}

// DeleteThreshold 删除阈值规则。
func (s *ThresholdService) DeleteThreshold(ctx context.Context, id string) error {
	if _, err := s.store.GetThresholdRule(id); err != nil {
		return model.ErrNotFound
	}
	return s.store.DeleteThresholdRule(id)
}
