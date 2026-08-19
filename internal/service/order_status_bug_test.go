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

// TestBugOther001_IllegalStateTransition 验证运输单状态机流转校验。
// 期望：pending -> arrived 是非法流转，必须返回 model.ErrInvalidStateTransition。
// 缺陷未修复时该流转会被错误接受（RED）；修复后正确拒绝（GREEN）。
func TestBugOther001_IllegalStateTransition(t *testing.T) {
	st, err := store.NewJSONStore(t.TempDir())
	if err != nil {
		t.Fatalf("create store failed: %v", err)
	}

	now := time.Now()
	order := &model.TransportOrder{
		ID:               "ord_test_001",
		OrderNo:          "ORD-TEST-001",
		RouteID:          "rt_0001",
		VehicleID:        "vh_0001",
		SensorID:         "sen_0001",
		Status:           model.OrderStatusPending,
		MinTemp:          2,
		MaxTemp:          8,
		PlannedDeparture: now,
		PlannedArrival:   now.Add(2 * time.Hour),
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	if err := st.CreateOrder(order); err != nil {
		t.Fatalf("seed order failed: %v", err)
	}

	svc := NewOrderService(st)

	// 非法流转一：pending 直接跳到 arrived，跳过了 in_transit。
	_, err = svc.UpdateOrderStatus(context.Background(), order.ID, model.OrderStatusArrived)

	if errors.Is(err, model.ErrInvalidStateTransition) {
		fmt.Println("GREEN（绿灯，缺陷已修复）：pending -> arrived 被正确拒绝")
	} else {
		fmt.Println("RED（红灯，缺陷未修复）：pending -> arrived 未返回 ErrInvalidStateTransition，非法流转被错误接受")
		t.Fatalf("expected ErrInvalidStateTransition for pending -> arrived, got err=%v", err)
	}
}
