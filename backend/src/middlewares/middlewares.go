// Package middlewares は、複数のエンドポイントに共通する前後処理を定義する。
package middlewares

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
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

	// リクエストのメソッド・パス・ステータス・所要時間をログに出力する。
	server.Use(middleware.Logger())
}
