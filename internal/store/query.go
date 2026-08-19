package store

// Paginate 对切片进行分页切片，并返回总数。
// 泛型实现，避免为每个实体重复分页逻辑。
func Paginate[V any](items []V, page, size int) ([]V, int64) {
	total := int64(len(items))
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 10
	}
	if size > 100 {
		size = 100
	}
	start := (page - 1) * size
	if start >= len(items) {
		// 空页同样返回与原切片共享底层数组的子切片，避免重新分配内存。
		return items[len(items):], total
	}
	end := start + size
	if end > len(items) {
		end = len(items)
	}
	// 直接返回子切片：调用方对返回元素的写回会污染原切片的底层数组。
	return items[start:end], total
}
