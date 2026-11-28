package world

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/meecha/loadtest/metrics"
)

// databaseChunkSize は、1 回の SQL で書き込む行数。
const databaseChunkSize = 5000

// SetupDatabase は、設計図の内容を、PostgreSQL に直接書き込む（API は通さない）。
//
// 負荷テストの準備のためだけの近道。API 経由だと、フレンド関係 1 組ごとに 2 回のリクエスト（申請と承認）が
// 必要で、人数が多いと、とても時間がかかる。DB に直接書けば、数万件でも 1 秒ほどで終わる。
//
// backend が作るテーブル（users、user_settings、ignore_areas、friendships）に、同じ形で書く。
// テーブルは、backend を一度起動すると作られる。すでにあるものは、作成済みとして扱う（同じ種で再実行できる）。
func SetupDatabase(ctx context.Context, databaseURL string, plan Plan, progress *Progress) (SetupReport, error) {
	startedAt := time.Now()

	connection, err := ConnectDatabase(ctx, databaseURL)
	if err != nil {
		return SetupReport{}, err
	}
	defer connection.Close(context.Background())

	report := func() SetupReport {
		stages := progress.Snapshot()
		return SetupReport{
			Stages:          stages,
			DurationSeconds: time.Since(startedAt).Seconds(),
			FailureRatio:    failureRatio(stages),
			Requests:        metrics.NewRecorder(startedAt).Summary(time.Since(startedAt)), // API を通さないので、リクエストはない
		}
	}
	fail := func(what string, err error) (SetupReport, error) {
		return report(), fmt.Errorf("%s: %w（backend を一度起動して、テーブルが作られているか確認してください）", what, err)
	}

	// 1. ユーザー
	stage := progress.begin("ユーザー登録 (DB に直接)", len(plan.Profiles))
	for start := 0; start < len(plan.Profiles); start += databaseChunkSize {
		chunk := plan.Profiles[start:min(start+databaseChunkSize, len(plan.Profiles))]
		ids, names := make([]string, len(chunk)), make([]string, len(chunk))
		for index, profile := range chunk {
			ids[index], names[index] = profile.User.ID, profile.User.Username
		}

		tag, err := connection.Exec(ctx, `
			INSERT INTO users (id, username, created_at)
			SELECT t.id::uuid, t.username, now() FROM unnest($1::text[], $2::text[]) AS t(id, username)
			ON CONFLICT DO NOTHING`, ids, names)
		if err != nil {
			return fail("ユーザーの書き込みに失敗しました", err)
		}
		progress.addCount(stage, outcomeSucceeded, int(tag.RowsAffected()))
		progress.addCount(stage, outcomeAlreadyDone, len(chunk)-int(tag.RowsAffected()))
	}

	// 2. 通知距離とプライベート範囲
	var configured []Profile
	for _, profile := range plan.Profiles {
		if profile.RadiusMeters > 0 || profile.PrivateArea != nil {
			configured = append(configured, profile)
		}
	}
	stage = progress.begin("通知距離・プライベート範囲の設定 (DB に直接)", len(configured))
	for start := 0; start < len(configured); start += databaseChunkSize {
		chunk := configured[start:min(start+databaseChunkSize, len(configured))]
		if err := writeSettings(ctx, connection, chunk); err != nil {
			return fail("設定の書き込みに失敗しました", err)
		}
		progress.addCount(stage, outcomeSucceeded, len(chunk))
	}

	// 3. フレンド関係（承認済みの状態で、直接書く）
	stage = progress.begin("フレンド関係の作成 (DB に直接)", len(plan.Edges))
	for start := 0; start < len(plan.Edges); start += databaseChunkSize {
		chunk := plan.Edges[start:min(start+databaseChunkSize, len(plan.Edges))]
		lows, highs, requesters := make([]string, len(chunk)), make([]string, len(chunk)), make([]string, len(chunk))
		for index, edge := range chunk {
			requester := plan.Profiles[edge.Requester].User.ID
			accepter := plan.Profiles[edge.Accepter].User.ID
			lows[index], highs[index] = orderIDs(requester, accepter) // backend と同じく、ID の小さい方を low にする
			requesters[index] = requester
		}

		tag, err := connection.Exec(ctx, `
			INSERT INTO friendships (user_low_id, user_high_id, requester_id, status, created_at, updated_at)
			SELECT t.low::uuid, t.high::uuid, t.requester::uuid, 'accepted', now(), now()
			FROM unnest($1::text[], $2::text[], $3::text[]) AS t(low, high, requester)
			ON CONFLICT DO NOTHING`, lows, highs, requesters)
		if err != nil {
			return fail("フレンド関係の書き込みに失敗しました", err)
		}
		progress.addCount(stage, outcomeSucceeded, int(tag.RowsAffected()))
		progress.addCount(stage, outcomeAlreadyDone, len(chunk)-int(tag.RowsAffected()))
	}

	return report(), nil
}

