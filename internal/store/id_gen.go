package store

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

// NewID 生成一个带前缀的全局唯一 ID。
// 使用加密安全随机数，避免碰撞。
func NewID(prefix string) string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%s_%s", prefix, hex.EncodeToString(b))
}
