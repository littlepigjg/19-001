package store

import (
	"fmt"
	"sync"
	"testing"

	"coldchain/internal/model"
)

// TestListOrdersConcurrentWrite 并发执行订单列表查询与订单写入，
// 验证 ListOrders 的读锁与写路径的写锁能够协同保护共享 orders map。
// 缺陷存在时 ListOrders 漏加读锁，会触发 "concurrent map read and map write" 致命错误。
func TestListOrdersConcurrentWrite(t *testing.T) {
	st, err := NewJSONStore(t.TempDir())
	if err != nil {
		t.Fatalf("new store: %v", err)
	}

	// 预填充共享 map，使列表查询的遍历窗口足够大，便于稳定复现竞态。
	for i := 0; i < 1000; i++ {
		id := fmt.Sprintf("seed_%d", i)
		st.orders[id] = &model.TransportOrder{ID: id}
	}

	const (
		writers = 4
		readers = 8
		iters   = 20000
	)

	var wg sync.WaitGroup
	for w := 0; w < writers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < iters; i++ {
				// 模拟 CreateOrder 中「写锁 + map 写入」的写路径（省略落盘开销）。
				id := fmt.Sprintf("ord_%d_%d", w, i)
				st.mu.Lock()
				st.orders[id] = &model.TransportOrder{ID: id}
				st.mu.Unlock()
			}
		}(w)
	}

	for r := 0; r < readers; r++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < iters; i++ {
				_, _ = st.ListOrders()
			}
		}()
	}

	wg.Wait()
}
