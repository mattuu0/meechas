package service

import (
	// "math"

	"github.com/meecha/backend/model"
)

// earthRadiusMeters は、地球の平均半径（メートル）。
const earthRadiusMeters = 6371000.0

// distanceMeters は、2 点間の距離（メートル）を Haversine 公式で計算する。
// 地球を球とみなした近似だが、数 km 程度の距離なら十分な精度がある。
// func distanceMeters(latitudeA, longitudeA, latitudeB, longitudeB float64) float64 {
// 	toRadians := func(degrees float64) float64 { return degrees * math.Pi / 180 }

// 	latitudeDiff := toRadians(latitudeB - latitudeA)
// 	longitudeDiff := toRadians(longitudeB - longitudeA)

// 	haversine := math.Sin(latitudeDiff/2)*math.Sin(latitudeDiff/2) +
// 		math.Cos(toRadians(latitudeA))*math.Cos(toRadians(latitudeB))*
// 			math.Sin(longitudeDiff/2)*math.Sin(longitudeDiff/2)

// 	return 2 * earthRadiusMeters * math.Asin(math.Sqrt(haversine))
// }

// isInsideAnyIgnoreArea は、座標が除外範囲のどれか 1 つでも含まれているかを返す。
func isInsideAnyIgnoreArea(latitude, longitude float64, areas []model.IgnoreArea) bool {
	for _, area := range areas {
		if distanceMeters(latitude, longitude, area.Latitude, area.Longitude) <= float64(area.RadiusMeters) {
			return true
		}
	}
	return false
}
