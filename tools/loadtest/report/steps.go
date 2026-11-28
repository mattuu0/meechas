package report

import (
	"fmt"
	"time"

	"github.com/meecha/loadtest/config"
	"github.com/meecha/loadtest/metrics"
)

// StepResult は、人数を増やしていく負荷（step）の、1 段階分の結果。
type StepResult struct {
	// Step は、段階の番号（1 から）。
	Step int `json:"step"`

	// Users は、この段階で動いていたユーザーの数。
	Users int `json:"users"`

	// Requests は、判定に使った期間（段階の後半）の、リクエスト数。
	Requests uint64 `json:"requests"`

	// RequestsPerSecond は、実際の件数（件/秒）。ExpectedRPS は、サーバーが追いついていれば出るはずの件数。
	RequestsPerSecond float64 `json:"requests_per_second"`
	ExpectedRPS       float64 `json:"expected_requests_per_second"`

	// Throughput は、実際の件数 ÷ 目標の件数。1 に近いほど、サーバーが追いついている。
	Throughput float64 `json:"throughput"`

	ErrorRate float64 `json:"error_rate"`
	P50Millis float64 `json:"p50_ms"`
	P95Millis float64 `json:"p95_ms"`
	P99Millis float64 `json:"p99_ms"`

	// StatusCounts は、ステータスコードごとの件数（判定に使った期間）。
	StatusCounts map[string]uint64 `json:"status_counts"`

	// Passed は、この段階に耐えたか。耐えなかったときの理由は、FailReasons に入る。
	Passed      bool     `json:"passed"`
	FailReasons []string `json:"fail_reasons,omitempty"`
}

// Capacity は、段階的に増やした結果の、まとめ（何人まで耐えられたか）。
type Capacity struct {
	// MaxPassedUsers は、耐えられた最大の人数。最初の段階で耐えられなかったときは 0。
	MaxPassedUsers int `json:"max_passed_users"`

	// FailedUsers は、最初に耐えられなかった段階の人数。最後まで耐えたときは 0。
	FailedUsers int `json:"failed_users"`

	// Summary は、結果を表す 1 行の文章。
	Summary string `json:"summary"`
}

// Judge は、段階の後半の結果（window）から、この段階に耐えたかを判定する。
// windowSeconds は、判定に使った期間の長さ（秒）。
func Judge(step int, users int, window metrics.GroupSummary, windowSeconds float64, settings config.Config) StepResult {
	result := StepResult{
		Step:         step,
		Users:        users,
		Requests:     window.Requests,
		ErrorRate:    1 - window.SuccessRate,
		P50Millis:    window.Latency.P50,
		P95Millis:    window.Latency.P95,
		P99Millis:    window.Latency.P99,
		StatusCounts: window.StatusCounts,
	}
	if window.Requests == 0 {
		result.ErrorRate = 0
	}
	if windowSeconds > 0 {
		result.RequestsPerSecond = float64(window.Requests) / windowSeconds
	}
	// 各ユーザーは、間隔ごとに 1 回の位置情報と、確率で、もう 1 回の追加のリクエストを送る。
	result.ExpectedRPS = float64(users) / settings.Interval.Seconds() * (1 + settings.ExtraRequestRatio)
	if result.ExpectedRPS > 0 {
		result.Throughput = result.RequestsPerSecond / result.ExpectedRPS
	}

	if window.Requests == 0 {
		result.FailReasons = append(result.FailReasons, "リクエストが 1 件も記録されませんでした")
	}
	if window.Requests > 0 && result.ErrorRate > settings.StepMaxErrorRate {
		result.FailReasons = append(result.FailReasons,
			fmt.Sprintf("失敗の割合 %.2f%% が、上限 %.2f%% を超えました", result.ErrorRate*100, settings.StepMaxErrorRate*100))
	}
	if window.Requests > 0 && result.P95Millis > float64(settings.StepMaxP95)/float64(time.Millisecond) {
		result.FailReasons = append(result.FailReasons,
			fmt.Sprintf("p95 %.0f ms が、上限 %s を超えました", result.P95Millis, settings.StepMaxP95))
	}
	if window.Requests > 0 && result.Throughput < settings.StepMinThroughput {
		result.FailReasons = append(result.FailReasons,
			fmt.Sprintf("実際の件数 %.0f 件/秒が、目標 %.0f 件/秒の %.0f%% しかありません（下限 %.0f%%）。サーバーの応答が遅く、各ユーザーが前の応答を待っています",
				result.RequestsPerSecond, result.ExpectedRPS, result.Throughput*100, settings.StepMinThroughput*100))
	}
	result.Passed = len(result.FailReasons) == 0
	return result
}

// SummarizeCapacity は、段階ごとの結果から、耐えられた最大の人数をまとめる。
// 段階は、最初に耐えられなかった時点で終わるので、最後の段階だけが、耐えられなかった可能性がある。
func SummarizeCapacity(steps []StepResult, maxUsers int) *Capacity {
	if len(steps) == 0 {
		return nil
	}

	capacity := &Capacity{}
	for _, step := range steps {
		if step.Passed {
			capacity.MaxPassedUsers = step.Users
			continue
		}
		capacity.FailedUsers = step.Users
		break
	}

	switch {
	case capacity.FailedUsers > 0 && capacity.MaxPassedUsers == 0:
		capacity.Summary = fmt.Sprintf("最初の段階（%d 人）で、すでに耐えられませんでした。-step-start を小さくして、もう一度試してください", capacity.FailedUsers)
	case capacity.FailedUsers > 0:
		capacity.Summary = fmt.Sprintf("%d 人まで耐えられました。%d 人で、耐えられなくなりました", capacity.MaxPassedUsers, capacity.FailedUsers)
	case capacity.MaxPassedUsers >= maxUsers:
		capacity.Summary = fmt.Sprintf("上限の %d 人まで、すべて耐えました。限界は、これより上です（-users を増やして、もう一度試してください）", capacity.MaxPassedUsers)
	default:
		capacity.Summary = fmt.Sprintf("%d 人まで耐えました（途中で中断しました）", capacity.MaxPassedUsers)
	}
	return capacity
}
