package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/meecha/backend/model"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// 通知距離キャッシュの有効期間。
const radiusCacheTTL = 24 * time.Hour

// 除外範囲キャッシュの有効期間。
const ignoreCacheTTL = 24 * time.Hour

// SettingRepository はユーザーの設定（通知距離・除外範囲）の保存と取得を行う。
type SettingRepository interface {
	// GetRadius は通知距離を返す。未設定なら model.DefaultRadiusMeters を返す。
	GetRadius(ctx context.Context, userID string) (int, error)

	// SaveRadius は通知距離を保存する（なければ作成、あれば更新）。
	SaveRadius(ctx context.Context, userID string, radiusMeters int) error

	// GetRadiusMap は複数ユーザーの通知距離を {ユーザー ID: 距離} で返す。
	// 未設定のユーザーには model.DefaultRadiusMeters が入る。
	GetRadiusMap(ctx context.Context, userIDs []string) (map[string]int, error)

	// ListIgnoreAreas はユーザーの除外範囲をすべて返す。
	ListIgnoreAreas(ctx context.Context, userID string) ([]model.IgnoreArea, error)

	// ReplaceIgnoreAreas は、ユーザーの除外範囲を渡した内容にすべて置き換える。
	ReplaceIgnoreAreas(ctx context.Context, userID string, areas []model.IgnoreArea) error
}

type settingRepository struct {
	database    *gorm.DB
	redisClient *redis.Client
}

// NewSettingRepository は SettingRepository を生成する。
// redisClient が nil の場合はキャッシュを使わず DB のみで動作する。
func NewSettingRepository(database *gorm.DB, redisClient *redis.Client) SettingRepository {
	return &settingRepository{
		database:    database,
		redisClient: redisClient,
	}
}

// radiusCacheKey はユーザーごとの通知距離キャッシュキーを生成する。
func radiusCacheKey(userID string) string {
	return fmt.Sprintf("setting:radius:%s", userID)
}

func (repo *settingRepository) GetRadius(ctx context.Context, userID string) (int, error) {
	// まず Redis キャッシュを参照し、ヒットして数値変換できれば DB アクセスを省略する。
	if repo.redisClient != nil {
		cached, err := repo.redisClient.Get(ctx, radiusCacheKey(userID)).Result()
		if err == nil {
			if radius, parseErr := strconv.Atoi(cached); parseErr == nil {
				return radius, nil
			}
		} else if !errors.Is(err, redis.Nil) {
			// キャッシュ取得エラー時は処理を止めず、DB へフォールバックする。
		}
	}

	var setting model.UserSetting
	err := repo.database.WithContext(ctx).First(&setting, "user_id = ?", userID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// 未設定ユーザーもデフォルト値をキャッシュして、次回以降の DB 参照を減らす。
		repo.setRadiusCache(ctx, userID, model.DefaultRadiusMeters)
		return model.DefaultRadiusMeters, nil
	}
	if err != nil {
		return 0, err
	}

	// 取得した値をキャッシュに保存して次回以降の読み出しを高速化する。
	repo.setRadiusCache(ctx, userID, setting.RadiusMeters)
	return setting.RadiusMeters, nil
}

func (repo *settingRepository) SaveRadius(ctx context.Context, userID string, radiusMeters int) error {
	setting := model.UserSetting{UserID: userID, RadiusMeters: radiusMeters}

	// user_id が重複したら、INSERT ではなく UPDATE に切り替える（upsert）。
	err := repo.database.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"radius_meters", "updated_at"}),
		}).
		Create(&setting).Error
	if err != nil {
		return err
	}

	// DB への保存が成功したあとにキャッシュも最新値へ更新し、不整合を防ぐ。
	repo.setRadiusCache(ctx, userID, radiusMeters)
	return nil
}

