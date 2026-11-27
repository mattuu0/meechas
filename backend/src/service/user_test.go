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

// TestUserService_UpdateUsername は、ユーザー名変更の検証と重複の扱いを確認する。
func TestUserService_UpdateUsername(test *testing.T) {
	ctx := context.Background()

	test.Run("変更できる", func(test *testing.T) {
		service := NewUserService(newFakeUserRepository(model.User{ID: aliceID, Username: "alice"}))
		user, err := service.UpdateUsername(ctx, aliceID, "alice_new")
		if err != nil || user.Username != "alice_new" {
			test.Errorf("変更できることを期待しましたが、%+v / %v でした", user, err)
		}
	})

	test.Run("不正なユーザー名はエラー", func(test *testing.T) {
		service := NewUserService(newFakeUserRepository(model.User{ID: aliceID, Username: "alice"}))
		if _, err := service.UpdateUsername(ctx, aliceID, "a"); !errors.Is(err, model.ErrInvalidArgument) {
			test.Errorf("ErrInvalidArgument を期待しましたが、%v でした", err)
		}
	})

	test.Run("使用済みのユーザー名はエラー", func(test *testing.T) {
		service := NewUserService(newFakeUserRepository(
			model.User{ID: aliceID, Username: "alice"}, model.User{ID: bobID, Username: "taken"}))
		if _, err := service.UpdateUsername(ctx, aliceID, "taken"); !errors.Is(err, model.ErrConflict) {
			test.Errorf("ErrConflict を期待しましたが、%v でした", err)
		}
	})

	test.Run("未登録のユーザーはエラー", func(test *testing.T) {
		service := NewUserService(newFakeUserRepository())
		if _, err := service.UpdateUsername(ctx, aliceID, "alice"); !errors.Is(err, model.ErrNotFound) {
			test.Errorf("ErrNotFound を期待しましたが、%v でした", err)
		}
	})
}

// TestUserService_UpdateIcon は、アイコン（絵文字）の変更と検証を確認する。
func TestUserService_UpdateIcon(test *testing.T) {
	ctx := context.Background()

	test.Run("絵文字を設定できる", func(test *testing.T) {
		service := NewUserService(newFakeUserRepository(model.User{ID: aliceID, Username: "alice"}))
		user, err := service.UpdateIcon(ctx, aliceID, "🐱")
		if err != nil || user.Icon != "🐱" {
			test.Errorf("設定できることを期待しましたが、%+v / %v でした", user, err)
		}
	})

	test.Run("空文字でアイコンを外せる", func(test *testing.T) {
		service := NewUserService(newFakeUserRepository(model.User{ID: aliceID, Username: "alice", Icon: "🐱"}))
		user, err := service.UpdateIcon(ctx, aliceID, "")
		if err != nil || user.Icon != "" {
			test.Errorf("外せることを期待しましたが、%+v / %v でした", user, err)
		}
	})

	test.Run("長すぎる文字列はエラー", func(test *testing.T) {
		service := NewUserService(newFakeUserRepository(model.User{ID: aliceID, Username: "alice"}))
		if _, err := service.UpdateIcon(ctx, aliceID, "これは長すぎるアイコンです"); !errors.Is(err, model.ErrInvalidArgument) {
			test.Errorf("ErrInvalidArgument を期待しましたが、%v でした", err)
		}
	})

	test.Run("ユーザーがいなければ ErrNotFound", func(test *testing.T) {
		service := NewUserService(newFakeUserRepository())
		if _, err := service.UpdateIcon(ctx, aliceID, "🐱"); !errors.Is(err, model.ErrNotFound) {
			test.Errorf("ErrNotFound を期待しましたが、%v でした", err)
		}
	})
}
