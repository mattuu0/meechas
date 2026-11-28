// Package config は、負荷テストの設定（コマンドラインの引数）を扱う。
package config

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"math/rand/v2"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"
)

// ユーザーの最初の配置の種類。
const (
	// LayoutUniform は、動き回る範囲の中に、一様にばらまく。
	LayoutUniform = "uniform"

	// LayoutClustered は、いくつかの密集地（駅前など）に集める。
	LayoutClustered = "clustered"

	// LayoutFriendGroups は、近くにいる人同士をフレンドにする。フレンドが実際に近くにいるので、近くのフレンドを探す処理が重くなる。
	LayoutFriendGroups = "friend-groups"
)

// 事前準備（ユーザーやフレンド関係の登録）の方法。
const (
	// SetupAPI は、backend の API を通して登録する。本番と同じ経路で確実だが、人数やフレンドが多いと、とても時間がかかる。
	SetupAPI = "api"

	// SetupDatabase は、PostgreSQL に直接書き込む。API を通さないので、桁違いに速い。
	// 負荷テスト用の環境（ステージングなど）で、大量のデータを用意するときに使う。
	SetupDatabase = "db"
)

// SetupModes は、選べる事前準備の方法の一覧。
func SetupModes() []string {
	return []string{SetupAPI, SetupDatabase}
}

// DefaultDatabaseURL は、-database-url を指定しなかったときの、PostgreSQL の接続先。
//
// 環境変数 LOADTEST_DATABASE_URL があれば、それを使う（task staging:* が、ステージングの接続先を設定する）。
// なければ、ステージングの PostgreSQL（docker-compose.staging.yml）に、ホストから直接つなぐための、公開用のポートの接続先。
// ユーザー名・パスワード・DB 名は、.env.staging.example の初期値と同じ。
func DefaultDatabaseURL() string {
	if fromEnvironment := os.Getenv("LOADTEST_DATABASE_URL"); fromEnvironment != "" {
		return fromEnvironment
	}
	return "postgres://meecha:staging-postgres-password@localhost:15433/meecha?sslmode=disable"
}

// 負荷のかけ方。
const (
	// ModeSteady は、決めた人数で、決めた時間、一定の負荷をかける。
	ModeSteady = "steady"

	// ModeStep は、人数を少しずつ増やして、何人まで耐えられるか（限界）を調べる。
	ModeStep = "step"
)

// Modes は、選べる負荷のかけ方の一覧。
func Modes() []string {
	return []string{ModeSteady, ModeStep}
}

// Layouts は、選べる配置の一覧。
func Layouts() []string {
	return []string{LayoutUniform, LayoutClustered, LayoutFriendGroups}
}

