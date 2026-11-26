package repository

import (
	"context"

	"gorm.io/gorm"
)

// HealthRepository は、ヘルスチェックのための疎通確認を行う。
type HealthRepository interface {
	// PingPostgres は PostgreSQL に接続できるか確認する。
	PingPostgres(ctx context.Context) error
}

type healthRepository struct {
	database *gorm.DB
}

// NewHealthRepository は HealthRepository を生成する。
func NewHealthRepository(database *gorm.DB) HealthRepository {
	return &healthRepository{database: database}
}

func (repo *healthRepository) PingPostgres(ctx context.Context) error {
	sqlDatabase, err := repo.database.DB()
	if err != nil {
		return err
	}
	return sqlDatabase.PingContext(ctx)
}
