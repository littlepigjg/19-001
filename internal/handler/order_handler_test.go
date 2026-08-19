package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"coldchain/internal/config"
	"coldchain/internal/service"
	"coldchain/internal/store"
	"coldchain/pkg/response"
)

// TestBugNil003_GetOrderNotFound 验证 GET /api/v1/orders/{不存在的id} 应返回 404。
// 缺陷存在时：接口持有 nil 指针，`order == nil` 比较为假，误判为成功并返回 data=null；
// 缺陷修复后：正确返回 404 / code=40400。
func TestBugNil003_GetOrderNotFound(t *testing.T) {
	st, err := store.NewJSONStore(t.TempDir())
	if err != nil {
		t.Fatalf("创建存储失败: %v", err)
	}
	svcs := service.NewServices(st, config.Default().Alert)
	router := NewRouter(svcs, st)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/orders/not-exist-order-id", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	var resp response.Response
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("解析响应失败: %v, body=%s", err, rec.Body.String())
	}

	fmt.Printf("HTTP 状态码=%d, 业务码=%d, message=%q, data=%v\n",
		rec.Code, resp.Code, resp.Message, resp.Data)

	correct := rec.Code == http.StatusNotFound && resp.Code == response.CodeNotFound
	if !correct {
		fmt.Println("RED（红灯，缺陷未修复）：查询不存在的运输单被误判为成功，data 为 null")
		t.Fatalf("期望 HTTP 404 / code=%d，实际 HTTP %d / code=%d，data=%v",
			response.CodeNotFound, rec.Code, resp.Code, resp.Data)
	}

	fmt.Println("GREEN（绿灯，缺陷已修复）：查询不存在的运输单正确返回 404")
}
