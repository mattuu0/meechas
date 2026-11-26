package middlewares

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/meecha/auth/model"
)

// TestErrorHandler は、エラーの種類ごとに正しいステータスコードが返ることを確認する。
func TestErrorHandler(test *testing.T) {
	testCases := []struct {
		name            string
		err             error
		wantStatus      int
		wantNotContains string
	}{
		{name: "InvalidArgument は 400", err: model.NewInvalidArgument("不正"), wantStatus: http.StatusBadRequest},
		{name: "Unauthorized は 401", err: model.NewUnauthorized("失敗"), wantStatus: http.StatusUnauthorized},
		{name: "echo のエラーはそのコード", err: echo.NewHTTPError(http.StatusServiceUnavailable, "down"), wantStatus: http.StatusServiceUnavailable},
		{name: "想定外は 500 で詳細を隠す", err: errors.New("secret detail"), wantStatus: http.StatusInternalServerError, wantNotContains: "secret"},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(test *testing.T) {
			server := echo.New()
			server.HTTPErrorHandler = newErrorHandler(server)
			server.Logger.SetOutput(&strings.Builder{})
			server.GET("/", func(echoCtx echo.Context) error { return testCase.err })

			recorder := httptest.NewRecorder()
			server.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))

			if recorder.Code != testCase.wantStatus {
				test.Errorf("ステータス %d を期待しましたが、%d でした", testCase.wantStatus, recorder.Code)
			}
			if testCase.wantNotContains != "" && strings.Contains(recorder.Body.String(), testCase.wantNotContains) {
				test.Errorf("ボディに %q が含まれてはいけませんが、%q でした", testCase.wantNotContains, recorder.Body.String())
			}
		})
	}
}
