package metrics

import (
	"sort"
	"strconv"
	"sync"
	"time"
)

// Result は、リクエスト 1 回分の結果。
type Result struct {
	// Operation は、リクエストの種類（例: "POST /location/post"）。
	Operation string

	// Status は、HTTP ステータスコード。レスポンスを受け取れなかったときは 0。
	Status int

	// ErrorKind は、レスポンスを受け取れなかった理由（"timeout"、"connection"、"other"）。成功・失敗にかかわらずレスポンスがあれば空。
	ErrorKind string

	// Latency は、リクエストを送ってから、レスポンスをすべて受け取るまでの時間。
	Latency time.Duration

	// At は、リクエストを送った時刻。
	At time.Time

	// Location は、位置情報の更新のレスポンスの内容。それ以外のリクエストでは nil。
	Location *LocationInfo
}

// LocationInfo は、位置情報の更新のレスポンスの内容。
type LocationInfo struct {
	// Shared は、位置を共有したか。false は、プライベート範囲の中にいたことを表す。
	Shared bool

	// NearbyFriends は、レスポンスに含まれていた、近くのフレンドの人数。
	NearbyFriends int
}

// Succeeded は、リクエストが成功した（2xx のレスポンスだった）かを返す。
func (result Result) Succeeded() bool {
	return result.Status >= 200 && result.Status < 300
}

// group は、リクエストの集まり（全体、操作ごと、1 秒ごと）の集計。
type group struct {
	requests     uint64
	succeeded    uint64
	statusCounts map[int]uint64
	errorKinds   map[string]uint64
	latency      *Histogram
}

func newGroup() *group {
	return &group{
		statusCounts: map[int]uint64{},
		errorKinds:   map[string]uint64{},
		latency:      NewHistogram(),
	}
}

func (target *group) add(result Result) {
	target.requests++
	if result.Succeeded() {
		target.succeeded++
	}
	if result.Status > 0 {
		target.statusCounts[result.Status]++
	}
	if result.ErrorKind != "" {
		target.errorKinds[result.ErrorKind]++
	}
	target.latency.Record(result.Latency)
}

func (target *group) merge(other *group) {
	target.requests += other.requests
	target.succeeded += other.succeeded
	for status, count := range other.statusCounts {
		target.statusCounts[status] += count
	}
	for kind, count := range other.errorKinds {
		target.errorKinds[kind] += count
	}
	target.latency.Merge(other.latency)
}

// locationTotals は、位置情報の更新のレスポンスの内容の合計。
type locationTotals struct {
	responses     uint64
	notShared     uint64
	friendsTotal  uint64
	maxFriends    int
	responsesWith uint64 // 近くのフレンドが 1 人以上いたレスポンスの数
}

// Recorder は、リクエストの結果を集めて集計する。複数の goroutine から同時に呼んでよい。
type Recorder struct {
	startedAt time.Time

	mutex       sync.Mutex
	overall     *group
	byOperation map[string]*group
	bySecond    []*group // 開始からの経過秒ごとの集計（添え字が経過秒）
	location    locationTotals
}

// NewRecorder は、startedAt を開始時刻（時系列の 0 秒）とする Recorder を作る。
func NewRecorder(startedAt time.Time) *Recorder {
	return &Recorder{
		startedAt:   startedAt,
		overall:     newGroup(),
		byOperation: map[string]*group{},
	}
}

// Record は、リクエスト 1 回分の結果を記録する。
func (recorder *Recorder) Record(result Result) {
	recorder.mutex.Lock()
	defer recorder.mutex.Unlock()

	recorder.overall.add(result)

	operation, found := recorder.byOperation[result.Operation]
	if !found {
		operation = newGroup()
		recorder.byOperation[result.Operation] = operation
	}
	operation.add(result)

	second := max(0, int(result.At.Sub(recorder.startedAt).Seconds()))
	for len(recorder.bySecond) <= second {
		recorder.bySecond = append(recorder.bySecond, nil)
	}
	if recorder.bySecond[second] == nil {
		recorder.bySecond[second] = newGroup()
	}
	recorder.bySecond[second].add(result)

	if result.Location != nil {
		recorder.location.responses++
		recorder.location.friendsTotal += uint64(result.Location.NearbyFriends)
		recorder.location.maxFriends = max(recorder.location.maxFriends, result.Location.NearbyFriends)
		if !result.Location.Shared {
			recorder.location.notShared++
		}
		if result.Location.NearbyFriends > 0 {
			recorder.location.responsesWith++
		}
	}
}

