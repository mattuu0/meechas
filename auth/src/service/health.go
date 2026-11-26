package service

import (
	"context"
	"fmt"

	"github.com/meecha/auth/repository"
)

// HealthService は、サービスが正常に動いているかを判定する。
type HealthService struct {
	healthRepository repository.HealthRepository
}

// NewHealthService は HealthService を生成する。
func NewHealthService(healthRepository repository.HealthRepository) *HealthService {
	return &HealthService{healthRepository: healthRepository}
}

// Check は、依存しているデータストアに接続できるか確認する。
func (service *HealthService) Check(ctx context.Context) error {
	if err := service.healthRepository.PingPostgres(ctx); err != nil {
		return fmt.Errorf("postgres: %w", err)
	}
	return nil
}
