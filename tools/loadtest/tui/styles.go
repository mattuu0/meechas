// Package tui は、負荷テストを、ターミナルの画面（TUI）から設定・実行・確認できるようにする。
package tui

import "github.com/charmbracelet/lipgloss"

// 色。明るい背景・暗い背景のどちらでも読めるように、両方を用意する。
var (
	colorMain   = lipgloss.AdaptiveColor{Light: "#00806a", Dark: "#3ddbb5"}
	colorWarm   = lipgloss.AdaptiveColor{Light: "#c2410c", Dark: "#ff9966"}
	colorCool   = lipgloss.AdaptiveColor{Light: "#1d4ed8", Dark: "#7aa7ff"}
	colorBad    = lipgloss.AdaptiveColor{Light: "#b42318", Dark: "#ff8a80"}
	colorMuted  = lipgloss.AdaptiveColor{Light: "#5b6776", Dark: "#9fb0aa"}
	colorText   = lipgloss.AdaptiveColor{Light: "#1f2a37", Dark: "#e6efec"}
	colorBorder = lipgloss.AdaptiveColor{Light: "#c4d0dc", Dark: "#3a4b46"}
)

var (
	titleStyle   = lipgloss.NewStyle().Bold(true).Foreground(colorMain)
	mutedStyle   = lipgloss.NewStyle().Foreground(colorMuted)
	boldStyle    = lipgloss.NewStyle().Bold(true).Foreground(colorText)
	badStyle     = lipgloss.NewStyle().Foreground(colorBad)
	goodStyle    = lipgloss.NewStyle().Foreground(colorMain)
	groupStyle   = lipgloss.NewStyle().Bold(true).Foreground(colorCool)
	cursorStyle  = lipgloss.NewStyle().Bold(true).Foreground(colorMain)
	buttonStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#ffffff")).Background(lipgloss.Color("#00806a")).Padding(0, 2)
	disabledText = lipgloss.NewStyle().Foreground(colorMuted).Faint(true)
	frameStyle   = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(colorBorder).Padding(0, 1)
)

// seriesColors は、グラフの線の色（先頭が主役）。
var seriesColors = []lipgloss.TerminalColor{colorMain, colorWarm, colorCool}

// colorizeSeries は、グラフの線の文字に、線ごとの色を付ける。
func colorizeSeries(seriesIndex int, text string) string {
	if seriesIndex < 0 || seriesIndex >= len(seriesColors) {
		return mutedStyle.Render(text)
	}
	return lipgloss.NewStyle().Foreground(seriesColors[seriesIndex]).Render(text)
}
