// Package runner は、負荷テスト 1 回分の実行（準備 → 負荷 → レポート作成）を管理する。
package runner

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/meecha/loadtest/config"
	"github.com/meecha/loadtest/identity"
	"github.com/meecha/loadtest/metrics"
	"github.com/meecha/loadtest/report"
	"github.com/meecha/loadtest/target"
	"github.com/meecha/loadtest/world"
)

// Phase は、実行の段階。
type Phase string

const (
	PhaseIdle      Phase = "idle"      // 開始前
	PhasePreparing Phase = "preparing" // 鍵の読み込み、疎通確認
	PhaseSetup     Phase = "setup"     // ユーザー・フレンド関係の登録
	PhaseLoad      Phase = "load"      // 負荷をかけている
	PhaseFinishing Phase = "finishing" // 負荷を止め、応答を待っている
	PhaseDone      Phase = "done"      // 完了（レポートを書き出した）
	PhaseFailed    Phase = "failed"    // 失敗
)

// recentSeconds は、Status に含める、直近の時系列の最大の長さ（秒）。
const recentSeconds = 600

// Status は、実行中の状態のスナップショット。画面（TUI や進捗の表示）が定期的に取得して使う。
type Status struct {
	Phase   Phase
	Message string

	// Setup は、事前準備の進み具合。
	Setup []world.StageProgress

	// Elapsed は、負荷をかけ始めてからの経過時間。
	Elapsed time.Duration

	// ActiveUsers は、いま動いている（位置情報を送っている）ユーザーの数。
	ActiveUsers int

	// OfferedRPS は、理論上かかる負荷（リクエスト/秒）。実際の値と比べる目安。
	OfferedRPS float64

	// Summary は、ここまでの集計。
	Summary metrics.Summary

	// Recent は、直近の 1 秒ごとの時系列（最大 recentSeconds 秒）。まだ終わっていない最新の 1 秒は含まない。
	Recent []metrics.SeriesPoint

	// StepUsers は、step のとき、いまの段階の人数。それ以外は 0。
	StepUsers int

	// Steps は、step のとき、ここまでに終えた段階ごとの結果。
	Steps []report.StepResult

	// ReportDir は、レポートの出力先（完了後）。
	ReportDir string
}

// Run は、負荷テスト 1 回分。Execute で実行し、Status で状態を取得する。
type Run struct {
	config config.Config

	mutex         sync.Mutex
	phase         Phase
	message       string
	progress      *world.Progress
	recorder      *metrics.Recorder
	fleet         loadFleet
	loadStartedAt time.Time
	loadEndedAt   time.Time
	reportDir     string
	stepUsers     int
	steps         []report.StepResult
}

// New は、設定から Run を作る。実行は Execute で行う。
func New(settings config.Config) *Run {
	return &Run{
		config:   settings.WithSeed(),
		phase:    PhaseIdle,
		progress: world.NewProgress(),
	}
}

// Config は、この実行の設定（乱数の種が決まったもの）を返す。
func (run *Run) Config() config.Config {
	return run.config
}

// Status は、いまの状態を返す。複数の goroutine から呼んでよい。
func (run *Run) Status() Status {
	run.mutex.Lock()
	phase, message := run.phase, run.message
	recorder, fleet := run.recorder, run.fleet
	loadStartedAt, loadEndedAt := run.loadStartedAt, run.loadEndedAt
	reportDir := run.reportDir
	stepUsers := run.stepUsers
	steps := append([]report.StepResult{}, run.steps...)
	run.mutex.Unlock()

	status := Status{
		Phase:      phase,
		Message:    message,
		Setup:      run.progress.Snapshot(),
		OfferedRPS: run.config.OfferedRequestsPerSecond(),
		StepUsers:  stepUsers,
		Steps:      steps,
		ReportDir:  reportDir,
	}
	if recorder == nil {
		return status
	}

	elapsed := time.Since(loadStartedAt)
	if !loadEndedAt.IsZero() {
		elapsed = loadEndedAt.Sub(loadStartedAt)
	}
	status.Elapsed = elapsed
	status.Summary = recorder.Summary(elapsed)
	if fleet != nil {
		status.ActiveUsers = fleet.Active()
	}

	// 子プロセスの結果は、少し遅れて届くので、その分は、まだ届いていない最新の秒として、含めない。
	lag := 0
	if fleet != nil {
		lag = int(fleet.Lag().Seconds())
	}
	currentSecond := int(elapsed.Seconds()) - lag
	status.Recent = recorder.SeriesBetween(currentSecond-recentSeconds, currentSecond)
	return status
}

