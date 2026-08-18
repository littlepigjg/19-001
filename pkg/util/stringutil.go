package util

import (
	"strings"
)

// IsNumeric 判断字符串是否全部由数字组成（可为空）。
func IsNumeric(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// ContainsFold 忽略大小写判断字符串是否包含子串。
func ContainsFold(s, substr string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(substr))
}

// EqualFoldAny 判断目标字符串是否与给定集合中的任一项忽略大小写相等。
func EqualFoldAny(target string, candidates ...string) bool {
	for _, c := range candidates {
		if strings.EqualFold(target, c) {
			return true
		}
	}
	return false
}

// JoinNonEmpty 将非空字符串以指定分隔符连接。
func JoinNonEmpty(sep string, parts ...string) string {
	var nonEmpty []string
	for _, p := range parts {
		if strings.TrimSpace(p) != "" {
			nonEmpty = append(nonEmpty, p)
		}
	}
	return strings.Join(nonEmpty, sep)
}

// NormalizePlate 将车牌号中的空白与全角字符规范化。
func NormalizePlate(plate string) string {
	plate = strings.TrimSpace(plate)
	plate = strings.ToUpper(plate)
	plate = strings.ReplaceAll(plate, " ", "")
	plate = strings.ReplaceAll(plate, "·", "")
	return plate
}
