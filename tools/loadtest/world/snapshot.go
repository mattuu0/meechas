package world

import (
	"bufio"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/meecha/loadtest/config"
	"github.com/meecha/loadtest/metrics"
)

// スナップショットは、事前準備で作ったデータ（ユーザー、設定、フレンド関係）を、SQL ファイルに保存したもの。
// 一度準備すれば、次からは、準備をスキップして、このファイルから復元できる。
//
// ファイルは、普通の SQL（INSERT 文）なので、psql でも流せる。拡張子が .gz なら、gzip で圧縮する。
// 先頭の 1 行に、どの条件で作ったかを表す「指紋」を書き、条件が違うときは、復元を拒否する。

// snapshotRowsPerStatement は、1 つの INSERT 文に入れる行数。
const snapshotRowsPerStatement = 1000

// snapshotHeaderPrefix は、スナップショットの先頭行の目印。
const snapshotHeaderPrefix = "-- loadtest-snapshot "

// Fingerprint は、世界の中身（ユーザー、フレンド関係、位置、設定）を決める条件から、指紋を作る。
// 同じ指紋なら、同じユーザー・同じフレンド関係になる。対象の URL や時間など、世界の中身に関係しない条件は含めない。
func Fingerprint(settings config.Config) string {
	conditions := fmt.Sprintf("seed=%d users=%d friends=%d layout=%s clusters=%d clusterRadius=%v friendDistance=%v "+
		"area=%v center=%v,%v setRadius=%v radius=%d-%d privateRatio=%v privateRadius=%d",
		settings.Seed, settings.Users, settings.AverageFriends, settings.Layout, settings.Clusters, settings.ClusterRadiusMeters,
		settings.FriendDistanceMeters, settings.AreaRadiusMeters, settings.CenterLatitude, settings.CenterLongitude,
		settings.SetRadius, settings.RadiusMinMeters, settings.RadiusMaxMeters, settings.PrivateRangeRatio, settings.PrivateRadiusMeters)
	return fmt.Sprintf("%x", sha256.Sum256([]byte(conditions)))[:16]
}

// SnapshotExists は、スナップショットのファイルがあるかを返す。
func SnapshotExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// WriteSnapshot は、設計図のユーザーに関するデータを、DB から読み出して、SQL ファイルに保存する。
func WriteSnapshot(ctx context.Context, databaseURL string, path string, plan Plan, fingerprint string, progress *Progress) error {
	connection, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		return fmt.Errorf("PostgreSQL に接続できません: %w", err)
	}
	defer connection.Close(context.Background())

	stage := progress.begin("スナップショットの保存", 1)

	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	// 途中で失敗したときに、壊れたファイルが残らないよう、一時ファイルに書いてから、名前を変える。
	temporaryPath := path + ".tmp"
	file, err := os.Create(temporaryPath)
	if err != nil {
		return err
	}
	defer os.Remove(temporaryPath)

	var output io.Writer = file
	var compressor *gzip.Writer
	if strings.HasSuffix(path, ".gz") {
		compressor = gzip.NewWriter(file)
		output = compressor
	}
	writer := bufio.NewWriter(output)

	userIDs := make([]string, len(plan.Profiles))
	for index, profile := range plan.Profiles {
		userIDs[index] = profile.User.ID
	}

	// 先に中身を数えて、先頭の行に書く（復元のときの進み具合の表示に使う）。
	var rowCount int
	body := &strings.Builder{}
	for _, table := range snapshotTables {
		count, err := table.dump(ctx, connection, userIDs, body)
		if err != nil {
			return fmt.Errorf("%s の読み出しに失敗しました: %w", table.name, err)
		}
		rowCount += count
	}

	fmt.Fprintf(writer, "%sfingerprint=%s rows=%d created=%s\n", snapshotHeaderPrefix, fingerprint, rowCount, time.Now().Format(time.RFC3339))
	writer.WriteString(body.String())

	if err := writer.Flush(); err != nil {
		return err
	}
	if compressor != nil {
		if err := compressor.Close(); err != nil {
			return err
		}
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Rename(temporaryPath, path); err != nil {
		return err
	}
	progress.addCount(stage, outcomeSucceeded, 1)
	return nil
}

