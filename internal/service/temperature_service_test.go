package service

import (
	"context"
	"fmt"
	"os"
	"syscall"
	"testing"
	"time"

	"coldchain/internal/model"
	"coldchain/internal/store"
)

// TestBugColdDefer001_BulkRecordFdLeak 验证缺陷 cold-defer-001：
// BulkRecordTemperatures 在循环体内对审计日志句柄执行 defer Close，
// 导致文件描述符随批量规模持续累积，最终触发 "too many open files"。
//
// 判定逻辑：
//   - 缺陷未修复：批量上报出现失败记录，打印 RED（红灯，缺陷未修复），并使测试失败。
//   - 缺陷已修复：批量上报全部成功，打印 GREEN（绿灯，缺陷已修复），测试通过。
func TestBugColdDefer001_BulkRecordFdLeak(t *testing.T) {
	dir := t.TempDir()
	st, err := store.NewJSONStore(dir)
	if err != nil {
		t.Fatalf("创建 JSONStore 失败: %v", err)
	}

	order := &model.TransportOrder{
		ID:       "ord_cold_defer_001",
		OrderNo:  "NO-COLD-DEFER-001",
		SensorID: "sensor_cold_defer_001",
		Status:   model.OrderStatusInTransit,
		MinTemp:  2,
		MaxTemp:  8,
	}
	if err := st.CreateOrder(order); err != nil {
		t.Fatalf("创建运输单失败: %v", err)
	}

	svc := NewTemperatureService(st, NewAlarmEvaluator())

	const n = 300
	records := make([]RecordTemperatureInput, n)
	base := time.Now()
	for i := range records {
		records[i] = RecordTemperatureInput{
			OrderID:     order.ID,
			SensorID:    order.SensorID,
			Temperature: 5,
			Humidity:    50,
			RecordedAt:  base.Add(time.Duration(i) * time.Second),
		}
	}

	restore := lowerNoFileLimit(t)
	defer restore()

	result, err := svc.BulkRecordTemperatures(context.Background(), records)
	if err != nil {
		t.Fatalf("BulkRecordTemperatures 返回错误: %v", err)
	}

	if result.Failed > 0 {
		first := ""
		if len(result.Errors) > 0 {
			first = result.Errors[0].Error
		}
		fmt.Printf("RED（红灯，缺陷未修复）：批量上报 %d 条记录中 %d 条失败，疑似文件描述符泄漏（循环内 defer 导致句柄堆积）；首条错误：%s\n",
			result.Total, result.Failed, first)
		t.Fatalf("缺陷未修复：批量上报出现失败，Failed=%d", result.Failed)
	}

	if result.Succeeded != n {
		fmt.Printf("RED（红灯，缺陷未修复）：预期成功 %d 条，实际成功 %d 条\n", n, result.Succeeded)
		t.Fatalf("缺陷未修复：成功条数不符，Succeeded=%d", result.Succeeded)
	}

	fmt.Printf("GREEN（绿灯，缺陷已修复）：批量上报 %d 条记录全部成功，未发生文件描述符泄漏\n", result.Succeeded)
}

// lowerNoFileLimit 将进程的文件描述符软限制压低到当前打开数 + 100，
// 使循环内未关闭的句柄在批量处理过程中快速耗尽并触发 EMFILE。
// 返回一个用于恢复原始限制的清理函数。
func lowerNoFileLimit(t *testing.T) func() {
	t.Helper()

	baseline := countOpenFDs(t)

	var rlim syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &rlim); err != nil {
		t.Fatalf("读取 RLIMIT_NOFILE 失败: %v", err)
	}
	old := rlim

	soft := uint64(baseline) + 100
	if soft > rlim.Max {
		soft = rlim.Max
	}
	rlim.Cur = soft
	if err := syscall.Setrlimit(syscall.RLIMIT_NOFILE, &rlim); err != nil {
		t.Fatalf("设置 RLIMIT_NOFILE 失败: %v", err)
	}
	t.Logf("baseline open fds=%d, soft limit=%d", baseline, soft)

	return func() { _ = syscall.Setrlimit(syscall.RLIMIT_NOFILE, &old) }
}

// countOpenFDs 返回当前进程已打开的文件描述符数量。
func countOpenFDs(t *testing.T) int {
	t.Helper()

	entries, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		t.Fatalf("读取 /proc/self/fd 失败: %v", err)
	}
	return len(entries)
}
