package sim

import (
	"context"
	"math/rand/v2"
	"sync"
	"sync/atomic"
	"time"

	"github.com/meecha/loadtest/metrics"
	"github.com/meecha/loadtest/target"
	"github.com/meecha/loadtest/world"
)

// Recorder は、リクエストの結果の記録先。metrics.Recorder（このプロセスで集計）も、
// metrics.Collector（子プロセスで集めて、親へ送る）も、これを満たす。
type Recorder interface {
	Record(result metrics.Result)
}

// UserSettings は、仮想ユーザーの動かし方の設定。
type UserSettings struct {
	// Interval は、位置情報を送る間隔。
	Interval time.Duration

	// ExtraRequestRatio は、位置情報を送るたびに、一覧の取得などを追加で行う確率（0〜1）。
	ExtraRequestRatio float64
}

// VirtualUser は、実際のアプリのように、動きながら位置情報を送り続ける、モックユーザー 1 人分。
type VirtualUser struct {
	profile  world.Profile
	walker   *Walker
	client   *target.Client
	recorder Recorder
	settings UserSettings
	rng      *rand.Rand
}

// NewVirtualUser は VirtualUser を作る。
func NewVirtualUser(profile world.Profile, walker *Walker, client *target.Client, recorder Recorder, settings UserSettings, rng *rand.Rand) *VirtualUser {
	return &VirtualUser{
		profile:  profile,
		walker:   walker,
		client:   client,
		recorder: recorder,
		settings: settings,
		rng:      rng,
	}
}

// Run は、ctx がキャンセルされるまで、一定間隔で動き続ける。
//
// 1 回の送信が、間隔より長くかかったときは、実際のアプリと同じく、その間の送信は飛ばす
// （前の応答を待ってから次を送る）。そのため、サーバーが遅くなると、実際に送れる回数が減る。
func (user *VirtualUser) Run(ctx context.Context) {
	ticker := time.NewTicker(user.settings.Interval)
	defer ticker.Stop()

	lastStep := time.Now()
	for {
		// 応答が遅くて、ティックが溜まっているときは、select がティックを選んでしまうことがある。
		// 終了の合図を、必ず先に確認する。
		if ctx.Err() != nil {
			return
		}

		now := time.Now()
		user.walker.Step(now.Sub(lastStep))
		lastStep = now

		user.sendLocation(ctx)
		if user.rng.Float64() < user.settings.ExtraRequestRatio {
			user.readSomething(ctx)
		}

		select {
		case <-ticker.C:
		case <-ctx.Done():
			return
		}
	}
}

func (user *VirtualUser) sendLocation(ctx context.Context) {
	position := user.walker.Position()
	user.recorder.Record(user.client.PostLocation(ctx, user.profile.User.ID, position.Latitude, position.Longitude))
}

func (user *VirtualUser) readSomething(ctx context.Context) {
	operation := target.ReadOperation(user.rng.IntN(target.ReadOperationCount))
	user.recorder.Record(user.client.Read(ctx, user.profile.User.ID, operation).Metric())
}

// Fleet は、全ユーザーをまとめて動かす。
type Fleet struct {
	waitGroup sync.WaitGroup
	active    atomic.Int64
}

// Start は、全ユーザーを動かし始める。
//
// 全員が同時に始まらないよう、各ユーザーの開始を rampUp の間にばらけさせ、
// さらに、送信のタイミングが全員で揃わないよう、最初の 1 回目をランダムにずらす。
func (fleet *Fleet) Start(ctx context.Context, users []*VirtualUser, rampUp time.Duration, interval time.Duration, rng *rand.Rand) {
	for index, user := range users {
		rampDelay := time.Duration(float64(rampUp) * float64(index) / float64(len(users)))
		phase := time.Duration(rng.Float64() * float64(interval))

		fleet.waitGroup.Add(1)
		go func() {
			defer fleet.waitGroup.Done()

			select {
			case <-time.After(rampDelay + phase):
			case <-ctx.Done():
				return
			}

			// 動き始めたユーザーだけを、動いているユーザーとして数える。
			fleet.active.Add(1)
			defer fleet.active.Add(-1)
			user.Run(ctx)
		}()
	}
}

// Wait は、全ユーザーが止まるまで待つ。
func (fleet *Fleet) Wait() {
	fleet.waitGroup.Wait()
}

// Active は、いま動いているユーザーの数を返す。
func (fleet *Fleet) Active() int {
	return int(fleet.active.Load())
}
