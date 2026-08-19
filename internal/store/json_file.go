package store

import (
	"encoding/json"
	"os"
)

// loadEntities 从 JSON 文件加载以 ID 为键的实体 map。
// 若文件不存在，返回空 map 而非错误，保证首次启动可用。
func loadEntities[V any](path string) (map[string]*V, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return make(map[string]*V), nil
	}
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return make(map[string]*V), nil
	}
	var m map[string]*V
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	if m == nil {
		m = make(map[string]*V)
	}
	return m, nil
}

// saveEntities 将实体 map 以带缩进 JSON 形式写入磁盘。
// 先写临时文件再原子重命名，避免写入中途崩溃导致文件损坏。
func saveEntities[V any](path string, m map[string]*V) error {
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// openAppendFile 以追加模式打开指定文件并返回句柄。
// 返回的句柄由调用方负责关闭，否则会造成文件描述符泄漏。
func openAppendFile(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
}

// OpenTemperatureLog 打开指定运输单的温度审计日志文件，返回已打开的句柄。
// 调用方必须在使用完毕后调用 Close，否则句柄会一直占用到进程退出。
func (s *JSONStore) OpenTemperatureLog(orderID string) (*os.File, error) {
	return openAppendFile(s.path(orderID + "_temperature.log"))
}