// setStepUsers は、step のとき、いまの段階の人数を記録する。
func (run *Run) setStepUsers(users int) {
	run.mutex.Lock()
	defer run.mutex.Unlock()
	run.stepUsers = users
}

// addStep は、終えた段階の結果を記録する。
func (run *Run) addStep(result report.StepResult) {
	run.mutex.Lock()
	defer run.mutex.Unlock()
	run.steps = append(run.steps, result)
}

func (run *Run) setPhase(phase Phase, message string) {
	run.mutex.Lock()
	defer run.mutex.Unlock()
	run.phase = phase
	run.message = message
}

// Execute は、負荷テストを実行して、レポートを書き出す。
//
// ctx がキャンセルされたら（Ctrl+C など）、負荷を止めて、それまでの結果でレポートを作る。
// 途中で止めたレポートには、interrupted が付く。
func (run *Run) Execute(ctx context.Context) (*report.Report, error) {
	startedAt := time.Now()
	finalReport, err := run.execute(ctx, startedAt)
	if err != nil {
		run.setPhase(PhaseFailed, err.Error())
		return finalReport, err
	}
	run.setPhase(PhaseDone, "完了しました")
	return finalReport, nil
}

func (run *Run) execute(ctx context.Context, startedAt time.Time) (*report.Report, error) {
	settings := run.config

	// 乱数は、種が同じなら、同じユーザー・同じフレンド関係・同じ動きになるように、用途ごとに分ける。
	baseSeed := uint64(settings.Seed)
	fleetRNG := rand.New(rand.NewPCG(baseSeed, 2))

	// ---- 準備: 鍵の読み込み、クライアント、疎通確認 ----
	run.setPhase(PhasePreparing, "秘密鍵を読み込んでいます")
	privateKey, err := identity.LoadPrivateKey(settings.PrivateKeyPath)
	if err != nil {
		return nil, err
	}
	tokens := identity.NewTokenSource(identity.NewTokenSigner(privateKey, settings.Issuer, settings.Audience, settings.TokenTTL))
	client := target.NewClient(settings.Target, tokens, settings.RequestTimeout, settings.Users, settings.ClientIPHeader)
	defer client.Close()

	run.setPhase(PhasePreparing, "対象への疎通を確認しています")
	if err := client.Health(ctx); err != nil {
		return nil, fmt.Errorf("対象 %s に接続できません: %w", settings.Target, err)
	}

	plan := world.PlanFor(settings)

	// ---- 事前準備: ユーザー、設定、フレンド関係 ----
	run.setPhase(PhaseSetup, "ユーザーとフレンド関係を作っています")
	setupReport, err := run.setup(ctx, client, plan)
	if err != nil {
		return nil, err
	}

	// ---- 負荷の前の準備 ----
	// ユーザーが多いときは、複数の子プロセスに分けて動かす（1 プロセスの件数の上限は、-max-rps-per-process）。
	// 子プロセスは、先にすべて起動して、準備（設計図とトークンの作成）を済ませておく。
	var processes *processFleet
	if settings.ProcessCount() > 1 {
		run.setPhase(PhaseSetup, fmt.Sprintf("子プロセス %d 個を起動しています（1 プロセス %d 人まで）", settings.ProcessCount(), settings.UsersPerProcess()))
		processes, err = startProcessFleet(ctx, settings)
		if err != nil {
			return nil, err
		}
		defer processes.Kill()
	} else {
		// このプロセスだけで動かす。全員分のトークンを、並列で作っておく。
		run.setPhase(PhaseSetup, "全ユーザーのトークンを作っています")
		userIDs := make([]string, len(plan.Profiles))
		for index, profile := range plan.Profiles {
			userIDs[index] = profile.User.ID
		}
		if err := tokens.Warm(userIDs); err != nil {
			return nil, fmt.Errorf("トークンを作れません: %w", err)
		}
	}

	// ---- 負荷 ----
	loadStartedAt := time.Now()
	recorder := metrics.NewRecorder(loadStartedAt)

	var fleet loadFleet
	var failed <-chan struct{} // 子プロセスが失敗したときに閉じられる（このプロセスだけのときは nil で、何も起きない）
	if processes != nil {
		processes.Attach(recorder, loadStartedAt)
		fleet, failed = processes, processes.Failed()
	} else {
		users := buildVirtualUsers(settings, plan, client, recorder, 0, len(plan.Profiles))
		fleet = newLocalFleet(users, settings.Interval, fleetRNG)
	}
	run.mutex.Lock()
	run.recorder, run.fleet, run.loadStartedAt = recorder, fleet, loadStartedAt
	run.mutex.Unlock()
	run.setPhase(PhaseLoad, "負荷をかけています")

	var steps []report.StepResult
	interrupted := false
	if settings.Mode == config.ModeStep {
		// 人数を少しずつ増やして、限界を探す。
		steps, interrupted = run.runSteps(ctx, fleet, failed, recorder, loadStartedAt)
	} else if err := fleet.Start(0, len(plan.Profiles), settings.RampUp); err != nil {
		interrupted = true
	} else {
		// 決めた人数で、決めた時間、一定の負荷をかける。
		select {
		case <-time.After(settings.Duration):
		case <-ctx.Done():
			interrupted = true
		case <-failed:
			interrupted = true
		}
	}

	run.setPhase(PhaseFinishing, "負荷を止めて、応答を待っています")
	fleetErr := fleet.Stop()

	loadEndedAt := time.Now()
	run.mutex.Lock()
	run.loadEndedAt = loadEndedAt
	run.mutex.Unlock()

	// ---- レポート ----
	finalReport := report.Build(report.BuildInput{
		Config:       settings,
		RunID:        identity.NewRunID(settings.Seed),
		SetupStarted: startedAt,
		LoadStarted:  loadStartedAt,
		LoadEnded:    loadEndedAt,
		Interrupted:  interrupted,
		Setup:        setupReport,
		LoadRecorder: recorder,
		LoadElapsed:  loadEndedAt.Sub(loadStartedAt),
		Steps:        steps,
		Processes:    settings.ProcessCount(),
	})

	directory := filepath.Join(settings.OutputDir, fmt.Sprintf("%s-%s", loadStartedAt.Format("20060102-150405"), finalReport.Meta.RunID))
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return finalReport, fmt.Errorf("レポートの出力先を作れません: %w", err)
	}
	if err := report.WriteAll(directory, finalReport); err != nil {
		return finalReport, fmt.Errorf("レポートを書き出せません: %w", err)
	}
	run.mutex.Lock()
	run.reportDir = directory
	run.mutex.Unlock()

	// 子プロセスが失敗していたときは、そこまでの結果でレポートは作るが、エラーとしても伝える。
	return finalReport, fleetErr
}

