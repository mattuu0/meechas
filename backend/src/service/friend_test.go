package service

import (
	"context"
	"errors"
	"testing"

	"github.com/meecha/backend/model"
)

// テストで使うユーザー ID（Alice が申請を送り、Bob が受け取る想定）。
const (
	aliceID = "00000000-0000-0000-0000-0000000000a1"
	bobID   = "00000000-0000-0000-0000-0000000000b2"
	carolID = "00000000-0000-0000-0000-0000000000c3"
)

// newFriendTestService は、3 人のユーザーがいてフレンド関係がまだない状態のサービスを作る。
func newFriendTestService() *FriendService {
	userRepository := newFakeUserRepository(
		model.User{ID: aliceID, Username: "alice"},
		model.User{ID: bobID, Username: "bob"},
		model.User{ID: carolID, Username: "carol"},
	)
	return NewFriendService(userRepository, &fakeFriendRepository{})
}

// TestFriendService_Send は、フレンド申請の送信の正常系と異常系を確認する。
func TestFriendService_Send(test *testing.T) {
	ctx := context.Background()

	test.Run("正常に送信できる", func(test *testing.T) {
		service := newFriendTestService()
		if err := service.Send(ctx, aliceID, bobID); err != nil {
			test.Errorf("エラーなしを期待しましたが、%v でした", err)
		}
	})

	test.Run("自分自身には送れない", func(test *testing.T) {
		service := newFriendTestService()
		if err := service.Send(ctx, aliceID, aliceID); !errors.Is(err, model.ErrInvalidArgument) {
			test.Errorf("ErrInvalidArgument を期待しましたが、%v でした", err)
		}
	})

	test.Run("user_id の形式が不正ならエラー", func(test *testing.T) {
		service := newFriendTestService()
		if err := service.Send(ctx, aliceID, "not-a-uuid"); !errors.Is(err, model.ErrInvalidArgument) {
			test.Errorf("ErrInvalidArgument を期待しましたが、%v でした", err)
		}
	})

	test.Run("存在しないユーザーには送れない", func(test *testing.T) {
		service := newFriendTestService()
		missingID := "00000000-0000-0000-0000-0000000000ff"
		if err := service.Send(ctx, aliceID, missingID); !errors.Is(err, model.ErrNotFound) {
			test.Errorf("ErrNotFound を期待しましたが、%v でした", err)
		}
	})

	test.Run("同じ相手に二重に送れない", func(test *testing.T) {
		service := newFriendTestService()
		_ = service.Send(ctx, aliceID, bobID)
		if err := service.Send(ctx, aliceID, bobID); !errors.Is(err, model.ErrConflict) {
			test.Errorf("ErrConflict を期待しましたが、%v でした", err)
		}
	})

	test.Run("相手から申請が来ている場合も送れない", func(test *testing.T) {
		service := newFriendTestService()
		_ = service.Send(ctx, bobID, aliceID)
		if err := service.Send(ctx, aliceID, bobID); !errors.Is(err, model.ErrConflict) {
			test.Errorf("ErrConflict を期待しましたが、%v でした", err)
		}
	})
}

// TestFriendService_Accept は、承認できるのが「申請を受け取った側」だけであることを確認する。
func TestFriendService_Accept(test *testing.T) {
	ctx := context.Background()

	test.Run("受け取った側は承認できる", func(test *testing.T) {
		service := newFriendTestService()
		_ = service.Send(ctx, aliceID, bobID)

		if err := service.Accept(ctx, bobID, aliceID); err != nil {
			test.Fatalf("エラーなしを期待しましたが、%v でした", err)
		}

		friends, _ := service.List(ctx, bobID)
		if len(friends) != 1 || friends[0].UserID != aliceID {
			test.Errorf("Bob のフレンドに Alice が入ることを期待しましたが、%+v でした", friends)
		}
	})

	test.Run("送った本人は承認できない", func(test *testing.T) {
		service := newFriendTestService()
		_ = service.Send(ctx, aliceID, bobID)

		if err := service.Accept(ctx, aliceID, bobID); !errors.Is(err, model.ErrNotFound) {
			test.Errorf("ErrNotFound を期待しましたが、%v でした", err)
		}
	})

	test.Run("申請がなければ承認できない", func(test *testing.T) {
		service := newFriendTestService()

		if err := service.Accept(ctx, bobID, carolID); !errors.Is(err, model.ErrNotFound) {
			test.Errorf("ErrNotFound を期待しましたが、%v でした", err)
		}
	})
}