// RestoreSnapshot は、スナップショットのファイルを、DB に流し込む（準備のスキップ）。
// 指紋が、いまの条件と違うときは、何もせずに、エラーを返す。すべて 1 つのトランザクションで行い、失敗したら元に戻す。
func RestoreSnapshot(ctx context.Context, databaseURL string, path string, fingerprint string, progress *Progress) (SetupReport, error) {
	startedAt := time.Now()

	file, err := os.Open(path)
	if err != nil {
		return SetupReport{}, err
	}
	defer file.Close()

	var input io.Reader = file
	if strings.HasSuffix(path, ".gz") {
		decompressor, err := gzip.NewReader(file)
		if err != nil {
			return SetupReport{}, fmt.Errorf("%s を解凍できません: %w", path, err)
		}
		defer decompressor.Close()
		input = decompressor
	}
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 1024*1024), 16*1024*1024)

	// 先頭の行（指紋と行数）を確認する。
	if !scanner.Scan() || !strings.HasPrefix(scanner.Text(), snapshotHeaderPrefix) {
		return SetupReport{}, fmt.Errorf("%s は、スナップショットのファイルではありません", path)
	}
	header := parseHeader(scanner.Text())
	if header["fingerprint"] != fingerprint {
		return SetupReport{}, fmt.Errorf("スナップショット %s は、いまと別の条件（種、人数、フレンド数、配置など）で作られています。"+
			"同じ条件に戻すか、別のファイル名を指定するか、このファイルを削除して、作り直してください（ファイルの指紋 %s、いまの指紋 %s）",
			path, header["fingerprint"], fingerprint)
	}
	totalRows, _ := strconv.Atoi(header["rows"])

	connection, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		return SetupReport{}, fmt.Errorf("PostgreSQL に接続できません: %w", err)
	}
	defer connection.Close(context.Background())
	transaction, err := connection.Begin(ctx)
	if err != nil {
		return SetupReport{}, err
	}
	defer transaction.Rollback(context.Background())

	stage := progress.begin("スナップショットの復元", totalRows)

	// 1 つの SQL 文は、複数行で、最後の行が ; で終わる（データの行は ; で終わらない）。
	var statement strings.Builder
	rows := 0
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "-- ") || line == "" {
			continue
		}
		statement.WriteString(line)
		statement.WriteString("\n")
		if strings.HasPrefix(line, "(") {
			rows++
		}
		if !strings.HasSuffix(line, ";") {
			continue
		}

		if _, err := transaction.Exec(ctx, statement.String()); err != nil {
			return SetupReport{}, fmt.Errorf("スナップショットの復元に失敗しました（テーブルが作られているか確認してください）: %w", err)
		}
		progress.addCount(stage, outcomeSucceeded, rows)
		statement.Reset()
		rows = 0
	}
	if err := scanner.Err(); err != nil {
		return SetupReport{}, err
	}
	if err := transaction.Commit(ctx); err != nil {
		return SetupReport{}, err
	}

	stages := progress.Snapshot()
	return SetupReport{
		Stages:          stages,
		DurationSeconds: time.Since(startedAt).Seconds(),
		FailureRatio:    failureRatio(stages),
		Requests:        metrics.NewRecorder(startedAt).Summary(time.Since(startedAt)), // API を通さないので、リクエストはない
	}, nil
}

// parseHeader は、先頭行の「キー=値」を読み取る。
func parseHeader(line string) map[string]string {
	values := map[string]string{}
	for _, part := range strings.Fields(strings.TrimPrefix(line, snapshotHeaderPrefix)) {
		if key, value, found := strings.Cut(part, "="); found {
			values[key] = value
		}
	}
	return values
}

// snapshotTable は、スナップショットに含める、テーブル 1 つ分。
type snapshotTable struct {
	name string

	// query は、ユーザー ID の一覧 ($1) に関する行を読み出す SQL。列の順番は、columns と同じ。
	query string

	// header と footer は、INSERT 文の前後の部分。
	header string
	footer string

	// replaceByUser が true のときは、INSERT の前に、そのユーザーのすでにある行を削除する（置き換えるため）。
	// 先頭の列が、ユーザー ID であること。
	replaceByUser bool

	// formatters は、列ごとの、SQL の値への変換。
	formatters []func(value any) string
}

