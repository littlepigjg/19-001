package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"coldchain/internal/model"
	"coldchain/internal/store"
)

// callAnalyze 安全调用 AnalyzeTemperature，将 panic 转换为 error 返回，
// 便于测试中判定缺陷是否触发。
func callAnalyze(svc *AnalysisService, orderID string) (analysis *TemperatureAnalysis, err error) {
	defer func() {
		if r := recover(); r != nil {
			analysis = nil
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return svc.AnalyzeTemperature(context.Background(), orderID)
}

// TestBugSlice003_AnalyzeTemperatureOutOfBounds 验证 cold-slice-003：
// Reverse 的容量估算错误导致 AnalyzeTemperature 分析温度时写入越界 panic。
func TestBugSlice003_AnalyzeTemperatureOutOfBounds(t *testing.T) {
	st, err := store.NewJSONStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewJSONStore: %v", err)
	}

	now := time.Now()
	order := &model.TransportOrder{
		ID:        "ord_slice_003",
		OrderNo:   "ORD-SLICE-003",
		MinTemp:   2.0,
		MaxTemp:   8.0,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := st.CreateOrder(order); err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}

	// 5 条温度记录，其中两条越界，形成 2 个越界事件。
	records := []*model.TemperatureRecord{
		{ID: "rec_s003_1", OrderID: order.ID, SensorID: "sen_s003", Temperature: 4.0, RecordedAt: now.Add(1 * time.Minute)},
		{ID: "rec_s003_2", OrderID: order.ID, SensorID: "sen_s003", Temperature: 12.0, RecordedAt: now.Add(2 * time.Minute)},
		{ID: "rec_s003_3", OrderID: order.ID, SensorID: "sen_s003", Temperature: 5.0, RecordedAt: now.Add(3 * time.Minute)},
		{ID: "rec_s003_4", OrderID: order.ID, SensorID: "sen_s003", Temperature: 13.0, RecordedAt: now.Add(4 * time.Minute)},
		{ID: "rec_s003_5", OrderID: order.ID, SensorID: "sen_s003", Temperature: 6.0, RecordedAt: now.Add(5 * time.Minute)},
	}
	for _, r := range records {
		if err := st.CreateTemperatureRecord(r); err != nil {
			t.Fatalf("CreateTemperatureRecord: %v", err)
		}
	}

	svc := NewAnalysisService(st)
	analysis, err := callAnalyze(svc, order.ID)
	if err != nil {
		fmt.Println("RED（红灯，缺陷未修复）: AnalyzeTemperature 触发异常:", err)
		t.Fatalf("RED（红灯，缺陷未修复）: AnalyzeTemperature 触发异常: %v", err)
	}

	// 校验分析结果内容（与事件顺序无关）。
	if analysis.RecordCount != int64(len(records)) {
		fmt.Printf("RED（红灯，缺陷未修复）: RecordCount = %d, want %d\n", analysis.RecordCount, len(records))
		t.Fatalf("RED（红灯，缺陷未修复）: RecordCount = %d, want %d", analysis.RecordCount, len(records))
	}
	if analysis.ExcursionCount != 2 || len(analysis.Events) != 2 {
		fmt.Printf("RED（红灯，缺陷未修复）: ExcursionCount = %d, Events = %d, want 2/2\n", analysis.ExcursionCount, len(analysis.Events))
		t.Fatalf("RED（红灯，缺陷未修复）: ExcursionCount = %d, Events = %d, want 2/2", analysis.ExcursionCount, len(analysis.Events))
	}

	peaks := map[float64]bool{}
	for _, e := range analysis.Events {
		peaks[e.PeakTemperature] = true
	}
	if !peaks[12.0] || !peaks[13.0] {
		fmt.Printf("RED（红灯，缺陷未修复）: 越界事件峰值温度不正确: %+v\n", analysis.Events)
		t.Fatalf("RED（红灯，缺陷未修复）: 越界事件峰值温度不正确: %+v", analysis.Events)
	}

	fmt.Printf("GREEN（绿灯，缺陷已修复）: AnalyzeTemperature 正常返回，%d 条记录、%d 个越界事件\n", analysis.RecordCount, analysis.ExcursionCount)
}
