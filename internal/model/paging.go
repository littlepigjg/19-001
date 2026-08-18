package model

import "errors"

// ErrInvalidHumidity 表示湿度值非法。
var ErrInvalidHumidity = errors.New("invalid humidity")

// Page 表示分页查询的通用结果结构。
type Page struct {
	// Page 为当前页码（从 1 开始）。
	Page int `json:"page"`
	// Size 为每页条数。
	Size int `json:"size"`
	// Total 为总条数。
	Total int64 `json:"total"`
	// Items 为当前页数据。
	Items []interface{} `json:"items"`
}

// PageQuery 表示分页查询的输入参数。
type PageQuery struct {
	Page int `json:"page"`
	Size int `json:"size"`
}

// Normalize 对分页参数进行规范化，保证其处于合理区间。
func (q *PageQuery) Normalize() {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.Size < 1 {
		q.Size = 10
	}
	if q.Size > 100 {
		q.Size = 100
	}
}

// Offset 返回当前页在底层切片中的起始下标。
func (q *PageQuery) Offset() int {
	return (q.Page - 1) * q.Size
}
