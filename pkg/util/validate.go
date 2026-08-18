// Package util 提供跨层复用的通用工具函数，不依赖第三方库。
package util

import (
	"regexp"
	"strings"
)

// 预编译的常用正则表达式。
var (
	phonePattern = regexp.MustCompile(`^1[3-9]\d{9}$`)
	emailPattern = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
)

// IsEmptyString 判断字符串去除空白后是否为空。
func IsEmptyString(s string) bool {
	return strings.TrimSpace(s) == ""
}

// IsValidPhone 判断字符串是否为合法中国大陆手机号。
func IsValidPhone(s string) bool {
	return phonePattern.MatchString(s)
}

// IsValidEmail 判断字符串是否为合法邮箱地址。
func IsValidEmail(s string) bool {
	return emailPattern.MatchString(s)
}

// ContainsString 判断切片中是否包含指定字符串。
func ContainsString(list []string, target string) bool {
	for _, v := range list {
		if v == target {
			return true
		}
	}
	return false
}

// UniqueStrings 返回去除重复元素后的字符串切片，保持首次出现顺序。
func UniqueStrings(list []string) []string {
	seen := make(map[string]struct{}, len(list))
	result := make([]string, 0, len(list))
	for _, v := range list {
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		result = append(result, v)
	}
	return result
}

// Truncate 截断字符串到指定长度，超出部分追加省略号。
func Truncate(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "..."
}
