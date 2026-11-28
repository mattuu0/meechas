package service

import (
	"context"
	"math"
	"time"

	"github.com/meecha/backend/model"
	"github.com/meecha/backend/repository"
)

const (
	// locationTTL は、位置情報を「新しい」とみなす期間。
	// これより古い位置は、近くにいるかの判定から外す。
	locationTTL = 10 * time.Minute

	// maxLatitude は、Redis の GEO が扱える緯度の上限（北緯・南緯）。
	maxLatitude = 85.05
)

// NearbyFriend は、近くにいるフレンド 1 人分の情報。
//
// 位置情報（座標）は、フレンドで、かつ双方の通知距離の範囲内にいる場合にだけ返す。
// 相手が除外範囲の中にいるときは、そもそも位置が保存されないので、ここには現れない。
type NearbyFriend struct {
	UserID         string
	Username       string
	Icon           string
	DistanceMeters int
	Latitude       float64
	Longitude      float64
}

// PostResult は、位置情報を更新したときの結果。
type PostResult struct {
	// Shared が false のときは、除外範囲の中にいるため位置を共有していない。
	Shared bool

	// Friends は、近くにいるフレンド（近い順）。
	Friends []NearbyFriend
}

// LocationService は、位置情報の更新と、近くにいるフレンドの取得を行う。
//
// サーバー内に状態を持たず、状態はすべて Redis と PostgreSQL に置いている。
// そのため、サーバーを何台に増やしても同じように動く。
type LocationService struct {
	locationRepository repository.LocationRepository
	friendRepository   repository.FriendRepository
	settingRepository  repository.SettingRepository
	userRepository     repository.UserRepository

	// now は現在時刻を返す関数。テストで時刻を固定できるように、差し替え可能にしている。
	now func() time.Time
}

// NewLocationService は LocationService を生成する。
func NewLocationService(
	locationRepository repository.LocationRepository,
	friendRepository repository.FriendRepository,
	settingRepository repository.SettingRepository,
	userRepository repository.UserRepository,
) *LocationService {
	return &LocationService{
		locationRepository: locationRepository,
		friendRepository:   friendRepository,
		settingRepository:  settingRepository,
		userRepository:     userRepository,
		now:                time.Now,
	}
}

// Post は、自分の位置を更新し、近くにいるフレンドを返す。
//
// 処理の流れ:
//  1. 自分が除外範囲の中にいたら、位置を共有せずに終了する（保存済みの位置も消す）
//  2. 古い位置を掃除し、自分の位置を保存する
//  3. 通知距離の範囲内にいるユーザーを、Redis から近い順に取得する
//  4. その中から、自分のフレンドだけに絞り込む
//  5. 相手側の通知距離の範囲外になっているフレンドを除外する
func (service *LocationService) Post(ctx context.Context, userID string, latitude float64, longitude float64) (*PostResult, error) {
	//TODO 最高性能を検証するために 一時的に すぐ返す
	// return &PostResult{Shared: true, Friends: []NearbyFriend{}}, nil

	if !isValidCoordinate(latitude, longitude) {
		return nil, model.NewInvalidArgument("緯度経度が正しくありません")
	}

	// 1. 除外範囲の確認
	ignoreAreas, err := service.settingRepository.ListIgnoreAreas(ctx, userID)
	if err != nil {
		return nil, err
	}
	if isInsideAnyIgnoreArea(latitude, longitude, ignoreAreas) {
		// 以前の位置が残っていると、他の人に見えてしまうので消しておく。
		if err := service.locationRepository.Remove(ctx, userID); err != nil {
			return nil, err
		}
		return &PostResult{Shared: false, Friends: []NearbyFriend{}}, nil
	}

	// 2. 古い位置の掃除と、自分の位置の保存
	currentTime := service.now()
	if err := service.locationRepository.RemoveExpired(ctx, currentTime.Add(-locationTTL)); err != nil {
		return nil, err
	}
	if err := service.locationRepository.Save(ctx, userID, latitude, longitude, currentTime); err != nil {
		return nil, err
	}

	// 3. 近くのユーザーを取得
	radiusMeters, err := service.settingRepository.GetRadius(ctx, userID)
	if err != nil {
		return nil, err
	}
	nearbyUsers, err := service.locationRepository.SearchNearby(ctx, latitude, longitude, radiusMeters)
	if err != nil {
		return nil, err
	}

	// 4. フレンドだけに絞り込む（自分自身は候補から外す）
	candidateIDs := make([]string, 0, len(nearbyUsers))
	for _, nearbyUser := range nearbyUsers {
		if nearbyUser.UserID != userID {
			candidateIDs = append(candidateIDs, nearbyUser.UserID)
		}
	}
	friendIDs, err := service.friendRepository.FilterFriendIDs(ctx, userID, candidateIDs)
	if err != nil {
		return nil, err
	}
	if len(friendIDs) == 0 {
		return &PostResult{Shared: true, Friends: []NearbyFriend{}}, nil
	}

	// 5. 相手側の通知距離を確認するために、フレンドの設定とユーザー名を取得する。
	friendRadiusMap, err := service.settingRepository.GetRadiusMap(ctx, friendIDs)
	if err != nil {
		return nil, err
	}
	friendUsers, err := service.userRepository.FindByIDs(ctx, friendIDs)
	if err != nil {
		return nil, err
	}
	friendByID := make(map[string]model.User, len(friendUsers))
	for _, friendUser := range friendUsers {
		friendByID[friendUser.ID] = friendUser
	}

	// nearbyUsers は近い順に並んでいるので、その順番のまま結果を作る。
	// 「自分の通知距離」と「相手の通知距離」の両方の範囲内にいるフレンドだけを返す。
	isFriend := make(map[string]bool, len(friendIDs))
	for _, friendID := range friendIDs {
		isFriend[friendID] = true
	}

	friends := []NearbyFriend{}
	for _, nearbyUser := range nearbyUsers {
		if !isFriend[nearbyUser.UserID] {
			continue
		}
		if nearbyUser.DistanceMeters > float64(friendRadiusMap[nearbyUser.UserID]) {
			continue
		}
		friendUser, found := friendByID[nearbyUser.UserID]
		if !found {
			continue
		}
		friends = append(friends, NearbyFriend{
			UserID:         nearbyUser.UserID,
			Username:       friendUser.Username,
			Icon:           friendUser.Icon,
			DistanceMeters: int(math.Round(nearbyUser.DistanceMeters)),
			Latitude:       nearbyUser.Latitude,
			Longitude:      nearbyUser.Longitude,
		})
	}

	return &PostResult{Shared: true, Friends: friends}, nil
}

// isValidCoordinate は、緯度経度が有効な範囲に収まっているかを返す。
func isValidCoordinate(latitude float64, longitude float64) bool {
	return latitude >= -maxLatitude && latitude <= maxLatitude &&
		longitude >= -180 && longitude <= 180
}
