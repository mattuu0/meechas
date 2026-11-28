package report

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/meecha/loadtest/metrics"
)

// Text は、レポートを、ターミナルに表示できる文章にする。summary.txt の中身にもなる。
func Text(report *Report) string {
	var builder strings.Builder
	write := func(format string, arguments ...any) { fmt.Fprintf(&builder, format, arguments...) }

	config := report.Config
	load := report.Load
	overall := load.Overall

	write("負荷テストの結果  (実行 ID: %s)\n", report.Meta.RunID)
	write("%s\n\n", strings.Repeat("=", 64))

	write("■ 条件\n")
	write("  対象              %s\n", config.Target)
	write("  ユーザー          %d 人 (フレンド平均 %d 人)\n", config.Users, config.AverageFriends)
	write("  位置情報の送信    %s ごと (目標 %.1f 件/秒)\n", config.Interval, config.OfferedRPS)
	if config.Mode == "step" {
		write("  負荷のかけ方      人数を増やす: %d 人から、%s ごとに %d 人ずつ、最大 %d 人まで (実際 %.1f 秒)%s\n",
			config.StepStartUsers, config.StepDuration, config.StepUsers, config.Users, report.Meta.LoadDurationSeconds, interruptedMark(report))
	} else {
		write("  負荷の時間        %s (実際 %.1f 秒)%s\n", config.Duration, report.Meta.LoadDurationSeconds, interruptedMark(report))
	}
	if report.Meta.Processes > 1 {
		write("  プロセス          %d 個（1 プロセスの件数の上限 %.0f 件/秒）\n", report.Meta.Processes, config.MaxRPSPerProcess)
	}
	write("  配置              %s / 範囲 半径 %.0f m / 速度 %.1f m/s\n", config.Layout, config.AreaRadiusMeters, config.SpeedMetersPerSecond)
	write("  通知距離          %d〜%d m / プライベート範囲 半径 %d m (%.0f%% のユーザー)\n",
		config.RadiusMinMeters, config.RadiusMaxMeters, config.PrivateRadiusMeters, config.PrivateRangeRatio*100)
	write("  乱数の種          %d\n\n", config.Seed)

	write("■ 結果\n")
	write("  リクエスト数      %d 件 (%.1f 件/秒)\n", overall.Requests, load.RequestsPerSecond)
	write("  成功率            %.2f%% (成功 %d / 失敗 %d)\n", overall.SuccessRate*100, overall.Succeeded, overall.Failed)
	write("  レスポンス        平均 %s / p50 %s / p90 %s / p95 %s / p99 %s / 最大 %s\n\n",
		formatMillis(overall.Latency.Mean), formatMillis(overall.Latency.P50), formatMillis(overall.Latency.P90),
		formatMillis(overall.Latency.P95), formatMillis(overall.Latency.P99), formatMillis(overall.Latency.Max))

	if len(report.Steps) > 0 {
		write("■ 人数を増やした結果（何人まで耐えられたか）\n")
		write("  判定: 失敗 %.1f%% 以下 / p95 %s 以下 / 実際の件数が目標の %.0f%% 以上\n", config.StepMaxErrorRate*100, config.StepMaxP95, config.StepMinThroughput*100)
		write("  %4s %7s %9s %9s %7s %9s %9s  %s\n", "段階", "人数", "実際/目標", "達成", "失敗", "p50", "p95", "判定")
		for _, step := range report.Steps {
			verdict := "耐えた"
			if !step.Passed {
				verdict = "✗ 耐えられない"
			}
			write("  %4d %7d %4.0f/%-4.0f %8.0f%% %6.2f%% %9s %9s  %s\n", step.Step, step.Users, step.RequestsPerSecond, step.ExpectedRPS,
				step.Throughput*100, step.ErrorRate*100, formatMillis(step.P50Millis), formatMillis(step.P95Millis), verdict)
			for _, reason := range step.FailReasons {
				write("       ・%s\n", reason)
			}
		}
		if report.Capacity != nil {
			write("\n  ▶ %s\n", report.Capacity.Summary)
		}
		write("\n")
	}

	write("■ ステータスコード別の割合\n")
	for _, row := range StatusRows(overall) {
		write("  %-14s %8d 件  %6.2f%%  %s\n", row.Label, row.Count, row.Ratio*100, bar(row.Ratio, 30))
	}
	write("\n")

	write("■ リクエストの種類別\n")
	write("  %-24s %9s %8s %8s %8s\n", "種類", "件数", "成功率", "p50", "p95")
	for _, operation := range load.Operations {
		write("  %-24s %9d %7.2f%% %8s %8s\n", operation.Operation, operation.Requests, operation.SuccessRate*100,
			formatMillis(operation.Latency.P50), formatMillis(operation.Latency.P95))
	}
	write("\n")

	location := load.Location
	if location.Responses > 0 {
		write("■ 位置情報の更新の内容\n")
		write("  近くのフレンド    平均 %.2f 人 / 最大 %d 人 (1 人以上いた応答 %d / %d)\n",
			location.AverageNearbyFriends, location.MaxNearbyFriends, location.ResponsesWithFriends, location.Responses)
		write("  プライベート範囲  %d 件は共有せず\n\n", location.NotShared)
	}

	write("■ 事前準備 (%.1f 秒)\n", report.Setup.DurationSeconds)
	for _, stage := range report.Setup.Stages {
		write("  %-30s 合計 %5d / 新規 %5d / 作成済み %5d / 失敗 %5d\n", stage.Name, stage.Total, stage.Succeeded, stage.AlreadyDone, stage.Failed)
	}
	write("\n")
	return builder.String()
}

