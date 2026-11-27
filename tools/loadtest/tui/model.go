package tui

import (
	"context"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/meecha/loadtest/config"
	"github.com/meecha/loadtest/report"
	"github.com/meecha/loadtest/runner"
)

// screen は、いま表示している画面。
type screen int

const (
	screenForm   screen = iota // 設定フォーム
	screenRun                  // 実行中（リアルタイムのグラフ）
	screenResult               // 結果
)

// tickInterval は、実行中の画面を更新する間隔。
const tickInterval = 250 * time.Millisecond

// tickMsg は、実行中の画面を更新する合図。
type tickMsg time.Time

// runFinishedMsg は、実行が終わった（レポートを書き出した、または失敗した）ことを表す。
type runFinishedMsg struct {
	report *report.Report
	err    error
}

// Model は、TUI 全体の状態。bubbletea の Model。
type Model struct {
	screen        screen
	width, height int

	// ---- 設定フォーム ----
	initial     config.Config // フォームの初期値（コマンドラインの引数など）
	fields      []field
	texts       []string // 各欄の、いま入力されている文字列
	cursor      int      // 選択中の欄の番号。len(fields) は「実行」ボタン
	input       textinput.Model
	settings    config.Config // 入力から作った設定
	fieldErrors map[int]string
	problems    []string
	flash       string // 実行しようとして止められたときなどの、一時的なメッセージ

	// ---- 実行 ----
	newRun     func(config.Config) *runner.Run
	run        *runner.Run
	cancel     context.CancelFunc
	canceling  bool
	status     runner.Status
	lastReport *report.Report
	runErr     error

	// ---- 結果 ----
	resultPage   int // 0: グラフ、1: 所見と詳細
	resultScroll int
}

// New は、initial を初期値とする、設定フォームから始まる TUI を作る。
func New(initial config.Config) Model {
	return newModel(initial, runner.New)
}

// newModel は、実行の部分を差し替えられる（テスト用）ように、Run の作り方を受け取る。
func newModel(initial config.Config, newRun func(config.Config) *runner.Run) Model {
	fields := buildFields()
	texts := make([]string, len(fields))
	for index, item := range fields {
		texts[index] = item.read(initial)
	}

	input := textinput.New()
	input.Prompt = ""
	input.CharLimit = 200
	input.Width = 40

	model := Model{
		screen:  screenForm,
		width:   100,
		height:  32,
		initial: initial,
		fields:  fields,
		texts:   texts,
		input:   input,
		newRun:  newRun,
	}
	model.recompute()
	model.focus(0)
	return model
}

// Init は、最初に実行するコマンド（カーソルの点滅）を返す。
func (model Model) Init() tea.Cmd {
	return textinput.Blink
}

// recompute は、入力された文字列から、設定・欄ごとのエラー・全体の問題を作り直す。
func (model *Model) recompute() {
	model.settings, model.fieldErrors, model.problems = applyTexts(model.initial, model.fields, model.texts)
}

// focus は、欄 index を選択する。文字入力の欄なら、入力できる状態にする。
func (model *Model) focus(index int) {
	model.cursor = max(0, min(index, len(model.fields)))
	model.input.Blur()
	if model.cursor < len(model.fields) && model.fields[model.cursor].kind != kindChoice {
		model.input.SetValue(model.texts[model.cursor])
		model.input.CursorEnd()
		model.input.Focus()
	}
}

// Update は、キー入力などのメッセージを受け取って、状態を更新する。
func (model Model) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	switch typed := message.(type) {
	case tea.WindowSizeMsg:
		model.width, model.height = typed.Width, typed.Height
		return model, nil

	case tickMsg:
		if model.run != nil && model.screen == screenRun {
			model.status = model.run.Status()
			return model, tickCommand()
		}
		return model, nil

	case runFinishedMsg:
		model.lastReport, model.runErr = typed.report, typed.err
		if model.run != nil {
			model.status = model.run.Status()
		}
		model.screen = screenResult
		model.resultPage, model.resultScroll = 0, 0
		model.cancel = nil
		return model, nil

	case tea.KeyMsg:
		switch model.screen {
		case screenRun:
			return model.updateRun(typed)
		case screenResult:
			return model.updateResult(typed)
		default:
			return model.updateForm(typed)
		}
	}

	// カーソルの点滅などは、文字入力の部品に任せる。
	if model.screen == screenForm && model.cursor < len(model.fields) && model.fields[model.cursor].kind != kindChoice {
		var command tea.Cmd
		model.input, command = model.input.Update(message)
		return model, command
	}
	return model, nil
}

