package util

// Ptr 返回任意值的指针，便于构造可选字段。
func Ptr[T any](v T) *T {
	return &v
}

// Value 解引用指针，若为 nil 则返回类型零值。
func Value[T any](p *T) T {
	if p == nil {
		var zero T
		return zero
	}
	return *p
}
