package service

import (
	"context"

	"github.com/meecha/backend/model"
	"github.com/meecha/backend/repository"
)

const (
	// 通知距離として設定できる範囲（メートル）。
	minRadiusMeters = 50
	maxRadiusMeters = 10000

	// 除外範囲 1 つあたりの半径として設定できる範囲（メートル）。
	minIgnoreRadiusMeters = 10
	maxIgnoreRadiusMeters = 5000

	// 登録できる除外範囲の最大数と、名前の最大文字数。
	maxIgnoreAreas      = 20
	maxIgnoreNameLength = 50
)

// SettingService は、通知距離と除外範囲の設定を扱う。
type SettingService struct {
	settingRepository repository.SettingRepository
}

// NewSettingService は SettingService を生成する。
func NewSettingService(settingRepository repository.SettingRepository) *SettingService {
	return &SettingService{settingRepository: settingRepository}
}

// GetRadius は、通知距離（メートル）を返す。
func (service *SettingService) GetRadius(ctx context.Context, userID string) (int, error) {
	return service.settingRepository.GetRadius(ctx, userID)
}

// UpdateRadius は、通知距離（メートル）を更新する。
func (service *SettingService) UpdateRadius(ctx context.Context, userID string, radiusMeters int) error {
	if radiusMeters < minRadiusMeters || radiusMeters > maxRadiusMeters {
		return model.NewInvalidArgument("radius_meters は 50〜10000 の範囲で指定してください")
	}
	return service.settingRepository.SaveRadius(ctx, userID, radiusMeters)
}

// GetIgnoreAreas は、除外範囲の一覧を返す。
func (service *SettingService) GetIgnoreAreas(ctx context.Context, userID string) ([]model.IgnoreArea, error) {
	return service.settingRepository.ListIgnoreAreas(ctx, userID)
}

// ReplaceIgnoreAreas は、除外範囲の一覧を渡した内容にすべて置き換える。
func (service *SettingService) ReplaceIgnoreAreas(ctx context.Context, userID string, areas []model.IgnoreArea) error {
	if len(areas) > maxIgnoreAreas {
		return model.NewInvalidArgument("除外範囲は最大 20 件までです")
	}
	for _, area := range areas {
		if err := validateIgnoreArea(area); err != nil {
			return err
		}
	}
	return service.settingRepository.ReplaceIgnoreAreas(ctx, userID, areas)
}

// validateIgnoreArea は、除外範囲 1 件分の値を検証する。
func validateIgnoreArea(area model.IgnoreArea) error {
	if len(area.Name) > maxIgnoreNameLength {
		return model.NewInvalidArgument("除外範囲の名前は 50 文字以内で指定してください")
	}
	if !isValidCoordinate(area.Latitude, area.Longitude) {
		return model.NewInvalidArgument("除外範囲の緯度経度が正しくありません")
	}
	if area.RadiusMeters < minIgnoreRadiusMeters || area.RadiusMeters > maxIgnoreRadiusMeters {
		return model.NewInvalidArgument("除外範囲の半径は 10〜5000 の範囲で指定してください")
	}
	return nil
}