// Config は、負荷テスト 1 回分の設定。
type Config struct {
	// Target は、負荷をかける backend（api）の URL。例: http://localhost:8080
	Target string

	// PrivateKeyPath は、JWT に署名する RSA 秘密鍵（PEM）のパス。
	// この鍵で、モックユーザーのアクセストークンをツールが自分で作る（auth サービスは不要）。
	PrivateKeyPath string

	// Issuer と Audience は、トークンの iss と aud。backend の JWT_ISSUER / JWT_AUDIENCE と同じにする。
	Issuer   string
	Audience string

	// TokenTTL は、ツールが作るアクセストークンの有効期間。
	TokenTTL time.Duration

	// ClientIPHeader は、ユーザーごとの接続元 IP を名乗る、HTTP ヘッダーの名前（例: CF-Connecting-IP）。
	// 空なら、何も付けない。
	//
	// 本番の gateway (nginx) は、このヘッダーで接続元を区別して、アクセス数を制限している。
	// 1 台から負荷をかけると、全員が同じ接続元に見えて、すぐ制限にかかってしまう。
	// ユーザーごとに別の IP を名乗ることで、実際の利用者のように、接続元ごとの制限がかかるようにする。
	ClientIPHeader string

	// Users は、作るモックユーザーの人数。
	Users int

	// AverageFriends は、1 人あたりのフレンドの平均人数。
	AverageFriends int

	// Interval は、各ユーザーが位置情報を送る間隔。
	Interval time.Duration

	// Duration は、負荷をかける時間（事前準備の時間は含まない）。
	Duration time.Duration

	// RampUp は、全ユーザーが送信を始めるまでにかける時間（一斉に始まらないようにする）。
	RampUp time.Duration

	// Mode は、負荷のかけ方（steady か step）。step のときは、Users が、増やしていく人数の上限になる。
	// 準備するユーザー・フレンド関係は、上限の人数分。
	Mode string

	// StepStartUsers は、step のときの、最初の段階の人数。
	StepStartUsers int

	// StepUsers は、step のときの、1 段階ごとに増やす人数。
	StepUsers int

	// StepDuration は、step のときの、1 段階の長さ。段階の後半（人数が増えて落ち着いたあと）を測って、判定する。
	StepDuration time.Duration

	// StepMaxErrorRate は、step のときの、段階が「耐えた」と言える、失敗の割合の上限（0〜1）。
	StepMaxErrorRate float64

	// StepMaxP95 は、step のときの、段階が「耐えた」と言える、p95 レスポンス時間の上限。
	StepMaxP95 time.Duration

	// StepMinThroughput は、step のときの、段階が「耐えた」と言える、目標の件数に対する実際の件数の割合の下限（0〜1）。
	// サーバーが遅くなると、各ユーザーは前の応答を待つので、送れる件数が減る。それを見つけるための値。
	StepMinThroughput float64

	// MaxRPSPerProcess は、1 つのプロセスが出す、リクエストの件数（件/秒）の上限。
	// 負荷をかけるツール自身が、1 プロセスでは、あまり多くの件数を出せない（CPU を使い切る）ので、
	// 人数が多いときは、ユーザーを、複数のプロセスに分けて動かす。0 なら、1 プロセスにまとめる。
	MaxRPSPerProcess float64

	// MaxProcesses は、起動するプロセスの数の上限。0 なら、上限なし（必要な数だけ起動する）。
	// 上限に達すると、1 プロセスあたりのユーザーを増やして、収める（MaxRPSPerProcess を超える）。
	MaxProcesses int

	// CenterLatitude / CenterLongitude は、ユーザーが動き回る範囲の中心。
	CenterLatitude  float64
	CenterLongitude float64

	// AreaRadiusMeters は、ユーザーが動き回る範囲の半径（メートル）。
	AreaRadiusMeters float64

	// SpeedMetersPerSecond は、ユーザーの移動速度（メートル/秒）。徒歩は約 1.4、自転車は約 5、車は約 15。0 なら動かない。
	SpeedMetersPerSecond float64

	// Layout は、ユーザーの最初の位置の決め方（uniform、clustered、friend-groups）。
	Layout string

	// Clusters は、Layout が clustered のときの、密集地の数。
	Clusters int

	// ClusterRadiusMeters は、Layout が clustered のときの、密集地 1 つの広がり（半径、メートル）。
	ClusterRadiusMeters float64

	// FriendDistanceMeters は、Layout が friend-groups のときの、フレンドを選ぶ距離（メートル）。この範囲の人からフレンドを選ぶ。
	FriendDistanceMeters float64

	// ExtraRequestRatio は、位置情報の送信のたびに、一覧の取得などを追加で行う確率（0〜1）。
	ExtraRequestRatio float64

	// PrivateRangeRatio は、プライベート範囲（除外範囲）を設定するユーザーの割合（0〜1）。
	PrivateRangeRatio float64

	// SetRadius が true なら、ユーザーごとに通知距離を設定する（RadiusMin〜RadiusMax の範囲でランダム）。
	// false なら、設定せず、backend の初期値のままにする。
	SetRadius bool

	// RadiusMinMeters と RadiusMaxMeters は、通知距離の範囲（メートル）。同じ値にすると固定になる。
	RadiusMinMeters int
	RadiusMaxMeters int

	// PrivateRadiusMeters は、プライベート範囲の半径（メートル）。
	PrivateRadiusMeters int

	// Seed は、乱数の種。同じ値なら、同じユーザー・同じフレンド関係・同じ動きになる（再現するための値）。
	// 0 のときは、実行（または保存）のときに、新しく決める。
	Seed int64

	// RequestTimeout は、1 リクエストのタイムアウト。
	RequestTimeout time.Duration

	// SetupMode は、事前準備の方法（api か db）。
	SetupMode string

	// DatabaseURL は、SetupMode が db のとき、およびスナップショットの保存・復元のときの、PostgreSQL の接続先。
	// パスワードを含むので、設定ファイルやレポートには書き出さない。-database-url か、環境変数 LOADTEST_DATABASE_URL で渡す。
	DatabaseURL string

	// SnapshotFile は、事前準備した状態を保存する SQL ファイルのパス（空なら使わない）。
	// ファイルがなければ、準備して、その状態を保存する。ファイルがあれば、準備をスキップして、復元する。
	// 保存・復元には、DatabaseURL が必要。
	SnapshotFile string

	// SetupConcurrency は、事前準備（API 経由のとき）の並列数。
	SetupConcurrency int

	// MaxSetupFailureRatio は、事前準備の失敗がこの割合を超えたら、負荷をかけずに中止する（0〜1）。
	MaxSetupFailureRatio float64

	// OutputDir は、レポートの出力先。この下に、実行ごとのフォルダを作る。
	OutputDir string

	// ProgressInterval は、実行中に進捗を表示する間隔。
	ProgressInterval time.Duration

	// ConfigFile は、設定を保存・読み込みする JSON ファイルのパス。TUI の「設定ファイル」の欄で使う。
	// -config で指定したファイルは、起動時に読み込まれる。ファイルには保存されない。
	ConfigFile string
}

