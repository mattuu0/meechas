package repository

import (
	"context"
	"errors"

	"github.com/meecha/backend/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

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
	database *gorm.DB
}

// NewSettingRepository は SettingRepository を生成する。
func NewSettingRepository(database *gorm.DB) SettingRepository {
	return &settingRepository{database: database}
}

func (repo *settingRepository) GetRadius(ctx context.Context, userID string) (int, error) {
	var setting model.UserSetting
	err := repo.database.WithContext(ctx).First(&setting, "user_id = ?", userID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.DefaultRadiusMeters, nil
	}
	if err != nil {
		return 0, err
	}
	return setting.RadiusMeters, nil
}

func (repo *settingRepository) SaveRadius(ctx context.Context, userID string, radiusMeters int) error {
	setting := model.UserSetting{UserID: userID, RadiusMeters: radiusMeters}

	// user_id が重複したら、INSERT ではなく UPDATE に切り替える（upsert）。
	return repo.database.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"radius_meters", "updated_at"}),
		}).
		Create(&setting).Error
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

	var settings []model.UserSetting
	err := repo.database.WithContext(ctx).Where("user_id IN ?", userIDs).Find(&settings).Error
	if err != nil {
		return nil, err
	}
	for _, setting := range settings {
		radiusMap[setting.UserID] = setting.RadiusMeters
	}
	return radiusMap, nil
}

func (repo *settingRepository) ListIgnoreAreas(ctx context.Context, userID string) ([]model.IgnoreArea, error) {
	var areas []model.IgnoreArea
	err := repo.database.WithContext(ctx).Where("user_id = ?", userID).Order("id").Find(&areas).Error
	return areas, err
}

func (repo *settingRepository) ReplaceIgnoreAreas(ctx context.Context, userID string, areas []model.IgnoreArea) error {
	// 「全削除してから追加」を 1 つのトランザクションにして、途中で失敗しても元に戻るようにする。
	return repo.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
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
}
