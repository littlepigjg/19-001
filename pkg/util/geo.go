package util

import "math"

// earthRadiusKM 为地球平均半径（公里）。
const earthRadiusKM = 6371.0

// Radians 将角度转换为弧度。
func Radians(deg float64) float64 {
	return deg * math.Pi / 180
}

// HaversineDistance 使用半正矢公式计算两个经纬度点之间的球面距离（公里）。
func HaversineDistance(lat1, lon1, lat2, lon2 float64) float64 {
	dlat := Radians(lat2 - lat1)
	dlon := Radians(lon2 - lon1)

	a := math.Sin(dlat/2)*math.Sin(dlat/2) +
		math.Cos(Radians(lat1))*math.Cos(Radians(lat2))*math.Sin(dlon/2)*math.Sin(dlon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return earthRadiusKM * c
}

// Round 将浮点数四舍五入到指定小数位。
func Round(v float64, decimals int) float64 {
	factor := math.Pow10(decimals)
	return math.Round(v*factor) / factor
}

// Clamp 将数值限制在 [min, max] 区间内。
func Clamp(v, min, max float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}
