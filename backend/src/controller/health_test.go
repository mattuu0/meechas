package controller

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/meecha/backend/service"
)

// fakeHealthRepository は repository.HealthRepository の偽物。
// 返すエラーを指定するだけで、正常・異常を再現できる。
type fakeHealthRepository struct {
	postgresError error
	redisError    error
}

func (fake *fakeHealthRepository) PingPostgres(ctx context.Context) error {
	return fake.postgresError
}

func (fake *fakeHealthRepository) PingRedis(ctx context.Context) error {
	return fake.redisError
}

// sendHealthRequest は GET /health を実際の echo 経由で呼び、レスポンスを返す補助関数。
func sendHealthRequest(fake *fakeHealthRepository) *httptest.ResponseRecorder {
	healthService := service.NewHealthService(fake)
	healthController := NewHealthController(healthService)

	server := echo.New()
	healthController.Register(server)

	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	recorder := httptest.NewRecorder()
	server.ServeHTTP(recorder, request)

	return recorder
}

// TestHealthController_Get は、接続状況に応じたステータスコードとボディを確認する。
func TestHealthController_Get(test *testing.T) {
	testCases := []struct {
		name         string
		fake         *fakeHealthRepository
		wantStatus   int
		wantContains string // レスポンスボディに含まれていてほしい文字列
	}{
		{
			name:         "正常なら 200 と status ok",
			fake:         &fakeHealthRepository{},
			wantStatus:   http.StatusOK,
			wantContains: `"status":"ok"`,
		},
		{
			name:         "PostgreSQL 障害なら 503",
			fake:         &fakeHealthRepository{postgresError: errors.New("down")},
			wantStatus:   http.StatusServiceUnavailable,
			wantContains: "postgres",
		},
		{
			name:         "Redis 障害なら 503",
			fake:         &fakeHealthRepository{redisError: errors.New("down")},
			wantStatus:   http.StatusServiceUnavailable,
			wantContains: "redis",
		},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(test *testing.T) {
			recorder := sendHealthRequest(testCase.fake)

			if recorder.Code != testCase.wantStatus {
				test.Errorf("ステータスコード %d を期待しましたが、%d でした", testCase.wantStatus, recorder.Code)
			}
			if body := recorder.Body.String(); !strings.Contains(body, testCase.wantContains) {
				test.Errorf("ボディに %q が含まれることを期待しましたが、%q でした", testCase.wantContains, body)
			}
		})
	}
}