// Default は、引数を指定しなかったときの設定。
func Default() Config {
	return Config{
		Target:               "http://localhost:8080",
		PrivateKeyPath:       "keys/private.pem",
		Issuer:               "meecha-auth",
		Audience:             "meecha-api",
		TokenTTL:             time.Hour,
		Users:                50,
		AverageFriends:       4,
		Interval:             3 * time.Second,
		Duration:             time.Minute,
		RampUp:               10 * time.Second,
		Mode:                 ModeSteady,
		StepStartUsers:       50,
		StepUsers:            50,
		StepDuration:         30 * time.Second,
		StepMaxErrorRate:     0.01,
		StepMaxP95:           time.Second,
		StepMinThroughput:    0.8,
		MaxRPSPerProcess:     400,
		CenterLatitude:       35.681236, // 東京駅
		CenterLongitude:      139.767125,
		AreaRadiusMeters:     1500,
		SpeedMetersPerSecond: 1.4,
		Layout:               LayoutUniform,
		Clusters:             5,
		ClusterRadiusMeters:  300,
		FriendDistanceMeters: 200,
		ExtraRequestRatio:    0.1,
		PrivateRangeRatio:    0.1,
		SetRadius:            true,
		RadiusMinMeters:      200,
		RadiusMaxMeters:      3000,
		PrivateRadiusMeters:  200,
		Seed:                 0, // 0 のときは、実行時刻から決める
		RequestTimeout:       10 * time.Second,
		SetupMode:            SetupAPI,
		DatabaseURL:          DefaultDatabaseURL(),
		SetupConcurrency:     20,
		MaxSetupFailureRatio: 0.05,
		OutputDir:            "loadtest-results",
		ProgressInterval:     5 * time.Second,
		ConfigFile:           "loadtest.json",
	}
}

// ParseRun は、run コマンドの引数から設定を作り、検証する。
// 使い方の表示（-h）は usageOutput に書き出す。
func ParseRun(arguments []string, usageOutput io.Writer) (Config, error) {
	return parse(arguments, usageOutput, true)
}

// ParseDefaults は、引数から設定を作る。検証はしない。
// TUI の入力フォームの初期値に使う（値は、TUI の中で入力しながら検証する）。
func ParseDefaults(arguments []string, usageOutput io.Writer) (Config, error) {
	return parse(arguments, usageOutput, false)
}

func parse(arguments []string, usageOutput io.Writer, validate bool) (Config, error) {
	config := Default()

	// 1 回目は、-config が指定されたかを調べるだけ（解析のエラーは、2 回目に、使い方と一緒に表示する）。
	probe := Default()
	probeFlags := newFlagSet(&probe, io.Discard)
	_ = probeFlags.Parse(arguments)
	probeFlags.Visit(func(option *flag.Flag) {
		if option.Name == "config" {
			config.ConfigFile = probe.ConfigFile
		}
	})

	// -config で指定されたファイルがあれば、それを読み込んで、初期値にする。
	if config.ConfigFile != Default().ConfigFile {
		loaded, err := LoadFile(config.ConfigFile)
		if err != nil {
			return Config{}, err
		}
		config = loaded
	}

	// 2 回目は、指定された個別のオプションで、上書きする（ファイルより、個別の指定が優先）。
	flags := newFlagSet(&config, usageOutput)
	if err := flags.Parse(arguments); err != nil {
		return Config{}, err
	}
	if flags.NArg() > 0 {
		return Config{}, fmt.Errorf("不明な引数です: %v", flags.Args())
	}

	if validate {
		config = config.WithSeed()
		if err := config.Validate(); err != nil {
			return Config{}, err
		}
	}
	return config, nil
}

