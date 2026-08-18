package util

import (
	"encoding/csv"
	"net/http"
	"strconv"
)

// WriteCSV 将表头与数据行以 CSV 形式写出到响应。
// 所有单元格统一以字符串处理，便于前端或评测脚本直接解析。
func WriteCSV(w http.ResponseWriter, headers []string, rows [][]string) error {
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=export.csv")

	writer := csv.NewWriter(w)
	defer writer.Flush()

	if len(headers) > 0 {
		if err := writer.Write(headers); err != nil {
			return err
		}
	}
	for _, row := range rows {
		if err := writer.Write(row); err != nil {
			return err
		}
	}
	return nil
}

// FormatFloat 将浮点数格式化为保留两位小数的字符串。
func FormatFloat(v float64) string {
	return strconv.FormatFloat(v, 'f', 2, 64)
}
