// loadtest は、meecha の backend（api）に負荷をかけるツール。
//
// モックユーザーとフレンド関係を自動で作り、動きながら位置情報を送り続けて、
// ステータスコード別の割合やレスポンス時間を、レポートにして残す。
//
// コマンド:
//
//	loadtest [tui]    ターミナルの画面 (TUI) で、設定・実行・リアルタイムのグラフ・結果の確認
//	loadtest run      画面なしで実行 (CI やスクリプト向け)
//	loadtest report   実行済みのレポートを、もう一度表示・再生成
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/meecha/loadtest/config"
	"github.com/meecha/loadtest/report"
	"github.com/meecha/loadtest/runner"
	"github.com/meecha/loadtest/tui"
)

func main() {
	os.Exit(execute(os.Args[1:], os.Stdout, os.Stderr))
}

// execute は、コマンドを実行して、終了コード（0 = 成功）を返す。
func execute(arguments []string, stdout io.Writer, stderr io.Writer) int {
	command, rest := "tui", arguments
	if len(arguments) > 0 && len(arguments[0]) > 0 && arguments[0][0] != '-' {
		command, rest = arguments[0], arguments[1:]
	}

	var err error
	switch command {
	case "tui":
		err = runTUI(rest, stderr)
	case "run":
		err = runHeadless(rest, stdout, stderr)
	case "report":
		err = showReport(rest, stdout, stderr)
	case "worker":
		// 負荷テストの、子プロセス。親から起動される（直接は使わない）。
		err = runner.RunWorker(os.Stdin, os.Stdout)
	case "help":
		printUsage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "不明なコマンドです: %s\n\n", command)
		printUsage(stderr)
		return 2
	}

	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		fmt.Fprintf(stderr, "エラー: %v\n", err)
		return 1
	}
	return 0
}

func printUsage(output io.Writer) {
	fmt.Fprint(output, `meecha 負荷テストツール

使い方:
  loadtest [tui] [オプション]   ターミナルの画面で、設定・実行・リアルタイムのグラフ・結果の確認
  loadtest run   [オプション]   画面なしで実行する (CI やスクリプト向け)
  loadtest report <フォルダ>     実行済みのレポートを、もう一度表示・再生成する

オプションの一覧は、loadtest run -h で表示できます。
tui のオプションは、設定フォームの初期値になります。
`)
}

// runTUI は、ターミナルの画面（TUI）を起動する。
func runTUI(arguments []string, stderr io.Writer) error {
	initial, err := config.ParseDefaults(arguments, stderr)
	if err != nil {
		return err
	}

	program := tea.NewProgram(tui.New(initial), tea.WithAltScreen())
	_, err = program.Run()
	return err
}

// runHeadless は、画面なしで、負荷テストを実行する。
// Ctrl+C を押すと、負荷を止めて、そこまでの結果でレポートを作る。
func runHeadless(arguments []string, stdout io.Writer, stderr io.Writer) error {
	settings, err := config.ParseRun(arguments, stderr)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	run := runner.New(settings)
	if settings.Mode == config.ModeStep {
		fmt.Fprintf(stdout, "対象 %s に、%d 人から %d 人まで、%s ごとに %d 人ずつ増やして、耐えられる人数を調べます（乱数の種 %d）\n",
			settings.Target, settings.StepStartUsers, settings.Users, settings.StepDuration, settings.StepUsers, run.Config().Seed)
	} else {
		fmt.Fprintf(stdout, "対象 %s に、ユーザー %d 人で、%s 間、負荷をかけます（乱数の種 %d）\n",
			settings.Target, settings.Users, settings.Duration, run.Config().Seed)
	}

	// 実行中は、一定間隔で、進捗を表示する。
	done := make(chan struct{})
	go printProgress(run, settings.ProgressInterval, stdout, done)

	finished, err := run.Execute(ctx)
	close(done)
	if err != nil {
		return err
	}

	fmt.Fprintln(stdout)
	fmt.Fprint(stdout, report.Text(finished))
	fmt.Fprintf(stdout, "\nレポート: %s\n  (%s / %s / %s / %s)\n",
		run.Status().ReportDir, report.HTMLFile, report.JSONFile, report.CSVFile, report.TextFile)
	return nil
}

