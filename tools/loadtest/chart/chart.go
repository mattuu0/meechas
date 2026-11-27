// Package chart は、ターミナルに表示する折れ線グラフを作る。
//
// 点字文字（⠁⠂⠃…）は、1 文字が縦 4 × 横 2 の点を表せるので、
// 普通の文字より、細かく滑らかな線を描ける。
package chart

import (
	"math"
	"strconv"
	"strings"
)

// Series は、グラフの線 1 本分。
type Series struct {
	Name   string
	Values []float64
}

// Options は、グラフの描き方。
type Options struct {
	// Width と Height は、線を描く部分の大きさ（文字数）。縦軸の値の欄は、これとは別に左に付く。
	Width  int
	Height int

	// Max は、縦軸の最大値。0 以下なら、値から自動で決める。
	Max float64

	// Unit は、縦軸の値の単位（例: "ms"）。
	Unit string
}

// labelWidth は、縦軸の値を表示する欄の幅（文字数）。
const labelWidth = 7

// Colorize は、文字に色を付ける関数。seriesIndex 番目の線の文字（seriesIndex が -1 なら、線以外の文字）を受け取る。
type Colorize func(seriesIndex int, text string) string

// brailleBits は、点字文字の中の、点の位置（[横][縦]）と、対応するビット。
var brailleBits = [2][4]rune{
	{0x01, 0x02, 0x04, 0x40},
	{0x08, 0x10, 0x20, 0x80},
}

// cell は、グラフの 1 文字分。
type cell struct {
	bits   rune // 点字のビット
	series int  // この文字に最も優先して描く線の番号（点がなければ -1）
}

// Render は、グラフを描いて、行ごとの文字列にして返す。
//
// 先に渡した線ほど優先して表示する（同じ文字に複数の線が重なったとき、先頭の線の色になる）。
// 値が 1 つもないときは、空の枠だけを描く。
func Render(series []Series, options Options, colorize Colorize) []string {
	width, height := max(options.Width, 2), max(options.Height, 2)
	axisMax := options.Max
	if axisMax <= 0 {
		axisMax = NiceCeiling(maxValue(series))
	}

	grid := make([][]cell, height)
	for row := range grid {
		grid[row] = make([]cell, width)
		for column := range grid[row] {
			grid[row][column].series = -1
		}
	}

	// 後ろの線から描き、先頭の線が上書きする。
	dotsWide, dotsHigh := width*2, height*4
	for index := len(series) - 1; index >= 0; index-- {
		values := resample(series[index].Values, dotsWide)
		previousX, previousY := -1, -1
		for position, value := range values {
			dotX := position
			if len(values) > 1 && len(values) < dotsWide {
				// 点が少ないときは、全体に引き伸ばす。
				dotX = int(math.Round(float64(position) * float64(dotsWide-1) / float64(len(values)-1)))
			}
			ratio := math.Min(math.Max(value/axisMax, 0), 1)
			dotY := int(math.Round((1 - ratio) * float64(dotsHigh-1)))

			if previousX >= 0 {
				drawLine(grid, previousX, previousY, dotX, dotY, index)
			} else {
				setDot(grid, dotX, dotY, index)
			}
			previousX, previousY = dotX, dotY
		}
	}

	if colorize == nil {
		colorize = func(_ int, text string) string { return text }
	}

	rows := make([]string, height)
	for row := range grid {
		var builder strings.Builder
		builder.WriteString(colorize(-1, axisLabel(row, height, axisMax, options.Unit)))
		builder.WriteString(colorize(-1, "│"))
		for _, cell := range grid[row] {
			if cell.bits == 0 {
				builder.WriteString(" ")
				continue
			}
			builder.WriteString(colorize(cell.series, string(0x2800+cell.bits)))
		}
		rows[row] = builder.String()
	}
	return rows
}

