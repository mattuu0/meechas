package tui

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/meecha/loadtest/config"
)

// fieldKind は、入力欄の種類。
type fieldKind int

const (
	kindText     fieldKind = iota // 文字列
	kindNumber                    // 数値（整数・小数）
	kindDuration                  // 時間（例: 30s、5m）
	kindChoice                    // 選択肢から選ぶ（← → で切り替え）
)

// field は、設定フォームの入力欄 1 つ分。
type field struct {
	// group は、この欄が属する見出し。
	group string

	label string
	help  string

	kind fieldKind

	// choices は、kindChoice の選択肢。
	choices []string

	// read は、設定から、入力欄に表示する文字列を取り出す。
	read func(settings config.Config) string

	// write は、入力された文字列を、設定に反映する。変換できなければエラーを返す。
	write func(settings *config.Config, text string) error

	// enabled は、いまの設定で、この欄が意味を持つか。false なら、薄く表示する。nil なら常に有効。
	enabled func(settings config.Config) bool
}

// 選択肢の表示（真偽値）。
const (
	choiceYes = "はい"
	choiceNo  = "いいえ"
)

// buildFields は、設定フォームの入力欄の一覧を作る。
func buildFields() []field {
	usesClusters := func(settings config.Config) bool { return settings.Layout == config.LayoutClustered }
	usesFriendDistance := func(settings config.Config) bool { return settings.Layout == config.LayoutFriendGroups }
	setsRadius := func(settings config.Config) bool { return settings.SetRadius }
	stepMode := func(settings config.Config) bool { return settings.Mode == config.ModeStep }

	fields := []field{
		// ---- 対象と認証 ----
		textField("対象と認証", "対象の URL", "負荷をかける backend (api) の URL。例: http://localhost:8080",
			func(settings *config.Config) *string { return &settings.Target }),
		textField("対象と認証", "秘密鍵のパス", "JWT に署名する RSA 秘密鍵 (PEM)。モックユーザーのトークンを、この鍵で作ります",
			func(settings *config.Config) *string { return &settings.PrivateKeyPath }),
		textField("対象と認証", "issuer", "トークンの iss。backend の JWT_ISSUER と同じにします",
			func(settings *config.Config) *string { return &settings.Issuer }),
		textField("対象と認証", "audience", "トークンの aud。backend の JWT_AUDIENCE と同じにします",
			func(settings *config.Config) *string { return &settings.Audience }),

		textField("対象と認証", "接続元 IP のヘッダー", "ユーザーごとに別の接続元 IP を名乗るヘッダー名。例: CF-Connecting-IP (本番と同じ gateway の、接続元ごとのアクセス制限を再現する)。空なら付けない",
			func(settings *config.Config) *string { return &settings.ClientIPHeader }),

		// ---- 事前準備 ----
		choiceField("事前準備", "事前準備の方法", "api: API 経由 (本番と同じ経路だが、人数とフレンドが多いと、とても遅い) / db: PostgreSQL に直接書き込む (桁違いに速い。負荷テスト用の環境向け)",
			config.SetupModes(), func(settings *config.Config) *string { return &settings.SetupMode }),
		enabledWhen(textField("事前準備", "データベースの URL", "事前準備の方法が db のとき、およびスナップショットで使う、PostgreSQL の接続先。初期値は、task staging:* が設定した、ステージングの接続先。パスワードを含むので、設定ファイルには保存されません",
			func(settings *config.Config) *string { return &settings.DatabaseURL }), func(settings config.Config) bool {
			return settings.SetupMode == config.SetupDatabase || settings.SnapshotFile != ""
		}),
		textField("事前準備", "スナップショットのファイル", "準備した状態を保存する SQL ファイル (.gz なら圧縮)。ファイルがなければ、準備して保存し、あれば、準備をスキップして復元します。空なら使いません。データベースの URL が必要",
			func(settings *config.Config) *string { return &settings.SnapshotFile }),

		// ---- 負荷 ----
		intField("負荷", "ユーザー数", "作るモックユーザーの人数 (2〜99999)。人数を増やすモードでは、増やしていく上限の人数",
			func(settings *config.Config) *int { return &settings.Users }),
		intField("負荷", "フレンドの平均人数", "1 人あたりのフレンドの平均人数。多いほど、近くのフレンドの処理が重くなります",
			func(settings *config.Config) *int { return &settings.AverageFriends }),
		durationField("負荷", "位置情報の送信間隔", "各ユーザーが位置情報を送る間隔。例: 3s (アプリと同じ)、500ms",
			func(settings *config.Config) *time.Duration { return &settings.Interval }),
		durationField("負荷", "負荷の時間", "負荷をかける時間 (事前準備は含まない)。例: 60s、10m、1h",
			func(settings *config.Config) *time.Duration { return &settings.Duration }),
		durationField("負荷", "立ち上げ時間", "全ユーザーが送信を始めるまでにかける時間。一斉に始まるのを避けます",
			func(settings *config.Config) *time.Duration { return &settings.RampUp }),
		floatField("負荷", "追加リクエストの確率", "位置情報の送信のたびに、フレンド一覧などの取得を追加で行う確率 (0〜1)",
			func(settings *config.Config) *float64 { return &settings.ExtraRequestRatio }),

		// ---- ユーザーの位置と動き ----
		floatField("負荷", "1 プロセスの件数の上限 (件/秒)", "負荷をかけるツール自身が、1 プロセスで出す件数の上限。人数が多いと、ユーザーを複数のプロセスに分けて動かします。0 なら 1 プロセスにまとめる。初期値 400",
			func(settings *config.Config) *float64 { return &settings.MaxRPSPerProcess }),
		intField("負荷", "最大プロセス数", "起動するプロセスの数の上限。0 なら、必要な数だけ。上限に達すると、1 プロセスあたりのユーザーが増えます",
			func(settings *config.Config) *int { return &settings.MaxProcesses }),

		// ---- 限界の測定 ----
		choiceField("限界の測定", "負荷のかけ方", "steady: 決めた人数で、決めた時間、一定の負荷 / step: 人数を少しずつ増やして、何人まで耐えられるか (限界) を調べる。step のとき「ユーザー数」が上限",
			config.Modes(), func(settings *config.Config) *string { return &settings.Mode }),
		enabledWhen(intField("限界の測定", "最初の人数", "人数を増やすモードで、最初の段階の人数",
			func(settings *config.Config) *int { return &settings.StepStartUsers }), stepMode),
		enabledWhen(intField("限界の測定", "1 段階ごとに増やす人数", "人数を増やすモードで、1 段階ごとに増やす人数",
			func(settings *config.Config) *int { return &settings.StepUsers }), stepMode),
		enabledWhen(durationField("限界の測定", "1 段階の長さ", "人数を増やすモードで、1 段階の長さ。段階の後半 (新しい人が動き出して落ち着いたあと) を測って判定します",
			func(settings *config.Config) *time.Duration { return &settings.StepDuration }), stepMode),
		enabledWhen(floatField("限界の測定", "判定: 失敗の割合の上限", "これを超えたら、耐えられなかったと判定します (0〜1。0.01 = 1%)",
			func(settings *config.Config) *float64 { return &settings.StepMaxErrorRate }), stepMode),
		enabledWhen(durationField("限界の測定", "判定: p95 の上限", "p95 のレスポンス時間がこれを超えたら、耐えられなかったと判定します。例: 1s、500ms",
			func(settings *config.Config) *time.Duration { return &settings.StepMaxP95 }), stepMode),
		enabledWhen(floatField("限界の測定", "判定: 件数の達成率の下限", "実際の件数が、目標の件数のこの割合を下回ったら、耐えられなかったと判定します (0〜1)。サーバーが遅くなると、各ユーザーは前の応答を待つので、件数が減ります",
			func(settings *config.Config) *float64 { return &settings.StepMinThroughput }), stepMode),

		choiceField("位置と動き", "配置", "最初の位置の決め方。uniform=一様 / clustered=密集地に集める / friend-groups=近くの人をフレンドにする",
			config.Layouts(), func(settings *config.Config) *string { return &settings.Layout }),
		floatField("位置と動き", "動き回る範囲の半径 (m)", "ユーザーが動き回る範囲の半径",
			func(settings *config.Config) *float64 { return &settings.AreaRadiusMeters }),
		floatField("位置と動き", "移動速度 (m/秒)", "徒歩 1.4 / 自転車 5 / 車 15。0 なら動かない",
			func(settings *config.Config) *float64 { return &settings.SpeedMetersPerSecond }),
		enabledWhen(intField("位置と動き", "密集地の数", "配置が clustered のとき。ユーザーが集まる場所の数",
			func(settings *config.Config) *int { return &settings.Clusters }), usesClusters),
		enabledWhen(floatField("位置と動き", "密集地の広がり (m)", "配置が clustered のとき。密集地 1 つの半径",
			func(settings *config.Config) *float64 { return &settings.ClusterRadiusMeters }), usesClusters),
		enabledWhen(floatField("位置と動き", "フレンド間の距離 (m)", "配置が friend-groups のとき。この距離以内の人から、フレンドを選ぶ",
			func(settings *config.Config) *float64 { return &settings.FriendDistanceMeters }), usesFriendDistance),
		floatField("位置と動き", "中心の緯度", "動き回る範囲の中心の緯度 (初期値は東京駅)",
			func(settings *config.Config) *float64 { return &settings.CenterLatitude }),
		floatField("位置と動き", "中心の経度", "動き回る範囲の中心の経度",
			func(settings *config.Config) *float64 { return &settings.CenterLongitude }),

		// ---- 距離の設定 ----
		boolField("距離の設定", "通知距離を設定する", "はい: ユーザーごとに通知距離を設定する / いいえ: backend の初期値 (500m) のまま",
			func(settings *config.Config) *bool { return &settings.SetRadius }),
		enabledWhen(intField("距離の設定", "通知距離の最小 (m)", "50〜10000。最小と最大が同じなら、全員が同じ距離になります",
			func(settings *config.Config) *int { return &settings.RadiusMinMeters }), setsRadius),
		enabledWhen(intField("距離の設定", "通知距離の最大 (m)", "50〜10000",
			func(settings *config.Config) *int { return &settings.RadiusMaxMeters }), setsRadius),
		floatField("距離の設定", "プライベート範囲のユーザー割合", "プライベート範囲 (この中では位置を共有しない) を持つユーザーの割合 (0〜1)",
			func(settings *config.Config) *float64 { return &settings.PrivateRangeRatio }),
		intField("距離の設定", "プライベート範囲の半径 (m)", "10〜5000。ユーザーの最初の位置を中心にした円",
			func(settings *config.Config) *int { return &settings.PrivateRadiusMeters }),

		// ---- その他 ----
		seedField("その他", "乱数の種", "0 なら実行のたびに、新しく決めます。同じ値なら、同じユーザー・フレンド関係・動きになります。設定を保存すると、決まった値がファイルに書かれます"),
		durationField("その他", "タイムアウト", "1 リクエストのタイムアウト",
			func(settings *config.Config) *time.Duration { return &settings.RequestTimeout }),
		intField("その他", "事前準備の並列数", "API 経由の事前準備で、ユーザー登録などを、同時にいくつ行うか。大きくしすぎると、サーバーの DB 接続が尽きて止まることがある",
			func(settings *config.Config) *int { return &settings.SetupConcurrency }),
		textField("その他", "レポートの出力先", "この下に、実行ごとのフォルダを作ります",
			func(settings *config.Config) *string { return &settings.OutputDir }),

		// ---- 設定ファイル ----
		textField("設定ファイル", "ファイルのパス", "Ctrl+S で、いまの設定をこの JSON ファイルに保存 / Ctrl+O で、このファイルから読み込み",
			func(settings *config.Config) *string { return &settings.ConfigFile }),
	}

	// 一定の負荷のときだけ使う項目は、人数を増やすモードでは、薄く表示する。
	for index := range fields {
		if fields[index].label == "負荷の時間" || fields[index].label == "立ち上げ時間" {
			fields[index].enabled = func(settings config.Config) bool { return settings.Mode != config.ModeStep }
		}
	}
	return fields
}