// StatusRow は、ステータスコード別の割合の 1 行。
type StatusRow struct {
	Label string
	Count uint64
	Ratio float64
}

// StatusRows は、HTTP ステータスコードと、通信エラーを、件数の多い順に並べた一覧にする。
// 割合は、全リクエストに対するもの。
func StatusRows(group metrics.GroupSummary) []StatusRow {
	rows := make([]StatusRow, 0, len(group.StatusCounts)+len(group.ErrorKinds))
	for status, count := range group.StatusCounts {
		rows = append(rows, StatusRow{Label: "HTTP " + status, Count: count, Ratio: group.StatusRatios[status]})
	}
	for kind, count := range group.ErrorKinds {
		ratio := 0.0
		if group.Requests > 0 {
			ratio = float64(count) / float64(group.Requests)
		}
		rows = append(rows, StatusRow{Label: "通信エラー " + kind, Count: count, Ratio: ratio})
	}

	// 件数の多い順。同じ件数なら、名前の順。
	sort.Slice(rows, func(left int, right int) bool {
		if rows[left].Count != rows[right].Count {
			return rows[left].Count > rows[right].Count
		}
		return rows[left].Label < rows[right].Label
	})
	return rows
}

func interruptedMark(report *Report) string {
	if report.Meta.Interrupted {
		return " ※途中で中断"
	}
	return ""
}

// formatMillis は、ミリ秒を、読みやすい表記にする。
func formatMillis(milliseconds float64) string {
	switch {
	case milliseconds >= 1000:
		return strconv.FormatFloat(milliseconds/1000, 'f', 2, 64) + " s"
	case milliseconds >= 10:
		return strconv.FormatFloat(milliseconds, 'f', 0, 64) + " ms"
	default:
		return strconv.FormatFloat(milliseconds, 'f', 1, 64) + " ms"
	}
}

// bar は、割合（0〜1）を、横棒にする。
func bar(ratio float64, width int) string {
	filled := int(ratio*float64(width) + 0.5)
	return strings.Repeat("█", min(filled, width)) + strings.Repeat("░", max(width-filled, 0))
}
