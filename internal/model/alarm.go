package model

import "time"

// Alarm 表示一次温度越界或设备异常触发的告警。
type Alarm struct {
	// ID 为告警唯一标识。
	ID string `json:"id"`
	// OrderID 为关联运输单 ID。
	OrderID string `json:"order_id"`
	// RecordID 为触发告警的温度记录 ID。
	RecordID string `json:"record_id,omitempty"`
	// Type 为告警类型：high_temp / low_temp / offline。
	Type string `json:"type"`
	// Severity 为告警级别：warning / critical。
	Severity string `json:"severity"`
	// MinThreshold 为触发时使用的下限阈值。
	MinThreshold float64 `json:"min_threshold"`
	// MaxThreshold 为触发时使用的上限阈值。
	MaxThreshold float64 `json:"max_threshold"`
	// ActualValue 为触发告警的实际值。
	ActualValue float64 `json:"actual_value"`
	// Message 为告警描述信息。
	Message string `json:"message"`
	// Status 为告警状态：open / acknowledged / resolved。
	Status string `json:"status"`
	// CreatedAt 为告警产生时间。
	CreatedAt time.Time `json:"created_at"`
	// AcknowledgedAt 为告警确认时间。
	AcknowledgedAt *time.Time `json:"acknowledged_at,omitempty"`
	// AcknowledgedBy 为确认人。
	AcknowledgedBy string `json:"acknowledged_by,omitempty"`
}

// IsOpen 判断告警是否仍未处理。
func (a *Alarm) IsOpen() bool {
	return a.Status == AlarmStatusOpen
}

// Acknowledge 将告警标记为已确认。
func (a *Alarm) Acknowledge(by string, at time.Time) {
	a.Status = AlarmStatusAcknowledged
	a.AcknowledgedBy = by
	a.AcknowledgedAt = &at
}

// Validate 对告警进行基本字段校验。
func (a *Alarm) Validate() error {
	if a.OrderID == "" {
		return ErrNotFound
	}
	if a.Type == "" {
		return ErrInvalidOrderStatus
	}
	return nil
}
