package model

import "time"

// Route 表示一条冷链运输线路，由若干个站点按顺序组成。
type Route struct {
	// ID 为线路唯一标识。
	ID string `json:"id"`
	// Code 为线路业务编码。
	Code string `json:"code"`
	// Name 为线路名称。
	Name string `json:"name"`
	// StationIDs 为线路按顺序经过的站点 ID 列表。
	StationIDs []string `json:"station_ids"`
	// DistanceKM 为线路总里程（公里）。
	DistanceKM float64 `json:"distance_km"`
	// EstHours 为预计行驶时长（小时）。
	EstHours float64 `json:"est_hours"`
	// Status 为线路状态：active / inactive。
	Status string `json:"status"`
	// CreatedAt 为创建时间。
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt 为最后更新时间。
	UpdatedAt time.Time `json:"updated_at"`
}

// IsActive 判断线路是否启用。
func (r *Route) IsActive() bool {
	return r.Status == RouteStatusActive
}

// OriginStationID 返回线路的始发站 ID。
func (r *Route) OriginStationID() string {
	if len(r.StationIDs) == 0 {
		return ""
	}
	return r.StationIDs[0]
}

// DestinationStationID 返回线路的目的站 ID。
func (r *Route) DestinationStationID() string {
	if len(r.StationIDs) == 0 {
		return ""
	}
	return r.StationIDs[len(r.StationIDs)-1]
}

// ContainsStation 判断线路是否经过指定站点。
func (r *Route) ContainsStation(stationID string) bool {
	for _, id := range r.StationIDs {
		if id == stationID {
			return true
		}
	}
	return false
}

// Validate 对线路进行基本字段校验。
func (r *Route) Validate() error {
	if r.Code == "" {
		return ErrEmptyCode
	}
	if r.Name == "" {
		return ErrEmptyName
	}
	if len(r.StationIDs) < 2 {
		return ErrRouteNeedTwoStations
	}
	if r.DistanceKM <= 0 {
		return ErrInvalidDistance
	}
	return nil
}
