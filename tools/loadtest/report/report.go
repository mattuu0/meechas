// Package report は、負荷テストの結果を、レポート（JSON、CSV、HTML、テキスト）にして書き出す。
package report

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/meecha/loadtest/config"
	"github.com/meecha/loadtest/metrics"
	"github.com/meecha/loadtest/world"
)

// Version は、report.json の形式のバージョン。形式を変えたときに上げる。
const Version = 1

// 出力するファイルの名前。
const (
	JSONFile = "report.json"
	CSVFile  = "timeseries.csv"
	HTMLFile = "report.html"
	TextFile = "summary.txt"
)

// maxSeriesPoints は、時系列の点の最大数。長時間のテストでも、レポートが大きくなりすぎないようにする。
const maxSeriesPoints = 600

// LocationOperation は、位置情報の更新の、リクエストの種類の名前。
const LocationOperation = "POST /location/post"

// Meta は、実行の情報。
type Meta struct {
	RunID string `json:"run_id"`
	Seed  int64  `json:"seed"`

	SetupStartedAt time.Time `json:"setup_started_at"`
	LoadStartedAt  time.Time `json:"load_started_at"`
	LoadEndedAt    time.Time `json:"load_ended_at"`

	// LoadDurationSeconds は、実際に負荷をかけていた時間（秒）。
	LoadDurationSeconds float64 `json:"load_duration_seconds"`

	// Interrupted は、予定の時間より前に、途中で止めたか。
	Interrupted bool `json:"interrupted"`

	// Processes は、負荷をかけたプロセスの数。1 のときは、このプロセスだけ。2 以上は、子プロセスに分けた。
	Processes int `json:"processes"`
}

// Report は、負荷テスト 1 回分の結果のすべて。report.json の中身。
type Report struct {
	Version int             `json:"version"`
	Meta    Meta            `json:"meta"`
	Config  config.Snapshot `json:"config"`

	// Setup は、事前準備（ユーザー・フレンド関係の登録）の結果。
	Setup world.SetupReport `json:"setup"`

	// Load は、負荷をかけた間の結果。
	Load metrics.Summary `json:"load"`

	// Steps と Capacity は、人数を増やしていく負荷（step）のときだけ入る。何人まで耐えられたか、の結果。
	Steps    []StepResult `json:"steps,omitempty"`
	Capacity *Capacity    `json:"capacity,omitempty"`

	// Series は、時系列。SeriesStepSeconds 秒ごとの集計。
	Series            []metrics.SeriesPoint `json:"series"`
	SeriesStepSeconds int                   `json:"series_step_seconds"`
}

// BuildInput は、レポートを作るための材料。
type BuildInput struct {
	Config       config.Config
	RunID        string
	SetupStarted time.Time
	LoadStarted  time.Time
	LoadEnded    time.Time
	Interrupted  bool
	Setup        world.SetupReport
	LoadRecorder *metrics.Recorder
	LoadElapsed  time.Duration

	// Steps は、step のときの、段階ごとの結果。
	Steps []StepResult

	// Processes は、負荷をかけたプロセスの数。
	Processes int
}

// Build は、集計結果から、レポートを作る。
func Build(input BuildInput) *Report {
	totalSeconds := int(math.Ceil(input.LoadElapsed.Seconds()))
	step := max(1, int(math.Ceil(float64(totalSeconds)/float64(maxSeriesPoints))))

	report := &Report{
		Version: Version,
		Meta: Meta{
			RunID:               input.RunID,
			Seed:                input.Config.Seed,
			SetupStartedAt:      input.SetupStarted,
			LoadStartedAt:       input.LoadStarted,
			LoadEndedAt:         input.LoadEnded,
			LoadDurationSeconds: input.LoadElapsed.Seconds(),
			Interrupted:         input.Interrupted,
			Processes:           input.Processes,
		},
		Config:            input.Config.Snapshot(),
		Setup:             input.Setup,
		Load:              input.LoadRecorder.Summary(input.LoadElapsed),
		Steps:             input.Steps,
		Capacity:          SummarizeCapacity(input.Steps, input.Config.Users),
		Series:            input.LoadRecorder.Series(step),
		SeriesStepSeconds: step,
	}
	return report
}

// WriteAll は、レポートの全ファイル（JSON、CSV、HTML、テキスト）を、directory に書き出す。
func WriteAll(directory string, report *Report) error {
	encoded, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	htmlText, err := HTML(report)
	if err != nil {
		return err
	}

	files := []struct {
		name    string
		content []byte
	}{
		{JSONFile, encoded},
		{CSVFile, []byte(CSV(report))},
		{HTMLFile, []byte(htmlText)},
		{TextFile, []byte(Text(report))},
	}
	for _, file := range files {
		if err := os.WriteFile(filepath.Join(directory, file.name), file.content, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// Load は、directory（または report.json のパス）から、レポートを読み込む。
func Load(path string) (*Report, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		path = filepath.Join(path, JSONFile)
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var report Report
	if err := json.Unmarshal(content, &report); err != nil {
		return nil, fmt.Errorf("%s を読み取れません: %w", path, err)
	}
	return &report, nil
}
