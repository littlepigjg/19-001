package store

import (
	"fmt"
	"testing"

	"coldchain/internal/model"
)

// TestBug01_CreateThresholdRuleNilMap 验证创建阈值规则不会因阈值 map 未初始化而 panic。
// 缺陷存在时：JSONStore.init 未初始化 s.thresholds，CreateThresholdRule 向 nil map 写入，
// 触发 "assignment to entry in nil map" panic，本测试输出 RED 并失败。
// 缺陷修复后：map 已被正确初始化，创建阈值规则成功返回，本测试输出 GREEN 并通过。
func TestBug01_CreateThresholdRuleNilMap(t *testing.T) {
	st, err := NewJSONStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewJSONStore failed: %v", err)
	}

	rule := &model.ThresholdRule{
		ID:        "thr_test",
		GoodsType: model.GoodsTypeVaccine,
		MinTemp:   2.0,
		MaxTemp:   8.0,
		Unit:      "celsius",
		Enabled:   true,
	}

	var panicked interface{}
	func() {
		defer func() {
			panicked = recover()
		}()
		if err := st.CreateThresholdRule(rule); err != nil {
			t.Fatalf("CreateThresholdRule failed: %v", err)
		}
	}()

	if panicked != nil {
		fmt.Println("========== 判定结果 ==========")
		fmt.Println("结果: RED（红灯，缺陷存在）")
		fmt.Printf("说明: CreateThresholdRule 触发 panic: %v\n", panicked)
		t.Fatalf("CreateThresholdRule panicked (defect present): %v", panicked)
	}

	got, err := st.GetThresholdRule(rule.ID)
	if err != nil {
		t.Fatalf("GetThresholdRule after create failed: %v", err)
	}
	if got.ID != rule.ID {
		t.Fatalf("expected rule id %q, got %q", rule.ID, got.ID)
	}

	fmt.Println("========== 判定结果 ==========")
	fmt.Println("结果: GREEN（绿灯，缺陷已修复）")
	fmt.Println("说明: CreateThresholdRule 成功执行，未触发 panic")
}