// dump は、テーブルの行を、INSERT 文にして書き出す。書き出した行数を返す。
func (table snapshotTable) dump(ctx context.Context, connection *pgx.Conn, userIDs []string, output *strings.Builder) (int, error) {
	rows, err := connection.Query(ctx, table.query, userIDs)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	count := 0
	var chunk []string           // 1 つの INSERT 文に入れる行（SQL の値の並び）
	var chunkOwners []string     // chunk の各行の、ユーザー ID
	deleted := map[string]bool{} // すでに DELETE 文を書いたユーザー

	// flush は、たまった行を、1 つの INSERT 文（必要なら、先に DELETE 文）にして書き出す。
	flush := func() {
		if len(chunk) == 0 {
			return
		}
		if table.replaceByUser {
			var newOwners []string
			for _, owner := range chunkOwners {
				if !deleted[owner] {
					deleted[owner] = true
					newOwners = append(newOwners, quote(owner))
				}
			}
			if len(newOwners) > 0 {
				output.WriteString("DELETE FROM " + table.name + " WHERE user_id IN (" + strings.Join(newOwners, ", ") + ");\n")
			}
		}
		output.WriteString(table.header + "\n" + strings.Join(chunk, ",\n") + "\n")
		if table.footer != "" {
			output.WriteString(table.footer)
		}
		output.WriteString(";\n")
		chunk, chunkOwners = chunk[:0], chunkOwners[:0]
	}

	for rows.Next() {
		values, err := rows.Values()
		if err != nil {
			return 0, err
		}
		cells := make([]string, len(values))
		for index, value := range values {
			cells[index] = table.formatters[index](value)
		}
		chunk = append(chunk, "("+strings.Join(cells, ", ")+")")
		chunkOwners = append(chunkOwners, fmt.Sprint(values[0]))
		count++

		if len(chunk) == snapshotRowsPerStatement {
			flush()
		}
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	flush()
	return count, nil
}

// SQL の値への変換。
var (
	asText      = func(value any) string { return quote(fmt.Sprint(value)) }
	asTimestamp = func(value any) string { return quote(value.(time.Time).Format(time.RFC3339Nano)) + "::timestamptz" }
	asNumber    = func(value any) string { return fmt.Sprint(value) }
)

// snapshotTables は、スナップショットに含めるテーブルの一覧（backend が作るテーブルと、同じ列）。
var snapshotTables = []snapshotTable{
	{
		name:       "users",
		query:      `SELECT id::text, username, icon, created_at FROM users WHERE id = ANY($1::text[]::uuid[]) ORDER BY username`,
		header:     `INSERT INTO users (id, username, icon, created_at) VALUES`,
		footer:     `ON CONFLICT DO NOTHING`,
		formatters: []func(any) string{asText, asText, asText, asTimestamp},
	},
	{
		name:       "user_settings",
		query:      `SELECT user_id::text, radius_meters, updated_at FROM user_settings WHERE user_id = ANY($1::text[]::uuid[]) ORDER BY user_id`,
		header:     `INSERT INTO user_settings (user_id, radius_meters, updated_at) VALUES`,
		footer:     `ON CONFLICT (user_id) DO UPDATE SET radius_meters = EXCLUDED.radius_meters, updated_at = EXCLUDED.updated_at`,
		formatters: []func(any) string{asText, asNumber, asTimestamp},
	},
	{
		name:       "ignore_areas",
		query:      `SELECT user_id::text, name, latitude::text, longitude::text, radius_meters FROM ignore_areas WHERE user_id = ANY($1::text[]::uuid[]) ORDER BY user_id, id`,
		header:     `INSERT INTO ignore_areas (user_id, name, latitude, longitude, radius_meters) VALUES`,
		footer:     "",
		formatters: []func(any) string{asText, asText, asNumber, asNumber, asNumber}, // 緯度・経度は、::text で取り出した数値の文字列
		// 同じユーザーの範囲が、重ならないよう、復元のときに、先に消してから入れる。
		replaceByUser: true,
	},
	{
		name:       "friendships",
		query:      `SELECT user_low_id::text, user_high_id::text, requester_id::text, status, created_at, updated_at FROM friendships WHERE user_low_id = ANY($1::text[]::uuid[]) AND user_high_id = ANY($1::text[]::uuid[]) ORDER BY user_low_id, user_high_id`,
		header:     `INSERT INTO friendships (user_low_id, user_high_id, requester_id, status, created_at, updated_at) VALUES`,
		footer:     `ON CONFLICT DO NOTHING`,
		formatters: []func(any) string{asText, asText, asText, asText, asTimestamp, asTimestamp},
	},
}

// quote は、文字列を、SQL の文字列リテラルにする（E'...' 形式で、引用符・バックスラッシュ・改行をエスケープする）。
// uuid や timestamptz の列にも、そのまま渡せる（文字列から自動で変換される）。
func quote(text string) string {
	escaped := strings.NewReplacer(`\`, `\\`, `'`, `''`, "\n", `\n`, "\r", `\r`).Replace(text)
	return "E'" + escaped + "'"
}
