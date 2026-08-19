package service

import (
	"context"
	"fmt"
	"testing"

	"coldchain/internal/model"
	"coldchain/internal/store"
)

// TestBugColdNil004_CreateRouteWithMissingStation 验证冷-nil-004 缺陷：
// 创建含不存在站点的线路时，GetStation 返回 nil 且未返回错误，
// CreateRoute 未校验 nil 即解引用，导致 panic。
// 缺陷未修复时：CreateRoute 发生 panic，判定为 RED。
// 缺陷已修复时：CreateRoute 返回 ErrStationNotFound，判定为 GREEN。
func TestBugColdNil004_CreateRouteWithMissingStation(t *testing.T) {
	st, err := store.NewJSONStore(t.TempDir())
	if err != nil {
		t.Fatalf("初始化存储失败: %v", err)
	}

	existing := &model.Station{
		ID:        "stn-existing",
		Code:      "S001",
		Name:      "现有站点",
		Latitude:  31.23,
		Longitude: 121.47,
		Type:      model.StationTypeOrigin,
		Status:    model.StationStatusActive,
	}
	if err := st.CreateStation(existing); err != nil {
		t.Fatalf("创建站点失败: %v", err)
	}

	svc := NewRouteService(st)
	in := CreateRouteInput{
		Code:       "R-BUG-004",
		Name:       "缺陷验证线路",
		StationIDs: []string{"stn-existing", "stn-missing"},
		DistanceKM: 100,
		EstHours:   2,
	}

	var (
		panicVal interface{}
		route    *model.Route
		callErr  error
	)
	func() {
		defer func() {
			panicVal = recover()
		}()
		route, callErr = svc.CreateRoute(context.Background(), in)
	}()

	switch {
	case panicVal != nil:
		fmt.Printf("RED（红灯，缺陷未修复）: CreateRoute 发生 panic：%v\n", panicVal)
		t.Fatalf("缺陷存在：创建含不存在站点的线路应返回 ErrStationNotFound，实际发生 panic")
	case callErr != nil:
		if callErr == model.ErrStationNotFound {
			fmt.Println("GREEN（绿灯，缺陷已修复）: CreateRoute 正确返回 ErrStationNotFound")
		} else {
			fmt.Printf("GREEN（绿灯，缺陷已修复）: CreateRoute 返回错误：%v\n", callErr)
		}
	default:
		fmt.Printf("RED（红灯，缺陷未修复）: CreateRoute 未报错且成功创建线路 %v\n", route)
		t.Fatalf("缺陷存在：创建含不存在站点的线路本应返回错误，实际却成功创建")
	}
}
