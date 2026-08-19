package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"coldchain/internal/config"
	"coldchain/internal/model"
	"coldchain/internal/service"
	"coldchain/internal/store"
)

// TestBugCtx001_CancelPropagation 验证客户端取消请求后，取消信号是否向下游传播。
//
// 缺陷未修复时（RED）：取消信号未向下游传播，客户端断开后服务端仍写入温度记录。
// 缺陷已修复时（GREEN）：取消信号正确传播，客户端断开后不再写入任何温度记录。
func TestBugCtx001_CancelPropagation(t *testing.T) {
	dir := t.TempDir()
	st, err := store.NewJSONStore(dir)
	if err != nil {
		t.Fatalf("create store: %v", err)
	}

	// 预置一张运输中的订单，使 RecordTemperature 的业务校验能够通过。
	order := &model.TransportOrder{
		ID:        "ord_test",
		OrderNo:   "ORD-CANCEL-001",
		SensorID:  "sensor_test",
		Status:    model.OrderStatusInTransit,
		MinTemp:   2,
		MaxTemp:   8,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := st.CreateOrder(order); err != nil {
		t.Fatalf("seed order: %v", err)
	}

	svcs := service.NewServices(st, config.AlertConfig{})
	router := NewRouter(svcs, st)

	body := `{"order_id":"ord_test","sensor_id":"sensor_test","temperature":5,"humidity":50,"recorded_at":"2026-08-19T10:00:00Z"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/temperature-records", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	// 模拟客户端请求中途断开连接：取消请求上下文。
	ctx, cancel := context.WithCancel(req.Context())
	cancel()
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	records, err := st.ListTemperatureRecords()
	if err != nil {
		t.Fatalf("list records: %v", err)
	}

	if len(records) > 0 {
		t.Errorf("RED（红灯，缺陷未修复）: 客户端取消请求后，服务端仍写入了 %d 条温度记录，取消信号未向下游传播", len(records))
		return
	}
	t.Logf("GREEN（绿灯，缺陷已修复）: 客户端取消请求后未写入任何温度记录，取消信号已正确向下游传播")
}