// newFlagSet は、設定の各項目に対応する、コマンドラインのオプションを定義する。
// 現在の設定の値が、そのまま、各オプションの初期値になる。
func newFlagSet(config *Config, usageOutput io.Writer) *flag.FlagSet {
	flags := flag.NewFlagSet("run", flag.ContinueOnError)
	flags.SetOutput(usageOutput)

	flags.StringVar(&config.ConfigFile, "config", config.ConfigFile, "設定を読み込む JSON ファイル (TUI の「設定の保存」で作れます。個別のオプションが優先されます)")

	flags.StringVar(&config.Target, "target", config.Target, "負荷をかける backend (api) の URL")
	flags.StringVar(&config.PrivateKeyPath, "private-key", config.PrivateKeyPath, "JWT に署名する RSA 秘密鍵 (PEM) のパス")
	flags.StringVar(&config.Issuer, "issuer", config.Issuer, "トークンの iss (backend の JWT_ISSUER と同じにする)")
	flags.StringVar(&config.Audience, "audience", config.Audience, "トークンの aud (backend の JWT_AUDIENCE と同じにする)")
	flags.DurationVar(&config.TokenTTL, "token-ttl", config.TokenTTL, "モックユーザーのアクセストークンの有効期間")
	flags.StringVar(&config.ClientIPHeader, "client-ip-header", config.ClientIPHeader, "ユーザーごとの接続元 IP を名乗るヘッダー名 (例: CF-Connecting-IP。本番と同じ gateway の、接続元ごとのアクセス制限を再現する)")

	flags.IntVar(&config.Users, "users", config.Users, "作るモックユーザーの人数")
	flags.IntVar(&config.AverageFriends, "friends", config.AverageFriends, "1 人あたりのフレンドの平均人数")
	flags.DurationVar(&config.Interval, "interval", config.Interval, "各ユーザーが位置情報を送る間隔")
	flags.DurationVar(&config.Duration, "duration", config.Duration, "負荷をかける時間 (事前準備は含まない)")
	flags.DurationVar(&config.RampUp, "ramp-up", config.RampUp, "全ユーザーが送信を始めるまでにかける時間")

	flags.StringVar(&config.Mode, "mode", config.Mode, "負荷のかけ方 (steady=一定の負荷 / step=人数を少しずつ増やして、耐えられる人数の限界を調べる。step のとき、-users は増やす上限)")
	flags.IntVar(&config.StepStartUsers, "step-start", config.StepStartUsers, "step: 最初の段階の人数")
	flags.IntVar(&config.StepUsers, "step-users", config.StepUsers, "step: 1 段階ごとに増やす人数")
	flags.DurationVar(&config.StepDuration, "step-duration", config.StepDuration, "step: 1 段階の長さ (後半を測って判定する)")
	flags.Float64Var(&config.StepMaxErrorRate, "step-max-error", config.StepMaxErrorRate, "step: 失敗の割合がこれを超えたら、耐えられなかったと判定する (0〜1)")
	flags.DurationVar(&config.StepMaxP95, "step-max-p95", config.StepMaxP95, "step: p95 のレスポンス時間がこれを超えたら、耐えられなかったと判定する")
	flags.Float64Var(&config.MaxRPSPerProcess, "max-rps-per-process", config.MaxRPSPerProcess, "1 プロセスが出す件数の上限 (件/秒)。人数が多いと、ユーザーを複数のプロセスに分けて動かす。0 なら 1 プロセスにまとめる")
	flags.IntVar(&config.MaxProcesses, "max-processes", config.MaxProcesses, "起動するプロセスの数の上限 (0 なら、必要な数だけ。上限に達すると、1 プロセスあたりのユーザーが増える)")
	flags.Float64Var(&config.StepMinThroughput, "step-min-throughput", config.StepMinThroughput, "step: 実際の件数が、目標の件数のこの割合を下回ったら、耐えられなかったと判定する (0〜1)")

	flags.Float64Var(&config.CenterLatitude, "center-lat", config.CenterLatitude, "動き回る範囲の中心の緯度")
	flags.Float64Var(&config.CenterLongitude, "center-lon", config.CenterLongitude, "動き回る範囲の中心の経度")
	flags.Float64Var(&config.AreaRadiusMeters, "area-radius", config.AreaRadiusMeters, "動き回る範囲の半径 (メートル)")
	flags.Float64Var(&config.SpeedMetersPerSecond, "speed", config.SpeedMetersPerSecond, "移動速度 (メートル/秒。徒歩 1.4、自転車 5、車 15)")

	flags.StringVar(&config.Layout, "layout", config.Layout, "ユーザーの最初の配置 (uniform=一様 / clustered=密集地 / friend-groups=近くの人をフレンドにする)")
	flags.IntVar(&config.Clusters, "clusters", config.Clusters, "密集地の数 (layout が clustered のとき)")
	flags.Float64Var(&config.ClusterRadiusMeters, "cluster-radius", config.ClusterRadiusMeters, "密集地 1 つの広がり・半径 (メートル。layout が clustered のとき)")
	flags.Float64Var(&config.FriendDistanceMeters, "friend-distance", config.FriendDistanceMeters, "フレンドを選ぶ距離 (メートル。layout が friend-groups のとき)")
	flags.Float64Var(&config.ExtraRequestRatio, "extra-ratio", config.ExtraRequestRatio, "位置情報の送信のたびに、一覧の取得などを追加で行う確率 (0〜1)")
	flags.Float64Var(&config.PrivateRangeRatio, "private-ratio", config.PrivateRangeRatio, "プライベート範囲を設定するユーザーの割合 (0〜1)")
	flags.BoolVar(&config.SetRadius, "set-radius", config.SetRadius, "ユーザーごとに通知距離を設定する (false なら backend の初期値のまま)")
	flags.IntVar(&config.RadiusMinMeters, "radius-min", config.RadiusMinMeters, "通知距離の最小 (メートル、50〜10000)")
	flags.IntVar(&config.RadiusMaxMeters, "radius-max", config.RadiusMaxMeters, "通知距離の最大 (メートル、50〜10000。最小と同じ値にすると固定)")
	flags.IntVar(&config.PrivateRadiusMeters, "private-radius", config.PrivateRadiusMeters, "プライベート範囲の半径 (メートル、10〜5000)")

	flags.Int64Var(&config.Seed, "seed", config.Seed, "乱数の種 (0 なら新しく決める。同じ値なら同じユーザー・関係・動きになる)")
	flags.DurationVar(&config.RequestTimeout, "timeout", config.RequestTimeout, "1 リクエストのタイムアウト")
	flags.StringVar(&config.SetupMode, "setup", config.SetupMode, "事前準備の方法 (api=API 経由 / db=PostgreSQL に直接書き込む。db は桁違いに速い)")
	flags.StringVar(&config.DatabaseURL, "database-url", config.DatabaseURL, "-setup db と -snapshot で使う、PostgreSQL の接続先 (初期値は、環境変数 LOADTEST_DATABASE_URL、なければステージングの公開ポート。設定ファイルには保存されない)")
	flags.StringVar(&config.SnapshotFile, "snapshot", config.SnapshotFile, "事前準備した状態を保存する SQL ファイル (.gz なら圧縮)。なければ準備して保存し、あれば準備をスキップして復元する")
	flags.IntVar(&config.SetupConcurrency, "setup-concurrency", config.SetupConcurrency, "API 経由の事前準備の並列数 (大きくしすぎると、サーバーの DB 接続が尽きて止まることがある)")
	flags.Float64Var(&config.MaxSetupFailureRatio, "max-setup-failure", config.MaxSetupFailureRatio, "事前準備の失敗がこの割合を超えたら中止する (0〜1)")

	flags.StringVar(&config.OutputDir, "out", config.OutputDir, "レポートの出力先 (この下に実行ごとのフォルダを作る)")
	flags.DurationVar(&config.ProgressInterval, "progress", config.ProgressInterval, "実行中に進捗を表示する間隔")

	return flags
}

