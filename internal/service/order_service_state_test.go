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

// TestBugColdOther005_OrderStateTransition 验证订单状态流转缺陷。
// 缺陷存在时：pending 可直接流转为 arrived，且 in_transit 未设置 ActualDeparture。
// 缺陷修复后：非法流转被拒绝，合法流转正确记录实际发运时间。
func TestBugColdOther005_OrderStateTransition(t *testing.T) {
	st, err := store.NewJSONStore(t.TempDir())
	if err != nil {
		t.Fatalf("初始化存储失败: %v", err)
	}
	svc := NewOrderService(st)

	newPendingOrder := func(id, orderNo string) *model.TransportOrder {
		return &model.TransportOrder{
			ID:        id,
			OrderNo:   orderNo,
			RouteID:   "rt_test",
			VehicleID: "veh_test",
			SensorID:  "sen_test",
			Status:    model.OrderStatusPending,
			MinTemp:   2,
			MaxTemp:   8,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
	}

	orderA := newPendingOrder("ord_a", "NO-A")
	orderB := newPendingOrder("ord_b", "NO-B")
	if err := st.CreateOrder(orderA); err != nil {
		t.Fatalf("创建测试订单 A 失败: %v", err)
	}
	if err := st.CreateOrder(orderB); err != nil {
		t.Fatalf("创建测试订单 B 失败: %v", err)
	}

	ctx := context.Background()
	failed := false

	// 1) pending 直接流转为 arrived 应被拒绝。
	gotA, err := svc.UpdateOrderStatus(ctx, orderA.ID, model.OrderStatusArrived)
	if err == nil {
		fmt.Printf("缺陷触发：pending 直接流转为 arrived 被接受，实际状态=%q\n", gotA.Status)
		failed = true
	} else if !errors.Is(err, model.ErrInvalidStateTransition) {
		fmt.Printf("非法流转返回了非预期错误: %v\n", err)
		failed = true
	}

	// 2) pending 流转为 in_transit 应记录实际发运时间。
	gotB, err := svc.UpdateOrderStatus(ctx, orderB.ID, model.OrderStatusInTransit)
	if err != nil {
		fmt.Printf("pending 流转为 in_transit 失败: %v\n", err)
		failed = true
	} else if gotB.ActualDeparture == nil {
		fmt.Println("缺陷触发：in_transit 流转后 ActualDeparture 仍为 nil")
		failed = true
	}

	if failed {
		fmt.Println("RED（红灯，缺陷未修复）：订单状态流转校验不完整")
		t.FailNow()
	}
	fmt.Println("GREEN（绿灯，缺陷已修复）：订单状态流转校验与字段更新正确")
}
