package handler

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"coldchain/internal/config"
	"coldchain/internal/service"
	"coldchain/internal/store"
)

// TestBugColdError001_OrderNotFound 验证缺陷 cold-error-001：
// 上报温度时运输单不存在，应返回 404（NotFound）；缺陷存在时返回 400（BadRequest）。
//
// 判定规则（单次运行）：
//   - 缺陷未修复：返回 400 -> go test 失败 -> 打印 RED（红灯，缺陷未修复）
//   - 缺陷已修复：返回 404 -> go test 通过 -> 打印 GREEN（绿灯，缺陷已修复）
func TestBugColdError001_OrderNotFound(t *testing.T) {
	st, err := store.NewJSONStore(t.TempDir())
	if err != nil {
		t.Fatalf("create store: %v", err)
	}
	svcs := service.NewServices(st, config.AlertConfig{})
	router := NewRouter(svcs, st)

	body := []byte(`{"order_id":"ord_nonexistent","sensor_id":"sen_0001","temperature":20.5,"humidity":60,"recorded_at":"2026-08-18T10:00:00+08:00"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/temperature-records", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	got := rec.Code
	if got == http.StatusNotFound {
		t.Logf("GREEN（绿灯，缺陷已修复）: 不存在运输单上报温度返回 404")
		return
	}
	t.Errorf("RED（红灯，缺陷未修复）: 不存在运输单上报温度，期望 404，实际返回 %d", got)
}
