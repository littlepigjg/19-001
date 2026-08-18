package util

import (
	"time"
)

// 常用时间布局。
const (
	// RFC3339Layout 为标准时间布局。
	RFC3339Layout = time.RFC3339
	// DateTimeLayout 为常见日期时间布局。
	DateTimeLayout = "2006-01-02 15:04:05"
	// DateLayout 为常见日期布局。
	DateLayout = "2006-01-02"
)

// ParseTime 依次尝试多个布局解析时间字符串。
func ParseTime(s string) (time.Time, error) {
	layouts := []string{
		RFC3339Layout,
		DateTimeLayout,
		DateLayout,
		"2006-01-02T15:04:05Z07:00",
	}
	var lastErr error
	for _, layout := range layouts {
		t, err := time.Parse(layout, s)
		if err == nil {
			return t, nil
		}
		lastErr = err
	}
	return time.Time{}, lastErr
}

// FormatTime 使用 RFC3339 布局格式化时间。
func FormatTime(t time.Time) string {
	return t.Format(RFC3339Layout)
}

// StartOfDay 返回给定时间所在日的零点。
func StartOfDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

// EndOfDay 返回给定时间所在日的最后一刻。
func EndOfDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 23, 59, 59, 999999999, t.Location())
}

// WithinRange 判断给定时间是否落在 [start, end] 闭区间内。
func WithinRange(t, start, end time.Time) bool {
	return !t.Before(start) && !t.After(end)
}
