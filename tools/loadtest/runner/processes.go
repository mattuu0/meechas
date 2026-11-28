package runner

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
	"time"

	"github.com/meecha/loadtest/config"
	"github.com/meecha/loadtest/metrics"
)

const (
	// workerReadyTimeout は、子プロセスの準備（設計図の作成、トークンの作成）を、待つ最大の時間。
	workerReadyTimeout = 3 * time.Minute

	// workerLag は、子プロセスの結果が、親に届くまでの、遅れの目安（1 秒ごとに送るため）。
	workerLag = 2 * time.Second
)

// processFleet は、ユーザーを、複数の子プロセス（loadtest worker）に分けて動かす。
//
// 1 つの子プロセスが担当するユーザーは、config.UsersPerProcess() 人（1 プロセスの件数の上限から決まる）。
// 子プロセスは、先にすべて起動して、準備を済ませておく。ユーザーが増えて、前のプロセスの担当が埋まるたびに、
// 次のプロセスのユーザーが、動き始める（人数を増やすモードで、プロセスが 1 つずつ増えていく）。
type processFleet struct {
	settings   config.Config
	perProcess int
	children   []*childProcess

	recorder          atomic.Pointer[metrics.Recorder]
	loadStartUnixNano atomic.Int64

	failOnce sync.Once
	failed   chan struct{}
	failure  error
}

// childProcess は、子プロセス 1 つ分。
type childProcess struct {
	index    int
	from, to int // 担当するユーザーの範囲 [from, to)

	command *exec.Cmd
	stdin   io.WriteCloser
	writeMu sync.Mutex

	ready    chan struct{}
	done     chan struct{}
	doneOnce sync.Once
	active   atomic.Int64
	stderr   *tailBuffer
}

// startProcessFleet は、必要な数の子プロセスを起動して、すべての準備が終わるまで待つ。
func startProcessFleet(ctx context.Context, settings config.Config) (*processFleet, error) {
	executable, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("実行ファイルのパスを取得できません: %w", err)
	}

	fleet := &processFleet{settings: settings, perProcess: settings.UsersPerProcess(), failed: make(chan struct{})}
	snapshot := settings.Snapshot()

	for index := 0; index < settings.ProcessCount(); index++ {
		child := &childProcess{
			index: index, from: index * fleet.perProcess, to: min((index+1)*fleet.perProcess, settings.Users),
			ready: make(chan struct{}), done: make(chan struct{}), stderr: &tailBuffer{},
		}
		child.command = exec.Command(executable, "worker")
		child.command.Stderr = child.stderr
		if child.stdin, err = child.command.StdinPipe(); err != nil {
			fleet.Kill()
			return nil, err
		}
		stdout, err := child.command.StdoutPipe()
		if err != nil {
			fleet.Kill()
			return nil, err
		}
		if err := child.command.Start(); err != nil {
			fleet.Kill()
			return nil, fmt.Errorf("子プロセスを起動できません: %w", err)
		}
		fleet.children = append(fleet.children, child)

		go fleet.read(child, stdout)
		if err := child.send(command{Name: "init", Snapshot: &snapshot, Index: index, From: child.from, To: child.to}); err != nil {
			fleet.Kill()
			return nil, err
		}
	}

	// すべての子プロセスの準備を待つ。
	timeout := time.After(workerReadyTimeout)
	for _, child := range fleet.children {
		select {
		case <-child.ready:
		case <-fleet.failed:
			fleet.Kill()
			return nil, fleet.failure
		case <-ctx.Done():
			fleet.Kill()
			return nil, errors.New("子プロセスの準備の途中で中断されました")
		case <-timeout:
			fleet.Kill()
			return nil, fmt.Errorf("子プロセスの準備が %s たっても終わりません", workerReadyTimeout)
		}
	}
	return fleet, nil
}

// send は、子プロセスに命令を送る。
func (child *childProcess) send(value command) error {
	child.writeMu.Lock()
	defer child.writeMu.Unlock()
	return json.NewEncoder(child.stdin).Encode(value)
}

