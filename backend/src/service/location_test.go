package service

import (
	"context"
	"errors"
	"testing"

	"github.com/meecha/backend/model"
)

// テストで使うユーザー ID。
const (
	meID       = "00000000-0000-0000-0000-00000000000a"
	friendID   = "00000000-0000-0000-0000-00000000000b"
	farFriend  = "00000000-0000-0000-0000-00000000000c"
	strangerID = "00000000-0000-0000-0000-00000000000d"
)

// newLocationTestService は、「自分」と「フレンド 2 人」「他人 1 人」がいる状態のサービスを作る。
func newLocationTestService(nearbyUsers []model.NearbyUser) (*LocationService, *fakeLocationRepository, *fakeSettingRepository) {
	userRepository := newFakeUserRepository(
		model.User{ID: meID, Username: "me"},
		model.User{ID: friendID, Username: "friend"},
		model.User{ID: farFriend, Username: "far_friend"},
		model.User{ID: strangerID, Username: "stranger"},
	)

	// 自分は friendID と farFriend の 2 人とフレンド（strangerID とは他人）。
	friendRepository := &fakeFriendRepository{}
	for _, otherID := range []string{friendID, farFriend} {
		friendship := model.NewFriendship(meID, otherID)
		friendship.Status = model.FriendshipStatusAccepted
		_ = friendRepository.Create(context.Background(), friendship)
	}

	settingRepository := &fakeSettingRepository{
		radiusByUser: map[string]int{},
		ignoreAreas:  map[string][]model.IgnoreArea{},
	}
	locationRepository := &fakeLocationRepository{nearbyUsers: nearbyUsers}

	service := NewLocationService(locationRepository, friendRepository, settingRepository, userRepository)
	return service, locationRepository, settingRepository
}

// TestLocationService_Post_近くのフレンドだけが位置情報つきで返る は、
// 他人と自分自身が除外され、フレンドの座標が返ることを確認する。
func TestLocationService_Post_近くのフレンドだけが位置情報つきで返る(test *testing.T) {
	service, locationRepository, _ := newLocationTestService([]model.NearbyUser{
		{UserID: meID, DistanceMeters: 0, Latitude: 35.0, Longitude: 139.0},         // 自分自身
		{UserID: strangerID, DistanceMeters: 50, Latitude: 35.1, Longitude: 139.1},  // 他人
		{UserID: friendID, DistanceMeters: 120.4, Latitude: 35.2, Longitude: 139.2}, // フレンド
	})

	result, err := service.Post(context.Background(), meID, 35.0, 139.0)
	if err != nil {
		test.Fatalf("エラーなしを期待しましたが、%v が返りました", err)
	}

	if !result.Shared {
		test.Error("位置が共有されることを期待しました")
	}
	if len(result.Friends) != 1 {
		test.Fatalf("フレンド 1 人を期待しましたが、%d 人でした: %+v", len(result.Friends), result.Friends)
	}

	friend := result.Friends[0]
	if friend.UserID != friendID || friend.Username != "friend" {
		test.Errorf("friend が返ることを期待しましたが、%+v でした", friend)
	}
	if friend.DistanceMeters != 120 {
		test.Errorf("距離は四捨五入して 120 を期待しましたが、%d でした", friend.DistanceMeters)
	}
	if friend.Latitude != 35.2 || friend.Longitude != 139.2 {
		test.Errorf("フレンドの座標 (35.2, 139.2) を期待しましたが、(%v, %v) でした", friend.Latitude, friend.Longitude)
	}
	if locationRepository.savedUserID != meID {
		test.Error("自分の位置が保存されることを期待しました")
	}
}

// TestLocationService_Post_自分の通知距離で検索する は、
// 自分の通知距離が検索範囲として使われることを確認する。
func TestLocationService_Post_自分の通知距離で検索する(test *testing.T) {
	service, locationRepository, settingRepository := newLocationTestService(nil)
	settingRepository.radiusByUser[meID] = 300

	if _, err := service.Post(context.Background(), meID, 35.0, 139.0); err != nil {
		test.Fatalf("エラーなしを期待しましたが、%v が返りました", err)
	}

	if locationRepository.searchedRadius != 300 {
		test.Errorf("検索範囲 300m を期待しましたが、%dm でした", locationRepository.searchedRadius)
	}
}

// TestLocationService_Post_相手の通知距離の外なら返らない は、
// 相手側の通知距離（200m）より遠いフレンドが、結果から外れることを確認する。
func TestLocationService_Post_相手の通知距離の外なら返らない(test *testing.T) {
	service, _, settingRepository := newLocationTestService([]model.NearbyUser{
		{UserID: friendID, DistanceMeters: 100},
		{UserID: farFriend, DistanceMeters: 400}, // 自分の範囲(500m)内だが、相手の範囲(200m)の外
	})
	settingRepository.radiusByUser[farFriend] = 200

	result, err := service.Post(context.Background(), meID, 35.0, 139.0)
	if err != nil {
		test.Fatalf("エラーなしを期待しましたが、%v が返りました", err)
	}

	if len(result.Friends) != 1 || result.Friends[0].UserID != friendID {
		test.Errorf("friend だけが返ることを期待しましたが、%+v でした", result.Friends)
	}
}

// TestLocationService_Post_除外範囲の中では共有しない は、
// 除外範囲の中にいるとき、位置を保存せず、保存済みの位置を削除することを確認する。
func TestLocationService_Post_除外範囲の中では共有しない(test *testing.T) {
	service, locationRepository, settingRepository := newLocationTestService([]model.NearbyUser{
		{UserID: friendID, DistanceMeters: 100},
	})
	settingRepository.ignoreAreas[meID] = []model.IgnoreArea{
		{Name: "自宅", Latitude: 35.0, Longitude: 139.0, RadiusMeters: 200},
	}

	result, err := service.Post(context.Background(), meID, 35.0, 139.0)
	if err != nil {
		test.Fatalf("エラーなしを期待しましたが、%v が返りました", err)
	}

	if result.Shared {
		test.Error("除外範囲の中では共有されないことを期待しました")
	}
	if len(result.Friends) != 0 {
		test.Errorf("フレンドは返らないことを期待しましたが、%+v でした", result.Friends)
	}
	if locationRepository.savedUserID != "" {
		test.Error("位置が保存されないことを期待しました")
	}
	if locationRepository.removedUserID != meID {
		test.Error("保存済みの位置が削除されることを期待しました")
	}
}

// TestLocationService_Post_不正な座標はエラー は、範囲外の緯度経度を拒否することを確認する。
func TestLocationService_Post_不正な座標はエラー(test *testing.T) {
	testCases := []struct {
		name      string
		latitude  float64
		longitude float64
	}{
		{name: "緯度が大きすぎる", latitude: 90, longitude: 0},
		{name: "緯度が小さすぎる", latitude: -86, longitude: 0},
		{name: "経度が大きすぎる", latitude: 0, longitude: 181},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(test *testing.T) {
			service, _, _ := newLocationTestService(nil)

			_, err := service.Post(context.Background(), meID, testCase.latitude, testCase.longitude)

			if !errors.Is(err, model.ErrInvalidArgument) {
				test.Errorf("ErrInvalidArgument を期待しましたが、%v でした", err)
			}
		})
	}
}
