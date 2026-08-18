package response

import (
	"errors"
	"fmt"
	"net/http"
)

// AppError 表示带 HTTP 状态码与业务码的业务错误。
// 服务层通过返回该类型，将领域错误映射为对外的 HTTP 响应。
type AppError struct {
	// Status 为对应的 HTTP 状态码。
	Status int
	// Code 为业务状态码。
	Code int
	// Message 为错误描述。
	Message string
	// Err 为底层原始错误，可用于错误链判断。
	Err error
}

// Error 实现 error 接口。
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

// Unwrap 支持 errors.Is / errors.As 沿错误链回溯。
func (e *AppError) Unwrap() error {
	return e.Err
}

// NewAppError 创建一个业务错误。
func NewAppError(status, code int, message string, err error) *AppError {
	return &AppError{Status: status, Code: code, Message: message, Err: err}
}

// BadRequest 返回 400 错误。
func BadRequest(message string) *AppError {
	return NewAppError(http.StatusBadRequest, CodeBadRequest, message, nil)
}

// NotFound 返回 404 错误。
func NotFound(message string) *AppError {
	return NewAppError(http.StatusNotFound, CodeNotFound, message, nil)
}

// Conflict 返回 409 错误。
func Conflict(message string) *AppError {
	return NewAppError(http.StatusConflict, CodeConflict, message, nil)
}

// Internal 返回 500 错误。
func Internal(message string, err error) *AppError {
	return NewAppError(http.StatusInternalServerError, CodeInternal, message, err)
}

// AsAppError 将任意错误转换为 AppError，若无法转换则返回 500。
func AsAppError(err error) *AppError {
	if err == nil {
		return nil
	}
	var ae *AppError
	if errors.As(err, &ae) {
		return ae
	}
	return Internal("internal error", err)
}
