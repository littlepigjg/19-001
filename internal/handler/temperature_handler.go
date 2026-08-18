package handler

import (
	"net/http"

	"coldchain/internal/service"
	"coldchain/pkg/util"
)

// recordTemperature 处理 POST /api/v1/temperature-records。
func (r *Router) recordTemperature(w http.ResponseWriter, req *http.Request) {
	var in service.RecordTemperatureInput
	if err := decodeBody(w, req, &in); err != nil {
		return
	}
	rec, alarm, err := r.services.Temperature.RecordTemperature(req.Context(), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeCreated(w, map[string]interface{}{
		"record": rec,
		"alarm":  alarm,
	})
}

// listTemperatureRecords 处理 GET /api/v1/temperature-records。
func (r *Router) listTemperatureRecords(w http.ResponseWriter, req *http.Request) {
	page := queryInt(req, "page", 1)
	size := queryInt(req, "size", 10)
	orderID := queryStr(req, "order_id")

	items, total, err := r.services.Temperature.ListRecords(req.Context(), orderID, page, size)
	if err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, map[string]interface{}{
		"items": items,
		"total": total,
		"page":  page,
		"size":  size,
	})
}

// getTemperatureRecord 处理 GET /api/v1/temperature-records/{id}。
func (r *Router) getTemperatureRecord(w http.ResponseWriter, req *http.Request) {
	rec, err := r.services.Temperature.GetRecord(req.Context(), pathParam(req, "id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, rec)
}

// batchRecordTemperature 处理 POST /api/v1/temperature-records/batch。
func (r *Router) batchRecordTemperature(w http.ResponseWriter, req *http.Request) {
	var in struct {
		Records []service.RecordTemperatureInput `json:"records"`
	}
	if err := decodeBody(w, req, &in); err != nil {
		return
	}
	result, err := r.services.Temperature.BulkRecordTemperatures(req.Context(), in.Records)
	if err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, result)
}

// exportTemperatureRecords 处理 GET /api/v1/temperature-records/export。
func (r *Router) exportTemperatureRecords(w http.ResponseWriter, req *http.Request) {
	orderID := queryStr(req, "order_id")
	records, err := r.services.Temperature.AllRecords(req.Context(), orderID)
	if err != nil {
		writeError(w, err)
		return
	}

	headers := []string{"id", "order_id", "sensor_id", "temperature", "humidity", "recorded_at"}
	rows := make([][]string, 0, len(records))
	for _, rec := range records {
		rows = append(rows, []string{
			rec.ID,
			rec.OrderID,
			rec.SensorID,
			util.FormatFloat(rec.Temperature),
			util.FormatFloat(rec.Humidity),
			rec.RecordedAt.Format("2006-01-02T15:04:05Z07:00"),
		})
	}
	if err := util.WriteCSV(w, headers, rows); err != nil {
		writeError(w, err)
		return
	}
}
