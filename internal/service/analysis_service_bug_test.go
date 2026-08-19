package service

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"coldchain/internal/model"
	"coldchain/internal/store"
)

// TestBugContext004_AnalysisIgnoresCancellation 验证温度分析接口是否在请求取消后仍执行完整分析。
//
// 缺陷存在时：请求已取消，但 AnalyzeTemperature 仍返回完整分析结果（err == nil 且 RecordCount > 0），
// 测试判定为 RED（红灯，缺陷未修复）并失败。
// 缺陷修复后：AnalyzeTemperature 应返回 context.Canceled，测试判定为 GREEN（绿灯，缺陷已修复）。
func TestBugContext004_AnalysisIgnoresCancellation(t *testing.T) {
	st, err := store.NewJSONStore(t.TempDir())
	if err != nil {
		t.Fatalf("初始化存储失败: %v", err)
	}

	order := &model.TransportOrder{
		ID:        "ord-context-004",
		OrderNo:   "NO-CONTEXT-004",
		RouteID:   "route-1",
		VehicleID: "vehicle-1",
		SensorID:  "sensor-1",
		MinTemp:   2,
		MaxTemp:   8,
		Status:    model.OrderStatusInTransit,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := st.CreateOrder(order); err != nil {
		t.Fatalf("创建运输单失败: %v", err)
	}

	base := time.Now()
	for i := 0; i < 200; i++ {
		rec := &model.TemperatureRecord{
			ID:          fmt.Sprintf("tmp-context-004-%03d", i),
			OrderID:     order.ID,
			SensorID:    order.SensorID,
			Temperature: 9.0, // 越界温度，用于触发完整分析
			Humidity:    50,
			RecordedAt:  base.Add(time.Duration(i) * time.Minute),
			CreatedAt:   base,
		}
		if err := st.CreateTemperatureRecord(rec); err != nil {
			t.Fatalf("创建温度记录失败: %v", err)
		}
	}

	svc := NewAnalysisService(st)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // 模拟客户端取消 GET /api/v1/analysis/temperature

	analysis, err := svc.AnalyzeTemperature(ctx, order.ID)

	// 缺陷存在：取消后仍返回完整分析结果（err == nil 且 RecordCount > 0）。
	if err == nil && analysis != nil && analysis.RecordCount > 0 {
		fmt.Println("RED（红灯，缺陷未修复）：请求已取消，但 AnalyzeTemperature 仍执行了完整分析，RecordCount =", analysis.RecordCount)
		t.Fatalf("缺陷存在：请求已取消仍返回完整分析结果（应返回 context.Canceled）")
	}

	// 修复后：应返回 context.Canceled（或其它取消相关错误）。
	if errors.Is(err, context.Canceled) {
		fmt.Println("GREEN（绿灯，缺陷已修复）：请求取消后 AnalyzeTemperature 正确返回 context.Canceled")
		return
	}

	if err != nil {
		fmt.Println("GREEN（绿灯，缺陷已修复）：请求取消后返回错误", err)
		return
	}

	fmt.Println("RED（红灯，缺陷未修复）：未返回错误且分析结果为空，判定为异常")
	t.Fatalf("未预期的结果: analysis=%+v err=%v", analysis, err)
}
