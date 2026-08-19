package service

import (
	"context"
	"fmt"
	"math"
	"testing"
	"time"

	"coldchain/internal/model"
	"coldchain/internal/store"
)

// TestBugColdSlice001_TemperatureStats 验证温度统计接口是否触发
// “append 后共享底层数组导致记录互相覆盖”的跨文件缺陷。
//
// 缺陷存在时统计结果被覆盖/错乱（RED）；缺陷修复后统计结果正确（GREEN）。
func TestBugColdSlice001_TemperatureStats(t *testing.T) {
	st, err := store.NewJSONStore(t.TempDir())
	if err != nil {
		t.Fatalf("create store: %v", err)
	}

	order := &model.TransportOrder{
		ID:        "order-1",
		OrderNo:   "ORD-1001",
		RouteID:   "route-1",
		VehicleID: "vehicle-1",
		SensorID:  "sensor-1",
		Status:    model.OrderStatusInTransit,
		MinTemp:   2,
		MaxTemp:   8,
	}
	if err := st.CreateOrder(order); err != nil {
		t.Fatalf("create order: %v", err)
	}

	base := time.Now()
	records := []*model.TemperatureRecord{
		{ID: "tmp-1", OrderID: "order-1", SensorID: "sensor-1", Temperature: 5, Humidity: 50, RecordedAt: base.Add(-1 * time.Hour)},
		{ID: "tmp-2", OrderID: "order-1", SensorID: "sensor-1", Temperature: 30, Humidity: 50, RecordedAt: base.Add(-2 * time.Hour)},
		{ID: "tmp-3", OrderID: "order-1", SensorID: "sensor-1", Temperature: 6, Humidity: 50, RecordedAt: base.Add(-3 * time.Hour)},
	}
	for _, r := range records {
		if err := st.CreateTemperatureRecord(r); err != nil {
			t.Fatalf("create temperature record: %v", err)
		}
	}

	svc := NewStatsService(st)
	stats, err := svc.TemperatureStats(context.Background(), "order-1")
	if err != nil {
		t.Fatalf("temperature stats: %v", err)
	}

	// 期望值：min=5、max=30、avg=(5+30+6)/3、count=3、越界数=1。
	expectMin := 5.0
	expectAvg := (5.0 + 30.0 + 6.0) / 3.0
	expectOutOfRange := int64(1)

	ok := stats != nil
	if stats != nil {
		if math.Abs(stats.Min-expectMin) > 1e-9 {
			t.Logf("Min 不匹配: got %v, want %v", stats.Min, expectMin)
			ok = false
		}
		if math.Abs(stats.Avg-expectAvg) > 1e-9 {
			t.Logf("Avg 不匹配: got %v, want %v", stats.Avg, expectAvg)
			ok = false
		}
		if stats.OutOfRangeCount != expectOutOfRange {
			t.Logf("OutOfRangeCount 不匹配: got %d, want %d", stats.OutOfRangeCount, expectOutOfRange)
			ok = false
		}
	}

	if ok {
		fmt.Println("GREEN（绿灯，缺陷已修复）")
		return
	}

	fmt.Println("RED（红灯，缺陷未修复）")
	if stats == nil {
		t.Fatalf("TemperatureStats 返回空结果")
	}
	t.Fatalf("温度统计结果被覆盖/错乱: min=%v avg=%v out_of_range=%d", stats.Min, stats.Avg, stats.OutOfRangeCount)
}
