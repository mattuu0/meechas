package world

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/meecha/loadtest/metrics"
	"github.com/meecha/loadtest/target"
)

// StageProgress は、事前準備の 1 つの段階（ユーザー登録など）の進み具合。
type StageProgress struct {
	Name string `json:"name"`

	// Total は、この段階でやることの数。
	Total int `json:"total"`

	// Succeeded は、新しく作れた数。
	Succeeded int `json:"succeeded"`

	// AlreadyDone は、すでに作ってあった数（同じ種で再実行したとき）。
	AlreadyDone int `json:"already_done"`

	// Failed は、失敗した数。
	Failed int `json:"failed"`
}

// Done は、処理が終わった数（成功、作成済み、失敗の合計）を返す。
func (stage StageProgress) Done() int {
	return stage.Succeeded + stage.AlreadyDone + stage.Failed
}

// Progress は、事前準備全体の進み具合。複数の goroutine から同時に更新・参照してよい。
type Progress struct {
	mutex  sync.Mutex
	stages []StageProgress
}

// NewProgress は、段階の名前と、やることの数から、進み具合の記録を作る。
func NewProgress() *Progress {
	return &Progress{}
}

// begin は、新しい段階を始める。
func (progress *Progress) begin(name string, total int) int {
	progress.mutex.Lock()
	defer progress.mutex.Unlock()
	progress.stages = append(progress.stages, StageProgress{Name: name, Total: total})
	return len(progress.stages) - 1
}

type outcome int

const (
	outcomeSucceeded outcome = iota
	outcomeAlreadyDone
	outcomeFailed
)

func (progress *Progress) add(stage int, result outcome) {
	progress.addCount(stage, result, 1)
}

// addCount は、結果を、count 件分まとめて数える（DB へのまとめて書き込みで使う）。
func (progress *Progress) addCount(stage int, result outcome, count int) {
	progress.mutex.Lock()
	defer progress.mutex.Unlock()
	switch result {
	case outcomeSucceeded:
		progress.stages[stage].Succeeded += count
	case outcomeAlreadyDone:
		progress.stages[stage].AlreadyDone += count
	default:
		progress.stages[stage].Failed += count
	}
}

// Snapshot は、ここまでの進み具合のコピーを返す。
func (progress *Progress) Snapshot() []StageProgress {
	progress.mutex.Lock()
	defer progress.mutex.Unlock()
	return append([]StageProgress{}, progress.stages...)
}

// SetupReport は、事前準備の結果。
type SetupReport struct {
	Stages          []StageProgress `json:"stages"`
	DurationSeconds float64         `json:"duration_seconds"`
	FailureRatio    float64         `json:"failure_ratio"`

	// Requests は、事前準備で送ったリクエストの集計（ステータスコードの内訳など）。
	Requests metrics.Summary `json:"requests"`
}

