package repository

import (
	"context"
	"errors"
	"strings"

	"github.com/meecha/backend/model"
	"gorm.io/gorm"
)

// UserRepository はユーザー情報の保存と取得を行う。
type UserRepository interface {
	// Create はユーザーを作成する。ID かユーザー名が重複していたら model.ErrConflict を返す。
	Create(ctx context.Context, user *model.User) error

	// UpdateUsername は自分のユーザー名を変更する。他のユーザーと重複していたら model.ErrConflict、
	// ユーザーがいなければ model.ErrNotFound を返す。
	UpdateUsername(ctx context.Context, userID string, username string) (*model.User, error)

	// UpdateIcon は自分のアイコンを変更する。ユーザーがいなければ model.ErrNotFound を返す。
	UpdateIcon(ctx context.Context, userID string, icon string) (*model.User, error)

	// FindByID は ID でユーザーを 1 人取得する。いなければ model.ErrNotFound を返す。
	FindByID(ctx context.Context, userID string) (*model.User, error)

	// FindByIDs は複数の ID でユーザーをまとめて取得する。存在しない ID は結果に含まれない。
	FindByIDs(ctx context.Context, userIDs []string) ([]model.User, error)

	// SearchByUsernamePrefix はユーザー名の前方一致（大文字小文字を区別しない）で検索する。
	// excludeUserID（自分自身）は結果から除く。
	SearchByUsernamePrefix(ctx context.Context, prefix string, excludeUserID string, limit int) ([]model.User, error)
}

type userRepository struct {
	database *gorm.DB
}

// NewUserRepository は UserRepository を生成する。
func NewUserRepository(database *gorm.DB) UserRepository {
	return &userRepository{database: database}
}

func (repo *userRepository) Create(ctx context.Context, user *model.User) error {
	err := repo.database.WithContext(ctx).Create(user).Error
	// gorm.Config の TranslateError を有効にしているので、一意制約違反は ErrDuplicatedKey になる。
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return model.ErrConflict
	}
	return err
}

func (repo *userRepository) UpdateUsername(ctx context.Context, userID string, username string) (*model.User, error) {
	result := repo.database.WithContext(ctx).Model(&model.User{}).Where("id = ?", userID).Update("username", username)
	if errors.Is(result.Error, gorm.ErrDuplicatedKey) {
		return nil, model.ErrConflict
	}
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, model.ErrNotFound
	}
	return repo.FindByID(ctx, userID)
}

func (repo *userRepository) UpdateIcon(ctx context.Context, userID string, icon string) (*model.User, error) {
	result := repo.database.WithContext(ctx).Model(&model.User{}).Where("id = ?", userID).Update("icon", icon)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, model.ErrNotFound
	}
	return repo.FindByID(ctx, userID)
}

func (repo *userRepository) FindByID(ctx context.Context, userID string) (*model.User, error) {
	var user model.User
	err := repo.database.WithContext(ctx).First(&user, "id = ?", userID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, model.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (repo *userRepository) FindByIDs(ctx context.Context, userIDs []string) ([]model.User, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}
	var users []model.User
	err := repo.database.WithContext(ctx).Where("id IN ?", userIDs).Find(&users).Error
	return users, err
}

func (repo *userRepository) SearchByUsernamePrefix(ctx context.Context, prefix string, excludeUserID string, limit int) ([]model.User, error) {
	// LIKE の特殊文字（\ % _）を検索文字として扱うために、エスケープしておく。
	escaper := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	pattern := escaper.Replace(prefix) + "%"

	var users []model.User
	err := repo.database.WithContext(ctx).
		Where("username ILIKE ? AND id <> ?", pattern, excludeUserID).
		Order("username").
		Limit(limit).
		Find(&users).Error
	return users, err
}
