// Package repository は PostgreSQL や Redis など、外部のデータストアへのアクセスを担当する。
// SQL や Redis コマンドはこの層だけに書き、上位の層には持ち込まない。
package repository

import (
	"context"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// HealthRepository はヘルスチェックに必要なデータストアへの疎通確認を表すインターフェース。
//
// インターフェースにしておくことで、service のテスト時に
// 本物の DB や Redis を使わず、偽物（fake）に差し替えられる。
type HealthRepository interface {
	// PingPostgres は PostgreSQL に接続できるか確認する。
	PingPostgres(ctx context.Context) error

	// PingRedis は Redis に接続できるか確認する。
	PingRedis(ctx context.Context) error
}

// healthRepository は HealthRepository の本物の実装。
// 外部から直接作らせず、NewHealthRepository 経由で生成させる。
type healthRepository struct {
	database    *gorm.DB
	redisClient *redis.Client
}

// NewHealthRepository は PostgreSQL と Redis の接続を受け取り、HealthRepository を返す。
func NewHealthRepository(database *gorm.DB, redisClient *redis.Client) HealthRepository {
	return &healthRepository{
		database:    database,
		redisClient: redisClient,
	}
}

// PingPostgres は PostgreSQL へ ping を送る。
func (repo *healthRepository) PingPostgres(ctx context.Context) error {
	// GORM は内部に標準の *sql.DB を持っているので、それを取り出して ping する。
	sqlDatabase, err := repo.database.DB()
	if err != nil {
		return err
	}
	return sqlDatabase.PingContext(ctx)
}

// PingRedis は Redis へ PING コマンドを送る。
func (repo *healthRepository) PingRedis(ctx context.Context) error {
	return repo.redisClient.Ping(ctx).Err()
}
