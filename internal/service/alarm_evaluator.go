package service

import (
	"fmt"
	"time"

	"coldchain/internal/model"
	"coldchain/internal/store"
)

// AlarmEvaluator 负责根据运输单阈值与温度记录判断是否触发告警。
type AlarmEvaluator struct{}

// NewAlarmEvaluator 创建告警评估器。
func NewAlarmEvaluator() *AlarmEvaluator {
	return &AlarmEvaluator{}
}

// Evaluate 评估一条温度记录，若越界则返回生成的告警与 true。
func (e *AlarmEvaluator) Evaluate(order *model.TransportOrder, rec *model.TemperatureRecord) (*model.Alarm, bool) {
	if order.IsTemperatureOK(rec.Temperature) {
		return nil, false
	}

	alarmType := model.AlarmTypeLowTemp
	deviation := order.MinTemp - rec.Temperature
	if rec.Temperature > order.MaxTemp {
		alarmType = model.AlarmTypeHighTemp
		deviation = rec.Temperature - order.MaxTemp
	}

	severity := model.AlarmSeverityWarning
	if deviation >= 5.0 {
		severity = model.AlarmSeverityCritical
	}

	alarm := &model.Alarm{
		ID:           store.NewID("alm"),
		OrderID:      order.ID,
		RecordID:     rec.ID,
		Type:         alarmType,
		Severity:     severity,
		MinThreshold: order.MinTemp,
		MaxThreshold: order.MaxTemp,
		ActualValue:  rec.Temperature,
		Message: fmt.Sprintf(
			"temperature %.2f°C out of range [%.2f, %.2f]",
			rec.Temperature, order.MinTemp, order.MaxTemp,
		),
		Status:    model.AlarmStatusOpen,
		CreatedAt: time.Now(),
	}
	return alarm, true
}
