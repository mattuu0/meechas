package service

import (
	"context"
	"errors"
	"testing"
)

// fakeHealthRepository は repository.HealthRepository の偽物。
// 本物の DB や Redis を使わずに、成功・失敗を自由に再現するために使う。
type fakeHealthRepository struct {
	postgresError error // PingPostgres が返すエラー（nil なら成功）
	redisError    error // PingRedis が返すエラー（nil なら成功）
	redisCalled   bool  // PingRedis が呼ばれたかどうかの記録
}

func (fake *fakeHealthRepository) PingPostgres(ctx context.Context) error {
	return fake.postgresError
}

func (fake *fakeHealthRepository) PingRedis(ctx context.Context) error {
	fake.redisCalled = true
	return fake.redisError
}

// TestHealthService_Check は、接続状況ごとに Check の結果が正しいかを確認する。
func TestHealthService_Check(test *testing.T) {
	postgresDown := errors.New("postgres is down")
	redisDown := errors.New("redis is down")

	testCases := []struct {
		name          string // テストケース名
		postgresError error  // PostgreSQL の状態
		redisError    error  // Redis の状態
		wantError     error  // 期待するエラー（nil なら成功を期待）
		wantPrefix    string // 期待するエラーメッセージの先頭
	}{
		{
			name: "すべて正常ならエラーなし",
		},
		{
			name:          "PostgreSQL が落ちていたらエラー",
			postgresError: postgresDown,
			wantError:     postgresDown,
			wantPrefix:    "postgres:",
		},
		{
			name:       "Redis が落ちていたらエラー",
			redisError: redisDown,
			wantError:  redisDown,
			wantPrefix: "redis:",
		},
		{
			name:          "両方落ちていたら先に確認する PostgreSQL のエラーを返す",
			postgresError: postgresDown,
			redisError:    redisDown,
			wantError:     postgresDown,
			wantPrefix:    "postgres:",
		},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(test *testing.T) {
			fake := &fakeHealthRepository{
				postgresError: testCase.postgresError,
				redisError:    testCase.redisError,
			}
			healthService := NewHealthService(fake)

			err := healthService.Check(context.Background())

			if testCase.wantError == nil {
				if err != nil {
					test.Fatalf("エラーなしを期待しましたが、%v が返りました", err)
				}
				return
			}

			if err == nil {
				test.Fatal("エラーを期待しましたが、nil が返りました")
			}
			// %w で包んでいるので、元のエラーを errors.Is で判定できるはず。
			if !errors.Is(err, testCase.wantError) {
				test.Errorf("元のエラー %v を包んでいることを期待しましたが、%v でした", testCase.wantError, err)
			}
			// 接続先の名前が先頭に付いているか。
			if got := err.Error(); len(got) < len(testCase.wantPrefix) || got[:len(testCase.wantPrefix)] != testCase.wantPrefix {
				test.Errorf("メッセージの先頭が %q であることを期待しましたが、%q でした", testCase.wantPrefix, got)
			}
		})
	}
}

// TestHealthService_Check_PostgreSQL失敗時はRedisを確認しない は、
// 最初の失敗で処理を打ち切り、無駄な確認をしないことを確認する。
func TestHealthService_Check_PostgreSQL失敗時はRedisを確認しない(test *testing.T) {
	fake := &fakeHealthRepository{postgresError: errors.New("postgres is down")}
	healthService := NewHealthService(fake)

	_ = healthService.Check(context.Background())

	if fake.redisCalled {
		test.Error("PostgreSQL が失敗した時点で打ち切るはずが、Redis も確認されました")
	}
}