// WithSeed は、乱数の種が 0（未指定）なら、新しく決めた種を入れた設定を返す。
// 種は、読みやすい 9 桁以内の数にする（結果の確認や、設定ファイルへの記録で、扱いやすいように）。
func (config Config) WithSeed() Config {
	if config.Seed == 0 {
		config.Seed = rand.Int64N(999_999_999) + 1
	}
	return config
}

// Validate は、設定の値が使える範囲にあるかを確認する。
func (config Config) Validate() error {
	var problems []error
	check := func(ok bool, message string) {
		if !ok {
			problems = append(problems, errors.New(message))
		}
	}

	parsedTarget, err := url.Parse(config.Target)
	check(err == nil && (parsedTarget.Scheme == "http" || parsedTarget.Scheme == "https") && parsedTarget.Host != "",
		"-target は http:// か https:// で始まる URL にしてください")
	check(config.PrivateKeyPath != "", "-private-key を指定してください")
	check(config.Issuer != "" && config.Audience != "", "-issuer と -audience を指定してください")
	check(config.TokenTTL >= time.Minute, "-token-ttl は 1 分以上にしてください")

	check(config.Users >= 2, "-users は 2 以上にしてください")
	check(config.Users <= 99999, "-users は 99999 以下にしてください")
	check(config.AverageFriends >= 0 && config.AverageFriends < config.Users, "-friends は 0 以上、-users 未満にしてください")
	check(config.Interval > 0, "-interval は 0 より大きくしてください")
	check(config.Duration > 0, "-duration は 0 より大きくしてください")
	check(config.RampUp >= 0, "-ramp-up は 0 以上にしてください")
	check(config.MaxRPSPerProcess >= 0, "-max-rps-per-process は 0 以上にしてください")
	check(config.MaxProcesses >= 0, "-max-processes は 0 以上にしてください")
	check(slices.Contains(Modes(), config.Mode), "-mode は "+strings.Join(Modes(), " / ")+" のどちらかにしてください")
	if config.Mode == ModeStep {
		check(config.StepStartUsers >= 1 && config.StepStartUsers <= config.Users, "-step-start は、1 以上、-users 以下にしてください")
		check(config.StepUsers >= 1, "-step-users は 1 以上にしてください")
		check(config.StepDuration > 0, "-step-duration は 0 より大きくしてください")
		check(inRange(config.StepMaxErrorRate), "-step-max-error は 0〜1 にしてください")
		check(config.StepMaxP95 > 0, "-step-max-p95 は 0 より大きくしてください")
		check(inRange(config.StepMinThroughput), "-step-min-throughput は 0〜1 にしてください")
	}

	check(config.CenterLatitude >= -85 && config.CenterLatitude <= 85, "-center-lat は -85〜85 にしてください")
	check(config.CenterLongitude >= -180 && config.CenterLongitude <= 180, "-center-lon は -180〜180 にしてください")
	check(config.AreaRadiusMeters > 0, "-area-radius は 0 より大きくしてください")
	check(config.SpeedMetersPerSecond >= 0, "-speed は 0 以上にしてください")

	check(slices.Contains(Layouts(), config.Layout), "-layout は "+strings.Join(Layouts(), " / ")+" のどれかにしてください")
	check(config.Clusters >= 1, "-clusters は 1 以上にしてください")
	check(config.ClusterRadiusMeters > 0, "-cluster-radius は 0 より大きくしてください")
	check(config.FriendDistanceMeters > 0, "-friend-distance は 0 より大きくしてください")
	check(config.RadiusMinMeters >= 50 && config.RadiusMaxMeters <= 10000 && config.RadiusMinMeters <= config.RadiusMaxMeters,
		"-radius-min / -radius-max は、50〜10000 で、最小 ≦ 最大 にしてください")
	check(config.PrivateRadiusMeters >= 10 && config.PrivateRadiusMeters <= 5000, "-private-radius は 10〜5000 にしてください")
	check(inRange(config.ExtraRequestRatio), "-extra-ratio は 0〜1 にしてください")
	check(inRange(config.PrivateRangeRatio), "-private-ratio は 0〜1 にしてください")
	check(inRange(config.MaxSetupFailureRatio), "-max-setup-failure は 0〜1 にしてください")

	check(slices.Contains(SetupModes(), config.SetupMode), "-setup は "+strings.Join(SetupModes(), " / ")+" のどちらかにしてください")
	hasDatabaseURL := strings.HasPrefix(config.DatabaseURL, "postgres://") || strings.HasPrefix(config.DatabaseURL, "postgresql://")
	check(config.SetupMode != SetupDatabase || hasDatabaseURL,
		"-setup db のときは、-database-url (または環境変数 LOADTEST_DATABASE_URL) に、postgres:// で始まる接続先を指定してください")
	check(config.SnapshotFile == "" || hasDatabaseURL,
		"-snapshot を使うときは、-database-url (または環境変数 LOADTEST_DATABASE_URL) に、postgres:// で始まる接続先を指定してください")
	check(config.RequestTimeout > 0, "-timeout は 0 より大きくしてください")
	check(config.SetupConcurrency >= 1, "-setup-concurrency は 1 以上にしてください")
	check(config.OutputDir != "", "-out を指定してください")
	check(config.ProgressInterval > 0, "-progress は 0 より大きくしてください")

	return errors.Join(problems...)
}

