// Package service はビジネスロジックを担当する。
// HTTP（echo）には依存せず、repository を組み合わせて「何をするか」を決める。
package service

import (
	"context"
	"fmt"

	"github.com/meecha/backend/repository"
)

// HealthService はサービス全体が正常に動いているかを判定する。
type HealthService struct {
	healthRepository repository.HealthRepository
}

// NewHealthService は HealthService を生成する。
func NewHealthService(healthRepository repository.HealthRepository) *HealthService {
	return &HealthService{healthRepository: healthRepository}
}

// Check は依存しているデータストアすべてに接続できるか確認する。
//
// 1 つでも失敗したらその時点でエラーを返す。
// どの接続で失敗したか分かるように、エラーメッセージの先頭に接続先の名前を付ける。
func (service *HealthService) Check(ctx context.Context) error {
	if err := service.healthRepository.PingPostgres(ctx); err != nil {
		// %w で包んでおくと、呼び出し側が errors.Is で元のエラーを判定できる。
		return fmt.Errorf("postgres: %w", err)
	}

	if err := service.healthRepository.PingRedis(ctx); err != nil {
		return fmt.Errorf("redis: %w", err)
	}

	return nil
}
