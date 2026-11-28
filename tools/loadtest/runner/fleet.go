package runner

import (
	"context"
	"math/rand/v2"
	"time"

	"github.com/meecha/loadtest/config"
	"github.com/meecha/loadtest/geo"
	"github.com/meecha/loadtest/sim"
	"github.com/meecha/loadtest/target"
	"github.com/meecha/loadtest/world"
)

// loadFleet は、負荷をかける、ユーザー全員の集まり。
// このプロセスだけで動かす localFleet と、複数の子プロセスに分けて動かす processFleet がある。
type loadFleet interface {
	// Start は、ユーザー [from, to)（設計図の番号）を、rampUp の間に、少しずつ動かし始める。
	Start(from int, to int, rampUp time.Duration) error

	// Active は、いま動いているユーザーの数を返す。
	Active() int

	// Lag は、結果が、記録されるまでの、遅れの目安。子プロセスの結果は、親に届くまで、少し遅れる。
	Lag() time.Duration

	// Stop は、全員を止めて、結果がすべて記録されるまで待つ。
	Stop() error
}

// buildVirtualUsers は、設計図のユーザー [from, to) に対応する、仮想ユーザーを作る。
func buildVirtualUsers(settings config.Config, plan world.Plan, client *target.Client, recorder sim.Recorder, from int, to int) []*sim.VirtualUser {
	center := geo.Point{Latitude: settings.CenterLatitude, Longitude: settings.CenterLongitude}

	users := make([]*sim.VirtualUser, 0, to-from)
	for index := from; index < to; index++ {
		profile := plan.Profiles[index]
		// ユーザーごとに別の乱数を持たせる（goroutine 間で乱数を共有しないため）。
		// 番号で決まるので、どのプロセスで作っても、同じ動きになる。
		userRNG := rand.New(rand.NewPCG(uint64(settings.Seed), uint64(100+index)))
		walker := sim.NewWalker(center, settings.AreaRadiusMeters, settings.SpeedMetersPerSecond, profile.EastMeters, profile.NorthMeters, userRNG)
		users = append(users, sim.NewVirtualUser(profile, walker, client, recorder, sim.UserSettings{
			Interval:          settings.Interval,
			ExtraRequestRatio: settings.ExtraRequestRatio,
		}, userRNG))
	}
	return users
}

// localFleet は、このプロセスの中だけで、ユーザーを動かす。
type localFleet struct {
	users    []*sim.VirtualUser
	interval time.Duration
	fleet    sim.Fleet
	rng      *rand.Rand
	ctx      context.Context
	cancel   context.CancelFunc
}

func newLocalFleet(users []*sim.VirtualUser, interval time.Duration, rng *rand.Rand) *localFleet {
	ctx, cancel := context.WithCancel(context.Background())
	return &localFleet{users: users, interval: interval, rng: rng, ctx: ctx, cancel: cancel}
}

func (local *localFleet) Start(from int, to int, rampUp time.Duration) error {
	local.fleet.Start(local.ctx, local.users[from:to], rampUp, local.interval, local.rng)
	return nil
}

func (local *localFleet) Active() int { return local.fleet.Active() }

func (local *localFleet) Lag() time.Duration { return 0 }

func (local *localFleet) Stop() error {
	local.cancel()
	local.fleet.Wait()
	return nil
}