// inRange は、値が 0〜1 の範囲にあるかを返す。
func inRange(value float64) bool {
	return value >= 0 && value <= 1
}

// OfferedRequestsPerSecond は、位置情報の送信だけで、理論上かかる負荷（リクエスト/秒）。
// 実際の結果と比べて、目標の負荷をかけられたかを確認するために使う。
func (config Config) OfferedRequestsPerSecond() float64 {
	return float64(config.Users) / config.Interval.Seconds()
}

// Snapshot は、レポートに残すための、設定の記録。秘密鍵の中身は含めない（パスだけ）。
type Snapshot struct {
	Target               string  `json:"target"`
	PrivateKeyPath       string  `json:"private_key_path"`
	Issuer               string  `json:"issuer"`
	Audience             string  `json:"audience"`
	TokenTTL             string  `json:"token_ttl"`
	ClientIPHeader       string  `json:"client_ip_header"`
	Users                int     `json:"users"`
	AverageFriends       int     `json:"average_friends"`
	Interval             string  `json:"interval"`
	Duration             string  `json:"duration"`
	RampUp               string  `json:"ramp_up"`
	Mode                 string  `json:"mode"`
	StepStartUsers       int     `json:"step_start_users"`
	StepUsers            int     `json:"step_users"`
	StepDuration         string  `json:"step_duration"`
	StepMaxErrorRate     float64 `json:"step_max_error_rate"`
	StepMaxP95           string  `json:"step_max_p95"`
	StepMinThroughput    float64 `json:"step_min_throughput"`
	MaxRPSPerProcess     float64 `json:"max_rps_per_process"`
	MaxProcesses         int     `json:"max_processes"`
	CenterLatitude       float64 `json:"center_latitude"`
	CenterLongitude      float64 `json:"center_longitude"`
	AreaRadiusMeters     float64 `json:"area_radius_meters"`
	SpeedMetersPerSecond float64 `json:"speed_meters_per_second"`
	Layout               string  `json:"layout"`
	Clusters             int     `json:"clusters"`
	ClusterRadiusMeters  float64 `json:"cluster_radius_meters"`
	FriendDistanceMeters float64 `json:"friend_distance_meters"`
	RadiusMinMeters      int     `json:"radius_min_meters"`
	RadiusMaxMeters      int     `json:"radius_max_meters"`
	PrivateRadiusMeters  int     `json:"private_radius_meters"`
	ExtraRequestRatio    float64 `json:"extra_request_ratio"`
	PrivateRangeRatio    float64 `json:"private_range_ratio"`
	SetRadius            bool    `json:"set_radius"`
	Seed                 int64   `json:"seed"`
	RequestTimeout       string  `json:"request_timeout"`
	SetupMode            string  `json:"setup_mode"`
	SnapshotFile         string  `json:"snapshot_file"`
	SetupConcurrency     int     `json:"setup_concurrency"`
	MaxSetupFailureRatio float64 `json:"max_setup_failure_ratio"`
	OutputDir            string  `json:"output_dir"`
	ProgressInterval     string  `json:"progress_interval"`

	// OfferedRPS は、設定から計算した値。読み込むときは無視する（レポートで見るためだけの項目）。
	OfferedRPS float64 `json:"offered_requests_per_second"`
}

