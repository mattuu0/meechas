package metrics

import (
	"sync"
	"time"
)

// このファイルは、複数のプロセスで負荷をかけるときの、結果の受け渡しを扱う。
//
// 子プロセスは、Collector に結果を記録し、1 秒ごとに、終わった秒の分を Chunk にして、親へ送る。
// 親は、Recorder.Apply で、Chunk を、自分の集計に足し合わせる。
// 足し合わせるだけなので、同じ秒の Chunk が、何回かに分かれて届いても、問題ない。

// Chunk は、「ある 1 秒の、ある種類のリクエスト」の集計。子プロセスから親へ送る。
type Chunk struct {
	Second    int    `json:"second"`
	Operation string `json:"operation"`

	Requests     uint64            `json:"requests"`
	Succeeded    uint64            `json:"succeeded"`
	StatusCounts map[int]uint64    `json:"status_counts,omitempty"`
	ErrorKinds   map[string]uint64 `json:"error_kinds,omitempty"`
	Latency      HistogramData     `json:"latency"`
	Location     ChunkLocation     `json:"location"`
}

// ChunkLocation は、Chunk に含まれる、位置情報の更新のレスポンスの内容の合計。
type ChunkLocation struct {
	Responses     uint64 `json:"responses"`
	NotShared     uint64 `json:"not_shared"`
	FriendsTotal  uint64 `json:"friends_total"`
	MaxFriends    int    `json:"max_friends"`
	ResponsesWith uint64 `json:"responses_with"`
}

// HistogramData は、ヒストグラムを、受け渡しできる形にしたもの（0 でない区間だけ）。
type HistogramData struct {
	Buckets   map[int]uint64 `json:"buckets,omitempty"`
	Total     uint64         `json:"total"`
	SumMicros float64        `json:"sum_micros"`
	MinMicros float64        `json:"min_micros"`
	MaxMicros float64        `json:"max_micros"`
}

func (histogram *Histogram) export() HistogramData {
	data := HistogramData{Buckets: map[int]uint64{}, Total: histogram.total, SumMicros: histogram.sumMicros,
		MinMicros: histogram.minMicros, MaxMicros: histogram.maxMicros}
	for index, count := range histogram.counts {
		if count > 0 {
			data.Buckets[index] = count
		}
	}
	return data
}

func (histogram *Histogram) mergeData(data HistogramData) {
	if data.Total == 0 {
		return
	}
	if histogram.total == 0 || data.MinMicros < histogram.minMicros {
		histogram.minMicros = data.MinMicros
	}
	histogram.maxMicros = max(histogram.maxMicros, data.MaxMicros)
	histogram.total += data.Total
	histogram.sumMicros += data.SumMicros
	for index, count := range data.Buckets {
		if index >= 0 && index < len(histogram.counts) {
			histogram.counts[index] += count
		}
	}
}

// Collector は、子プロセスで、結果を記録して、秒ごとの Chunk にまとめる。複数の goroutine から同時に呼んでよい。
type Collector struct {
	mutex sync.Mutex
	start time.Time
	cells map[int]map[string]*collectorCell // 秒 → 種類 → 集計
}

type collectorCell struct {
	group    *group
	location locationTotals
}

// NewCollector は、空の Collector を作る。時系列の 0 秒は、SetStart で決める。
func NewCollector() *Collector {
	return &Collector{cells: map[int]map[string]*collectorCell{}}
}

// SetStart は、時系列の 0 秒（親の、負荷の開始時刻）を決める。結果を記録する前に呼ぶ。
func (collector *Collector) SetStart(start time.Time) {
	collector.mutex.Lock()
	defer collector.mutex.Unlock()
	collector.start = start
}

// CurrentSecond は、いま、開始から何秒目かを返す。
func (collector *Collector) CurrentSecond() int {
	collector.mutex.Lock()
	defer collector.mutex.Unlock()
	return max(0, int(time.Since(collector.start).Seconds()))
}

// Record は、リクエスト 1 回分の結果を記録する。
func (collector *Collector) Record(result Result) {
	collector.mutex.Lock()
	defer collector.mutex.Unlock()

	second := max(0, int(result.At.Sub(collector.start).Seconds()))
	operations := collector.cells[second]
	if operations == nil {
		operations = map[string]*collectorCell{}
		collector.cells[second] = operations
	}
	cell := operations[result.Operation]
	if cell == nil {
		cell = &collectorCell{group: newGroup()}
		operations[result.Operation] = cell
	}

	cell.group.add(result)
	if result.Location != nil {
		cell.location.add(*result.Location)
	}
}

// Drain は、beforeSecond より前の秒の集計を、Chunk にして取り出す（取り出した分は、消える）。
func (collector *Collector) Drain(beforeSecond int) []Chunk {
	collector.mutex.Lock()
	defer collector.mutex.Unlock()

	var chunks []Chunk
	for second, operations := range collector.cells {
		if second >= beforeSecond {
			continue
		}
		for operation, cell := range operations {
			chunks = append(chunks, Chunk{
				Second: second, Operation: operation,
				Requests: cell.group.requests, Succeeded: cell.group.succeeded,
				StatusCounts: cell.group.statusCounts, ErrorKinds: cell.group.errorKinds,
				Latency: cell.group.latency.export(),
				Location: ChunkLocation{Responses: cell.location.responses, NotShared: cell.location.notShared,
					FriendsTotal: cell.location.friendsTotal, MaxFriends: cell.location.maxFriends, ResponsesWith: cell.location.responsesWith},
			})
		}
		delete(collector.cells, second)
	}
	return chunks
}

// DrainAll は、残りのすべての集計を、取り出す。
func (collector *Collector) DrainAll() []Chunk {
	return collector.Drain(int(^uint(0) >> 1))
}

// Apply は、子プロセスから届いた Chunk を、この集計に足し合わせる。
func (recorder *Recorder) Apply(chunk Chunk) {
	incoming := newGroup()
	incoming.requests, incoming.succeeded = chunk.Requests, chunk.Succeeded
	for status, count := range chunk.StatusCounts {
		incoming.statusCounts[status] = count
	}
	for kind, count := range chunk.ErrorKinds {
		incoming.errorKinds[kind] = count
	}
	incoming.latency.mergeData(chunk.Latency)

	recorder.mutex.Lock()
	defer recorder.mutex.Unlock()

	recorder.overall.merge(incoming)

	operation, found := recorder.byOperation[chunk.Operation]
	if !found {
		operation = newGroup()
		recorder.byOperation[chunk.Operation] = operation
	}
	operation.merge(incoming)

	for len(recorder.bySecond) <= chunk.Second {
		recorder.bySecond = append(recorder.bySecond, nil)
	}
	if recorder.bySecond[chunk.Second] == nil {
		recorder.bySecond[chunk.Second] = newGroup()
	}
	recorder.bySecond[chunk.Second].merge(incoming)

	location := &recorder.location
	location.responses += chunk.Location.Responses
	location.notShared += chunk.Location.NotShared
	location.friendsTotal += chunk.Location.FriendsTotal
	location.maxFriends = max(location.maxFriends, chunk.Location.MaxFriends)
	location.responsesWith += chunk.Location.ResponsesWith
}

// add は、位置情報の更新のレスポンスの内容を、合計に足す。
func (totals *locationTotals) add(info LocationInfo) {
	totals.responses++
	totals.friendsTotal += uint64(info.NearbyFriends)
	totals.maxFriends = max(totals.maxFriends, info.NearbyFriends)
	if !info.Shared {
		totals.notShared++
	}
	if info.NearbyFriends > 0 {
		totals.responsesWith++
	}
}
