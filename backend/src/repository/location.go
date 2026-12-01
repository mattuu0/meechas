package repository

import (
	"context"
	"strconv"
	"time"

	"github.com/meecha/backend/model"
	"github.com/redis/go-redis/v9"
)

const (
	// locationGeoKey は、全ユーザーの最新の位置を入れる Redis の GEO キー。
	locationGeoKey = "location:geo"

	// locationUpdatedKey は、ユーザーごとの最終更新時刻（Unix 秒）を入れる Redis の ZSET キー。
	// Redis の GEO はメンバーごとの有効期限を持てないため、古い位置の掃除に使う。
	locationUpdatedKey = "location:updated"

	// maxNearbyCandidates は、1 回の検索で取得する近くのユーザー数の上限。
	// 人が多い場所で、フレンドが漏れる可能性がある。チューニングはあとで行う。
	maxNearbyCandidates = 1000

	// maxExpiredPerCleanup は、1 回の掃除で消す古い位置の上限。
	maxExpiredPerCleanup = 1000
)

// LocationRepository はユーザーの最新の位置情報を Redis に保存し、近くのユーザーを検索する。
// 位置は Redis に置くので、サーバーを何台に増やしても共通の状態を参照できる。
type LocationRepository interface {
	// Save はユーザーの最新の位置と更新時刻を保存する。
	Save(ctx context.Context, userID string, latitude float64, longitude float64, updatedAt time.Time) error

	// Remove はユーザーの位置を削除する（位置共有を止めるときに使う）。
	Remove(ctx context.Context, userID string) error

	// SearchNearby は、指定した座標から半径 radiusMeters 以内にいるユーザーを近い順に返す。
	SearchNearby(ctx context.Context, latitude float64, longitude float64, radiusMeters int) ([]model.NearbyUser, error)

	// FindByUserIDs は、指定したユーザーのうち、since 以降に更新された位置があるものを返す。
	// DistanceMeters は設定しないので、呼び出し元で計算する。
	FindByUserIDs(ctx context.Context, userIDs []string, since time.Time) ([]model.NearbyUser, error)

	// RemoveExpired は、olderThan より前に更新された古い位置を削除する。
	RemoveExpired(ctx context.Context, olderThan time.Time) error
}

type locationRepository struct {
	redisClient *redis.Client
}

// NewLocationRepository は LocationRepository を生成する。
func NewLocationRepository(redisClient *redis.Client) LocationRepository {
	return &locationRepository{redisClient: redisClient}
}

func (repo *locationRepository) Save(ctx context.Context, userID string, latitude float64, longitude float64, updatedAt time.Time) error {
	// 位置と更新時刻は必ずセットで更新したいので、トランザクションで一括実行する。
	_, err := repo.redisClient.TxPipelined(ctx, func(pipeline redis.Pipeliner) error {
		pipeline.GeoAdd(ctx, locationGeoKey, &redis.GeoLocation{
			Name:      userID,
			Longitude: longitude,
			Latitude:  latitude,
		})
		pipeline.ZAdd(ctx, locationUpdatedKey, redis.Z{
			Score:  float64(updatedAt.Unix()),
			Member: userID,
		})
		return nil
	})
	return err
}

func (repo *locationRepository) Remove(ctx context.Context, userID string) error {
	// GEO の実体は ZSET なので、ZREM で削除できる。
	_, err := repo.redisClient.TxPipelined(ctx, func(pipeline redis.Pipeliner) error {
		pipeline.ZRem(ctx, locationGeoKey, userID)
		pipeline.ZRem(ctx, locationUpdatedKey, userID)
		return nil
	})
	return err
}

func (repo *locationRepository) SearchNearby(ctx context.Context, latitude float64, longitude float64, radiusMeters int) ([]model.NearbyUser, error) {
	locations, err := repo.redisClient.GeoSearchLocation(ctx, locationGeoKey, &redis.GeoSearchLocationQuery{
		GeoSearchQuery: redis.GeoSearchQuery{
			Longitude:  longitude,
			Latitude:   latitude,
			Radius:     float64(radiusMeters),
			RadiusUnit: "m",
			Sort:       "ASC", // 近い順
			Count:      maxNearbyCandidates,
		},
		WithDist:  true,
		WithCoord: true, // 近くのユーザーの座標も一緒に取得する
	}).Result()
	if err != nil {
		return nil, err
	}

	nearbyUsers := make([]model.NearbyUser, 0, len(locations))
	for _, location := range locations {
		nearbyUsers = append(nearbyUsers, model.NearbyUser{
			UserID:         location.Name,
			DistanceMeters: location.Dist,
			Latitude:       location.Latitude,
			Longitude:      location.Longitude,
		})
	}
	return nearbyUsers, nil
}

func (repo *locationRepository) FindByUserIDs(ctx context.Context, userIDs []string, since time.Time) ([]model.NearbyUser, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}

	pipeline := repo.redisClient.Pipeline()
	positionCommand := pipeline.GeoPos(ctx, locationGeoKey, userIDs...)
	updatedCommand := pipeline.ZMScore(ctx, locationUpdatedKey, userIDs...)
	if _, err := pipeline.Exec(ctx); err != nil {
		return nil, err
	}

	positions, updatedTimes := positionCommand.Val(), updatedCommand.Val()
	users := make([]model.NearbyUser, 0, len(userIDs))
	for index, userID := range userIDs {
		// 位置がない人と、位置が古い人は除く。
		if positions[index] == nil || updatedTimes[index] < float64(since.Unix()) {
			continue
		}
		users = append(users, model.NearbyUser{
			UserID:    userID,
			Latitude:  positions[index].Latitude,
			Longitude: positions[index].Longitude,
		})
	}
	return users, nil
}

func (repo *locationRepository) RemoveExpired(ctx context.Context, olderThan time.Time) error {
	// 更新時刻が olderThan 以前のユーザーを探す。
	expiredIDs, err := repo.redisClient.ZRangeByScore(ctx, locationUpdatedKey, &redis.ZRangeBy{
		Min:   "-inf",
		Max:   strconv.FormatInt(olderThan.Unix(), 10),
		Count: maxExpiredPerCleanup,
	}).Result()
	if err != nil || len(expiredIDs) == 0 {
		return err
	}

	// ZRem は any の可変長引数を取るので、[]string を []any に変換する。
	members := make([]any, len(expiredIDs))
	for index, expiredID := range expiredIDs {
		members[index] = expiredID
	}

	_, err = repo.redisClient.TxPipelined(ctx, func(pipeline redis.Pipeliner) error {
		pipeline.ZRem(ctx, locationGeoKey, members...)
		pipeline.ZRem(ctx, locationUpdatedKey, members...)
		return nil
	})
	return err
}
