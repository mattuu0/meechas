package report

import (
	"bytes"
	"fmt"
	"html/template"

	"github.com/meecha/loadtest/metrics"
)

// HTML は、レポートを、単独で開ける HTML ファイル（グラフつき）にする。
func HTML(report *Report) (string, error) {
	view := htmlView{
		Report:      report,
		Title:       "負荷テストの結果 " + report.Meta.RunID,
		StatusRows:  StatusRows(report.Load.Overall),
		Operations:  report.Load.Operations,
		Steps:       report.Steps,
		Capacity:    report.Capacity,
		Interrupted: report.Meta.Interrupted,
	}

	step := report.SeriesStepSeconds
	requests, offered, p50, p95, p99, errorRates := []float64{}, []float64{}, []float64{}, []float64{}, []float64{}, []float64{}
	for _, point := range report.Series {
		requests = append(requests, point.RequestsPerSecond)
		offered = append(offered, report.Config.OfferedRPS)
		p50 = append(p50, point.P50Millis)
		p95 = append(p95, point.P95Millis)
		p99 = append(p99, point.P99Millis)
		errorRates = append(errorRates, point.ErrorRate*100)
	}
	view.ThroughputChart = chartSVG("1 秒あたりのリクエスト数", []ChartLine{
		{Name: "実際", Values: requests, ColorVariable: "--series-1"},
		{Name: "目標（位置情報の送信のみ）", Values: offered, ColorVariable: "--series-2"},
	}, step, "")
	view.LatencyChart = chartSVG("レスポンス時間", []ChartLine{
		{Name: "p50", Values: p50, ColorVariable: "--series-1"},
		{Name: "p95", Values: p95, ColorVariable: "--series-3"},
		{Name: "p99", Values: p99, ColorVariable: "--series-2"},
	}, step, "ms")
	view.ErrorChart = chartSVG("失敗の割合", []ChartLine{
		{Name: "失敗の割合", Values: errorRates, ColorVariable: "--series-2"},
	}, step, "%")

	var output bytes.Buffer
	if err := htmlTemplate.Execute(&output, view); err != nil {
		return "", err
	}
	return output.String(), nil
}

// htmlView は、HTML のテンプレートに渡す内容。
type htmlView struct {
	Report          *Report
	Title           string
	StatusRows      []StatusRow
	Operations      []metrics.OperationSummary
	Steps           []StepResult
	Capacity        *Capacity
	Interrupted     bool
	ThroughputChart template.HTML
	LatencyChart    template.HTML
	ErrorChart      template.HTML
}

var htmlTemplate = template.Must(template.New("report").Funcs(template.FuncMap{
	"percent": func(ratio float64) string { return fmt.Sprintf("%.2f%%", ratio*100) },
	"millis":  formatMillis,
	"width":   func(ratio float64) string { return fmt.Sprintf("%.1f%%", ratio*100) },
}).Parse(htmlSource))