// printProgress は、実行中の進捗を、interval ごとに 1 行ずつ表示する。done が閉じられたら終わる。
func printProgress(run *runner.Run, interval time.Duration, output io.Writer, done <-chan struct{}) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	lastPhase := runner.PhaseIdle
	printedSteps := 0
	for {
		select {
		case <-done:
			return
		case <-ticker.C:
		}

		status := run.Status()
		switch status.Phase {
		case runner.PhaseSetup:
			for _, stage := range status.Setup {
				fmt.Fprintf(output, "  [準備] %s %d/%d (失敗 %d)\n", stage.Name, stage.Done(), stage.Total, stage.Failed)
			}
		case runner.PhaseLoad, runner.PhaseFinishing:
			for index := printedSteps; index < len(status.Steps); index++ {
				step := status.Steps[index]
				verdict := "耐えた"
				if !step.Passed {
					verdict = "✗ 耐えられない"
				}
				fmt.Fprintf(output, "  ── 段階 %d: %d 人  %.0f/%.0f 件/秒 (達成 %.0f%%) 失敗 %.2f%% p95 %.0f ms → %s\n",
					step.Step, step.Users, step.RequestsPerSecond, step.ExpectedRPS, step.Throughput*100, step.ErrorRate*100, step.P95Millis, verdict)
				for _, reason := range step.FailReasons {
					fmt.Fprintf(output, "       ・%s\n", reason)
				}
			}
			printedSteps = len(status.Steps)
			if lastPhase != status.Phase && status.Phase == runner.PhaseLoad {
				fmt.Fprintln(output, "  負荷を開始しました")
			}
			overall := status.Summary.Overall
			if status.StepUsers > 0 {
				fmt.Fprintf(output, "  [段階 %d/%d: %d 人] ", len(status.Steps)+1, run.Config().StepCount(), status.StepUsers)
			}
			fmt.Fprintf(output, "  [%s] 動作 %d 人 | %d 件 (%.1f 件/秒) | 成功率 %.2f%% | p95 %.0f ms | 失敗 %d\n",
				formatElapsed(status.Elapsed), status.ActiveUsers, overall.Requests, status.Summary.RequestsPerSecond,
				overall.SuccessRate*100, overall.Latency.P95, overall.Failed)
		}
		lastPhase = status.Phase
	}
}

func formatElapsed(duration time.Duration) string {
	total := int(duration.Seconds())
	return fmt.Sprintf("%02d:%02d", total/60, total%60)
}

// showReport は、実行済みのレポートを読み込んで、表示し、HTML などを作り直す。
func showReport(arguments []string, stdout io.Writer, stderr io.Writer) error {
	flags := flag.NewFlagSet("report", flag.ContinueOnError)
	flags.SetOutput(stderr)
	rewrite := flags.Bool("rewrite", true, "HTML・CSV・テキストを、report.json から作り直す")
	if err := flags.Parse(arguments); err != nil {
		return err
	}
	if flags.NArg() != 1 {
		return errors.New("レポートのフォルダ（または report.json）を 1 つ指定してください。例: loadtest report loadtest-results/20261127-120000-abc123")
	}

	path := flags.Arg(0)
	loaded, err := report.Load(path)
	if err != nil {
		return err
	}
	fmt.Fprint(stdout, report.Text(loaded))

	if *rewrite {
		directory := path
		if info, statErr := os.Stat(path); statErr == nil && !info.IsDir() {
			directory = filepath.Dir(path)
		}
		if err := report.WriteAll(directory, loaded); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "\n%s にレポートを書き出しました\n", directory)
	}
	return nil
}
