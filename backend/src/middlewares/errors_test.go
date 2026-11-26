package middlewares

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/meecha/backend/model"
)

// TestErrorHandler は、エラーの種類ごとに正しいステータスコードとメッセージが返ることを確認する。
func TestErrorHandler(test *testing.T) {
	testCases := []struct {
		name            string
		err             error
		wantStatus      int
		wantContains    string
		wantNotContains string // 利用者に見せてはいけない文字列
	}{
		{name: "NotFound は 404", err: model.NewNotFound("相手がいません"), wantStatus: http.StatusNotFound, wantContains: "相手がいません"},
		{name: "Conflict は 409", err: model.NewConflict("重複です"), wantStatus: http.StatusConflict, wantContains: "重複です"},
		{name: "InvalidArgument は 400", err: model.NewInvalidArgument("値が不正です"), wantStatus: http.StatusBadRequest, wantContains: "値が不正です"},
		{name: "センチネルエラーも判定できる", err: model.ErrNotFound, wantStatus: http.StatusNotFound},
		{name: "echo のエラーはそのコードを使う", err: echo.NewHTTPError(http.StatusUnauthorized, "認証が必要です"), wantStatus: http.StatusUnauthorized, wantContains: "認証が必要です"},
		{
			name:            "想定外のエラーは 500 で詳細を隠す",
			err:             errors.New("password=secret の接続に失敗"),
			wantStatus:      http.StatusInternalServerError,
			wantContains:    "サーバー内部",
			wantNotContains: "secret",
		},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(test *testing.T) {
			server := echo.New()
			server.HTTPErrorHandler = newErrorHandler(server)
			server.Logger.SetOutput(&strings.Builder{}) // 500 のときのログ出力でテスト結果を汚さない
			server.GET("/", func(echoCtx echo.Context) error { return testCase.err })

			recorder := httptest.NewRecorder()
			server.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))

			if recorder.Code != testCase.wantStatus {
				test.Errorf("ステータス %d を期待しましたが、%d でした", testCase.wantStatus, recorder.Code)
			}
			body := recorder.Body.String()
			if testCase.wantContains != "" && !strings.Contains(body, testCase.wantContains) {
				test.Errorf("ボディに %q を期待しましたが、%q でした", testCase.wantContains, body)
			}
			if testCase.wantNotContains != "" && strings.Contains(body, testCase.wantNotContains) {
				test.Errorf("ボディに %q が含まれてはいけませんが、%q でした", testCase.wantNotContains, body)
			}
		})
	}
}
