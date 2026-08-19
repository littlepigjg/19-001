package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"coldchain/internal/model"
	"coldchain/internal/seed"
	"coldchain/internal/store"
)

// TestBugColdDefer003_VehicleNotRolledBack 验证：创建运输单失败后，被预占的车辆是否回滚为空闲。
// 缺陷存在时应判定为 RED（红灯，缺陷未修复）；缺陷修复后应判定为 GREEN（绿灯，缺陷已修复）。
func TestBugColdDefer003_VehicleNotRolledBack(t *testing.T) {
	st, err := store.NewJSONStore(t.TempDir())
	if err != nil {
		t.Fatalf("创建存储失败: %v", err)
	}
	if _, err := seed.Apply(st); err != nil {
		t.Fatalf("注入种子数据失败: %v", err)
	}

	svc := NewOrderService(st)
	ctx := context.Background()

	now := time.Now()
	// 第一次创建成功，占用 vh_0001。
	if _, err := svc.CreateOrder(ctx, CreateOrderInput{
		OrderNo:          "SO-COLD-DEFER-001",
		RouteID:          "rt_0001",
		VehicleID:        "vh_0001",
		SensorID:         "sen_0001",
		GoodsType:        model.GoodsTypeVaccine,
		PlannedDeparture: now,
		PlannedArrival:   now.Add(5 * time.Hour),
	}); err != nil {
		t.Fatalf("第一次创建运输单失败: %v", err)
	}

	// 第二次使用相同单号但不同车辆 vh_0002，触发“重复单号”错误。
	// 此时 vh_0002 已被预占为 in_transit，创建失败后应回滚为 idle。
	_, err = svc.CreateOrder(ctx, CreateOrderInput{
		OrderNo:          "SO-COLD-DEFER-001",
		RouteID:          "rt_0001",
		VehicleID:        "vh_0002",
		SensorID:         "sen_0002",
		GoodsType:        model.GoodsTypeVaccine,
		PlannedDeparture: now,
		PlannedArrival:   now.Add(5 * time.Hour),
	})
	if err == nil {
		t.Fatalf("第二次创建运输单应因重复单号失败")
	}

	v, err := st.GetVehicle("vh_0002")
	if err != nil {
		t.Fatalf("查询车辆 vh_0002 失败: %v", err)
	}

	if v.Status == model.VehicleStatusIdle {
		fmt.Println("GREEN（绿灯，缺陷已修复）：创建失败后车辆 vh_0002 状态已正确回滚为 idle")
		return
	}

	fmt.Printf("RED（红灯，缺陷未修复）：创建失败后车辆 vh_0002 状态为 %q，期望 %q\n", v.Status, model.VehicleStatusIdle)
	t.Fatalf("RED（红灯，缺陷未修复）：车辆 vh_0002 未回滚，实际=%q，期望=%q", v.Status, model.VehicleStatusIdle)
}
