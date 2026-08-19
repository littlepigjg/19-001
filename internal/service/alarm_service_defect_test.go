package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"coldchain/internal/model"
	"coldchain/internal/store"
)

// TestBugColdDefer002_AckAlarmReturnsNil 验证确认告警后服务层不应返回 nil。
// 缺陷未修复时返回 nil（RED），修复后返回非空已确认告警（GREEN）。
func TestBugColdDefer002_AckAlarmReturnsNil(t *testing.T) {
	st, err := store.NewJSONStore(t.TempDir())
	if err != nil {
		t.Fatalf("create store: %v", err)
	}

	alarm := &model.Alarm{
		ID:        store.NewID("alarm"),
		OrderID:   "order_001",
		Type:      model.AlarmTypeHighTemp,
		Severity:  model.AlarmSeverityCritical,
		Status:    model.AlarmStatusOpen,
		CreatedAt: time.Now(),
	}
	if err := st.CreateAlarm(alarm); err != nil {
		t.Fatalf("create alarm: %v", err)
	}

	svc := NewAlarmService(st)
	got, err := svc.AcknowledgeAlarm(context.Background(), alarm.ID, "tester")
	if err != nil {
		fmt.Printf("RED（红灯，缺陷未修复）: AcknowledgeAlarm 确认告警返回错误: %v\n", err)
		t.FailNow()
	}
	if got == nil {
		fmt.Printf("RED（红灯，缺陷未修复）: AcknowledgeAlarm 成功确认告警后却返回 nil\n")
		t.FailNow()
	}
	if got.Status != model.AlarmStatusAcknowledged {
		fmt.Printf("RED（红灯，缺陷未修复）: 确认后状态应为 %s，实际为 %q\n", model.AlarmStatusAcknowledged, got.Status)
		t.FailNow()
	}

	fmt.Printf("GREEN（绿灯，缺陷已修复）: AcknowledgeAlarm 返回告警 id=%s status=%s\n", got.ID, got.Status)
}
