package model

import "time"

// フレンド関係の状態。
const (
	// FriendshipStatusPending は、申請中でまだ承認されていない状態。
	FriendshipStatusPending = "pending"

	// FriendshipStatusAccepted は、承認されてフレンドになっている状態。
	FriendshipStatusAccepted = "accepted"
)

// Friendship は 2 人のユーザーの間のフレンド関係（申請中・承認済み）を表す。
//
// 2 人の関係を必ず 1 行で表すために、ユーザー ID を辞書順で小さい方（UserLowID）と
// 大きい方（UserHighID）に並べ替えて保存し、その組に一意制約を付けている。
// これにより「A→B の申請」と「B→A の申請」が同時に作られる事故を DB が防いでくれる。
// サーバーを複数台に増やしても、アプリ側で排他制御をしなくて済む。
type Friendship struct {
	ID uint `gorm:"primaryKey"`

	// UserLowID と UserHighID は、2 人のユーザー ID を辞書順に並べたもの。
	UserLowID  string `gorm:"type:uuid;not null;uniqueIndex:idx_friendship_pair"`
	UserHighID string `gorm:"type:uuid;not null;uniqueIndex:idx_friendship_pair;index"`

	// RequesterID は、申請を送った側のユーザー ID。
	RequesterID string `gorm:"type:uuid;not null"`

	// Status は FriendshipStatusPending か FriendshipStatusAccepted。
	Status string `gorm:"not null;index"`

	CreatedAt time.Time
	UpdatedAt time.Time // 承認された日時として使う
}

// OrderUserIDs は、2 つのユーザー ID を辞書順（小さい方, 大きい方）に並べて返す。
func OrderUserIDs(firstID, secondID string) (string, string) {
	if firstID < secondID {
		return firstID, secondID
	}
	return secondID, firstID
}

// NewFriendship は、requesterID から addresseeID への申請中のフレンド関係を作る。
func NewFriendship(requesterID, addresseeID string) *Friendship {
	lowID, highID := OrderUserIDs(requesterID, addresseeID)
	return &Friendship{
		UserLowID:   lowID,
		UserHighID:  highID,
		RequesterID: requesterID,
		Status:      FriendshipStatusPending,
	}
}

// OtherUserID は、指定したユーザーから見た「相手」のユーザー ID を返す。
func (friendship *Friendship) OtherUserID(userID string) string {
	if friendship.UserLowID == userID {
		return friendship.UserHighID
	}
	return friendship.UserLowID
}

// AddresseeID は、申請を受け取った側のユーザー ID を返す。
func (friendship *Friendship) AddresseeID() string {
	return friendship.OtherUserID(friendship.RequesterID)
}
