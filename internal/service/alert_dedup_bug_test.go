package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"coldchain/internal/config"
	"coldchain/internal/model"
	"coldchain/internal/store"
)

// TestBugConcur006_DuplicateAlarmDedup 验证实时上报与后台扫描对同一条越界
// 温度记录是否只生成一条告警。缺陷存在时该测试会失败（RED），修复后通过（GREEN）。
func TestBugConcur006_DuplicateAlarmDedup(t *testing.T) {
	st, err := store.NewJSONStore(t.TempDir())
	if err != nil {
		t.Fatalf("创建存储失败: %v", err)
	}

	order := &model.TransportOrder{
		ID:        "ord_test_001",
		OrderNo:   "ORD-TEST-001",
		RouteID:   "rt_0001",
		VehicleID: "vh_0001",
		SensorID:  "sen_0001",
		Status:    model.OrderStatusInTransit,
		MinTemp:   2.0,
		MaxTemp:   8.0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := st.CreateOrder(order); err != nil {
		t.Fatalf("创建运输单失败: %v", err)
	}

	evaluator := NewAlarmEvaluator()
	tempSvc := NewTemperatureService(st, evaluator)

	// 实时上报越界温度，触发实时告警路径。
	if _, _, err := tempSvc.RecordTemperature(context.Background(), RecordTemperatureInput{
		OrderID:     order.ID,
		SensorID:    order.SensorID,
		Temperature: 20.5,
		Humidity:    60,
		RecordedAt:  time.Now(),
	}); err != nil {
		t.Fatalf("上报越界温度失败: %v", err)
	}

	// 后台扫描一轮，模拟兜底补建告警路径。
	engine := NewAlertEngine(st, evaluator, config.AlertConfig{
		Enabled:        true,
		Interval:       time.Second,
		LookbackWindow: time.Minute,
	})
	engine.scan(context.Background())

	alarms, err := st.ListAlarmsByOrder(order.ID)
	if err != nil {
		t.Fatalf("查询告警失败: %v", err)
	}
	if len(alarms) != 1 {
		fmt.Println("VERIFY_RESULT: RED（红灯，缺陷未修复：同一条越界记录产生了多条告警）")
		t.Fatalf("告警去重失败：期望同一条越界记录只有 1 条告警，实际 %d 条", len(alarms))
	}
	fmt.Println("VERIFY_RESULT: GREEN（绿灯，缺陷已修复：告警已正确去重）")
}
