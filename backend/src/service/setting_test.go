package service

import (
	"context"
	"errors"
	"testing"

	"github.com/meecha/backend/model"
)

// TestSettingService_UpdateRadius は、通知距離の範囲チェックを確認する。
func TestSettingService_UpdateRadius(test *testing.T) {
	testCases := []struct {
		name      string
		radius    int
		wantError bool
	}{
		{name: "下限ちょうどは OK", radius: 50},
		{name: "上限ちょうどは OK", radius: 10000},
		{name: "下限未満はエラー", radius: 49, wantError: true},
		{name: "上限超過はエラー", radius: 10001, wantError: true},
		{name: "負の値はエラー", radius: -1, wantError: true},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(test *testing.T) {
			settingRepository := &fakeSettingRepository{}
			service := NewSettingService(settingRepository)

			err := service.UpdateRadius(context.Background(), meID, testCase.radius)

			if testCase.wantError {
				if !errors.Is(err, model.ErrInvalidArgument) {
					test.Errorf("ErrInvalidArgument を期待しましたが、%v でした", err)
				}
				return
			}
			if err != nil {
				test.Errorf("エラーなしを期待しましたが、%v でした", err)
			}
			if settingRepository.savedRadius != testCase.radius {
				test.Errorf("%d が保存されることを期待しましたが、%d でした", testCase.radius, settingRepository.savedRadius)
			}
		})
	}
}

// TestSettingService_ReplaceIgnoreAreas は、除外範囲の検証を確認する。
func TestSettingService_ReplaceIgnoreAreas(test *testing.T) {
	validArea := model.IgnoreArea{Name: "自宅", Latitude: 35.0, Longitude: 139.0, RadiusMeters: 100}

	testCases := []struct {
		name      string
		areas     []model.IgnoreArea
		wantError bool
	}{
		{name: "正しい値は OK", areas: []model.IgnoreArea{validArea}},
		{name: "空にして全削除は OK", areas: nil},
		{name: "緯度が範囲外", areas: []model.IgnoreArea{{Latitude: 91, Longitude: 0, RadiusMeters: 100}}, wantError: true},
		{name: "半径が小さすぎる", areas: []model.IgnoreArea{{Latitude: 35, Longitude: 139, RadiusMeters: 5}}, wantError: true},
		{name: "半径が大きすぎる", areas: []model.IgnoreArea{{Latitude: 35, Longitude: 139, RadiusMeters: 5001}}, wantError: true},
		{name: "21 件はエラー", areas: make([]model.IgnoreArea, 21), wantError: true},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(test *testing.T) {
			settingRepository := &fakeSettingRepository{}
			service := NewSettingService(settingRepository)

			err := service.ReplaceIgnoreAreas(context.Background(), meID, testCase.areas)

			if testCase.wantError {
				if !errors.Is(err, model.ErrInvalidArgument) {
					test.Errorf("ErrInvalidArgument を期待しましたが、%v でした", err)
				}
				if settingRepository.replaced {
					test.Error("エラー時は保存されないことを期待しました")
				}
				return
			}
			if err != nil {
				test.Errorf("エラーなしを期待しましたが、%v でした", err)
			}
		})
	}
}
