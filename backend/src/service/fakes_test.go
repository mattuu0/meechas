package service

import (
	"context"
	"time"

	"github.com/meecha/backend/model"
	"github.com/meecha/backend/repository"
)

// このファイルには、service のテストで使う偽物（fake）の repository をまとめている。
// 偽物はインターフェースを埋め込み、テストで使うメソッドだけを実装している。
// 実装していないメソッドが呼ばれると nil への呼び出しで panic するので、想定外の呼び出しにも気付ける。

// ---------- ユーザー ----------

// fakeUserRepository は、メモリ上でユーザーを管理する偽物。
type fakeUserRepository struct {
	repository.UserRepository
	users map[string]model.User
}

func newFakeUserRepository(users ...model.User) *fakeUserRepository {
	fake := &fakeUserRepository{users: map[string]model.User{}}
	for _, user := range users {
		fake.users[user.ID] = user
	}
	return fake
}

func (fake *fakeUserRepository) FindByID(ctx context.Context, userID string) (*model.User, error) {
	user, found := fake.users[userID]
	if !found {
		return nil, model.ErrNotFound
	}
	return &user, nil
}

func (fake *fakeUserRepository) UpdateUsername(ctx context.Context, userID string, username string) (*model.User, error) {
	user, found := fake.users[userID]
	if !found {
		return nil, model.ErrNotFound
	}
	for _, existing := range fake.users {
		if existing.ID != userID && existing.Username == username {
			return nil, model.ErrConflict
		}
	}
	user.Username = username
	fake.users[userID] = user
	return &user, nil
}

func (fake *fakeUserRepository) UpdateIcon(ctx context.Context, userID string, icon string) (*model.User, error) {
	user, found := fake.users[userID]
	if !found {
		return nil, model.ErrNotFound
	}
	user.Icon = icon
	fake.users[userID] = user
	return &user, nil
}

func (fake *fakeUserRepository) FindByIDs(ctx context.Context, userIDs []string) ([]model.User, error) {
	users := []model.User{}
	for _, userID := range userIDs {
		if user, found := fake.users[userID]; found {
			users = append(users, user)
		}
	}
	return users, nil
}

func (fake *fakeUserRepository) Create(ctx context.Context, user *model.User) error {
	for _, existing := range fake.users {
		if existing.ID == user.ID || existing.Username == user.Username {
			return model.ErrConflict
		}
	}
	fake.users[user.ID] = *user
	return nil
}

// ---------- フレンド ----------

// fakeFriendRepository は、メモリ上でフレンド関係を管理する偽物。
// 本物と同じく、2 人の間に関係が 1 つしか作れない（重複は ErrConflict）。
type fakeFriendRepository struct {
	repository.FriendRepository
	friendships []*model.Friendship
	nextID      uint
}

func (fake *fakeFriendRepository) Create(ctx context.Context, friendship *model.Friendship) error {
	for _, existing := range fake.friendships {
		if existing.UserLowID == friendship.UserLowID && existing.UserHighID == friendship.UserHighID {
			return model.ErrConflict
		}
	}
	fake.nextID++
	friendship.ID = fake.nextID
	fake.friendships = append(fake.friendships, friendship)
	return nil
}

func (fake *fakeFriendRepository) Find(ctx context.Context, userID string, otherUserID string) (*model.Friendship, error) {
	lowID, highID := model.OrderUserIDs(userID, otherUserID)
	for _, existing := range fake.friendships {
		if existing.UserLowID == lowID && existing.UserHighID == highID {
			return existing, nil
		}
	}
	return nil, model.ErrNotFound
}

func (fake *fakeFriendRepository) Accept(ctx context.Context, friendship *model.Friendship) error {
	friendship.Status = model.FriendshipStatusAccepted
	return nil
}

func (fake *fakeFriendRepository) Delete(ctx context.Context, friendship *model.Friendship) error {
	remaining := []*model.Friendship{}
	for _, existing := range fake.friendships {
		if existing.ID != friendship.ID {
			remaining = append(remaining, existing)
		}
	}
	fake.friendships = remaining
	return nil
}

func (fake *fakeFriendRepository) ListAccepted(ctx context.Context, userID string) ([]model.Friendship, error) {
	return fake.list(userID, model.FriendshipStatusAccepted), nil
}

func (fake *fakeFriendRepository) ListPending(ctx context.Context, userID string) ([]model.Friendship, error) {
	return fake.list(userID, model.FriendshipStatusPending), nil
}

