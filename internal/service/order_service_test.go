package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"coldchain/internal/model"
	"coldchain/internal/store"
)

// TestUpdateOrderStatusConcurrencyDefect 复现并验证 cold-concur-005 跨文件缺陷：
// 1) store.GetOrder 返回内部 map 元素共享指针；
// 2) service.UpdateOrderStatus 仅写状态、未完整持久化时间戳字段。
func TestUpdateOrderStatusConcurrencyDefect(t *testing.T) {
	st, err := store.NewJSONStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	order := &model.TransportOrder{
		ID:        "ord_race",
		OrderNo:   "RACE-0001",
		Status:    model.OrderStatusPending,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := st.CreateOrder(order); err != nil {
		t.Fatal(err)
	}

	// 检查根因 1：GetOrder 是否返回内部 map 元素的共享指针。
	a, err := st.GetOrder("ord_race")
	if err != nil {
		t.Fatal(err)
	}
	b, err := st.GetOrder("ord_race")
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		fmt.Println("RED 红灯：GetOrder 返回内部 map 元素共享指针，缺陷存在")
		t.Fail()
		return
	}

	// 检查根因 2：状态流转后，状态与时间戳是否都被正确持久化。
	svc := NewOrderService(st)
	if _, err := svc.UpdateOrderStatus(context.Background(), "ord_race", model.OrderStatusInTransit); err != nil {
		t.Fatal(err)
	}
	got, err := st.GetOrder("ord_race")
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != model.OrderStatusInTransit {
		fmt.Println("RED 红灯：状态未正确更新，缺陷存在")
		t.Fail()
		return
	}
	if got.ActualDeparture == nil {
		fmt.Println("RED 红灯：发运时间未持久化，缺陷存在")
		t.Fail()
		return
	}

	fmt.Println("GREEN 绿灯：GetOrder 返回独立副本，状态与时间戳正确持久化，缺陷不存在")
}