// Snapshot は、レポートに残す設定の記録を作る。
func (config Config) Snapshot() Snapshot {
	return Snapshot{
		Target:               config.Target,
		PrivateKeyPath:       config.PrivateKeyPath,
		Issuer:               config.Issuer,
		Audience:             config.Audience,
		TokenTTL:             config.TokenTTL.String(),
		ClientIPHeader:       config.ClientIPHeader,
		Users:                config.Users,
		AverageFriends:       config.AverageFriends,
		Interval:             config.Interval.String(),
		Duration:             config.Duration.String(),
		RampUp:               config.RampUp.String(),
		Mode:                 config.Mode,
		StepStartUsers:       config.StepStartUsers,
		StepUsers:            config.StepUsers,
		StepDuration:         config.StepDuration.String(),
		StepMaxErrorRate:     config.StepMaxErrorRate,
		StepMaxP95:           config.StepMaxP95.String(),
		StepMinThroughput:    config.StepMinThroughput,
		MaxRPSPerProcess:     config.MaxRPSPerProcess,
		MaxProcesses:         config.MaxProcesses,
		CenterLatitude:       config.CenterLatitude,
		CenterLongitude:      config.CenterLongitude,
		AreaRadiusMeters:     config.AreaRadiusMeters,
		SpeedMetersPerSecond: config.SpeedMetersPerSecond,
		Layout:               config.Layout,
		Clusters:             config.Clusters,
		ClusterRadiusMeters:  config.ClusterRadiusMeters,
		FriendDistanceMeters: config.FriendDistanceMeters,
		RadiusMinMeters:      config.RadiusMinMeters,
		RadiusMaxMeters:      config.RadiusMaxMeters,
		PrivateRadiusMeters:  config.PrivateRadiusMeters,
		ExtraRequestRatio:    config.ExtraRequestRatio,
		PrivateRangeRatio:    config.PrivateRangeRatio,
		SetRadius:            config.SetRadius,
		Seed:                 config.Seed,
		RequestTimeout:       config.RequestTimeout.String(),
		SetupMode:            config.SetupMode,
		SnapshotFile:         config.SnapshotFile,
		SetupConcurrency:     config.SetupConcurrency,
		MaxSetupFailureRatio: config.MaxSetupFailureRatio,
		OutputDir:            config.OutputDir,
		ProgressInterval:     config.ProgressInterval.String(),
		OfferedRPS:           config.OfferedRequestsPerSecond(),
	}
}