// Setup は、設計図の内容を、対象の backend に登録する。
//
//  1. ユーザーの登録（プロフィール）
//  2. 通知距離とプライベート範囲の設定
//  3. フレンド関係（申請を送る → 相手が承認する）
//
// 同じ種で再実行すると、すでに登録済みのものは「作成済み」として扱い、失敗にしない。
// ctx がキャンセルされたら、残りの処理を打ち切る。
func Setup(ctx context.Context, client *target.Client, plan Plan, concurrency int, progress *Progress, recorder *metrics.Recorder) SetupReport {
	startedAt := time.Now()

	// 1. ユーザーの登録
	stage := progress.begin("ユーザー登録", len(plan.Profiles))
	forEach(ctx, len(plan.Profiles), concurrency, func(index int) {
		response := client.RegisterUser(ctx, plan.Profiles[index].User)
		recorder.Record(response.Metric())
		// 201 = 登録した、409 = すでに登録済み
		progress.add(stage, classify(response, http.StatusCreated, http.StatusConflict))
	})

	// 2. 設定（通知距離、プライベート範囲）
	settingCount := 0
	for _, profile := range plan.Profiles {
		if profile.RadiusMeters > 0 || profile.PrivateArea != nil {
			settingCount++
		}
	}
	stage = progress.begin("通知距離・プライベート範囲の設定", settingCount)
	configured := make([]Profile, 0, settingCount)
	for _, profile := range plan.Profiles {
		if profile.RadiusMeters > 0 || profile.PrivateArea != nil {
			configured = append(configured, profile)
		}
	}
	forEach(ctx, len(configured), concurrency, func(index int) {
		profile := configured[index]
		result := outcomeSucceeded
		if profile.RadiusMeters > 0 {
			response := client.UpdateRadius(ctx, profile.User.ID, profile.RadiusMeters)
			recorder.Record(response.Metric())
			result = worse(result, classify(response, http.StatusOK))
		}
		if profile.PrivateArea != nil {
			response := client.ReplaceIgnoreAreas(ctx, profile.User.ID, []target.IgnoreArea{{
				Name:         "loadtest",
				Latitude:     profile.PrivateArea.Center.Latitude,
				Longitude:    profile.PrivateArea.Center.Longitude,
				RadiusMeters: profile.PrivateArea.RadiusMeters,
			}})
			recorder.Record(response.Metric())
			result = worse(result, classify(response, http.StatusOK))
		}
		progress.add(stage, result)
	})

	// 3. フレンド関係（送信 → 承認 を 1 組ずつ）
	stage = progress.begin("フレンド関係の作成", len(plan.Edges))
	forEach(ctx, len(plan.Edges), concurrency, func(index int) {
		edge := plan.Edges[index]
		requester := plan.Profiles[edge.Requester].User
		accepter := plan.Profiles[edge.Accepter].User

		// 204 = 送れた、409 = すでに申請中・フレンド
		send := client.SendFriendRequest(ctx, requester.ID, accepter.ID)
		recorder.Record(send.Metric())
		result := classify(send, http.StatusNoContent, http.StatusConflict)

		// 204 = 承認した、404 = 承認する申請がない（すでに承認済み）
		accept := client.AcceptFriendRequest(ctx, accepter.ID, requester.ID)
		recorder.Record(accept.Metric())
		result = worse(result, classify(accept, http.StatusNoContent, http.StatusNotFound))

		progress.add(stage, result)
	})

	report := SetupReport{
		Stages:          progress.Snapshot(),
		DurationSeconds: time.Since(startedAt).Seconds(),
	}
	report.Requests = recorder.Summary(time.Since(startedAt))
	report.FailureRatio = failureRatio(report.Stages)
	return report
}

// failureRatio は、事前準備全体の、処理した数に対する、失敗の割合を返す。
// 途中で打ち切ったときも、そこまでの結果で、意味のある値になる。
func failureRatio(stages []StageProgress) float64 {
	done, failed := Totals(stages)
	if done == 0 {
		return 0
	}
	return float64(failed) / float64(done)
}

// Totals は、事前準備全体で、処理した数と、そのうちの失敗の数を返す。
func Totals(stages []StageProgress) (done int, failed int) {
	for _, stage := range stages {
		done += stage.Done()
		failed += stage.Failed
	}
	return done, failed
}

// classify は、レスポンスの結果を、「新しく作れた」「作成済み」「失敗」に分ける。
// created は新しく作れたときのステータス、alreadyDone は作成済みのときのステータス。
func classify(response target.Response, created int, alreadyDone ...int) outcome {
	if response.ErrorKind != "" {
		return outcomeFailed
	}
	if response.Status == created {
		return outcomeSucceeded
	}
	for _, status := range alreadyDone {
		if response.Status == status {
			return outcomeAlreadyDone
		}
	}
	return outcomeFailed
}

// worse は、2 つの結果のうち、悪い方を返す（失敗 > 作成済み > 成功）。
func worse(first outcome, second outcome) outcome {
	return max(first, second)
}

// forEach は、0 から count-1 までの番号について、最大 concurrency 並列で work を実行する。
// ctx がキャンセルされたら、残りの番号は実行しない。
func forEach(ctx context.Context, count int, concurrency int, work func(index int)) {
	indexes := make(chan int)
	var waitGroup sync.WaitGroup

	for worker := 0; worker < min(concurrency, max(count, 1)); worker++ {
		waitGroup.Add(1)
		go func() {
			defer waitGroup.Done()
			for index := range indexes {
				work(index)
			}
		}()
	}

	for index := 0; index < count; index++ {
		select {
		case indexes <- index:
		case <-ctx.Done():
			close(indexes)
			waitGroup.Wait()
			return
		}
	}
	close(indexes)
	waitGroup.Wait()
}
