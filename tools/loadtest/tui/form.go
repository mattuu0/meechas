package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// labelColumnWidth は、設定フォームの、項目名の欄の幅（表示幅）。
const labelColumnWidth = 30

// viewForm は、設定フォームの画面を作る。
func (model Model) viewForm() string {
	var header []string
	header = append(header,
		titleStyle.Render("meecha 負荷テスト")+mutedStyle.Render("  ─  設定"),
		mutedStyle.Render("モックユーザーとフレンド関係を自動で作り、動きながら位置情報を送り続けます"),
		"",
	)

	var footer []string
	footer = append(footer, "")
	footer = append(footer, model.formStatusLines()...)
	footer = append(footer, mutedStyle.Render("↑↓/Tab 移動   ←→/Space 選択   Ctrl+R 実行   Ctrl+S 設定を保存   Ctrl+O 設定を読み込み   Ctrl+C 終了"))

	bodyHeight := max(model.height-len(header)-len(footer), 5)
	body := model.formBody(bodyHeight)

	return strings.Join(append(append(header, body...), footer...), "\n")
}

// formBody は、設定フォームの項目の一覧を、height 行に収まるように作る。
// 選択中の項目が見えるように、必要なら、スクロールする。
func (model Model) formBody(height int) []string {
	var lines []string
	cursorLine := 0
	previousGroup := ""

	for index, item := range model.fields {
		if item.group != previousGroup {
			if previousGroup != "" {
				lines = append(lines, "")
			}
			lines = append(lines, groupStyle.Render("■ "+item.group))
			previousGroup = item.group
		}
		if index == model.cursor {
			cursorLine = len(lines)
		}
		lines = append(lines, model.formRow(index, item))
	}

	lines = append(lines, "")
	if model.cursor == len(model.fields) {
		cursorLine = len(lines)
	}
	lines = append(lines, model.runButton())

	// 選択中の行が、表示範囲の真ん中あたりに来るようにする。
	start := max(0, min(cursorLine-height/2, len(lines)-height))
	return lines[start:min(start+height, len(lines))]
}

// formRow は、項目 1 行分を作る。
func (model Model) formRow(index int, item field) string {
	selected := index == model.cursor
	marker := "  "
	if selected {
		marker = cursorStyle.Render("▶ ")
	}

	labelStyle := lipgloss.NewStyle().Width(labelColumnWidth)
	enabled := item.enabled == nil || item.enabled(model.settings)
	switch {
	case !enabled:
		labelStyle = labelStyle.Inherit(disabledText)
	case selected:
		labelStyle = labelStyle.Inherit(boldStyle)
	}

	value := model.texts[index]
	_, hasError := model.fieldErrors[index]
	switch {
	case selected && item.kind != kindChoice:
		value = model.input.View()
	case selected && item.kind == kindChoice:
		value = goodStyle.Render("‹ " + value + " ›")
	case hasError:
		value = badStyle.Render(value)
	case !enabled:
		value = disabledText.Render(value)
	}
	if hasError && selected {
		value += "  " + badStyle.Render("✗ "+model.fieldErrors[index])
	}
	return marker + labelStyle.Render(item.label) + " " + value
}

// runButton は、「実行」ボタンの行を作る。
func (model Model) runButton() string {
	marker := "  "
	if model.cursor == len(model.fields) {
		marker = cursorStyle.Render("▶ ")
	}
	return marker + buttonStyle.Render("▶ 実行")
}

// formStatusLines は、フォームの下に表示する、説明・目標の負荷・問題の一覧を作る。
func (model Model) formStatusLines() []string {
	var lines []string

	// 選択中の項目の説明。
	if model.cursor < len(model.fields) {
		lines = append(lines, mutedStyle.Render("説明: "+model.fields[model.cursor].help))
	} else {
		lines = append(lines, mutedStyle.Render("説明: Enter か Ctrl+R で、負荷テストを開始します"))
	}

	// 入力から計算した、目標の負荷。
	if len(model.fieldErrors) == 0 && model.settings.Interval > 0 {
		lines = append(lines, mutedStyle.Render(fmt.Sprintf(
			"目標の負荷: 位置情報 %.1f 件/秒  (%d 人 ÷ %s)   フレンド関係 約 %d 組",
			model.settings.OfferedRequestsPerSecond(), model.settings.Users, model.settings.Interval,
			model.settings.Users*model.settings.AverageFriends/2)))
		if processes := model.settings.ProcessCount(); processes > 1 {
			lines = append(lines, mutedStyle.Render(fmt.Sprintf(
				"プロセス: %d 個に分けて動かします（1 プロセス %d 人まで）", processes, model.settings.UsersPerProcess())))
		}
	}

	// 入力の問題（最大 3 件）。
	if model.flash != "" && model.flashIsOK {
		lines = append(lines, goodStyle.Render("✓ "+model.flash))
	} else if model.flash != "" {
		lines = append(lines, badStyle.Render("⚠ "+model.flash))
	}
	for index, problem := range model.problems {
		if index >= 3 {
			lines = append(lines, badStyle.Render(fmt.Sprintf("  …ほか %d 件", len(model.problems)-3)))
			break
		}
		lines = append(lines, badStyle.Render("✗ "+problem))
	}
	return lines
}