// LatencyMillis は、レイテンシの統計（ミリ秒）。
type LatencyMillis struct {
	Min  float64 `json:"min_ms"`
	Mean float64 `json:"mean_ms"`
	P50  float64 `json:"p50_ms"`
	P90  float64 `json:"p90_ms"`
	P95  float64 `json:"p95_ms"`
	P99  float64 `json:"p99_ms"`
	P999 float64 `json:"p999_ms"`
	Max  float64 `json:"max_ms"`
}

// GroupSummary は、リクエストの集まり 1 つ分の集計結果。
type GroupSummary struct {
	Requests    uint64  `json:"requests"`
	Succeeded   uint64  `json:"succeeded"`
	Failed      uint64  `json:"failed"`
	SuccessRate float64 `json:"success_rate"`

	// StatusCounts は、HTTP ステータスコードごとの件数（キーは "200" など）。
	StatusCounts map[string]uint64 `json:"status_counts"`

	// StatusRatios は、ステータスコードごとの、全リクエストに対する割合（0〜1）。
	StatusRatios map[string]float64 `json:"status_ratios"`

	// ErrorKinds は、レスポンスを受け取れなかった理由ごとの件数。
	ErrorKinds map[string]uint64 `json:"error_kinds"`

	Latency LatencyMillis `json:"latency"`
}

// OperationSummary は、リクエストの種類ごとの集計結果。
type OperationSummary struct {
	Operation string `json:"operation"`
	GroupSummary
}

// LocationSummary は、位置情報の更新のレスポンスの内容の集計結果。
type LocationSummary struct {
	Responses uint64 `json:"responses"`

	// NotShared は、プライベート範囲の中にいて、位置を共有しなかったレスポンスの数。
	NotShared uint64 `json:"not_shared"`

	// AverageNearbyFriends は、1 回のレスポンスに含まれる、近くのフレンドの平均人数。
	AverageNearbyFriends float64 `json:"average_nearby_friends"`

	MaxNearbyFriends int `json:"max_nearby_friends"`

	// ResponsesWithFriends は、近くのフレンドが 1 人以上いたレスポンスの数。
	ResponsesWithFriends uint64 `json:"responses_with_friends"`
}

// Summary は、ここまでの結果全体の集計。
type Summary struct {
	// ElapsedSeconds は、計測した時間（秒）。
	ElapsedSeconds float64 `json:"elapsed_seconds"`

	// RequestsPerSecond は、1 秒あたりの平均リクエスト数。
	RequestsPerSecond float64 `json:"requests_per_second"`

	Overall    GroupSummary       `json:"overall"`
	Operations []OperationSummary `json:"operations"`
	Location   LocationSummary    `json:"location"`
}

// Summary は、ここまでの結果を集計する。elapsed は、計測した時間（1 秒あたりの値の計算に使う）。
func (recorder *Recorder) Summary(elapsed time.Duration) Summary {
	recorder.mutex.Lock()
	defer recorder.mutex.Unlock()

	summary := Summary{
		ElapsedSeconds: elapsed.Seconds(),
		Overall:        summarizeGroup(recorder.overall),
		Operations:     []OperationSummary{},
	}
	if elapsed > 0 {
		summary.RequestsPerSecond = float64(recorder.overall.requests) / elapsed.Seconds()
	}

	names := make([]string, 0, len(recorder.byOperation))
	for name := range recorder.byOperation {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		summary.Operations = append(summary.Operations, OperationSummary{
			Operation:    name,
			GroupSummary: summarizeGroup(recorder.byOperation[name]),
		})
	}

	totals := recorder.location
	summary.Location = LocationSummary{
		Responses:            totals.responses,
		NotShared:            totals.notShared,
		MaxNearbyFriends:     totals.maxFriends,
		ResponsesWithFriends: totals.responsesWith,
	}
	if totals.responses > 0 {
		summary.Location.AverageNearbyFriends = float64(totals.friendsTotal) / float64(totals.responses)
	}
	return summary
}

// SeriesPoint は、時系列の 1 点（stepSeconds 秒分の集計）。
type SeriesPoint struct {
	// Second は、この点の開始時刻（計測開始からの秒）。
	Second int `json:"second"`

	Requests          uint64  `json:"requests"`
	RequestsPerSecond float64 `json:"requests_per_second"`
	Failed            uint64  `json:"failed"`
	ErrorRate         float64 `json:"error_rate"`
	P50Millis         float64 `json:"p50_ms"`
	P95Millis         float64 `json:"p95_ms"`
	P99Millis         float64 `json:"p99_ms"`

	// StatusCounts は、この間のステータスコードごとの件数。
	StatusCounts map[string]uint64 `json:"status_counts"`
}

