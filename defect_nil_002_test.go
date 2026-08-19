package coldchain

import (
	"context"
	"fmt"
	"testing"

	"coldchain/internal/model"
	"coldchain/internal/service"
	"coldchain/internal/store"
)

// TestBugColdNil002_UnshippedOrderTimelineNoPanic 验证查询未发运运输单时间线时
// 不会因实际发运/到达时间为 nil 而触发 nil 指针解引用 panic，并直接输出绿灯/红灯判定。
//
// 缺陷 cold-nil-002：未发运运输单的 ActualDeparture / ActualArrival 为 nil，
// report_service.go.OrderTimeline 与 analysis_service.go.AnalyzeTemperature 均
// 直接解引用这两个指针，导致查询时间线时 panic。
func TestBugColdNil002_UnshippedOrderTimelineNoPanic(t *testing.T) {
	st, err := store.NewJSONStore(t.TempDir())
	if err != nil {
		t.Fatalf("create store: %v", err)
	}

	// 直接写入一张未发运运输单：ActualDeparture / ActualArrival 保持 nil。
	order := &model.TransportOrder{
		ID:        "ord_unshipped",
		OrderNo:   "ORD-UNSHIPPED-001",
		RouteID:   "rt_0001",
		VehicleID: "vh_0001",
		SensorID:  "sen_0001",
		Status:    model.OrderStatusPending,
		MinTemp:   2,
		MaxTemp:   8,
	}
	if err := st.CreateOrder(order); err != nil {
		t.Fatalf("create order: %v", err)
	}

	svc := service.NewReportService(st)

	// 捕获查询时间线过程中的 panic，据此判定缺陷是否已修复。
	var (
		panicked interface{}
		tlErr    error
	)
	func() {
		defer func() {
			panicked = recover()
		}()
		_, tlErr = svc.OrderTimeline(context.Background(), order.ID)
	}()

	if panicked != nil || tlErr != nil {
		fmt.Println("RED（红灯）：缺陷仍存在，未发运运输单时间线触发异常")
		t.Fatalf("缺陷 cold-nil-002 未修复: panic=%v err=%v", panicked, tlErr)
	}

	fmt.Println("GREEN（绿灯）：缺陷已修复，未发运运输单时间线正常返回")
}