// setup は、事前準備を行う。スナップショットが指定されていれば、あるときは復元（準備のスキップ）、
// ないときは、準備してから保存する。
func (run *Run) setup(ctx context.Context, client *target.Client, plan world.Plan) (world.SetupReport, error) {
	settings := run.config
	if settings.SnapshotFile == "" {
		return run.prepare(ctx, client, plan)
	}

	fingerprint := world.Fingerprint(settings)
	if world.SnapshotExists(settings.SnapshotFile) {
		run.setPhase(PhaseSetup, "スナップショットから復元しています（準備はスキップ）")
		report, err := world.RestoreSnapshot(ctx, settings.DatabaseURL, settings.SnapshotFile, fingerprint, run.progress)
		if ctx.Err() != nil {
			return report, errors.New("事前準備の途中で中断されました")
		}
		return report, err
	}

	report, err := run.prepare(ctx, client, plan)
	if err != nil {
		return report, err
	}
	run.setPhase(PhaseSetup, "スナップショットを保存しています")
	if err := world.WriteSnapshot(ctx, settings.DatabaseURL, settings.SnapshotFile, plan, fingerprint, run.progress); err != nil {
		return report, fmt.Errorf("スナップショットを保存できません: %w", err)
	}
	report.Stages = run.progress.Snapshot()
	return report, nil
}

// prepare は、設定された方法（API 経由、または DB に直接）で、ユーザーやフレンド関係を作る。
func (run *Run) prepare(ctx context.Context, client *target.Client, plan world.Plan) (world.SetupReport, error) {
	settings := run.config

	// DB に直接書き込む。API を通さないので、桁違いに速い。
	if settings.SetupMode == config.SetupDatabase {
		setupReport, err := world.SetupDatabase(ctx, settings.DatabaseURL, plan, run.progress)
		if ctx.Err() != nil {
			return setupReport, errors.New("事前準備の途中で中断されました")
		}
		return setupReport, err
	}

	// API 経由。対象や鍵の設定が間違っていると、準備の大半が失敗する。
	// 何万件も送り続けないよう、失敗が多いと分かった時点で、すぐ打ち切る。
	setupCtx, abortSetup := context.WithCancel(ctx)
	defer abortSetup()
	go run.abortSetupOnManyFailures(setupCtx, abortSetup)

	setupReport := world.Setup(setupCtx, client, plan, settings.SetupConcurrency, run.progress, metrics.NewRecorder(time.Now()))
	if ctx.Err() != nil {
		return setupReport, errors.New("事前準備の途中で中断されました")
	}
	if setupReport.FailureRatio > settings.MaxSetupFailureRatio {
		return setupReport, describeSetupFailure(setupReport, settings.MaxSetupFailureRatio)
	}
	return setupReport, nil
}

