package handler

import (
	"net/http"
	"os"
)

// health 处理存活探针，服务启动即返回成功。
func (r *Router) health(w http.ResponseWriter, req *http.Request) {
	writeOK(w, map[string]string{"status": "ok"})
}

// ready 处理就绪探针，校验数据目录可写。
func (r *Router) ready(w http.ResponseWriter, req *http.Request) {
	// 通过向数据目录写入并删除一个探针文件，验证存储是否就绪。
	probe := r.store.Dir() + "/.ready_probe"
	if err := writeProbe(probe); err != nil {
		writeError(w, err)
		return
	}
	removeProbe(probe)
	writeOK(w, map[string]string{"status": "ready"})
}

// writeProbe 写入就绪探针文件。
func writeProbe(path string) error {
	return os.WriteFile(path, []byte("ok"), 0o644)
}

// removeProbe 删除就绪探针文件。
func removeProbe(path string) {
	_ = os.Remove(path)
}