// TestFriendService_RejectとCancel は、拒否は受け取った側、取り消しは送った側だけができることを確認する。
func TestFriendService_RejectとCancel(test *testing.T) {
	ctx := context.Background()

	test.Run("受け取った側は拒否できる", func(test *testing.T) {
		service := newFriendTestService()
		_ = service.Send(ctx, aliceID, bobID)

		if err := service.Reject(ctx, bobID, aliceID); err != nil {
			test.Fatalf("エラーなしを期待しましたが、%v でした", err)
		}
		requests, _ := service.Requests(ctx, bobID)
		if len(requests.Received) != 0 {
			test.Errorf("申請が消えることを期待しましたが、%+v でした", requests.Received)
		}
	})

	test.Run("送った側は取り消せる", func(test *testing.T) {
		service := newFriendTestService()
		_ = service.Send(ctx, aliceID, bobID)

		if err := service.Cancel(ctx, aliceID, bobID); err != nil {
			test.Errorf("エラーなしを期待しましたが、%v でした", err)
		}
	})

	test.Run("受け取った側は取り消せない", func(test *testing.T) {
		service := newFriendTestService()
		_ = service.Send(ctx, aliceID, bobID)

		if err := service.Cancel(ctx, bobID, aliceID); !errors.Is(err, model.ErrNotFound) {
			test.Errorf("ErrNotFound を期待しましたが、%v でした", err)
		}
	})
}

// TestFriendService_Requests は、申請が「受信」と「送信」に正しく分かれることを確認する。
func TestFriendService_Requests(test *testing.T) {
	ctx := context.Background()
	service := newFriendTestService()
	_ = service.Send(ctx, aliceID, bobID)   // Alice → Bob
	_ = service.Send(ctx, carolID, aliceID) // Carol → Alice

	requests, err := service.Requests(ctx, aliceID)
	if err != nil {
		test.Fatalf("エラーなしを期待しましたが、%v でした", err)
	}

	if len(requests.Sent) != 1 || requests.Sent[0].UserID != bobID {
		test.Errorf("送信は Bob 宛の 1 件を期待しましたが、%+v でした", requests.Sent)
	}
	if len(requests.Received) != 1 || requests.Received[0].UserID != carolID {
		test.Errorf("受信は Carol からの 1 件を期待しましたが、%+v でした", requests.Received)
	}
}

// TestFriendService_DeleteとInfo は、承認済みのフレンドだけが削除・参照できることを確認する。
func TestFriendService_DeleteとInfo(test *testing.T) {
	ctx := context.Background()

	test.Run("フレンドの情報を取得して削除できる", func(test *testing.T) {
		service := newFriendTestService()
		_ = service.Send(ctx, aliceID, bobID)
		_ = service.Accept(ctx, bobID, aliceID)

		info, err := service.Info(ctx, aliceID, bobID)
		if err != nil || info.Username != "bob" {
			test.Fatalf("Bob の情報を期待しましたが、%+v / %v でした", info, err)
		}

		if err := service.Delete(ctx, aliceID, bobID); err != nil {
			test.Fatalf("エラーなしを期待しましたが、%v でした", err)
		}
		if _, err := service.Info(ctx, aliceID, bobID); !errors.Is(err, model.ErrNotFound) {
			test.Errorf("削除後は ErrNotFound を期待しましたが、%v でした", err)
		}
	})

	test.Run("申請中の相手の情報は取得できない", func(test *testing.T) {
		service := newFriendTestService()
		_ = service.Send(ctx, aliceID, bobID)

		if _, err := service.Info(ctx, aliceID, bobID); !errors.Is(err, model.ErrNotFound) {
			test.Errorf("ErrNotFound を期待しましたが、%v でした", err)
		}
	})
}

// TestFriendService_Search は、検索キーワードの検証を確認する。
func TestFriendService_Search(test *testing.T) {
	service := newFriendTestService()

	for _, keyword := range []string{"", "   ", "123456789012345678901"} {
		if _, err := service.Search(context.Background(), aliceID, keyword); !errors.Is(err, model.ErrInvalidArgument) {
			test.Errorf("キーワード %q は ErrInvalidArgument を期待しましたが、%v でした", keyword, err)
		}
	}
}
