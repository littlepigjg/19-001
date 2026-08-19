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

// TestBugError004_SensorLastSeenRefresh 验证 cold-error-004：
// 上报温度时若关联传感器不存在，系统应返回错误且不产生孤儿温度记录，
// 从而避免出现“温度已入库但传感器 LastSeen 未刷新”的状态不一致。
//
// 缺陷存在时：RecordTemperature 静默成功（返回 nil 错误）且温度记录被写入，
// 测试失败并打印 RED；缺陷修复后：返回 ErrSensorNotFound 且无孤儿记录，
// 测试通过并打印 GREEN。
func TestBugError004_SensorLastSeenRefresh(t *testing.T) {
	st, err := store.NewJSONStore(t.TempDir())
	if err != nil {
		t.Fatalf("init store: %v", err)
	}

	// 运输中的运输单，关联一个“已不存在”的传感器。
	order := &model.TransportOrder{
		ID:       "ord-1",
		OrderNo:  "NO-ERROR-004",
		SensorID: "sen-missing",
		Status:   model.OrderStatusInTransit,
		MinTemp:  2,
		MaxTemp:  8,
	}
	if err := st.CreateOrder(order); err != nil {
		t.Fatalf("create order: %v", err)
	}

	svc := NewTemperatureService(st, NewAlarmEvaluator())
	in := RecordTemperatureInput{
		OrderID:     "ord-1",
		SensorID:    "sen-missing",
		Temperature: 5,
		Humidity:    60,
		RecordedAt:  time.Now(),
	}

	_, _, recErr := svc.RecordTemperature(context.Background(), in)
	records, _ := st.ListTemperatureRecords()

	// 正确行为：传感器不存在时应报错，且不得产生孤儿温度记录。
	correctErr := errors.Is(recErr, model.ErrSensorNotFound)
	noOrphan := len(records) == 0

	if correctErr && noOrphan {
		fmt.Println("GREEN（绿灯，缺陷已修复）")
		return
	}

	fmt.Printf("RED（红灯，缺陷未修复）: err=%v (want ErrSensorNotFound), orphan_records=%d (want 0)\n",
		recErr, len(records))
	t.Fatalf("缺陷 cold-error-004 仍存在：err=%v (want ErrSensorNotFound), orphan_records=%d (want 0)",
		recErr, len(records))
}
