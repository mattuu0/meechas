package middlewares

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
)

// newTestServer は、ミドルウェアを登録した echo と、確認用のルートを用意する。
func newTestServer() *echo.Echo {
	server := echo.New()
	Register(server)

	// 正常に応答するルート。
	server.GET("/ok", func(echoCtx echo.Context) error {
		return echoCtx.String(http.StatusOK, "ok")
	})

	// わざと panic を起こすルート。Recover が効くかを確認するために使う。
	server.GET("/panic", func(echoCtx echo.Context) error {
		panic("テスト用の意図的な panic")
	})

	return server
}

// TestRegister_リクエストIDが付与される は、
// レスポンスに X-Request-Id ヘッダーが付くことを確認する。
func TestRegister_リクエストIDが付与される(test *testing.T) {
	server := newTestServer()
	request := httptest.NewRequest(http.MethodGet, "/ok", nil)
	recorder := httptest.NewRecorder()

	server.ServeHTTP(recorder, request)

	if recorder.Header().Get(echo.HeaderXRequestID) == "" {
		test.Error("X-Request-Id ヘッダーが付与されることを期待しましたが、空でした")
	}
}

// TestRegister_panicしてもサーバーが落ちず500を返す は、
// ハンドラーで panic が起きても Recover が捕まえて 500 を返すことを確認する。
func TestRegister_panicしてもサーバーが落ちず500を返す(test *testing.T) {
	server := newTestServer()
	request := httptest.NewRequest(http.MethodGet, "/panic", nil)
	recorder := httptest.NewRecorder()

	// Recover が効いていなければ、ここで panic がテスト自体を落とす。
	server.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		test.Errorf("ステータスコード 500 を期待しましたが、%d でした", recorder.Code)
	}
}
