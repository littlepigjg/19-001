package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"coldchain/internal/model"
	"coldchain/internal/store"
)

// TestColdSlice002_PaginatePollutesStore 验证缺陷 cold-slice-002：
// 分页查询告警后，对返回元素做展示层脱敏不应污染存储中的底层告警数据。
func TestColdSlice002_PaginatePollutesStore(t *testing.T) {
	dir := t.TempDir()
	st, err := store.NewJSONStore(dir)
	if err != nil {
		t.Fatalf("初始化存储失败: %v", err)
	}
	svc := NewAlarmService(st)

	now := time.Now()
	seeds := []*model.Alarm{
		{
			ID:        "alm_001",
			OrderID:   "ord_abcdef1234",
			Type:      model.AlarmTypeHighTemp,
			Severity:  model.AlarmSeverityCritical,
			Status:    model.AlarmStatusOpen,
			Message:   "temperature 20.50°C out of range",
			CreatedAt: now.Add(-3 * time.Minute),
		},
		{
			ID:        "alm_002",
			OrderID:   "ord_ghijkl5678",
			Type:      model.AlarmTypeLowTemp,
			Severity:  model.AlarmSeverityWarning,
			Status:    model.AlarmStatusOpen,
			Message:   "temperature -2.00°C out of range",
			CreatedAt: now.Add(-2 * time.Minute),
		},
		{
			ID:        "alm_003",
			OrderID:   "ord_mnopqr9012",
			Type:      model.AlarmTypeOffline,
			Severity:  model.AlarmSeverityWarning,
			Status:    model.AlarmStatusOpen,
			Message:   "sensor offline",
			CreatedAt: now.Add(-1 * time.Minute),
		},
	}
	for _, a := range seeds {
		if err := st.CreateAlarm(a); err != nil {
			t.Fatalf("写入种子告警失败: %v", err)
		}
	}

	const newestID = "alm_003"
	const newestOrderID = "ord_mnopqr9012"

	items, total, err := svc.ListAlarms(context.Background(), "", "", "", 1, 2)
	if err != nil {
		t.Fatalf("ListAlarms 失败: %v", err)
	}
	if total != 3 {
		t.Fatalf("total = %d, 期望 3", total)
	}
	if len(items) != 2 {
		t.Fatalf("第一页长度 = %d, 期望 2", len(items))
	}

	// 回归检查：分页返回元素确实完成了展示层脱敏。
	if items[0].ID != newestID {
		t.Fatalf("第一页首条 ID = %q, 期望 %q", items[0].ID, newestID)
	}
	if items[0].OrderID != maskOrderID(newestOrderID) {
		t.Fatalf("返回元素 OrderID = %q, 期望脱敏为 %q", items[0].OrderID, maskOrderID(newestOrderID))
	}

	got, err := st.GetAlarm(newestID)
	if err != nil {
		t.Fatalf("读取底层告警失败: %v", err)
	}

	if got.OrderID != newestOrderID {
		fmt.Println("RED（红灯，缺陷未修复）：ListAlarms 原地脱敏污染了存储中的底层告警数据")
		t.Fatalf("底层告警 OrderID = %q, 期望 %q（分页脱敏污染了底层数据）", got.OrderID, newestOrderID)
	}
	fmt.Println("GREEN（绿灯，缺陷已修复）：分页返回结果未污染底层告警数据")
}
