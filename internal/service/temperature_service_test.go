package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"coldchain/internal/model"
	"coldchain/internal/store"
)

// TestBugContext003_BatchCancel 验证批量上报在请求取消后是否停止处理。
// 缺陷存在时：批量上报忽略 ctx 取消信号，继续处理全部记录 -> RED（红灯，缺陷未修复）。
// 缺陷修复后：批量上报在请求取消后停止处理 -> GREEN（绿灯，缺陷已修复）。
func TestBugContext003_BatchCancel(t *testing.T) {
	st, err := store.NewJSONStore(t.TempDir())
	if err != nil {
		t.Fatalf("创建存储失败: %v", err)
	}

	const (
		orderID  = "order-test-1"
		sensorID = "sen_0001"
	)

	if err := st.CreateOrder(&model.TransportOrder{
		ID:        orderID,
		OrderNo:   "NO-CONTEXT-003",
		SensorID:  sensorID,
		Status:    model.OrderStatusInTransit,
		MinTemp:   0,
		MaxTemp:   10,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}); err != nil {
		t.Fatalf("创建运输单失败: %v", err)
	}

	svc := NewTemperatureService(st, NewAlarmEvaluator())

	const n = 100
	records := make([]RecordTemperatureInput, 0, n)
	now := time.Now()
	for i := 0; i < n; i++ {
		records = append(records, RecordTemperatureInput{
			OrderID:     orderID,
			SensorID:    sensorID,
			Temperature: 5.0,
			Humidity:    50,
			RecordedAt:  now,
		})
	}

	// 模拟“大批量上报后立即取消请求”。
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	result, err := svc.BulkRecordTemperatures(ctx, records)

	// 缺陷判定：请求已取消，批量上报不应继续处理全部记录。
	if err == nil && result.Succeeded == len(records) {
		fmt.Println("RED（红灯，缺陷未修复）：请求取消后批量上报仍处理了全部记录")
		t.Fatalf("期望取消后停止处理，实际处理了 %d/%d 条记录且未返回取消错误", result.Succeeded, len(records))
	}

	fmt.Printf("GREEN（绿灯，缺陷已修复）：请求取消后批量上报已停止，处理 %d/%d 条，错误=%v\n",
		result.Succeeded, len(records), err)
}