// Series は、1 秒ごとの結果を stepSeconds 秒ずつにまとめた、時系列を返す。
// 長時間のテストで点が多くなりすぎないように、まとめる幅を大きくして使う。
func (recorder *Recorder) Series(stepSeconds int) []SeriesPoint {
	stepSeconds = max(stepSeconds, 1)

	recorder.mutex.Lock()
	defer recorder.mutex.Unlock()

	points := []SeriesPoint{}
	for start := 0; start < len(recorder.bySecond); start += stepSeconds {
		merged := newGroup()
		for second := start; second < min(start+stepSeconds, len(recorder.bySecond)); second++ {
			if recorder.bySecond[second] != nil {
				merged.merge(recorder.bySecond[second])
			}
		}

		points = append(points, makePoint(start, stepSeconds, merged))
	}
	return points
}

// SeriesBetween は、計測開始から fromSecond 秒以上 toSecond 秒未満の、1 秒ごとの時系列を返す。
// 実行中のグラフの表示に使う。まだ終わっていない最新の 1 秒は、件数が少なく見えるので、含めないで呼ぶ。
func (recorder *Recorder) SeriesBetween(fromSecond int, toSecond int) []SeriesPoint {
	recorder.mutex.Lock()
	defer recorder.mutex.Unlock()

	points := []SeriesPoint{}
	for second := max(fromSecond, 0); second < toSecond; second++ {
		merged := newGroup()
		if second < len(recorder.bySecond) && recorder.bySecond[second] != nil {
			merged.merge(recorder.bySecond[second])
		}
		points = append(points, makePoint(second, 1, merged))
	}
	return points
}

// makePoint は、集計を、時系列の 1 点にする。
func makePoint(second int, stepSeconds int, merged *group) SeriesPoint {
	point := SeriesPoint{
		Second:            second,
		Requests:          merged.requests,
		RequestsPerSecond: float64(merged.requests) / float64(stepSeconds),
		Failed:            merged.requests - merged.succeeded,
		P50Millis:         toMillis(merged.latency.Percentile(50)),
		P95Millis:         toMillis(merged.latency.Percentile(95)),
		P99Millis:         toMillis(merged.latency.Percentile(99)),
		StatusCounts:      stringKeys(merged.statusCounts),
	}
	if merged.requests > 0 {
		point.ErrorRate = float64(point.Failed) / float64(merged.requests)
	}
	return point
}

// Window は、計測開始から fromSecond 秒以上 toSecond 秒未満の間の結果を、まとめて集計する。
// 段階ごとの判定（step）で、段階の後半だけを測るために使う。
func (recorder *Recorder) Window(fromSecond int, toSecond int) GroupSummary {
	recorder.mutex.Lock()
	defer recorder.mutex.Unlock()

	merged := newGroup()
	for second := max(fromSecond, 0); second < min(toSecond, len(recorder.bySecond)); second++ {
		if recorder.bySecond[second] != nil {
			merged.merge(recorder.bySecond[second])
		}
	}
	return summarizeGroup(merged)
}

// summarizeGroup は、集計を、レポートに出す形にする。
func summarizeGroup(source *group) GroupSummary {
	summary := GroupSummary{
		Requests:     source.requests,
		Succeeded:    source.succeeded,
		Failed:       source.requests - source.succeeded,
		StatusCounts: stringKeys(source.statusCounts),
		StatusRatios: map[string]float64{},
		ErrorKinds:   map[string]uint64{},
		Latency: LatencyMillis{
			Min:  toMillis(source.latency.Min()),
			Mean: toMillis(source.latency.Mean()),
			P50:  toMillis(source.latency.Percentile(50)),
			P90:  toMillis(source.latency.Percentile(90)),
			P95:  toMillis(source.latency.Percentile(95)),
			P99:  toMillis(source.latency.Percentile(99)),
			P999: toMillis(source.latency.Percentile(99.9)),
			Max:  toMillis(source.latency.Max()),
		},
	}
	for kind, count := range source.errorKinds {
		summary.ErrorKinds[kind] = count
	}
	if source.requests > 0 {
		summary.SuccessRate = float64(source.succeeded) / float64(source.requests)
		for status, count := range summary.StatusCounts {
			summary.StatusRatios[status] = float64(count) / float64(source.requests)
		}
	}
	return summary
}

// stringKeys は、ステータスコードをキーにした件数を、JSON にしやすい文字列のキーに変える。
func stringKeys(counts map[int]uint64) map[string]uint64 {
	converted := make(map[string]uint64, len(counts))
	for status, count := range counts {
		converted[strconv.Itoa(status)] = count
	}
	return converted
}

func toMillis(duration time.Duration) float64 {
	return float64(duration) / float64(time.Millisecond)
}
