package report

import (
	"fmt"
	"html/template"
	"math"
	"strings"

	"github.com/meecha/loadtest/chart"
)

// ChartLine は、グラフの線 1 本分。
type ChartLine struct {
	Name   string
	Values []float64

	// ColorVariable は、線の色を表す CSS 変数の名前（例: "--series-1"）。
	ColorVariable string
}

// chartSVG は、折れ線グラフを、SVG（HTML に埋め込める文字列）にする。
//
// 外部のライブラリを使わず、単独の HTML ファイルだけで、グラフまで見られるようにするためのもの。
// xLabel は横軸の単位（例: "経過時間 (秒)"）、unit は縦軸の値の単位（例: "ms"）。
func chartSVG(title string, lines []ChartLine, stepSeconds int, unit string) template.HTML {
	const (
		width        = 720
		height       = 220
		marginLeft   = 56
		marginRight  = 12
		marginTop    = 12
		marginBottom = 28
	)
	plotWidth := float64(width - marginLeft - marginRight)
	plotHeight := float64(height - marginTop - marginBottom)

	// 縦軸の最大値は、全部の線の最大値を、切りのよい数に切り上げたもの。
	maxValue, pointCount := 0.0, 0
	for _, line := range lines {
		pointCount = max(pointCount, len(line.Values))
		for _, value := range line.Values {
			maxValue = math.Max(maxValue, value)
		}
	}
	axisMax := chart.NiceCeiling(maxValue)

	var builder strings.Builder
	fmt.Fprintf(&builder, `<svg viewBox="0 0 %d %d" role="img" aria-label="%s" class="chart">`, width, height, template.HTMLEscapeString(title))

	// 横線（目盛り）と縦軸の値。
	for tick := 0; tick <= 4; tick++ {
		value := axisMax * float64(tick) / 4
		positionY := float64(marginTop) + plotHeight*(1-float64(tick)/4)
		fmt.Fprintf(&builder, `<line x1="%d" y1="%.1f" x2="%d" y2="%.1f" class="grid"/>`, marginLeft, positionY, width-marginRight, positionY)
		fmt.Fprintf(&builder, `<text x="%d" y="%.1f" class="axis" text-anchor="end">%s</text>`, marginLeft-6, positionY+4, formatAxis(value, unit))
	}

	// 横軸（経過時間）。
	if pointCount > 1 {
		totalSeconds := (pointCount - 1) * stepSeconds
		for tick := 0; tick <= 4; tick++ {
			seconds := totalSeconds * tick / 4
			positionX := float64(marginLeft) + plotWidth*float64(tick)/4
			anchor := "middle"
			if tick == 0 {
				anchor = "start"
			} else if tick == 4 {
				anchor = "end"
			}
			fmt.Fprintf(&builder, `<text x="%.1f" y="%d" class="axis" text-anchor="%s">%d 秒</text>`, positionX, height-8, anchor, seconds)
		}
	}

	// 線。
	for _, line := range lines {
		if len(line.Values) == 0 {
			continue
		}
		points := make([]string, len(line.Values))
		for index, value := range line.Values {
			positionX := float64(marginLeft)
			if pointCount > 1 {
				positionX += plotWidth * float64(index) / float64(pointCount-1)
			}
			positionY := float64(marginTop) + plotHeight*(1-value/axisMax)
			points[index] = fmt.Sprintf("%.1f,%.1f", positionX, positionY)
		}
		fmt.Fprintf(&builder, `<polyline points="%s" fill="none" stroke="var(%s)" stroke-width="2" stroke-linejoin="round"><title>%s</title></polyline>`,
			strings.Join(points, " "), line.ColorVariable, template.HTMLEscapeString(line.Name))
	}
	builder.WriteString(`</svg>`)

	// 凡例（色だけに頼らず、名前と一緒に示す）。
	builder.WriteString(`<ul class="legend">`)
	for _, line := range lines {
		fmt.Fprintf(&builder, `<li><span class="swatch" style="background:var(%s)"></span>%s</li>`, line.ColorVariable, template.HTMLEscapeString(line.Name))
	}
	builder.WriteString(`</ul>`)
	return template.HTML(builder.String())
}

// formatAxis は、縦軸の目盛りの値を、単位つきの短い文字列にする。
func formatAxis(value float64, unit string) string {
	switch {
	case value >= 100 || value == math.Trunc(value):
		return fmt.Sprintf("%.0f%s", value, unit)
	case value >= 10:
		return fmt.Sprintf("%.1f%s", value, unit)
	default:
		return fmt.Sprintf("%.2f%s", value, unit)
	}
}
