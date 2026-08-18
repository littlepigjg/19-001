// Package response 定义统一的 HTTP 响应格式与业务错误。
package response

import (
	"encoding/json"
	"net/http"
)

// 通用业务状态码。
const (
	CodeOK           = 0     // 成功
	CodeBadRequest   = 40000 // 请求参数错误
	CodeUnauthorized = 40100 // 未授权
	CodeNotFound     = 40400 // 资源不存在
	CodeConflict     = 40900 // 资源冲突
	CodeInternal     = 50000 // 服务器内部错误
)

// Response 是系统对外统一的响应结构。
type Response struct {
	// Code 为业务状态码，0 表示成功。
	Code int `json:"code"`
	// Message 为面向调用方的提示信息。
	Message string `json:"message"`
	// Data 为响应数据，可为任意类型。
	Data interface{} `json:"data,omitempty"`
	// TraceID 为请求追踪 ID，便于日志关联。
	TraceID string `json:"trace_id,omitempty"`
}

// OK 返回成功响应。
func OK(data interface{}) Response {
	return Response{Code: CodeOK, Message: "ok", Data: data}
}

// Created 返回资源创建成功响应。
func Created(data interface{}) Response {
	return Response{Code: CodeOK, Message: "created", Data: data}
}

// Fail 返回指定业务码与消息的失败响应。
func Fail(code int, message string) Response {
	return Response{Code: code, Message: message}
}

// FailWithTrace 返回携带 trace id 的失败响应。
func FailWithTrace(code int, message, traceID string) Response {
	return Response{Code: code, Message: message, TraceID: traceID}
}

// WriteJSON 将响应以 JSON 形式写出。
func WriteJSON(w http.ResponseWriter, status int, resp Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(resp)
}

// WriteOK 以 200 状态写出成功响应。
func WriteOK(w http.ResponseWriter, data interface{}) {
	WriteJSON(w, http.StatusOK, OK(data))
}

// WriteCreated 以 201 状态写出创建成功响应。
func WriteCreated(w http.ResponseWriter, data interface{}) {
	WriteJSON(w, http.StatusCreated, Created(data))
}

// WriteError 以指定 HTTP 状态写出错误响应。
func WriteError(w http.ResponseWriter, status, code int, message string) {
	WriteJSON(w, status, Fail(code, message))
}
