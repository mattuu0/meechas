package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/meecha/backend/model"
	"github.com/meecha/backend/repository"
)

// maxSearchKeywordLength は、ユーザー名検索のキーワードの最大文字数。
// ユーザー名の最大文字数と同じ。
const maxSearchKeywordLength = 20

// searchLimit は、ユーザー名検索で返す最大件数。
const searchLimit = 20

// FriendSummary は、フレンド 1 人分の情報。
type FriendSummary struct {
	UserID   string
	Username string
	Icon     string
	Since    time.Time // フレンドになった日時
}

// PendingRequest は、申請中のフレンド申請 1 件分の情報。
type PendingRequest struct {
	UserID      string // 申請の相手のユーザー ID
	Username    string
	Icon        string
	RequestedAt time.Time
}

// FriendRequests は、自分に届いた申請と、自分が送った申請の一覧。
type FriendRequests struct {
	Received []PendingRequest
	Sent     []PendingRequest
}

// FriendService は、フレンド機能の処理を行う。
type FriendService struct {
	userRepository   repository.UserRepository
	friendRepository repository.FriendRepository
}

// NewFriendService は FriendService を生成する。
func NewFriendService(userRepository repository.UserRepository, friendRepository repository.FriendRepository) *FriendService {
	return &FriendService{
		userRepository:   userRepository,
		friendRepository: friendRepository,
	}
}

// Search は、ユーザー名の前方一致でユーザーを検索する。自分自身は結果に含めない。
func (service *FriendService) Search(ctx context.Context, userID string, keyword string) ([]model.User, error) {
	keyword = strings.TrimSpace(keyword)
	if keyword == "" || len(keyword) > maxSearchKeywordLength {
		return nil, model.NewInvalidArgument("検索するユーザー名は 1〜20 文字で指定してください")
	}
	return service.userRepository.SearchByUsernamePrefix(ctx, keyword, userID, searchLimit)
}

// Send は、相手にフレンド申請を送る。
func (service *FriendService) Send(ctx context.Context, userID string, targetUserID string) error {
	targetID, err := normalizeUserID(targetUserID)
	if err != nil {
		return err
	}
	if targetID == userID {
		return model.NewInvalidArgument("自分自身にフレンド申請はできません")
	}

	// 相手が実在するかを確認する（いなければ 404）。
	if _, err := service.userRepository.FindByID(ctx, targetID); err != nil {
		return err
	}

	// 「すでに申請済み」「相手から申請が来ている」「すでにフレンド」は、
	// すべて DB の一意制約が検出して ErrConflict になる。
	err = service.friendRepository.Create(ctx, model.NewFriendship(userID, targetID))
	if errors.Is(err, model.ErrConflict) {
		return model.NewConflict("すでにフレンド申請中、またはフレンドです")
	}
	return err
}

// Accept は、相手から届いたフレンド申請を承認する。
func (service *FriendService) Accept(ctx context.Context, userID string, requesterUserID string) error {
	friendship, err := service.findReceivedRequest(ctx, userID, requesterUserID)
	if err != nil {
		return err
	}
	return service.friendRepository.Accept(ctx, friendship)
}

// Reject は、相手から届いたフレンド申請を拒否する。
func (service *FriendService) Reject(ctx context.Context, userID string, requesterUserID string) error {
	friendship, err := service.findReceivedRequest(ctx, userID, requesterUserID)
	if err != nil {
		return err
	}
	return service.friendRepository.Delete(ctx, friendship)
}

// Cancel は、自分が送ったフレンド申請を取り消す。
func (service *FriendService) Cancel(ctx context.Context, userID string, targetUserID string) error {
	targetID, err := normalizeUserID(targetUserID)
	if err != nil {
		return err
	}

	friendship, err := service.friendRepository.Find(ctx, userID, targetID)
	if err != nil {
		return err
	}
	// 申請中で、かつ自分が送った側のときだけ取り消せる。
	if friendship.Status != model.FriendshipStatusPending || friendship.RequesterID != userID {
		return model.NewNotFound("取り消せるフレンド申請がありません")
	}
	return service.friendRepository.Delete(ctx, friendship)
}

// Delete は、フレンドを削除する。
func (service *FriendService) Delete(ctx context.Context, userID string, friendUserID string) error {
	friendship, err := service.findFriend(ctx, userID, friendUserID)
	if err != nil {
		return err
	}
	return service.friendRepository.Delete(ctx, friendship)
}