// updateForm は、設定フォームでのキー入力を処理する。
func (model Model) updateForm(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	model.flash = ""

	switch key.String() {
	case "ctrl+c":
		return model, tea.Quit
	case "ctrl+r":
		return model.start()
	case "up", "shift+tab":
		model.focus(model.cursor - 1)
		return model, nil
	case "down", "tab":
		model.focus(model.cursor + 1)
		return model, nil
	case "enter":
		if model.cursor == len(model.fields) {
			return model.start()
		}
		model.focus(model.cursor + 1)
		return model, nil
	}

	// 「実行」ボタンの上では、これ以外のキーは使わない。
	if model.cursor >= len(model.fields) {
		return model, nil
	}

	selected := model.fields[model.cursor]
	if selected.kind == kindChoice {
		switch key.String() {
		case "left", "h":
			model.texts[model.cursor] = cycle(selected.choices, model.texts[model.cursor], -1)
		case "right", "l", " ":
			model.texts[model.cursor] = cycle(selected.choices, model.texts[model.cursor], +1)
		}
		model.recompute()
		return model, nil
	}

	var command tea.Cmd
	model.input, command = model.input.Update(key)
	model.texts[model.cursor] = model.input.Value()
	model.recompute()
	return model, command
}

// cycle は、選択肢の中で、いまの値から direction（+1 か -1）だけ動いた値を返す。端はつながっている。
func cycle(choices []string, current string, direction int) string {
	position := 0
	for index, choice := range choices {
		if choice == current {
			position = index
		}
	}
	return choices[(position+direction+len(choices))%len(choices)]
}

// start は、入力に問題がなければ、負荷テストを開始する。
func (model Model) start() (tea.Model, tea.Cmd) {
	if len(model.fieldErrors) > 0 || len(model.problems) > 0 {
		model.flash = "入力に問題があるため、実行できません。赤い項目を直してください"
		return model, nil
	}

	run := model.newRun(model.settings)
	ctx, cancel := context.WithCancel(context.Background())
	model.run, model.cancel = run, cancel
	model.canceling, model.runErr, model.lastReport = false, nil, nil
	model.status = run.Status()
	model.screen = screenRun

	execute := func() tea.Msg {
		finished, err := run.Execute(ctx)
		return runFinishedMsg{report: finished, err: err}
	}
	return model, tea.Batch(execute, tickCommand())
}

// updateRun は、実行中のキー入力を処理する。
func (model Model) updateRun(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "ctrl+c", "esc", "q":
		// 1 回目は、負荷を止めて、それまでの結果でレポートを作る。もう一度押したら、すぐ終了する。
		if model.canceling {
			return model, tea.Quit
		}
		model.canceling = true
		if model.cancel != nil {
			model.cancel()
		}
	}
	return model, nil
}

// updateResult は、結果の画面でのキー入力を処理する。
func (model Model) updateResult(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "ctrl+c", "q":
		return model, tea.Quit
	case "enter", "r":
		// 設定を変えて、もう一度実行できるように、フォームへ戻る。
		model.screen = screenForm
		model.focus(len(model.fields))
		return model, nil
	case "tab":
		model.resultPage = (model.resultPage + 1) % 2
		model.resultScroll = 0
	case "up", "k":
		model.resultScroll = max(0, model.resultScroll-1)
	case "down", "j":
		model.resultScroll++
	case "pgup":
		model.resultScroll = max(0, model.resultScroll-10)
	case "pgdown":
		model.resultScroll += 10
	}
	return model, nil
}

func tickCommand() tea.Cmd {
	return tea.Tick(tickInterval, func(now time.Time) tea.Msg { return tickMsg(now) })
}

// View は、いまの状態を、画面に表示する文字列にする。
func (model Model) View() string {
	switch model.screen {
	case screenRun:
		return model.viewRun()
	case screenResult:
		return model.viewResult()
	default:
		return model.viewForm()
	}
}
