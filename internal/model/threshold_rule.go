package model

// ThresholdRule 表示按货物类型配置的默认温度阈值规则。
// 运输单创建时若未显式指定温度区间，则据此规则自动填充。
type ThresholdRule struct {
	// ID 为规则唯一标识。
	ID string `json:"id"`
	// GoodsType 为货物类型。
	GoodsType string `json:"goods_type"`
	// MinTemp 为允许最低温度。
	MinTemp float64 `json:"min_temp"`
	// MaxTemp 为允许最高温度。
	MaxTemp float64 `json:"max_temp"`
	// Unit 为温度单位，固定为 celsius。
	Unit string `json:"unit"`
	// Enabled 为规则是否启用。
	Enabled bool `json:"enabled"`
}

// Contains 判断给定温度是否处于规则区间内。
func (t *ThresholdRule) Contains(temp float64) bool {
	return temp >= t.MinTemp && temp <= t.MaxTemp
}

// Validate 对阈值规则进行基本字段校验。
func (t *ThresholdRule) Validate() error {
	if t.GoodsType == "" {
		return ErrEmptyName
	}
	if t.MinTemp > t.MaxTemp {
		return ErrTemperatureOutOfRange
	}
	return nil
}
