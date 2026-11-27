// Package sim は、モックユーザーの動き（移動と、リクエストの送信）を再現する。
package sim

import (
	"math"
	"math/rand/v2"
	"time"

	"github.com/meecha/loadtest/geo"
)

// Walker は、動き回る範囲（円）の中を歩く、1 人分の位置を管理する。
//
// 向きを少しずつ変えながら進むランダムウォークで、人の移動に近い動きにする。
// 範囲の縁に当たったら、中心の方へ向きを変える。
type Walker struct {
	center           geo.Point
	areaRadiusMeters float64
	speed            float64 // メートル/秒

	eastMeters  float64
	northMeters float64
	heading     float64 // 進む向き（ラジアン。0 が東、π/2 が北）

	rng *rand.Rand
}

// turnStandardDeviation は、1 歩ごとに向きを変える量（ラジアン）のばらつき。
const turnStandardDeviation = 0.35

// NewWalker は、中心からの位置（東・北へのメートル）を最初の位置とする Walker を作る。
func NewWalker(center geo.Point, areaRadiusMeters float64, speedMetersPerSecond float64, eastMeters float64, northMeters float64, rng *rand.Rand) *Walker {
	return &Walker{
		center:           center,
		areaRadiusMeters: areaRadiusMeters,
		speed:            speedMetersPerSecond,
		eastMeters:       eastMeters,
		northMeters:      northMeters,
		heading:          rng.Float64() * 2 * math.Pi,
		rng:              rng,
	}
}

// Position は、現在の緯度経度を返す。
func (walker *Walker) Position() geo.Point {
	return geo.Offset(walker.center, walker.eastMeters, walker.northMeters)
}

// Step は、elapsed の時間だけ歩く。
func (walker *Walker) Step(elapsed time.Duration) {
	distance := walker.speed * elapsed.Seconds()
	if distance <= 0 {
		return
	}

	// 向きを少し変えて、進む。
	walker.heading += walker.rng.NormFloat64() * turnStandardDeviation
	nextEast := walker.eastMeters + distance*math.Cos(walker.heading)
	nextNorth := walker.northMeters + distance*math.Sin(walker.heading)

	// 範囲の外に出てしまう場合は、動かずに、中心の方へ向きを変える。
	if math.Hypot(nextEast, nextNorth) > walker.areaRadiusMeters {
		towardCenter := math.Atan2(-walker.northMeters, -walker.eastMeters)
		walker.heading = towardCenter + (walker.rng.Float64()-0.5)*math.Pi/2
		return
	}
	walker.eastMeters = nextEast
	walker.northMeters = nextNorth
}
