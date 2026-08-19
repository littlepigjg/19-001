package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"coldchain/internal/model"
	"coldchain/internal/store"
)

// TestBugConcur007_UpdateOrderValidationCorruption 验证缺陷 cold-concur-007：
// 运输单查询返回内部共享指针，且更新时温度区间校验被移到落盘之后，
// 导致非法更新（min_temp > max_temp）返回错误后，运输单内存/磁盘数据仍被污染。
//
// 缺陷未修复时：go test 失败，输出 RED（红灯，缺陷未修复）。
// 缺陷已修复时：go test 通过，输出 GREEN（绿灯，缺陷已修复）。
func TestBugConcur007_UpdateOrderValidationCorruption(t *testing.T) {
	st, err := store.NewJSONStore(t.TempDir())
	if err != nil {
		t.Fatalf("create store: %v", err)
	}
	svc := NewOrderService(st)

	now := time.Now()
	original := &model.TransportOrder{
		ID:         "ord_bug_1",
		OrderNo:    "ORD-BUG-1",
		DriverName: "张三",
		MinTemp:    2.0,
		MaxTemp:    8.0,
		Status:     model.OrderStatusPending,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := st.CreateOrder(original); err != nil {
		t.Fatalf("create order: %v", err)
	}

	// 非法更新：min_temp(30) > max_temp(10)，并同时尝试修改司机姓名。
	minT, maxT := 30.0, 10.0
	_, updateErr := svc.UpdateOrder(context.Background(), "ord_bug_1", UpdateOrderInput{
		DriverName: "Hacker",
		MinTemp:    &minT,
		MaxTemp:    &maxT,
	})

	got, err := st.GetOrder("ord_bug_1")
	if err != nil {
		t.Fatalf("get order: %v", err)
	}

	if updateErr == nil {
		fmt.Println("RED（红灯，缺陷未修复）：非法更新（min_temp > max_temp）未返回错误")
		t.Fatalf("expected error for min_temp > max_temp, got nil")
	}

	if got.DriverName == "Hacker" || got.MinTemp != 2.0 || got.MaxTemp != 8.0 {
		fmt.Println("RED（红灯，缺陷未修复）：非法更新返回错误后运输单数据仍被污染")
		t.Fatalf("data corrupted after rejected update: driver=%q min=%v max=%v",
			got.DriverName, got.MinTemp, got.MaxTemp)
	}

	fmt.Println("GREEN（绿灯，缺陷已修复）：非法更新返回错误且运输单数据保持一致")
}
