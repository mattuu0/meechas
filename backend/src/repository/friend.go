package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/meecha/backend/model"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// FriendRepository はフレンド関係（申請中・承認済み）の保存と取得を行う。
type FriendRepository interface {
	// Create は申請を作成する。2 人の間にすでに関係があれば model.ErrConflict を返す。
	Create(ctx context.Context, friendship *model.Friendship) error

	// Find は 2 人の間の関係を取得する（申請の向きは問わない）。なければ model.ErrNotFound を返す。
	Find(ctx context.Context, userID string, otherUserID string) (*model.Friendship, error)

	// Accept は申請中の関係を承認済みにする。申請中でなければ model.ErrNotFound を返す。
	Accept(ctx context.Context, friendship *model.Friendship) error

	// Delete は関係を削除する（申請の取り消し・拒否・フレンド削除で共通して使う）。
	Delete(ctx context.Context, friendship *model.Friendship) error

	// ListAccepted は、ユーザーの承認済みのフレンド関係を返す。
	ListAccepted(ctx context.Context, userID string) ([]model.Friendship, error)

	// ListPending は、ユーザーが送った・受け取った申請中の関係を返す。
	ListPending(ctx context.Context, userID string) ([]model.Friendship, error)

	// FilterFriendIDs は candidateIDs のうち、userID と承認済みのフレンドである ID だけを返す。
	FilterFriendIDs(ctx context.Context, userID string, candidateIDs []string) ([]string, error)

	// ListFriendIDs は、承認済みのフレンドの ID を返す（Redis にキャッシュする）。
	ListFriendIDs(ctx context.Context, userID string) ([]string, error)
}

// friendIDsCacheTTL は、フレンド ID キャッシュの有効期間。
const friendIDsCacheTTL = 5 * time.Minute

// friendIDsKey はフレンド ID キャッシュのキー。以前の壊れたキャッシュを読まないように v2 にしている。
func friendIDsKey(userID string) string {
	return "friend_ids:v2:" + userID
}

type friendRepository struct {
	database    *gorm.DB
	redisClient *redis.Client
}

// NewFriendRepository は FriendRepository を生成する。
func NewFriendRepository(database *gorm.DB, redisClient *redis.Client) FriendRepository {
	return &friendRepository{database: database, redisClient: redisClient}
}

func (repo *friendRepository) Create(ctx context.Context, friendship *model.Friendship) error {
	err := repo.database.WithContext(ctx).Create(friendship).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return model.ErrConflict
	}
	if err != nil {
		return err
	}

	// 成功している場合
	// キャッシュを更新する
	err = repo.UpdateFriendIDsCache(ctx, friendship.UserLowID)
	if err != nil {
		return err
	}
	err = repo.UpdateFriendIDsCache(ctx, friendship.UserHighID)
	if err != nil {
		return err
	}

	return nil
}

func (repo *friendRepository) Find(ctx context.Context, userID string, otherUserID string) (*model.Friendship, error) {
	lowID, highID := model.OrderUserIDs(userID, otherUserID)

	var friendship model.Friendship
	err := repo.database.WithContext(ctx).
		First(&friendship, "user_low_id = ? AND user_high_id = ?", lowID, highID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, model.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &friendship, nil
}

func (repo *friendRepository) Accept(ctx context.Context, friendship *model.Friendship) error {
	// 「申請中のときだけ」という条件を付けて更新し、二重承認を防ぐ。
	result := repo.database.WithContext(ctx).
		Model(&model.Friendship{}).
		Where("id = ? AND status = ?", friendship.ID, model.FriendshipStatusPending).
		Update("status", model.FriendshipStatusAccepted)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return model.ErrNotFound
	}

	// キャッシュを更新する
	err := repo.UpdateFriendIDsCache(ctx, friendship.UserLowID)
	if err != nil {
		return err
	}
	err = repo.UpdateFriendIDsCache(ctx, friendship.UserHighID)
	if err != nil {
		return err
	}

	return nil
}

func (repo *friendRepository) Delete(ctx context.Context, friendship *model.Friendship) error {
	// 先に データを更新する
	err := repo.database.WithContext(ctx).Delete(&model.Friendship{}, friendship.ID).Error
	if err != nil {
		return err
	}

	// キャッシュを更新する
	err = repo.UpdateFriendIDsCache(ctx, friendship.UserLowID)
	if err != nil {
		return err
	}
	err = repo.UpdateFriendIDsCache(ctx, friendship.UserHighID)
	if err != nil {
		return err
	}

	return nil
}

func (repo *friendRepository) ListAccepted(ctx context.Context, userID string) ([]model.Friendship, error) {
	return repo.listByStatus(ctx, userID, model.FriendshipStatusAccepted)
}

func (repo *friendRepository) ListPending(ctx context.Context, userID string) ([]model.Friendship, error) {
	return repo.listByStatus(ctx, userID, model.FriendshipStatusPending)
}

// UpdateFriendIDsCache はキャッシュを削除する。次に読むときに DB から作り直される。
func (repo *friendRepository) UpdateFriendIDsCache(ctx context.Context, userID string) error {
	return repo.redisClient.Del(ctx, friendIDsKey(userID)).Err()
}

// ListFriendIDs は、フレンドの ID だけを返す。
func (repo *friendRepository) ListFriendIDs(ctx context.Context, userID string) ([]string, error) {
	cached, err := repo.redisClient.Get(ctx, friendIDsKey(userID)).Result()
	if err == nil {
		// フレンドが 0 人のときは空文字が入っている。
		if cached == "" {
			return []string{}, nil
		}
		return strings.Split(cached, ","), nil
	}
	if !errors.Is(err, redis.Nil) {
		return nil, err
	}

	friendships, err := repo.ListAccepted(ctx, userID)
	if err != nil {
		return nil, err
	}
	friendIDs := make([]string, 0, len(friendships))
	for _, friendship := range friendships {
		friendIDs = append(friendIDs, friendship.OtherUserID(userID))
	}

	// キャッシュの書き込みに失敗しても、結果は返す。
	_ = repo.redisClient.Set(ctx, friendIDsKey(userID), strings.Join(friendIDs, ","), friendIDsCacheTTL).Err()
	return friendIDs, nil
}

// listByStatus は、ユーザーが関わっている関係を状態で絞り込んで、新しい順に返す。
func (repo *friendRepository) listByStatus(ctx context.Context, userID string, status string) ([]model.Friendship, error) {
	var friendships []model.Friendship
	err := repo.database.WithContext(ctx).
		Where("status = ? AND (user_low_id = ? OR user_high_id = ?)", status, userID, userID).
		Order("updated_at DESC").
		Find(&friendships).Error
	return friendships, err
}

func (repo *friendRepository) FilterFriendIDs(ctx context.Context, userID string, candidateIDs []string) ([]string, error) {
	if len(candidateIDs) == 0 {
		return nil, nil
	}

	// 自分が low 側のときは相手が high 側、自分が high 側のときは相手が low 側にいる。
	var friendships []model.Friendship
	err := repo.database.WithContext(ctx).
		Where("status = ?", model.FriendshipStatusAccepted).
		Where("(user_low_id = ? AND user_high_id IN ?) OR (user_high_id = ? AND user_low_id IN ?)",
			userID, candidateIDs, userID, candidateIDs).
		Find(&friendships).Error
	if err != nil {
		return nil, err
	}

	friendIDs := make([]string, 0, len(friendships))
	for _, friendship := range friendships {
		friendIDs = append(friendIDs, friendship.OtherUserID(userID))
	}

	return friendIDs, nil
}