const htmlSource = `<!doctype html>
<html lang="ja">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}}</title>
<style>
:root {
  color-scheme: light;
  --bg: #f6fffc; --surface: #ffffff; --text: #1f2a37; --muted: #5b6776; --border: #d9e2ec;
  --accent: #00806a; --bad: #b42318; --warn: #8a5a00;
  --series-1: #00806a; --series-2: #c2410c; --series-3: #1d4ed8;
}
@media (prefers-color-scheme: dark) {
  :root:not([data-theme="light"]) {
    color-scheme: dark;
    --bg: #0f1a17; --surface: #16231f; --text: #e6efec; --muted: #9fb0aa; --border: #2a3b36;
    --accent: #3ddbb5; --bad: #ff8a80; --warn: #f5c04a;
    --series-1: #3ddbb5; --series-2: #ff9966; --series-3: #7aa7ff;
  }
}
* { box-sizing: border-box; }
body { margin: 0; background: var(--bg); color: var(--text); font: 15px/1.6 system-ui, "Hiragino Sans", "Noto Sans JP", sans-serif; }
main { max-width: 960px; margin: 0 auto; padding: 24px 16px 64px; }
h1 { font-size: 1.5rem; margin: 0 0 4px; }
h2 { font-size: 1.1rem; margin: 32px 0 12px; padding-bottom: 6px; border-bottom: 1px solid var(--border); }
.sub { color: var(--muted); margin: 0 0 20px; }
.cards { display: grid; grid-template-columns: repeat(auto-fit, minmax(150px, 1fr)); gap: 12px; }
.card { background: var(--surface); border: 1px solid var(--border); border-radius: 10px; padding: 12px 14px; }
.card .label { color: var(--muted); font-size: .8rem; }
.card .value { font-size: 1.5rem; font-weight: 700; font-variant-numeric: tabular-nums; }
.card .note { color: var(--muted); font-size: .78rem; }
.panel { background: var(--surface); border: 1px solid var(--border); border-radius: 10px; padding: 14px; margin-bottom: 12px; }
.panel h3 { margin: 0 0 8px; font-size: .95rem; }
.scroll { overflow-x: auto; }
table { border-collapse: collapse; width: 100%; font-variant-numeric: tabular-nums; }
th, td { text-align: left; padding: 6px 10px; border-bottom: 1px solid var(--border); white-space: nowrap; }
th { color: var(--muted); font-weight: 600; font-size: .82rem; }
td.num, th.num { text-align: right; }
.bar { background: var(--border); border-radius: 4px; height: 10px; min-width: 120px; }
.bar > span { display: block; height: 100%; border-radius: 4px; background: var(--accent); }
.bar.bad > span { background: var(--bad); }
.chart { width: 100%; height: auto; display: block; }
.chart .grid { stroke: var(--border); stroke-width: 1; }
.chart .axis { fill: var(--muted); font-size: 11px; }
.legend { list-style: none; display: flex; gap: 16px; padding: 0; margin: 6px 0 0; color: var(--muted); font-size: .85rem; }
.swatch { display: inline-block; width: 14px; height: 4px; border-radius: 2px; margin-right: 6px; vertical-align: middle; }
.interrupted { color: var(--warn); font-weight: 600; }
dl { display: grid; grid-template-columns: max-content 1fr; gap: 4px 16px; margin: 0; }
dt { color: var(--muted); } dd { margin: 0; font-variant-numeric: tabular-nums; }
</style>
</head>
<body>
<main>
<h1>{{.Title}}</h1>
<p class="sub">{{.Report.Config.Target}} ・ {{.Report.Meta.LoadStartedAt.Format "2006-01-02 15:04:05"}} 開始 ・ 乱数の種 {{.Report.Meta.Seed}}
{{if .Interrupted}}<span class="interrupted"> ・ 途中で中断</span>{{end}}</p>

<div class="cards">
  <div class="card"><div class="label">リクエスト数</div><div class="value">{{.Report.Load.Overall.Requests}}</div><div class="note">{{printf "%.1f" .Report.Load.RequestsPerSecond}} 件/秒</div></div>
  <div class="card"><div class="label">成功率</div><div class="value">{{percent .Report.Load.Overall.SuccessRate}}</div><div class="note">失敗 {{.Report.Load.Overall.Failed}} 件</div></div>
  <div class="card"><div class="label">p95 レスポンス</div><div class="value">{{millis .Report.Load.Overall.Latency.P95}}</div><div class="note">p99 {{millis .Report.Load.Overall.Latency.P99}}</div></div>
  <div class="card"><div class="label">目標の負荷</div><div class="value">{{printf "%.1f" .Report.Config.OfferedRPS}}</div><div class="note">件/秒（位置情報のみ）</div></div>
</div>

{{if .Steps}}
<h2>人数を増やした結果（何人まで耐えられたか）</h2>
{{if .Capacity}}<div class="panel"><strong>{{.Capacity.Summary}}</strong></div>{{end}}
<div class="panel scroll"><table>
<thead><tr><th class="num">段階</th><th class="num">人数</th><th class="num">実際 / 目標 (件/秒)</th><th class="num">達成</th><th class="num">失敗</th><th class="num">p50</th><th class="num">p95</th><th>判定</th></tr></thead>
<tbody>{{range .Steps}}<tr><td class="num">{{.Step}}</td><td class="num">{{.Users}}</td><td class="num">{{printf "%.0f" .RequestsPerSecond}} / {{printf "%.0f" .ExpectedRPS}}</td><td class="num">{{percent .Throughput}}</td><td class="num">{{percent .ErrorRate}}</td><td class="num">{{millis .P50Millis}}</td><td class="num">{{millis .P95Millis}}</td><td>{{if .Passed}}耐えた{{else}}<span class="interrupted">✗ 耐えられない</span>{{range .FailReasons}}<br><small>{{.}}</small>{{end}}{{end}}</td></tr>{{end}}</tbody>
</table></div>
{{end}}

<h2>時間ごとの推移</h2>
<div class="panel"><h3>1 秒あたりのリクエスト数</h3>{{.ThroughputChart}}</div>
<div class="panel"><h3>レスポンス時間</h3>{{.LatencyChart}}</div>
<div class="panel"><h3>失敗の割合</h3>{{.ErrorChart}}</div>

<h2>ステータスコード別の割合</h2>
<div class="panel scroll"><table>
<thead><tr><th>種類</th><th class="num">件数</th><th class="num">割合</th><th></th></tr></thead>
<tbody>{{range .StatusRows}}<tr><td>{{.Label}}</td><td class="num">{{.Count}}</td><td class="num">{{percent .Ratio}}</td><td><div class="bar"><span style="width:{{width .Ratio}}"></span></div></td></tr>{{end}}</tbody>
</table></div>

<h2>リクエストの種類別</h2>
<div class="panel scroll"><table>
<thead><tr><th>種類</th><th class="num">件数</th><th class="num">成功率</th><th class="num">平均</th><th class="num">p50</th><th class="num">p95</th><th class="num">p99</th><th class="num">最大</th></tr></thead>
<tbody>{{range .Operations}}<tr><td>{{.Operation}}</td><td class="num">{{.Requests}}</td><td class="num">{{percent .SuccessRate}}</td><td class="num">{{millis .Latency.Mean}}</td><td class="num">{{millis .Latency.P50}}</td><td class="num">{{millis .Latency.P95}}</td><td class="num">{{millis .Latency.P99}}</td><td class="num">{{millis .Latency.Max}}</td></tr>{{end}}</tbody>
</table></div>

<h2>位置情報の更新の内容</h2>
<div class="panel"><dl>
<dt>応答の数</dt><dd>{{.Report.Load.Location.Responses}}</dd>
<dt>近くのフレンド（平均）</dt><dd>{{printf "%.2f" .Report.Load.Location.AverageNearbyFriends}} 人（最大 {{.Report.Load.Location.MaxNearbyFriends}} 人）</dd>
<dt>フレンドが近くにいた応答</dt><dd>{{.Report.Load.Location.ResponsesWithFriends}} 件</dd>
<dt>プライベート範囲で共有せず</dt><dd>{{.Report.Load.Location.NotShared}} 件</dd>
</dl></div>

<h2>事前準備</h2>
<div class="panel scroll"><table>
<thead><tr><th>段階</th><th class="num">合計</th><th class="num">新規</th><th class="num">作成済み</th><th class="num">失敗</th></tr></thead>
<tbody>{{range .Report.Setup.Stages}}<tr><td>{{.Name}}</td><td class="num">{{.Total}}</td><td class="num">{{.Succeeded}}</td><td class="num">{{.AlreadyDone}}</td><td class="num">{{.Failed}}</td></tr>{{end}}</tbody>
</table></div>

<h2>条件</h2>
<div class="panel"><dl>
<dt>ユーザー</dt><dd>{{.Report.Config.Users}} 人（フレンド平均 {{.Report.Config.AverageFriends}} 人）</dd>
<dt>位置情報の送信</dt><dd>{{.Report.Config.Interval}} ごと</dd>
{{if eq .Report.Config.Mode "step"}}<dt>負荷のかけ方</dt><dd>人数を増やす: {{.Report.Config.StepStartUsers}} 人から、{{.Report.Config.StepDuration}} ごとに {{.Report.Config.StepUsers}} 人ずつ、最大 {{.Report.Config.Users}} 人まで</dd>
<dt>判定の基準</dt><dd>失敗 {{percent .Report.Config.StepMaxErrorRate}} 以下 / p95 {{.Report.Config.StepMaxP95}} 以下 / 実際の件数が目標の {{percent .Report.Config.StepMinThroughput}} 以上</dd>{{else}}<dt>負荷の時間</dt><dd>{{.Report.Config.Duration}}（立ち上げ {{.Report.Config.RampUp}}）</dd>{{end}}
<dt>配置</dt><dd>{{.Report.Config.Layout}}（動き回る範囲 半径 {{printf "%.0f" .Report.Config.AreaRadiusMeters}} m、速度 {{printf "%.1f" .Report.Config.SpeedMetersPerSecond}} m/s）</dd>
<dt>密集地 / フレンドの距離</dt><dd>{{.Report.Config.Clusters}} か所（広がり {{printf "%.0f" .Report.Config.ClusterRadiusMeters}} m） / {{printf "%.0f" .Report.Config.FriendDistanceMeters}} m</dd>
<dt>通知距離</dt><dd>{{.Report.Config.RadiusMinMeters}}〜{{.Report.Config.RadiusMaxMeters}} m</dd>
<dt>プライベート範囲</dt><dd>半径 {{.Report.Config.PrivateRadiusMeters}} m（{{percent .Report.Config.PrivateRangeRatio}} のユーザー）</dd>
<dt>追加のリクエスト</dt><dd>{{printf "%.2f" .Report.Config.ExtraRequestRatio}} の確率</dd>
<dt>タイムアウト</dt><dd>{{.Report.Config.RequestTimeout}}</dd>
</dl></div>
</main>
</body>
</html>
`
