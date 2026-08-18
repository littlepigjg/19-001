package store

import (
	"coldchain/internal/model"
)

// CreateThresholdRule 创建温度阈值规则。
func (s *JSONStore) CreateThresholdRule(rule *model.ThresholdRule) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.thresholds[rule.ID]; exists {
		return model.ErrDuplicateCode
	}
	s.thresholds[rule.ID] = rule
	return saveEntities(s.path(fileThresholds), s.thresholds)
}

// GetThresholdRule 按 ID 查询阈值规则。
func (s *JSONStore) GetThresholdRule(id string) (*model.ThresholdRule, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	r, ok := s.thresholds[id]
	if !ok {
		return nil, model.ErrNotFound
	}
	cp := *r
	return &cp, nil
}

// FindThresholdByGoodsType 按货物类型查询启用的阈值规则。
func (s *JSONStore) FindThresholdByGoodsType(goodsType string) (*model.ThresholdRule, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, r := range s.thresholds {
		if r.GoodsType == goodsType && r.Enabled {
			cp := *r
			return &cp, nil
		}
	}
	return nil, model.ErrNotFound
}

// ListThresholdRules 返回全部阈值规则。
func (s *JSONStore) ListThresholdRules() ([]*model.ThresholdRule, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*model.ThresholdRule, 0, len(s.thresholds))
	for _, r := range s.thresholds {
		result = append(result, r)
	}
	return result, nil
}

// UpdateThresholdRule 更新阈值规则。
func (s *JSONStore) UpdateThresholdRule(rule *model.ThresholdRule) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.thresholds[rule.ID]; !ok {
		return model.ErrNotFound
	}
	s.thresholds[rule.ID] = rule
	return saveEntities(s.path(fileThresholds), s.thresholds)
}

// DeleteThresholdRule 删除阈值规则。
func (s *JSONStore) DeleteThresholdRule(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.thresholds[id]; !ok {
		return model.ErrNotFound
	}
	delete(s.thresholds, id)
	return saveEntities(s.path(fileThresholds), s.thresholds)
}
