package service

import (
	"context"
	"fmt"
	"testing"

	"coldchain/internal/model"
	"coldchain/internal/store"
)

// TestBugSlice004_EmptyStationListIndexOutOfRange 验证缺陷 cold-slice-004：
// 关联“站点列表为空”的线路创建运输单时，应当返回业务错误，而不是触发
// index out of range panic。
//
// 判定规则：
//   - 触发 panic                -> RED（红灯，缺陷未修复）
//   - 未 panic 但成功创建运输单 -> RED（红灯，缺陷未修复）
//   - 未 panic 且返回业务错误   -> GREEN（绿灯，缺陷已修复）
func TestBugSlice004_EmptyStationListIndexOutOfRange(t *testing.T) {
	st, err := store.NewJSONStore(t.TempDir())
	if err != nil {
		t.Fatalf("初始化存储失败: %v", err)
	}

	// 直接通过存储层写入一条“启用但站点列表为空”的线路，
	// 绕过 RouteService.CreateRoute 的校验，模拟持久化数据中存在的非法线路。
	emptyRoute := &model.Route{
		ID:         "rt_empty_001",
		Code:       "EMPTY-ROUTE",
		Name:       "空站点线路",
		StationIDs: []string{},
		DistanceKM: 100,
		EstHours:   2,
		Status:     model.RouteStatusActive,
	}
	if err := st.CreateRoute(emptyRoute); err != nil {
		t.Fatalf("写入空站点线路失败: %v", err)
	}

	if err := st.CreateVehicle(&model.Vehicle{
		ID:          "vh_001",
		PlateNumber: "沪A00001",
		Type:        model.VehicleTypeRefrigerated,
		MaxCapacity: 10,
		Status:      model.VehicleStatusIdle,
	}); err != nil {
		t.Fatalf("写入车辆失败: %v", err)
	}

	if err := st.CreateSensor(&model.Sensor{
		ID:       "sen_001",
		DeviceID: "SENSOR-EMPTY-001",
		Model:    "TC-100",
		Status:   model.SensorStatusOffline,
	}); err != nil {
		t.Fatalf("写入传感器失败: %v", err)
	}

	svc := NewOrderService(st)

	minTemp, maxTemp := 2.0, 8.0
	input := CreateOrderInput{
		OrderNo:   "ORD-EMPTY-001",
		RouteID:   emptyRoute.ID,
		VehicleID: "vh_001",
		SensorID:  "sen_001",
		GoodsName: "测试货物",
		GoodsType: model.GoodsTypeVaccine,
		MinTemp:   &minTemp,
		MaxTemp:   &maxTemp,
	}

	var (
		order   *model.TransportOrder
		callErr error
		panicd  interface{}
	)

	// 使用匿名函数 + recover 捕获可能的 panic，避免测试进程直接崩溃。
	func() {
		defer func() {
			panicd = recover()
		}()
		order, callErr = svc.CreateOrder(context.Background(), input)
	}()

	if panicd != nil {
		fmt.Println("RED（红灯，缺陷未修复）：关联空站点线路创建运输单触发 panic：", panicd)
		t.Fatalf("缺陷触发：CreateOrder 对空站点线路发生 index out of range panic: %v", panicd)
	}

	if callErr == nil {
		fmt.Println("RED（红灯，缺陷未修复）：空站点线路竟然成功创建了运输单，OriginStationID/DestStationID 为空")
		t.Fatalf("期望返回业务错误，实际成功创建运输单: %+v", order)
	}

	fmt.Println("GREEN（绿灯，缺陷已修复）：空站点线路返回业务错误而非 panic，err =", callErr)
}
