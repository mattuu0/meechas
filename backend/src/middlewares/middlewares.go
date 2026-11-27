// Package middlewares は、複数のエンドポイントに共通する前後処理を定義する。
package middlewares

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"os"
	"strings"
)

// Register は、全エンドポイントに共通するミドルウェアを登録する。
//
// 登録した順に外側から実行される。
// JWT の検証のような「認証が必要なルートだけに付けたいもの」は、
// ここではなくルートのグループごとに個別で付ける。
func Register(server *echo.Echo) {
	// エラーを {"message": "..."} 形式の JSON に統一して返す。
	server.HTTPErrorHandler = newErrorHandler(server)

	// panic が起きてもサーバー全体が落ちないようにし、500 エラーとして返す。
	server.Use(middleware.Recover())

	// リクエストごとに一意の ID を発行し、X-Request-Id ヘッダーに載せる。
	// ログと突き合わせて、1 つのリクエストの流れを追うために使う。
	server.Use(middleware.RequestID())

	// ブラウザから直接呼ぶデバッグ画面（tools/debug）のために、CORS_ALLOW_ORIGINS が設定されているときだけ
	// CORS を許可する。例: "*" や "http://localhost:8000,http://127.0.0.1:8000"。未設定なら何もしない。
	if origins := os.Getenv("CORS_ALLOW_ORIGINS"); origins != "" {
		server.Use(middleware.CORSWithConfig(middleware.CORSConfig{
			AllowOrigins: strings.Split(origins, ","),
			AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
			AllowHeaders: []string{"Content-Type", "Authorization"},
		}))
	}

	// リクエストのメソッド・パス・ステータス・所要時間をログに出力する。
	server.Use(middleware.Logger())
}
