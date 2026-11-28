package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/meecha/loadtest/chart"
	"github.com/meecha/loadtest/metrics"
	"github.com/meecha/loadtest/report"
	"github.com/meecha/loadtest/runner"
	"github.com/meecha/loadtest/world"
)

// dashboardData は、ダッシュボードに表示する内容。
// 実行中は runner.Status から、結果の画面ではレポートから作る。
type dashboardData struct {
	Phase   runner.Phase
	Message string

	Elapsed  time.Duration
	Duration time.Duration

	Users       int
	ActiveUsers int
	OfferedRPS  float64

	Summary metrics.Summary

	// Series は、グラフに描く時系列。
	Series []metrics.SeriesPoint

	// Setup は、事前準備の進み具合。
	Setup []world.StageProgress

	// StepUsers は、人数を増やすモードの、いまの段階の人数（それ以外は 0）。Steps は、終えた段階の結果。MaxUsers は、人数の上限。
	StepUsers int
	Steps     []report.StepResult
	MaxUsers  int
	StepTotal int
}

// twoColumnMinWidth は、グラフと表を左右に並べる、最小の画面の幅。
const twoColumnMinWidth = 120

// phaseLabels は、実行の段階の表示名。
var phaseLabels = map[runner.Phase]string{
	runner.PhaseIdle:      "待機中",
	runner.PhasePreparing: "準備中",
	runner.PhaseSetup:     "事前準備中",
	runner.PhaseLoad:      "負荷をかけています",
	runner.PhaseFinishing: "終了処理中",
	runner.PhaseDone:      "完了",
	runner.PhaseFailed:    "失敗",
}

// renderDashboard は、ダッシュボードを、width × height に収まるように作る。
func renderDashboard(data dashboardData, width int, height int) []string {
	lines := []string{headerLine(data), progressLine(data, width), ""}

	// 事前準備の間は、グラフではなく、準備の進み具合を見せる。
	if data.Phase == runner.PhasePreparing || data.Phase == runner.PhaseSetup {
		lines = append(lines, setupLines(data, width)...)
		return fitHeight(lines, height)
	}

	lines = append(lines, statsLines(data)...)
	lines = append(lines, "")

	remaining := height - len(lines)
	if width >= twoColumnMinWidth {
		// 左にグラフ、右に表を並べる。
		leftWidth := width*58/100 - 1
		rightWidth := width - leftWidth - 2
		charts := chartLines(data, leftWidth, remaining)
		tables := tableLines(data, rightWidth, remaining)
		joined := lipgloss.JoinHorizontal(lipgloss.Top,
			lipgloss.NewStyle().Width(leftWidth).Render(strings.Join(charts, "\n")),
			"  ",
			lipgloss.NewStyle().Width(rightWidth).Render(strings.Join(tables, "\n")),
		)
		lines = append(lines, strings.Split(joined, "\n")...)
		return fitHeight(lines, height)
	}

	// 1 列のときは、グラフを小さめにして、そのあとに表を並べる。
	tables := tableLines(data, width, remaining)
	chartHeight := max(remaining-len(tables)-1, 12)
	lines = append(lines, chartLines(data, width, chartHeight)...)
	lines = append(lines, "")
	lines = append(lines, tables...)
	return fitHeight(lines, height)
}

// fitHeight は、行数が height を超えるとき、後ろを切り捨てる。
// bubbletea は、画面より長い表示を、先頭から切るので、必ず収める。
func fitHeight(lines []string, height int) []string {
	if len(lines) <= height {
		return lines
	}
	return lines[:max(height, 0)]
}

// headerLine は、1 行目（段階、動作中のユーザー数）を作る。
func headerLine(data dashboardData) string {
	label := phaseLabels[data.Phase]
	style := goodStyle
	if data.Phase == runner.PhaseFailed {
		style = badStyle
	}

	line := titleStyle.Render("meecha 負荷テスト") + "  " + style.Render("● "+label)
	if data.Message != "" && data.Phase != runner.PhaseLoad && data.Phase != runner.PhaseDone {
		line += mutedStyle.Render("  " + data.Message)
	}
	if data.Phase == runner.PhaseLoad || data.Phase == runner.PhaseFinishing {
		line += mutedStyle.Render(fmt.Sprintf("   動作中のユーザー %d / %d 人", data.ActiveUsers, data.Users))
		if data.StepUsers > 0 {
			line += "  " + boldStyle.Render(fmt.Sprintf("段階 %d/%d: %d 人", len(data.Steps)+1, data.StepTotal, data.StepUsers))
		}
	}
	return line
}

// progressLine は、経過時間と、進み具合のバーを作る。
func progressLine(data dashboardData, width int) string {
	ratio := 0.0
	if data.Duration > 0 {
		ratio = min(float64(data.Elapsed)/float64(data.Duration), 1)
	}
	barWidth := max(min(width-34, 40), 10)
	return fmt.Sprintf("%s / %s  %s %3.0f%%",
		formatClock(data.Elapsed), formatClock(data.Duration), progressBar(ratio, barWidth), ratio*100)
}