// read は、子プロセスの標準出力を読み続けて、結果を、親の集計に足し合わせる。
func (fleet *processFleet) read(child *childProcess, stdout io.Reader) {
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 1024*1024), 64*1024*1024)

	for scanner.Scan() {
		var received message
		if err := json.Unmarshal(scanner.Bytes(), &received); err != nil {
			continue
		}
		switch received.Type {
		case "ready":
			close(child.ready)
		case "chunks":
			child.active.Store(int64(received.Active))
			if recorder := fleet.recorder.Load(); recorder != nil {
				for _, chunk := range received.Chunks {
					recorder.Apply(chunk)
				}
			}
		case "error":
			fleet.fail(fmt.Errorf("子プロセス %d: %s", child.index, received.Error))
		case "done":
			child.doneOnce.Do(func() { close(child.done) })
		}
	}

	// 標準出力が閉じた。done を受け取る前なら、予期しない終了。
	select {
	case <-child.done:
	default:
		fleet.fail(fmt.Errorf("子プロセス %d が、途中で終了しました: %s", child.index, child.stderr.String()))
		child.doneOnce.Do(func() { close(child.done) })
	}
}

func (fleet *processFleet) fail(err error) {
	fleet.failOnce.Do(func() {
		fleet.failure = err
		close(fleet.failed)
	})
}

// Attach は、結果の足し合わせ先（親の集計）と、負荷の開始時刻（時系列の 0 秒）を決める。Start の前に呼ぶ。
func (fleet *processFleet) Attach(recorder *metrics.Recorder, loadStart time.Time) {
	fleet.loadStartUnixNano.Store(loadStart.UnixNano())
	fleet.recorder.Store(recorder)
}

// Failed は、子プロセスの失敗があったときに閉じられる。
func (fleet *processFleet) Failed() <-chan struct{} { return fleet.failed }

// Err は、子プロセスの失敗の内容を返す（なければ nil）。
func (fleet *processFleet) Err() error {
	select {
	case <-fleet.failed:
		return fleet.failure
	default:
		return nil
	}
}

func (fleet *processFleet) Start(from int, to int, rampUp time.Duration) error {
	for _, child := range fleet.children {
		low, high := max(from, child.from), min(to, child.to)
		if low >= high {
			continue
		}
		err := child.send(command{Name: "start", From: low, To: high, RampUpNanos: int64(rampUp), LoadStartUnixNano: fleet.loadStartUnixNano.Load()})
		if err != nil {
			return fmt.Errorf("子プロセス %d に命令を送れません: %w", child.index, err)
		}
	}
	return nil
}

func (fleet *processFleet) Active() int {
	total := 0
	for _, child := range fleet.children {
		total += int(child.active.Load())
	}
	return total
}

func (fleet *processFleet) Lag() time.Duration { return workerLag }

// Stop は、全員に止まるよう伝えて、最後の結果が届くまで待つ。
func (fleet *processFleet) Stop() error {
	for _, child := range fleet.children {
		_ = child.send(command{Name: "stop"})
		_ = child.stdin.Close()
	}

	timeout := time.After(fleet.settings.RequestTimeout + 15*time.Second)
	for _, child := range fleet.children {
		select {
		case <-child.done:
		case <-timeout:
			fleet.fail(fmt.Errorf("子プロセス %d が、時間内に止まりませんでした", child.index))
		}
	}
	fleet.Kill()
	return fleet.Err()
}

// Kill は、まだ動いている子プロセスを、すべて終了させる（すでに終わっていてもよい）。
func (fleet *processFleet) Kill() {
	for _, child := range fleet.children {
		if child.command.Process != nil {
			_ = child.command.Process.Kill()
		}
		_ = child.command.Wait()
	}
}

// tailBuffer は、書き込まれた内容の、最後の部分だけを覚えておく（子プロセスの、エラー出力の記録用）。
type tailBuffer struct {
	mutex sync.Mutex
	text  []byte
}

const tailBufferSize = 4096

func (buffer *tailBuffer) Write(data []byte) (int, error) {
	buffer.mutex.Lock()
	defer buffer.mutex.Unlock()
	buffer.text = append(buffer.text, data...)
	if len(buffer.text) > tailBufferSize {
		buffer.text = buffer.text[len(buffer.text)-tailBufferSize:]
	}
	return len(data), nil
}

func (buffer *tailBuffer) String() string {
	buffer.mutex.Lock()
	defer buffer.mutex.Unlock()
	return string(buffer.text)
}
