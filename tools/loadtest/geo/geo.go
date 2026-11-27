// Package geo は、緯度経度とメートルの変換など、地理の計算をまとめる。
package geo

import (
	"math"
	"math/rand/v2"
)

const (
	// metersPerDegreeLatitude は、緯度 1 度あたりの距離（メートル）。
	metersPerDegreeLatitude = 111320.0
)

// Point は、緯度経度。
type Point struct {
	Latitude  float64
	Longitude float64
}

// Offset は、基準点から、東へ eastMeters、北へ northMeters 動いた点を返す。
// 数 km 程度の範囲なら、十分な精度がある。
func Offset(origin Point, eastMeters float64, northMeters float64) Point {
	latitudeDegrees := northMeters / metersPerDegreeLatitude
	longitudeDegrees := eastMeters / (metersPerDegreeLatitude * math.Cos(origin.Latitude*math.Pi/180))
	return Point{
		Latitude:  origin.Latitude + latitudeDegrees,
		Longitude: origin.Longitude + longitudeDegrees,
	}
}

// RandomOffsetInDisk は、半径 radiusMeters の円の中から、一様な確率で選んだ点の
// （東, 北）の位置（メートル）を返す。
func RandomOffsetInDisk(radiusMeters float64, rng *rand.Rand) (eastMeters float64, northMeters float64) {
	// 面積が一様になるように、距離は平方根を取る。
	distance := radiusMeters * math.Sqrt(rng.Float64())
	angle := rng.Float64() * 2 * math.Pi
	return distance * math.Cos(angle), distance * math.Sin(angle)
}
