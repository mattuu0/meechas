package service

import (
	"context"
	"errors"
	"regexp"

	"github.com/meecha/backend/model"
	"github.com/meecha/backend/repository"
)

// usernamePattern は、使えるユーザー名の形式（英数字とアンダースコアの 3〜20 文字）。
var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_]{3,20}$`)

// UserService は、ユーザー自身のプロフィールに関する処理を行う。
type UserService struct {
	userRepository repository.UserRepository
}

// NewUserService は UserService を生成する。
func NewUserService(userRepository repository.UserRepository) *UserService {
	return &UserService{userRepository: userRepository}
}

// Register は、ログイン済みのユーザーのプロフィールを初めて登録する。
// ユーザー ID は auth が発行したものをそのまま使う。
func (service *UserService) Register(ctx context.Context, userID string, username string) (*model.User, error) {
	if !usernamePattern.MatchString(username) {
		return nil, model.NewInvalidArgument("username は英数字とアンダースコアの 3〜20 文字で指定してください")
	}

	user := &model.User{ID: userID, Username: username}
	if err := service.userRepository.Create(ctx, user); err != nil {
		if errors.Is(err, model.ErrConflict) {
			return nil, model.NewConflict("すでに登録済みか、そのユーザー名は使われています")
		}
		return nil, err
	}
	return user, nil
}

// UpdateUsername は、自分のユーザー名を変更する。
func (service *UserService) UpdateUsername(ctx context.Context, userID string, username string) (*model.User, error) {
	if !usernamePattern.MatchString(username) {
		return nil, model.NewInvalidArgument("username は英数字とアンダースコアの 3〜20 文字で指定してください")
	}

	user, err := service.userRepository.UpdateUsername(ctx, userID, username)
	if errors.Is(err, model.ErrConflict) {
		return nil, model.NewConflict("そのユーザー名は使われています")
	}
	return user, err
}

// Get は、ユーザー自身のプロフィールを取得する。
func (service *UserService) Get(ctx context.Context, userID string) (*model.User, error) {
	return service.userRepository.FindByID(ctx, userID)
}
