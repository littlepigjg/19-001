package handler

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"coldchain/internal/model"
	"coldchain/pkg/response"
	"coldchain/pkg/util"
)

// writeOK 以 200 写出成功响应。
func writeOK(w http.ResponseWriter, data interface{}) {
	response.WriteOK(w, data)
}

// writeCreated 以 201 写出创建成功响应。
func writeCreated(w http.ResponseWriter, data interface{}) {
	response.WriteCreated(w, data)
}

// writeError 将错误映射为统一错误响应。
func writeError(w http.ResponseWriter, err error) {
	ae := mapError(err)
	response.WriteJSON(w, ae.Status, response.Fail(ae.Code, ae.Message))
}

// mapError 将领域错误映射为带 HTTP 状态码的业务错误。
func mapError(err error) *response.AppError {
	switch {
	case errors.Is(err, model.ErrNotFound),
		errors.Is(err, model.ErrRouteNotFound),
		errors.Is(err, model.ErrVehicleNotFound),
		errors.Is(err, model.ErrSensorNotFound),
		errors.Is(err, model.ErrStationNotFound):
		return response.NotFound(err.Error())
	case errors.Is(err, model.ErrDuplicateCode),
		errors.Is(err, model.ErrDuplicateOrderNo):
		return response.Conflict(err.Error())
	default:
		return response.BadRequest(err.Error())
	}
}

// decodeBody 解析 JSON 请求体，失败时写出 400 并返回错误。
func decodeBody(w http.ResponseWriter, r *http.Request, dst interface{}) error {
	if err := util.DecodeJSONBody(w, r, dst); err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.Fail(response.CodeBadRequest, err.Error()))
		return err
	}
	return nil
}

// decodeJSON 解析 JSON 请求体，仅返回错误，不写响应。
func decodeJSON(r *http.Request, dst interface{}) error {
	return json.NewDecoder(r.Body).Decode(dst)
}

// pathParam 读取路径参数。
func pathParam(r *http.Request, key string) string {
	return r.PathValue(key)
}

// queryStr 读取字符串查询参数。
func queryStr(r *http.Request, key string) string {
	return r.URL.Query().Get(key)
}

// queryInt 读取整型查询参数，解析失败时返回默认值。
func queryInt(r *http.Request, key string, def int) int {
	v := r.URL.Query().Get(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

// newTraceID 生成一个用于请求追踪的短随机 ID。
func newTraceID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
