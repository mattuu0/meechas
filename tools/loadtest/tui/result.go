package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/meecha/loadtest/report"
	"github.com/meecha/loadtest/runner"
)

// viewRun は、実行中の画面（リアルタイムのグラフ）を作る。
func (model Model) viewRun() string {
	settings := model.settings
	data := dashboardData{
		Phase:       model.status.Phase,
		Message:     model.status.Message,
		Elapsed:     model.status.Elapsed,
		Duration:    settings.PlannedDuration(),
		Users:       settings.Users,
		ActiveUsers: model.status.ActiveUsers,
		OfferedRPS:  model.status.OfferedRPS,
		Summary:     model.status.Summary,
		Series:      model.status.Recent,
		Setup:       model.status.Setup,
		StepUsers:   model.status.StepUsers,
		Steps:       model.status.Steps,
		MaxUsers:    settings.Users,
		StepTotal:   settings.StepCount(),
	}

	footer := mutedStyle.Render("Esc / Q で負荷を止めて、そこまでの結果でレポートを作ります   Ctrl+C 2 回で、すぐ終了")
	if model.canceling {
		footer = badStyle.Render("中断しています。応答を待ってから、レポートを作ります…（もう一度 Esc で、すぐ終了）")
	}

	lines := renderDashboard(data, model.width, model.height-1)
	return strings.Join(append(lines, footer), "\n")
}

// viewResult は、結果の画面を作る。
func (model Model) viewResult() string {
	// 失敗して、レポートがないとき。
	if model.lastReport == nil {
		message := "原因は不明です"
		if model.runErr != nil {
			message = model.runErr.Error()
		}
		return strings.Join([]string{
			badStyle.Render("✗ 負荷テストを実行できませんでした"),
			"",
			message,
			"",
			mutedStyle.Render("Enter 設定に戻る   Q 終了"),
		}, "\n")
	}

	finished := model.lastReport
	if model.resultPage == 1 {
		return model.viewResultDetails(finished)
	}

	data := dashboardData{
		Phase:      runner.PhaseDone,
		Elapsed:    time.Duration(finished.Meta.LoadDurationSeconds * float64(time.Second)),
		Duration:   model.settings.PlannedDuration(),
		Users:      finished.Config.Users,
		OfferedRPS: finished.Config.OfferedRPS,
		Summary:    finished.Load,
		Series:     finished.Series,
		Steps:      finished.Steps,
		MaxUsers:   finished.Config.Users,
	}
	// 人数を増やすモードは、限界が見つかると、予定より早く終わる。バーは、実際の長さで満たす。
	if len(finished.Steps) > 0 {
		data.Duration = data.Elapsed
	}
	if finished.Meta.Interrupted {
		data.Message = "途中で中断"
	}

	footer := []string{
		mutedStyle.Render(fmt.Sprintf("レポート: %s", model.status.ReportDir)),
		mutedStyle.Render("Tab 所見・詳細   Enter 設定に戻る   Q 終了"),
	}
	lines := renderDashboard(data, model.width, model.height-len(footer))
	return strings.Join(append(lines, footer...), "\n")
}

// viewResultDetails は、結果の 2 ページ目（所見と、詳細のテキスト）を作る。縦にスクロールできる。
func (model Model) viewResultDetails(finished *report.Report) string {
	body := strings.Split(strings.TrimRight(report.Text(finished), "\n"), "\n")

	footer := []string{
		mutedStyle.Render(fmt.Sprintf("レポート: %s", model.status.ReportDir)),
		mutedStyle.Render("↑↓ スクロール   Tab グラフ   Enter 設定に戻る   Q 終了"),
	}
	visible := max(model.height-len(footer), 5)
	start := min(model.resultScroll, max(len(body)-visible, 0))
	end := min(start+visible, len(body))
	return strings.Join(append(append([]string{}, body[start:end]...), footer...), "\n")
}
