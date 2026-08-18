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
		return []V{}, total
	}
	end := start + size
	if end > len(items) {
		end = len(items)
	}
	return items[start:end], total
}