func enabledWhen(item field, enabled func(config.Config) bool) field {
	item.enabled = enabled
	return item
}

func textField(group string, label string, help string, access func(*config.Config) *string) field {
	return field{
		group: group, label: label, help: help, kind: kindText,
		read: func(settings config.Config) string { return *access(&settings) },
		write: func(settings *config.Config, text string) error {
			*access(settings) = strings.TrimSpace(text)
			return nil
		},
	}
}

func choiceField(group string, label string, help string, choices []string, access func(*config.Config) *string) field {
	return field{
		group: group, label: label, help: help, kind: kindChoice, choices: choices,
		read: func(settings config.Config) string { return *access(&settings) },
		write: func(settings *config.Config, text string) error {
			*access(settings) = text
			return nil
		},
	}
}

func boolField(group string, label string, help string, access func(*config.Config) *bool) field {
	return field{
		group: group, label: label, help: help, kind: kindChoice, choices: []string{choiceYes, choiceNo},
		read: func(settings config.Config) string {
			if *access(&settings) {
				return choiceYes
			}
			return choiceNo
		},
		write: func(settings *config.Config, text string) error {
			*access(settings) = text == choiceYes
			return nil
		},
	}
}

func intField(group string, label string, help string, access func(*config.Config) *int) field {
	return field{
		group: group, label: label, help: help, kind: kindNumber,
		read: func(settings config.Config) string { return strconv.Itoa(*access(&settings)) },
		write: func(settings *config.Config, text string) error {
			value, err := strconv.Atoi(strings.TrimSpace(text))
			if err != nil {
				return errors.New("整数で入力してください")
			}
			*access(settings) = value
			return nil
		},
	}
}