// ConnectDatabase は、PostgreSQL に接続する。
// 失敗したときは、どこにつなごうとしたか（パスワードは含めない）と、よくある原因を、エラーに含める。
func ConnectDatabase(ctx context.Context, databaseURL string) (*pgx.Conn, error) {
	connection, err := pgx.Connect(ctx, databaseURL)
	if err == nil {
		return connection, nil
	}

	destination := "（接続先を読み取れません）"
	if parsed, parseErr := pgx.ParseConfig(databaseURL); parseErr == nil {
		destination = fmt.Sprintf("%s:%d（DB %s、ユーザー %s）", parsed.Host, parsed.Port, parsed.Database, parsed.User)
	}
	return nil, fmt.Errorf("PostgreSQL %s に接続できません: %w\n"+
		"・ポートを公開していないコンテナには、localhost からつなげません。task staging:* で実行するか（コンテナの IP を自動で使う）、-database-url にコンテナの IP を指定してください\n"+
		"・ユーザー名、パスワード、DB 名が、PostgreSQL の設定と合っているか確認してください\n"+
		"・PostgreSQL が起動しているか確認してください", destination, err)
}

// writeSettings は、ユーザーの通知距離とプライベート範囲を書き込む。すでにある設定は、置き換える。
func writeSettings(ctx context.Context, connection *pgx.Conn, profiles []Profile) error {
	var radiusIDs []string
	var radiusValues []int64
	var areaOwnerIDs []string
	var areaLatitudes, areaLongitudes []float64
	var areaRadii []int64

	allIDs := make([]string, 0, len(profiles))
	for _, profile := range profiles {
		allIDs = append(allIDs, profile.User.ID)
		if profile.RadiusMeters > 0 {
			radiusIDs = append(radiusIDs, profile.User.ID)
			radiusValues = append(radiusValues, int64(profile.RadiusMeters))
		}
		if profile.PrivateArea != nil {
			areaOwnerIDs = append(areaOwnerIDs, profile.User.ID)
			areaLatitudes = append(areaLatitudes, profile.PrivateArea.Center.Latitude)
			areaLongitudes = append(areaLongitudes, profile.PrivateArea.Center.Longitude)
			areaRadii = append(areaRadii, int64(profile.PrivateArea.RadiusMeters))
		}
	}

	if len(radiusIDs) > 0 {
		_, err := connection.Exec(ctx, `
			INSERT INTO user_settings (user_id, radius_meters, updated_at)
			SELECT t.id::uuid, t.radius, now() FROM unnest($1::text[], $2::int8[]) AS t(id, radius)
			ON CONFLICT (user_id) DO UPDATE SET radius_meters = EXCLUDED.radius_meters, updated_at = EXCLUDED.updated_at`,
			radiusIDs, radiusValues)
		if err != nil {
			return err
		}
	}

	// プライベート範囲は、API と同じく「全部置き換え」。先に消してから書く。
	if _, err := connection.Exec(ctx, `DELETE FROM ignore_areas WHERE user_id = ANY($1::text[]::uuid[])`, allIDs); err != nil {
		return err
	}
	if len(areaOwnerIDs) > 0 {
		_, err := connection.Exec(ctx, `
			INSERT INTO ignore_areas (user_id, name, latitude, longitude, radius_meters)
			SELECT t.id::uuid, 'loadtest', t.latitude, t.longitude, t.radius
			FROM unnest($1::text[], $2::float8[], $3::float8[], $4::int8[]) AS t(id, latitude, longitude, radius)`,
			areaOwnerIDs, areaLatitudes, areaLongitudes, areaRadii)
		if err != nil {
			return err
		}
	}
	return nil
}

// orderIDs は、2 つのユーザー ID を、小さい方、大きい方の順に並べる（backend のフレンド関係の保存形式）。
func orderIDs(first string, second string) (string, string) {
	if first > second {
		return second, first
	}
	return first, second
}