// formatClock は、時間を、分:秒（1 時間以上は 時:分:秒）の形にする。
func formatClock(duration time.Duration) string {
	total := int(duration.Round(time.Second).Seconds())
	hours, minutes, seconds := total/3600, total/60%60, total%60
	if hours > 0 {
		return fmt.Sprintf("%d:%02d:%02d", hours, minutes, seconds)
	}
	return fmt.Sprintf("%02d:%02d", minutes, seconds)
}

// progressBar は、割合（0〜1）を、横棒にする。
func progressBar(ratio float64, width int) string {
	filled := int(ratio*float64(width) + 0.5)
	return goodStyle.Render(strings.Repeat("█", min(filled, width))) + mutedStyle.Render(strings.Repeat("░", max(width-filled, 0)))
}

// setupLines は、事前準備の進み具合を作る。
func setupLines(data dashboardData, width int) []string {
	if len(data.Setup) == 0 {
		return []string{mutedStyle.Render("準備しています…")}
	}
	barWidth := max(min(width-60, 30), 10)

	var lines []string
	for _, stage := range data.Setup {
		ratio := 0.0
		if stage.Total > 0 {
			ratio = float64(stage.Done()) / float64(stage.Total)
		}
		line := fmt.Sprintf("%s %s %5d / %-5d", lipgloss.NewStyle().Width(34).Render(stage.Name), progressBar(ratio, barWidth), stage.Done(), stage.Total)
		if stage.Failed > 0 {
			line += badStyle.Render(fmt.Sprintf("  失敗 %d", stage.Failed))
		}
		if stage.AlreadyDone > 0 {
			line += mutedStyle.Render(fmt.Sprintf("  作成済み %d", stage.AlreadyDone))
		}
		lines = append(lines, line)
	}
	return lines
}

// statsLines は、数字のまとめ（件数、成功率、レスポンス時間）を作る。
func statsLines(data dashboardData) []string {
	overall := data.Summary.Overall
	successStyle := goodStyle
	if overall.Requests > 0 && overall.SuccessRate < 0.99 {
		successStyle = badStyle
	}

	first := fmt.Sprintf("%s %s   %s %s   %s %s",
		mutedStyle.Render("リクエスト"), boldStyle.Render(fmt.Sprintf("%d", overall.Requests)),
		mutedStyle.Render("成功率"), successStyle.Render(fmt.Sprintf("%.2f%%", overall.SuccessRate*100)),
		mutedStyle.Render("失敗"), boldStyle.Render(fmt.Sprintf("%d", overall.Failed)))

	second := fmt.Sprintf("%s %s   %s %s   %s %s",
		mutedStyle.Render("p50"), boldStyle.Render(formatMillis(overall.Latency.P50)),
		mutedStyle.Render("p95"), boldStyle.Render(formatMillis(overall.Latency.P95)),
		mutedStyle.Render("p99"), boldStyle.Render(formatMillis(overall.Latency.P99)))
	lines := []string{first, second}

	// 人数を増やすモードでは、いま耐えられている最大の人数を示す。
	if len(data.Steps) > 0 {
		capacity := report.SummarizeCapacity(data.Steps, data.MaxUsers)
		style := goodStyle
		if capacity.FailedUsers > 0 {
			style = badStyle
		}
		lines = append(lines, style.Render("▶ "+capacity.Summary))
	}
	return lines
}

// chartLines は、3 つのグラフ（リクエスト数、レスポンス時間、失敗の割合）を、
// width 幅・合計 height 行に収まるように作る。
func chartLines(data dashboardData, width int, height int) []string {
	// 1 つのグラフは、見出し 1 行 + グラフの行。余った高さを 3 等分する。
	plotHeight := max(min((height-3)/3-1, 8), 3)
	plotWidth := max(width-8, 10)

	var requests, offered, p50, p95, p99, errorRate []float64
	for _, point := range data.Series {
		requests = append(requests, point.RequestsPerSecond)
		offered = append(offered, data.OfferedRPS)
		p50 = append(p50, point.P50Millis)
		p95 = append(p95, point.P95Millis)
		p99 = append(p99, point.P99Millis)
		errorRate = append(errorRate, point.ErrorRate*100)
	}

	var lines []string
	lines = append(lines, chartTitle("リクエスト数/秒", []string{"実際", "目標"}, currentValue(requests, "")+fmt.Sprintf(" (目標 %.1f)", data.OfferedRPS)))
	lines = append(lines, chart.Render([]chart.Series{{Name: "実際", Values: requests}, {Name: "目標", Values: offered}},
		chart.Options{Width: plotWidth, Height: plotHeight}, colorizeSeries)...)

	lines = append(lines, chartTitle("レスポンス時間", []string{"p50", "p95", "p99"}, currentValue(p95, "ms")+" (p95)"))
	lines = append(lines, chart.Render([]chart.Series{{Name: "p50", Values: p50}, {Name: "p95", Values: p95}, {Name: "p99", Values: p99}},
		chart.Options{Width: plotWidth, Height: plotHeight, Unit: "ms"}, colorizeSeries)...)

	lines = append(lines, chartTitle("失敗の割合", []string{"失敗"}, currentValue(errorRate, "%")))
	lines = append(lines, chart.Render([]chart.Series{{Name: "失敗", Values: errorRate}},
		chart.Options{Width: plotWidth, Height: plotHeight, Max: maxOfAtLeast(errorRate, 1), Unit: "%"}, colorizeSeries)...)
	return lines
}