func floatField(group string, label string, help string, access func(*config.Config) *float64) field {
	return field{
		group: group, label: label, help: help, kind: kindNumber,
		read: func(settings config.Config) string {
			return strconv.FormatFloat(*access(&settings), 'f', -1, 64)
		},
		write: func(settings *config.Config, text string) error {
			value, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
			if err != nil {
				return errors.New("数値で入力してください")
			}
			*access(settings) = value
			return nil
		},
	}
}

func durationField(group string, label string, help string, access func(*config.Config) *time.Duration) field {
	return field{
		group: group, label: label, help: help, kind: kindDuration,
		read: func(settings config.Config) string { return access(&settings).String() },
		write: func(settings *config.Config, text string) error {
			duration, err := parseDuration(text)
			if err != nil {
				return err
			}
			*access(settings) = duration
			return nil
		},
	}
}

func seedField(group string, label string, help string) field {
	return field{
		group: group, label: label, help: help, kind: kindNumber,
		read: func(settings config.Config) string { return strconv.FormatInt(settings.Seed, 10) },
		write: func(settings *config.Config, text string) error {
			value, err := strconv.ParseInt(strings.TrimSpace(text), 10, 64)
			if err != nil {
				return errors.New("整数で入力してください")
			}
			settings.Seed = value
			return nil
		},
	}
}

