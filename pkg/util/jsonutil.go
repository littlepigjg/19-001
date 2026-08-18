package util

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// DecodeJSONBody 从请求体中解析 JSON，并限制请求体大小避免恶意超大请求。
func DecodeJSONBody(w http.ResponseWriter, r *http.Request, dst interface{}) error {
	// 限制请求体最大 1MB。
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	// 禁止未知字段，帮助调用方尽早发现拼写错误。
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("decode request body: %w", err)
	}
	// 确保请求体仅包含单个 JSON 对象。
	var extra interface{}
	if err := dec.Decode(&extra); err != io.EOF {
		return fmt.Errorf("request body must contain a single JSON object")
	}
	return nil
}

// MarshalIndent 将对象序列化为带缩进的 JSON 字节，供文件持久化使用。
func MarshalIndent(v interface{}) ([]byte, error) {
	return json.MarshalIndent(v, "", "  ")
}
