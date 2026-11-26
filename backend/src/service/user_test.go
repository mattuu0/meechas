package service

import (
	"context"
	"errors"
	"testing"

	"github.com/meecha/backend/model"
)

// TestUserService_Register は、ユーザー名の検証と重複の扱いを確認する。
func TestUserService_Register(test *testing.T) {
	ctx := context.Background()

	test.Run("正しいユーザー名で登録できる", func(test *testing.T) {
		service := NewUserService(newFakeUserRepository())
		user, err := service.Register(ctx, aliceID, "alice_01")
		if err != nil || user.Username != "alice_01" {
			test.Errorf("登録できることを期待しましたが、%+v / %v でした", user, err)
		}
	})

	test.Run("不正なユーザー名はエラー", func(test *testing.T) {
		for _, username := range []string{"", "ab", "has space", "日本語", "this_name_is_way_too_long"} {
			service := NewUserService(newFakeUserRepository())
			if _, err := service.Register(ctx, aliceID, username); !errors.Is(err, model.ErrInvalidArgument) {
				test.Errorf("%q は ErrInvalidArgument を期待しましたが、%v でした", username, err)
			}
		}
	})

	test.Run("使用済みのユーザー名はエラー", func(test *testing.T) {
		service := NewUserService(newFakeUserRepository(model.User{ID: bobID, Username: "taken"}))
		if _, err := service.Register(ctx, aliceID, "taken"); !errors.Is(err, model.ErrConflict) {
			test.Errorf("ErrConflict を期待しましたが、%v でした", err)
		}
	})
}