// parseDuration は、時間の入力を解釈する。単位つき（30s、5m、1h30m）のほかに、
// 単位のない数値は、秒として扱う（"60" は 60 秒）。
func parseDuration(text string) (time.Duration, error) {
	text = strings.TrimSpace(text)
	if duration, err := time.ParseDuration(text); err == nil {
		return duration, nil
	}
	if seconds, err := strconv.ParseFloat(text, 64); err == nil {
		return time.Duration(seconds * float64(time.Second)), nil
	}
	return 0, fmt.Errorf("時間で入力してください（例: 30s、5m、1h）")
}

// applyTexts は、各欄の文字列を、初期の設定に反映して、設定を作る。
//
// 変換できなかった欄は、欄の番号をキーにしたエラーとして返し、その欄は初期値のままにする。
// 変換できた設定について、全体の検証（Validate）で見つかった問題は、problems として返す。
func applyTexts(initial config.Config, fields []field, texts []string) (settings config.Config, fieldErrors map[int]string, problems []string) {
	settings = initial
	fieldErrors = map[int]string{}
	for index, item := range fields {
		if err := item.write(&settings, texts[index]); err != nil {
			fieldErrors[index] = err.Error()
		}
	}

	// Validate は、複数の問題を改行でつないで返すので、1 行ずつに分ける。
	if err := settings.Validate(); err != nil {
		for _, line := range strings.Split(err.Error(), "\n") {
			if strings.TrimSpace(line) != "" {
				problems = append(problems, line)
			}
		}
	}
	return settings, fieldErrors, problems
}