// axisLabel は、行の左に表示する、縦軸の値。上端・中央・下端の行にだけ表示する。
func axisLabel(row int, height int, axisMax float64, unit string) string {
	var text string
	switch row {
	case 0:
		text = FormatValue(axisMax, unit)
	case height / 2:
		text = FormatValue(axisMax/2, unit)
	case height - 1:
		text = FormatValue(0, unit)
	}
	if len([]rune(text)) > labelWidth-1 {
		text = string([]rune(text)[:labelWidth-1])
	}
	return strings.Repeat(" ", labelWidth-1-len([]rune(text))) + text + " "
}

// setDot は、点 (dotX, dotY) を、線 seriesIndex の色で描く。範囲外なら何もしない。
func setDot(grid [][]cell, dotX int, dotY int, seriesIndex int) {
	row, column := dotY/4, dotX/2
	if row < 0 || row >= len(grid) || column < 0 || column >= len(grid[0]) {
		return
	}
	grid[row][column].bits |= brailleBits[dotX%2][dotY%4]
	grid[row][column].series = seriesIndex
}

// drawLine は、2 つの点の間を、ブレゼンハムのアルゴリズムで線でつなぐ。
func drawLine(grid [][]cell, fromX int, fromY int, toX int, toY int, seriesIndex int) {
	deltaX, deltaY := abs(toX-fromX), -abs(toY-fromY)
	stepX, stepY := 1, 1
	if fromX > toX {
		stepX = -1
	}
	if fromY > toY {
		stepY = -1
	}

	errorTerm := deltaX + deltaY
	for {
		setDot(grid, fromX, fromY, seriesIndex)
		if fromX == toX && fromY == toY {
			return
		}
		doubled := 2 * errorTerm
		if doubled >= deltaY {
			errorTerm += deltaY
			fromX += stepX
		}
		if doubled <= deltaX {
			errorTerm += deltaX
			fromY += stepY
		}
	}
}

// resample は、点の数が maxPoints を超えるとき、区間ごとの平均にして、maxPoints 個にまとめる。
func resample(values []float64, maxPoints int) []float64 {
	if len(values) <= maxPoints {
		return values
	}
	resampled := make([]float64, maxPoints)
	for index := range resampled {
		start := index * len(values) / maxPoints
		end := max((index+1)*len(values)/maxPoints, start+1)
		var sum float64
		for _, value := range values[start:end] {
			sum += value
		}
		resampled[index] = sum / float64(end-start)
	}
	return resampled
}

func maxValue(series []Series) float64 {
	largest := 0.0
	for _, line := range series {
		for _, value := range line.Values {
			largest = math.Max(largest, value)
		}
	}
	return largest
}

func abs(value int) int {
	if value < 0 {
		return -value
	}
	return value
}

// NiceCeiling は、値を、1・2・2.5・5 の倍数のような、切りのよい数に切り上げる。0 以下のときは 1 を返す。
func NiceCeiling(value float64) float64 {
	if value <= 0 {
		return 1
	}
	magnitude := math.Pow(10, math.Floor(math.Log10(value)))
	for _, factor := range []float64{1, 2, 2.5, 5, 10} {
		if value <= factor*magnitude {
			return factor * magnitude
		}
	}
	return 10 * magnitude
}

// FormatValue は、縦軸の値を、単位つきの短い文字列にする。
func FormatValue(value float64, unit string) string {
	switch {
	case value >= 1000 && unit == "ms":
		return trimZero(value/1000) + "s"
	case value >= 100 || value == math.Trunc(value):
		return trimZero(math.Round(value)) + unit
	case value >= 10:
		return trimZero(math.Round(value*10)/10) + unit
	default:
		return trimZero(math.Round(value*100)/100) + unit
	}
}

func trimZero(value float64) string {
	text := strings.TrimRight(strings.TrimRight(strconvFormat(value), "0"), ".")
	if text == "" {
		return "0"
	}
	return text
}

func strconvFormat(value float64) string {
	return strconv.FormatFloat(value, 'f', 2, 64)
}