// minRequestsToJudge は、事前準備の失敗が多すぎるかを判断するのに必要な、最低限の処理数。
// 最初の数件だけで判断して、一時的な失敗で止めてしまうのを避ける。
const minRequestsToJudge = 50

// abortSetupOnManyFailures は、事前準備の失敗の割合を見張り、上限を超えたら abort を呼んで打ち切る。
// ctx が終わったら（事前準備が終わったら）止まる。
func (run *Run) abortSetupOnManyFailures(ctx context.Context, abort context.CancelFunc) {
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			done, failed := world.Totals(run.progress.Snapshot())
			if done >= minRequestsToJudge && float64(failed)/float64(done) > run.config.MaxSetupFailureRatio {
				abort()
				return
			}
		}
	}
}

// statusHints は、事前準備で多く返ってきたステータスごとの、原因の目安。
var statusHints = map[string]string{
	"401": "認証に失敗しています。-private-key、-issuer、-audience が、対象の backend の設定（JWT_PUBLIC_KEY_PATH、JWT_ISSUER、JWT_AUDIENCE）と合っているか確認してください。",
	"404": "対象が見つかりません。ユーザーの登録が失敗している（その後の操作が、登録されていないユーザーに対して行われている）可能性があります。",
	"429": "アクセス数の制限（nginx の limit_req など）にかかっています。接続元ごとに制限する gateway（本番と同じ構成）に向けるときは、-client-ip-header CF-Connecting-IP を指定してください（指定しないと、全員が同じ接続元に見えて、すぐ制限にかかります）。本番に向けていないかも確認してください。制限が厳しいときは、-users と -friends を減らし、-setup-concurrency を小さくしてください。",
	"500": "backend の内部エラーです。backend のログ、PostgreSQL・Redis の接続を確認してください。",
	"502": "ゲートウェイから backend に接続できていません。backend が落ちているか、過負荷かもしれません。",
	"503": "backend が処理できていません。過負荷、または PostgreSQL・Redis への接続の失敗が考えられます。",
	"504": "ゲートウェイが、backend の応答を待ちきれませんでした。backend が過負荷かもしれません。",
}

// describeSetupFailure は、事前準備の失敗が多すぎたときの、エラーを作る。
// 返ってきたステータスの内訳と、原因の目安を含める（何が起きたか、分かるようにするため）。
func describeSetupFailure(setupReport world.SetupReport, maxRatio float64) error {
	var message strings.Builder
	fmt.Fprintf(&message, "事前準備の失敗が多すぎるため、中止しました（失敗 %.1f%%。上限 %.1f%%）。\n",
		setupReport.FailureRatio*100, maxRatio*100)

	overall := setupReport.Requests.Overall
	message.WriteString("\n返ってきたステータス:\n")
	for _, row := range report.StatusRows(overall) {
		fmt.Fprintf(&message, "  %s  %d 件 (%.1f%%)\n", row.Label, row.Count, row.Ratio*100)
	}

	// 失敗の多いものから、原因の目安を示す。
	message.WriteString("\n原因の目安:\n")
	hinted := false
	for _, row := range report.StatusRows(overall) {
		status := strings.TrimPrefix(row.Label, "HTTP ")
		if hint, found := statusHints[status]; found {
			fmt.Fprintf(&message, "  ・HTTP %s: %s\n", status, hint)
			hinted = true
		}
	}
	for kind := range overall.ErrorKinds {
		if kind == "timeout" || kind == "connection" {
			message.WriteString("  ・通信エラー: サーバーが応答しない、または接続できません。-target と、サーバーの状態を確認してください。\n")
			hinted = true
			break
		}
	}
	if !hinted {
		message.WriteString("  ・対象の backend のログを確認してください。\n")
	}
	return errors.New(strings.TrimRight(message.String(), "\n"))
}