// chartTitle は、グラフの見出し（名前、線の凡例、いまの値）を作る。
func chartTitle(title string, names []string, current string) string {
	var legend []string
	for index, name := range names {
		legend = append(legend, colorizeSeries(index, "━")+mutedStyle.Render(name))
	}
	return boldStyle.Render(title) + "  " + strings.Join(legend, " ") + "  " + mutedStyle.Render(current)
}

// currentValue は、時系列の、最新の値を文字列にする。
func currentValue(values []float64, unit string) string {
	if len(values) == 0 {
		return "—"
	}
	return "いま " + chart.FormatValue(values[len(values)-1], unit)
}

// maxOfAtLeast は、値の最大値を返す。ただし、floor より小さくならない。
// 失敗の割合のグラフで、失敗が少ないときに、細かい揺れが大きく見えないようにするため。
func maxOfAtLeast(values []float64, floor float64) float64 {
	largest := floor
	for _, value := range values {
		largest = max(largest, value)
	}
	return chart.NiceCeiling(largest)
}

// tableLines は、ステータスコード別の割合と、リクエストの種類別の表を作る。
func tableLines(data dashboardData, width int, height int) []string {
	var lines []string
	overall := data.Summary.Overall

	// 人数を増やすモードでは、段階ごとの結果を、先頭に出す（直近の 8 段階）。
	if len(data.Steps) > 0 {
		lines = append(lines, boldStyle.Render("段階ごとの結果"))
		for _, step := range data.Steps[max(len(data.Steps)-8, 0):] {
			verdict, style := "耐えた", goodStyle
			if !step.Passed {
				verdict, style = "✗ 耐えられない", badStyle
			}
			lines = append(lines, fmt.Sprintf("  %5d 人  %5.0f/%-5.0f 件/秒  p95 %-7s %s",
				step.Users, step.RequestsPerSecond, step.ExpectedRPS, formatMillis(step.P95Millis), style.Render(verdict)))
		}
		lines = append(lines, "")
	}

	lines = append(lines, boldStyle.Render("ステータスコード別の割合"))
	rows := report.StatusRows(overall)
	if len(rows) == 0 {
		lines = append(lines, mutedStyle.Render("  まだありません"))
	}
	barWidth := max(min(width-34, 20), 6)
	for index, row := range rows {
		if index >= 6 {
			lines = append(lines, mutedStyle.Render(fmt.Sprintf("  …ほか %d 種類", len(rows)-6)))
			break
		}
		style := goodStyle
		if !strings.HasPrefix(row.Label, "HTTP 2") {
			style = badStyle
		}
		bar := style.Render(strings.Repeat("█", min(int(row.Ratio*float64(barWidth)+0.5), barWidth)))
		lines = append(lines, fmt.Sprintf("  %s %s %s %s",
			lipgloss.NewStyle().Width(14).Render(row.Label),
			lipgloss.NewStyle().Width(barWidth).Render(bar),
			fmt.Sprintf("%6.2f%%", row.Ratio*100), mutedStyle.Render(fmt.Sprintf("%d", row.Count))))
	}

	lines = append(lines, "", boldStyle.Render("リクエストの種類別"))
	for index, operation := range data.Summary.Operations {
		if len(lines) >= height-3 && index > 0 {
			break
		}
		lines = append(lines, fmt.Sprintf("  %s %7d  %s",
			lipgloss.NewStyle().Width(22).Render(operation.Operation), operation.Requests,
			mutedStyle.Render(fmt.Sprintf("p95 %s", formatMillis(operation.Latency.P95)))))
	}

	location := data.Summary.Location
	if location.Responses > 0 {
		lines = append(lines, "", boldStyle.Render("位置情報の更新の内容"))
		lines = append(lines, fmt.Sprintf("  近くのフレンド 平均 %.2f 人 / 最大 %d 人", location.AverageNearbyFriends, location.MaxNearbyFriends))
		if location.NotShared > 0 {
			lines = append(lines, mutedStyle.Render(fmt.Sprintf("  プライベート範囲で共有せず %d 件", location.NotShared)))
		}
	}
	return lines
}

// formatMillis は、ミリ秒を、読みやすい表記にする。
func formatMillis(milliseconds float64) string {
	switch {
	case milliseconds >= 1000:
		return fmt.Sprintf("%.2fs", milliseconds/1000)
	case milliseconds >= 10:
		return fmt.Sprintf("%.0fms", milliseconds)
	default:
		return fmt.Sprintf("%.1fms", milliseconds)
	}
}
