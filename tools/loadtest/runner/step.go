package runner

import (
	"context"
	"time"

	"github.com/meecha/loadtest/metrics"
	"github.com/meecha/loadtest/report"
)

// runSteps は、人数を少しずつ増やしながら、段階ごとに、サーバーが耐えられるかを判定する。
//
// 1 つの段階は、次の流れ:
//  1. 新しく増えるユーザーを、段階の最初の 4 分の 1 の間に、少しずつ動かし始める（すでに動いているユーザーは止めない）
//  2. 段階の最後まで待つ
//  3. 段階の後半（新しいユーザーが動き出して、落ち着いたあと）の結果から、耐えたかを判定する
//
// 最初に耐えられなかった段階で止める。それまでの段階の結果と、中断したか（Ctrl+C など）を返す。
func (run *Run) runSteps(ctx context.Context, fleet loadFleet, failed <-chan struct{},
	recorder *metrics.Recorder, loadStartedAt time.Time) (steps []report.StepResult, interrupted bool) {

	settings := run.config
	started := 0 // すでに動かし始めたユーザーの数

	for stepIndex := 0; stepIndex < settings.StepCount(); stepIndex++ {
		stepUsers := settings.StepUsersAt(stepIndex)
		run.setStepUsers(stepUsers)

		// 増えた分のユーザーを動かし始める。
		if err := fleet.Start(started, stepUsers, settings.StepDuration/4); err != nil {
			return steps, true
		}
		started = stepUsers

		// 段階の最後まで待つ。
		stepStart := time.Since(loadStartedAt)
		select {
		case <-time.After(settings.StepDuration):
		case <-ctx.Done():
			return steps, true // 途中の段階は、判定しない
		case <-failed:
			return steps, true // 子プロセスが、失敗した
		}

		// 子プロセスの結果は、親に届くまで、少し遅れる。判定の前に、待つ。
		if lag := fleet.Lag(); lag > 0 {
			select {
			case <-time.After(lag):
			case <-ctx.Done():
				return steps, true
			}
		}

		// 段階の後半だけを測る。
		from := int((stepStart + settings.StepDuration/2).Seconds())
		to := int((stepStart + settings.StepDuration).Seconds())
		if to <= from {
			from = max(to-1, 0) // 段階が短くても、最低 1 秒分は測る
		}
		window := recorder.Window(from, to)
		result := report.Judge(stepIndex+1, stepUsers, window, float64(to-from), settings)

		steps = append(steps, result)
		run.addStep(result)
		if !result.Passed {
			break // 限界が見つかったので、止める
		}
	}
	return steps, false
}