// StepCount は、step のとき、人数を増やしていく段階の数（最初の段階を含む）。
func (config Config) StepCount() int {
	if config.StepUsers < 1 {
		return 1
	}
	remaining := max(config.Users-config.StepStartUsers, 0)
	return 1 + (remaining+config.StepUsers-1)/config.StepUsers
}

// StepUsersAt は、段階 index（0 から）の人数を返す。上限（Users）は超えない。
func (config Config) StepUsersAt(index int) int {
	return min(config.StepStartUsers+index*config.StepUsers, config.Users)
}

// PlannedDuration は、負荷をかける、予定の長さを返す。
// step のときは、すべての段階を終えた場合の長さ（途中で限界が見つかれば、これより早く終わる）。
func (config Config) PlannedDuration() time.Duration {
	if config.Mode == ModeStep {
		return time.Duration(config.StepCount()) * config.StepDuration
	}
	return config.Duration
}

// UsersPerProcess は、1 つのプロセスが担当するユーザーの数を返す。
//
// 1 人のユーザーは、間隔ごとに 1 回の位置情報と、確率で追加のリクエストを送る。
// 1 プロセスの件数が MaxRPSPerProcess を超えないように、人数を決める。
// MaxProcesses があって、足りないときは、全員が収まる人数まで増やす。
func (config Config) UsersPerProcess() int {
	if config.MaxRPSPerProcess <= 0 {
		return max(config.Users, 1)
	}
	perUser := (1 + config.ExtraRequestRatio) / config.Interval.Seconds() // 1 人あたりの件数（件/秒）
	perProcess := max(int(config.MaxRPSPerProcess/perUser), 1)
	if config.MaxProcesses > 0 {
		perProcess = max(perProcess, (config.Users+config.MaxProcesses-1)/config.MaxProcesses)
	}
	return perProcess
}

// ProcessCount は、必要なプロセスの数を返す。1 のときは、子プロセスを使わず、このプロセスだけで動かす。
func (config Config) ProcessCount() int {
	perProcess := config.UsersPerProcess()
	return max((config.Users+perProcess-1)/perProcess, 1)
}

// ToConfig は、記録された設定（Snapshot）を、設定に戻す。子プロセスに、設定を渡すときに使う。
func (snapshot Snapshot) ToConfig() (Config, error) {
	return snapshot.toConfig()
}
