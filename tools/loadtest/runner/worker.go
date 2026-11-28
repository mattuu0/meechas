package runner

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/meecha/loadtest/config"
	"github.com/meecha/loadtest/identity"
	"github.com/meecha/loadtest/metrics"
	"github.com/meecha/loadtest/sim"
	"github.com/meecha/loadtest/target"
	"github.com/meecha/loadtest/world"
)

// 子プロセス（loadtest worker）と、親プロセスの間は、標準入出力で、1 行 1 件の JSON をやり取りする。
//
//	親 → 子（標準入力）: init（最初に 1 回）、start（ユーザーを動かし始める）、stop（止めて、終わる）
//	子 → 親（標準出力）: ready（準備ができた）、chunks（1 秒ごとの結果）、done（止まった）

// command は、親から子への命令。
type command struct {
	Name string `json:"name"` // init / start / stop

	// init
	Snapshot *config.Snapshot `json:"snapshot,omitempty"`
	Index    int              `json:"index,omitempty"` // 何番目の子プロセスか
	From     int              `json:"from,omitempty"`  // このプロセスが担当する、ユーザーの範囲 [From, To)
	To       int              `json:"to,omitempty"`

	// start（From 〜 To は、動かし始めるユーザーの範囲。init の範囲の中）
	RampUpNanos       int64 `json:"ramp_up_nanos,omitempty"`
	LoadStartUnixNano int64 `json:"load_start_unix_nano,omitempty"`
}

// message は、子から親へのメッセージ。
type message struct {
	Type   string          `json:"type"` // ready / chunks / done / error
	Active int             `json:"active,omitempty"`
	Chunks []metrics.Chunk `json:"chunks,omitempty"`
	Error  string          `json:"error,omitempty"`
}

// RunWorker は、子プロセスの本体。親の命令に従って、担当のユーザーを動かし、結果を 1 秒ごとに送る。
func RunWorker(input io.Reader, output io.Writer) error {
	decoder := json.NewDecoder(bufio.NewReader(input))
	var writeMutex sync.Mutex
	send := func(value message) {
		writeMutex.Lock()
		defer writeMutex.Unlock()
		_ = json.NewEncoder(output).Encode(value)
	}
	fail := func(err error) error {
		send(message{Type: "error", Error: err.Error()})
		return err
	}

	// ---- init ----
	var initial command
	if err := decoder.Decode(&initial); err != nil || initial.Name != "init" || initial.Snapshot == nil {
		return fmt.Errorf("最初の命令（init）を読み取れません: %v", err)
	}
	settings, err := initial.Snapshot.ToConfig()
	if err != nil {
		return fail(err)
	}
	privateKey, err := identity.LoadPrivateKey(settings.PrivateKeyPath)
	if err != nil {
		return fail(err)
	}
	tokens := identity.NewTokenSource(identity.NewTokenSigner(privateKey, settings.Issuer, settings.Audience, settings.TokenTTL))
	client := target.NewClient(settings.Target, tokens, settings.RequestTimeout, initial.To-initial.From, settings.ClientIPHeader)
	defer client.Close()

	plan := world.PlanFor(settings)
	collector := metrics.NewCollector()
	users := buildVirtualUsers(settings, plan, client, collector, initial.From, initial.To)

	// 担当のユーザーのトークンを、先に作っておく（負荷が始まってから、署名で遅れないように）。
	userIDs := make([]string, 0, len(users))
	for index := initial.From; index < initial.To; index++ {
		userIDs = append(userIDs, plan.Profiles[index].User.ID)
	}
	if err := tokens.Warm(userIDs); err != nil {
		return fail(err)
	}
	send(message{Type: "ready"})

	// ---- 命令を受けながら、1 秒ごとに結果を送る ----
	var fleet sim.Fleet
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	rng := rand.New(rand.NewPCG(uint64(settings.Seed), uint64(1000+initial.Index)))

	started := false
	stopReporting := make(chan struct{})
	var reporting sync.WaitGroup
	report := func() {
		send(message{Type: "chunks", Active: fleet.Active(), Chunks: collector.Drain(collector.CurrentSecond())})
	}

	for {
		var next command
		if err := decoder.Decode(&next); err != nil {
			break // 親が、いなくなった（標準入力が閉じた）。止まる。
		}
		if next.Name == "stop" {
			break
		}
		if next.Name != "start" {
			continue
		}

		if !started {
			collector.SetStart(time.Unix(0, next.LoadStartUnixNano))
			started = true
			reporting.Add(1)
			go func() {
				defer reporting.Done()
				ticker := time.NewTicker(time.Second)
				defer ticker.Stop()
				for {
					select {
					case <-ticker.C:
						report()
					case <-stopReporting:
						return
					}
				}
			}()
		}
		fleet.Start(ctx, users[next.From-initial.From:next.To-initial.From], time.Duration(next.RampUpNanos), settings.Interval, rng)
	}

	// ---- 止める ----
	cancel()
	fleet.Wait()
	close(stopReporting)
	reporting.Wait()
	send(message{Type: "chunks", Chunks: collector.DrainAll()})
	send(message{Type: "done"})
	return nil
}
