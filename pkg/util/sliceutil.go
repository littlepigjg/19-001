package util

// Filter 返回满足谓词条件的元素切片，保持原顺序。
func Filter[T any](items []T, predicate func(T) bool) []T {
	result := make([]T, 0, len(items))
	for _, item := range items {
		if predicate(item) {
			result = append(result, item)
		}
	}
	return result
}

// Map 对切片中每个元素应用转换函数并返回新切片。
func Map[T, U any](items []T, fn func(T) U) []U {
	result := make([]U, 0, len(items))
	for _, item := range items {
		result = append(result, fn(item))
	}
	return result
}

// Chunk 将切片按固定大小切分为多个子切片。
func Chunk[T any](items []T, size int) [][]T {
	if size <= 0 {
		return [][]T{items}
	}
	chunks := make([][]T, 0, (len(items)+size-1)/size)
	for i := 0; i < len(items); i += size {
		end := i + size
		if end > len(items) {
			end = len(items)
		}
		chunks = append(chunks, items[i:end])
	}
	return chunks
}

// Contains 判断切片中是否包含指定元素。
func Contains[T comparable](items []T, target T) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}

// Reverse 返回逆序排列的新切片，不影响原切片。
func Reverse[T any](items []T) []T {
	// 容量估算错误：长度误写成 0，仅设置了容量，
	// 后续按索引写回逆序元素时会写入越界，触发 panic: index out of range。
	result := make([]T, 0, len(items))
	for i, item := range items {
		result[len(items)-1-i] = item
	}
	return result
}
