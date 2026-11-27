// Package middlewares は、複数のエンドポイントに共通する前後処理を定義する。
package middlewares

import (
	"errors"
	"net/http"
	"os"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/meecha/auth/model"
)

// Register は、全エンドポイントに共通するミドルウェアとエラー処理を登録する。
func Register(server *echo.Echo) {
	// エラーを {"message": "..."} 形式の JSON に統一して返す。
	server.HTTPErrorHandler = newErrorHandler(server)

	server.Use(middleware.Recover())   // panic でサーバーが落ちないようにする
	server.Use(middleware.RequestID()) // リクエストごとの ID を発行する

	// ブラウザから直接呼ぶデバッグ画面（tools/debug）のために、CORS_ALLOW_ORIGINS が設定されているときだけ
	// CORS を許可する。例: "*" や "http://localhost:8000,http://127.0.0.1:8000"。未設定なら何もしない。
	if origins := os.Getenv("CORS_ALLOW_ORIGINS"); origins != "" {
		server.Use(middleware.CORSWithConfig(middleware.CORSConfig{
			AllowOrigins: strings.Split(origins, ","),
			AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
			AllowHeaders: []string{"Content-Type", "Authorization"},
		}))
	}
	server.Use(middleware.Logger()) // アクセスログを出力する
}

// newErrorHandler は、ハンドラーが返したエラーを HTTP レスポンスに変換する関数を返す。
func newErrorHandler(server *echo.Echo) echo.HTTPErrorHandler {
	return func(err error, echoCtx echo.Context) {
		if echoCtx.Response().Committed {
			return
		}

		status, message := statusAndMessage(err)
		if status == http.StatusInternalServerError {
			server.Logger.Errorf("予期しないエラー: %v", err)
		}
		if jsonErr := echoCtx.JSON(status, map[string]string{"message": message}); jsonErr != nil {
			server.Logger.Error(jsonErr)
		}
	}
}

// statusAndMessage は、エラーの種類から HTTP ステータスコードとメッセージを決める。
func statusAndMessage(err error) (int, string) {
	var httpErr *echo.HTTPError

	switch {
	case errors.As(err, &httpErr):
		message, isText := httpErr.Message.(string)
		if !isText {
			message = http.StatusText(httpErr.Code)
		}
		return httpErr.Code, message
	case errors.Is(err, model.ErrInvalidArgument):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, model.ErrUnauthorized):
		return http.StatusUnauthorized, err.Error()
	default:
		// 想定外のエラーの詳細は、内部情報が漏れないように利用者へは返さない。
		return http.StatusInternalServerError, "サーバー内部でエラーが発生しました"
	}
}