func (fake *fakeFriendRepository) list(userID string, status string) []model.Friendship {
	result := []model.Friendship{}
	for _, existing := range fake.friendships {
		isMember := existing.UserLowID == userID || existing.UserHighID == userID
		if isMember && existing.Status == status {
			result = append(result, *existing)
		}
	}
	return result
}

// ListFriendIDs は、承認済みのフレンドの ID を返す。
func (fake *fakeFriendRepository) ListFriendIDs(ctx context.Context, userID string) ([]string, error) {
	friendIDs := []string{}
	for _, friendship := range fake.list(userID, model.FriendshipStatusAccepted) {
		friendIDs = append(friendIDs, friendship.OtherUserID(userID))
	}
	return friendIDs, nil
}

func (fake *fakeFriendRepository) FilterFriendIDs(ctx context.Context, userID string, candidateIDs []string) ([]string, error) {
	friendIDs := []string{}
	for _, friendship := range fake.list(userID, model.FriendshipStatusAccepted) {
		for _, candidateID := range candidateIDs {
			if friendship.OtherUserID(userID) == candidateID {
				friendIDs = append(friendIDs, candidateID)
			}
		}
	}
	return friendIDs, nil
}

// ---------- 設定 ----------

// fakeSettingRepository は、メモリ上で設定を管理する偽物。
type fakeSettingRepository struct {
	repository.SettingRepository
	radiusByUser map[string]int
	ignoreAreas  map[string][]model.IgnoreArea
	savedRadius  int // SaveRadius で最後に保存された値
	replaced     bool
}

func (fake *fakeSettingRepository) GetRadius(ctx context.Context, userID string) (int, error) {
	if radius, found := fake.radiusByUser[userID]; found {
		return radius, nil
	}
	return model.DefaultRadiusMeters, nil
}

func (fake *fakeSettingRepository) SaveRadius(ctx context.Context, userID string, radiusMeters int) error {
	fake.savedRadius = radiusMeters
	return nil
}

func (fake *fakeSettingRepository) GetRadiusMap(ctx context.Context, userIDs []string) (map[string]int, error) {
	radiusMap := map[string]int{}
	for _, userID := range userIDs {
		radiusMap[userID], _ = fake.GetRadius(ctx, userID)
	}
	return radiusMap, nil
}

func (fake *fakeSettingRepository) ListIgnoreAreas(ctx context.Context, userID string) ([]model.IgnoreArea, error) {
	return fake.ignoreAreas[userID], nil
}

func (fake *fakeSettingRepository) ReplaceIgnoreAreas(ctx context.Context, userID string, areas []model.IgnoreArea) error {
	fake.replaced = true
	return nil
}

// ---------- 位置情報 ----------

// fakeLocationRepository は、Redis の代わりに、検索結果を固定で返す偽物。
// 呼び出しの記録も残して、テストで確認できるようにしている。
type fakeLocationRepository struct {
	repository.LocationRepository
	nearbyUsers []model.NearbyUser // SearchNearby が返す値

	savedUserID    string
	removedUserID  string
	searchedRadius int
}

func (fake *fakeLocationRepository) RemoveExpired(ctx context.Context, olderThan time.Time) error {
	return nil
}

func (fake *fakeLocationRepository) Save(ctx context.Context, userID string, latitude float64, longitude float64, updatedAt time.Time) error {
	fake.savedUserID = userID
	return nil
}

func (fake *fakeLocationRepository) Remove(ctx context.Context, userID string) error {
	fake.removedUserID = userID
	return nil
}

// FindByUserIDs は、指定したユーザーのうち、nearbyUsers に含まれるものだけを返す。
func (fake *fakeLocationRepository) FindByUserIDs(ctx context.Context, userIDs []string, since time.Time) ([]model.NearbyUser, error) {
	found := []model.NearbyUser{}
	for _, nearbyUser := range fake.nearbyUsers {
		for _, userID := range userIDs {
			if nearbyUser.UserID == userID {
				found = append(found, nearbyUser)
			}
		}
	}
	return found, nil
}

func (fake *fakeLocationRepository) SearchNearby(ctx context.Context, latitude float64, longitude float64, radiusMeters int) ([]model.NearbyUser, error) {
	fake.searchedRadius = radiusMeters
	return fake.nearbyUsers, nil
}
