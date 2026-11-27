// Package metrics は、負荷テストの結果（ステータスコード、レイテンシなど）を集計する。
package metrics

import (
	"math"
	"time"
)

const (
	// histogramGrowth は、ヒストグラムの隣り合う区間の幅の比。1.05 なら、各区間は前の区間の 1.05 倍。
	// 結果として、パーセンタイルの誤差は最大でも約 5% に収まる。
	histogramGrowth = 1.05

	// histogramMinMicros は、ヒストグラムが区別できる最小のレイテンシ（マイクロ秒）。これより短いものは同じ区間に入る。
	histogramMinMicros = 10.0

	// histogramMaxMicros は、最大のレイテンシ（マイクロ秒、10 分）。これより長いものは最後の区間に入る。
	histogramMaxMicros = 600 * 1e6
)

// histogramBucketCount は、区間の数。
var histogramBucketCount = int(math.Ceil(math.Log(histogramMaxMicros/histogramMinMicros)/math.Log(histogramGrowth))) + 2

// Histogram は、レイテンシの分布を、一定のメモリで記録する。
//
// すべてのレイテンシを保存すると、長時間の負荷テストでメモリが足りなくなるので、
// 対数目盛りの区間ごとの件数だけを持つ。
type Histogram struct {
	counts    []uint64
	total     uint64
	sumMicros float64
	minMicros float64
	maxMicros float64
}

// NewHistogram は、空のヒストグラムを作る。
func NewHistogram() *Histogram {
	return &Histogram{counts: make([]uint64, histogramBucketCount)}
}

// Record は、レイテンシを 1 件記録する。
func (histogram *Histogram) Record(latency time.Duration) {
	micros := float64(latency.Microseconds())
	if histogram.total == 0 || micros < histogram.minMicros {
		histogram.minMicros = micros
	}
	if micros > histogram.maxMicros {
		histogram.maxMicros = micros
	}
	histogram.total++
	histogram.sumMicros += micros
	histogram.counts[bucketIndex(micros)]++
}

// Merge は、別のヒストグラムの内容を、このヒストグラムに足し合わせる。
func (histogram *Histogram) Merge(other *Histogram) {
	if other == nil || other.total == 0 {
		return
	}
	if histogram.total == 0 || other.minMicros < histogram.minMicros {
		histogram.minMicros = other.minMicros
	}
	if other.maxMicros > histogram.maxMicros {
		histogram.maxMicros = other.maxMicros
	}
	histogram.total += other.total
	histogram.sumMicros += other.sumMicros
	for index, count := range other.counts {
		histogram.counts[index] += count
	}
}

// Count は、記録した件数を返す。
func (histogram *Histogram) Count() uint64 { return histogram.total }

// Min は、最小のレイテンシを返す。
func (histogram *Histogram) Min() time.Duration { return microsToDuration(histogram.minMicros) }

// Max は、最大のレイテンシを返す。
func (histogram *Histogram) Max() time.Duration { return microsToDuration(histogram.maxMicros) }

// Mean は、平均のレイテンシを返す。
func (histogram *Histogram) Mean() time.Duration {
	if histogram.total == 0 {
		return 0
	}
	return microsToDuration(histogram.sumMicros / float64(histogram.total))
}

// Percentile は、パーセンタイル（percent は 0〜100）のレイテンシを返す。
// 例: Percentile(95) は、全体の 95% がこの時間以内に終わっている、という値。
func (histogram *Histogram) Percentile(percent float64) time.Duration {
	if histogram.total == 0 {
		return 0
	}

	// 小さい方から数えて、何件目が、そのパーセンタイルにあたるか。
	rank := uint64(math.Ceil(percent / 100 * float64(histogram.total)))
	rank = max(rank, 1)

	var cumulative uint64
	for index, count := range histogram.counts {
		cumulative += count
		if cumulative >= rank {
			// 区間の上限を代表値にして、実際に観測した最小・最大の範囲に収める。
			value := bucketUpperBound(index)
			value = max(value, histogram.minMicros)
			value = min(value, histogram.maxMicros)
			return microsToDuration(value)
		}
	}
	return histogram.Max()
}

// bucketIndex は、レイテンシ（マイクロ秒）が入る区間の番号を返す。
func bucketIndex(micros float64) int {
	if micros <= histogramMinMicros {
		return 0
	}
	index := int(math.Log(micros/histogramMinMicros)/math.Log(histogramGrowth)) + 1
	return min(index, histogramBucketCount-1)
}

// bucketUpperBound は、区間の上限（マイクロ秒）を返す。
func bucketUpperBound(index int) float64 {
	if index == 0 {
		return histogramMinMicros
	}
	return histogramMinMicros * math.Pow(histogramGrowth, float64(index))
}

func microsToDuration(micros float64) time.Duration {
	return time.Duration(micros * float64(time.Microsecond))
}