func (repo *settingRepository) GetRadiusMap(ctx context.Context, userIDs []string) (map[string]int, error) {
	// 先に全員を初期値で埋めておき、設定がある人だけ上書きする。
	radiusMap := make(map[string]int, len(userIDs))
	for _, userID := range userIDs {
		radiusMap[userID] = model.DefaultRadiusMeters
	}
	if len(userIDs) == 0 {
		return radiusMap, nil
	}

	// キャッシュに無かった（またはパースできなかった）ユーザー ID を集める。
	missedUserIDs := make([]string, 0, len(userIDs))

	if repo.redisClient != nil {
		keys := make([]string, len(userIDs))
		for i, userID := range userIDs {
			keys[i] = radiusCacheKey(userID)
		}

		// MGet でまとめて取得し、ユーザー数が増えてもラウンドトリップが増えないようにする。
		vals, err := repo.redisClient.MGet(ctx, keys...).Result()
		if err == nil {
			for i, val := range vals {
				userID := userIDs[i]
				strVal, ok := val.(string)
				if !ok || strVal == "" {
					missedUserIDs = append(missedUserIDs, userID)
					continue
				}
				radius, parseErr := strconv.Atoi(strVal)
				if parseErr != nil {
					missedUserIDs = append(missedUserIDs, userID)
					continue
				}
				radiusMap[userID] = radius
			}
		} else {
			// MGet 全体が失敗した場合は全員分を DB から取得する。
			missedUserIDs = append(missedUserIDs, userIDs...)
		}
	} else {
		missedUserIDs = append(missedUserIDs, userIDs...)
	}

	// 全員キャッシュヒットしていれば DB クエリを発行せずに返却する。
	if len(missedUserIDs) == 0 {
		return radiusMap, nil
	}

	var settings []model.UserSetting
	err := repo.database.WithContext(ctx).Where("user_id IN ?", missedUserIDs).Find(&settings).Error
	if err != nil {
		return nil, err
	}

	dbFound := make(map[string]int, len(settings))
	for _, setting := range settings {
		radiusMap[setting.UserID] = setting.RadiusMeters
		dbFound[setting.UserID] = setting.RadiusMeters
	}

	// キャッシュミス分（DB 未設定のユーザーも含む）をパイプラインでまとめて書き込む。
	if repo.redisClient != nil {
		pipe := repo.redisClient.Pipeline()
		for _, userID := range missedUserIDs {
			val := model.DefaultRadiusMeters
			if r, ok := dbFound[userID]; ok {
				val = r
			}
			pipe.Set(ctx, radiusCacheKey(userID), val, radiusCacheTTL)
		}
		_, _ = pipe.Exec(ctx)
	}

	return radiusMap, nil
}

// setRadiusCache は通知距離を Redis に保存する。キャッシュ書き込み失敗時は呼び出し元を止めない。
func (repo *settingRepository) setRadiusCache(ctx context.Context, userID string, radiusMeters int) {
	if repo.redisClient == nil {
		return
	}
	_ = repo.redisClient.Set(ctx, radiusCacheKey(userID), radiusMeters, radiusCacheTTL).Err()
}

func ignoreAreasCacheKey(userID string) string {
	return "ignore_areas:" + userID
}

func (repo *settingRepository) ListIgnoreAreas(ctx context.Context, userID string) ([]model.IgnoreArea, error) {
	// キャッシュをチェックする。読めない・壊れている場合は DB から取り直す。
	if repo.redisClient != nil {
		cachedAreas, err := repo.redisClient.Get(ctx, ignoreAreasCacheKey(userID)).Result()
		if err == nil {
			var areas []model.IgnoreArea
			if json.Unmarshal([]byte(cachedAreas), &areas) == nil {
				return areas, nil
			}
		}
	}

	var areas []model.IgnoreArea
	// DB エラーのときはキャッシュしない（「除外範囲なし」と扱うと位置が漏れる）。
	if err := repo.database.WithContext(ctx).Where("user_id = ?", userID).Order("id").Find(&areas).Error; err != nil {
		return nil, err
	}

	if repo.redisClient != nil {
		marshaled, err := json.Marshal(areas)
		if err != nil {
			return nil, err
		}
		_ = repo.redisClient.Set(ctx, ignoreAreasCacheKey(userID), marshaled, ignoreCacheTTL).Err()
	}

	return areas, nil
}

func (repo *settingRepository) ReplaceIgnoreAreas(ctx context.Context, userID string, areas []model.IgnoreArea) error {
	// 「全削除してから追加」を 1 つのトランザクションにして、途中で失敗しても元に戻るようにする。
	err := repo.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		if err := transaction.Where("user_id = ?", userID).Delete(&model.IgnoreArea{}).Error; err != nil {
			return err
		}
		if len(areas) == 0 {
			return nil
		}

		// 呼び出し元が渡した値を書き換えないよう、コピーしてから所有者を設定する。
		newAreas := make([]model.IgnoreArea, len(areas))
		for index, area := range areas {
			area.ID = 0
			area.UserID = userID
			newAreas[index] = area
		}
		return transaction.Create(&newAreas).Error
	})
	if err != nil {
		return err
	}

	// DB の更新が成功したあとにキャッシュを消す。
	if repo.redisClient == nil {
		return nil
	}
	return repo.redisClient.Del(ctx, ignoreAreasCacheKey(userID)).Err()
}