// List は、フレンドの一覧を返す。
func (service *FriendService) List(ctx context.Context, userID string) ([]FriendSummary, error) {
	friendships, err := service.friendRepository.ListAccepted(ctx, userID)
	if err != nil {
		return nil, err
	}

	users, err := service.findUsers(ctx, userID, friendships)
	if err != nil {
		return nil, err
	}

	summaries := make([]FriendSummary, 0, len(friendships))
	for _, friendship := range friendships {
		friendID := friendship.OtherUserID(userID)
		user, found := users[friendID]
		if !found {
			continue // ユーザーが削除済みなどで見つからない場合は飛ばす
		}
		summaries = append(summaries, FriendSummary{UserID: friendID, Username: user.Username, Icon: user.Icon, Since: friendship.UpdatedAt})
	}
	return summaries, nil
}

// Info は、フレンド 1 人の情報を返す。フレンドでない相手のことは取得できない。
func (service *FriendService) Info(ctx context.Context, userID string, friendUserID string) (*FriendSummary, error) {
	friendship, err := service.findFriend(ctx, userID, friendUserID)
	if err != nil {
		return nil, err
	}

	friend, err := service.userRepository.FindByID(ctx, friendship.OtherUserID(userID))
	if err != nil {
		return nil, err
	}
	return &FriendSummary{UserID: friend.ID, Username: friend.Username, Icon: friend.Icon, Since: friendship.UpdatedAt}, nil
}

// Requests は、申請中のフレンド申請（受信・送信）を返す。
func (service *FriendService) Requests(ctx context.Context, userID string) (*FriendRequests, error) {
	friendships, err := service.friendRepository.ListPending(ctx, userID)
	if err != nil {
		return nil, err
	}

	users, err := service.findUsers(ctx, userID, friendships)
	if err != nil {
		return nil, err
	}

	requests := &FriendRequests{Received: []PendingRequest{}, Sent: []PendingRequest{}}
	for _, friendship := range friendships {
		otherID := friendship.OtherUserID(userID)
		user, found := users[otherID]
		if !found {
			continue
		}
		request := PendingRequest{UserID: otherID, Username: user.Username, Icon: user.Icon, RequestedAt: friendship.CreatedAt}

		// 申請を送ったのが自分なら「送信」、相手なら「受信」。
		if friendship.RequesterID == userID {
			requests.Sent = append(requests.Sent, request)
		} else {
			requests.Received = append(requests.Received, request)
		}
	}
	return requests, nil
}

// findReceivedRequest は、相手から自分に届いている申請中の関係を取得する。
func (service *FriendService) findReceivedRequest(ctx context.Context, userID string, requesterUserID string) (*model.Friendship, error) {
	requesterID, err := normalizeUserID(requesterUserID)
	if err != nil {
		return nil, err
	}

	friendship, err := service.friendRepository.Find(ctx, userID, requesterID)
	if err != nil {
		return nil, err
	}
	// 申請中で、かつ相手が送った側のときだけ、承認・拒否できる。
	// （自分が送った申請を自分で承認できてしまうのを防ぐ）
	if friendship.Status != model.FriendshipStatusPending || friendship.RequesterID != requesterID {
		return nil, model.NewNotFound("対象のフレンド申請がありません")
	}
	return friendship, nil
}

// findFriend は、承認済みのフレンド関係を取得する。
func (service *FriendService) findFriend(ctx context.Context, userID string, friendUserID string) (*model.Friendship, error) {
	friendID, err := normalizeUserID(friendUserID)
	if err != nil {
		return nil, err
	}

	friendship, err := service.friendRepository.Find(ctx, userID, friendID)
	if err != nil {
		return nil, err
	}
	if friendship.Status != model.FriendshipStatusAccepted {
		return nil, model.NewNotFound("フレンドではありません")
	}
	return friendship, nil
}

// findUsers は、フレンド関係の相手のユーザー情報を {ユーザー ID: ユーザー} でまとめて取得する。
func (service *FriendService) findUsers(ctx context.Context, userID string, friendships []model.Friendship) (map[string]model.User, error) {
	otherIDs := make([]string, 0, len(friendships))
	for _, friendship := range friendships {
		otherIDs = append(otherIDs, friendship.OtherUserID(userID))
	}

	found, err := service.userRepository.FindByIDs(ctx, otherIDs)
	if err != nil {
		return nil, err
	}

	users := make(map[string]model.User, len(found))
	for _, user := range found {
		users[user.ID] = user
	}
	return users, nil
}
