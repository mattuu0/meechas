// Package repository は DB へのアクセスを担当する。
package repository

import (
	"context"
	"errors"

	"github.com/meecha/auth/model"
	"gorm.io/gorm"
)

// IdentityRepository は、外部アカウントと内部ユーザー ID の対応を保存・取得する。
type IdentityRepository interface {
	// FindOrCreate は、外部アカウントに対応する Identity を返す。
	// 初めてのアカウントなら、新しい内部ユーザー ID を発行して保存する。
	FindOrCreate(ctx context.Context, provider string, providerUID string) (*model.Identity, error)
}

type identityRepository struct {
	database *gorm.DB
}

// NewIdentityRepository は IdentityRepository を生成する。
func NewIdentityRepository(database *gorm.DB) IdentityRepository {
	return &identityRepository{database: database}
}

func (repo *identityRepository) FindOrCreate(ctx context.Context, provider string, providerUID string) (*model.Identity, error) {
	identity, err := repo.find(ctx, provider, providerUID)
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return identity, err
	}

	// 見つからなかったので新規作成する。
	newIdentity := &model.Identity{Provider: provider, ProviderUID: providerUID}
	err = repo.database.WithContext(ctx).Create(newIdentity).Error

	// 複数台のサーバーが同時に同じユーザーを作ろうとすると、一意制約違反になる。
	// その場合は、先に作られた方を取得し直して返す。
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return repo.find(ctx, provider, providerUID)
	}
	if err != nil {
		return nil, err
	}
	return newIdentity, nil
}

// find は、外部アカウントに対応する Identity を取得する。なければ gorm.ErrRecordNotFound を返す。
func (repo *identityRepository) find(ctx context.Context, provider string, providerUID string) (*model.Identity, error) {
	var identity model.Identity
	err := repo.database.WithContext(ctx).
		First(&identity, "provider = ? AND provider_uid = ?", provider, providerUID).Error
	if err != nil {
		return nil, err
	}
	return &identity, nil
}
