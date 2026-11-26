// Package controller は HTTP のリクエストとレスポンスを担当する。
// リクエストの読み取りとレスポンスの組み立てだけを行い、判断は service に任せる。
package controller

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/meecha/backend/service"
)

// healthCheckTimeout はヘルスチェック 1 回あたりの制限時間。
// DB が応答しないときに、リクエストが延々と待たされるのを防ぐ。
const healthCheckTimeout = 2 * time.Second

// HealthController はヘルスチェック用のエンドポイントを提供する。
type HealthController struct {
	healthService *service.HealthService
}

// NewHealthController は HealthController を生成する。
func NewHealthController(healthService *service.HealthService) *HealthController {
	return &HealthController{healthService: healthService}
}

// Register は、このコントローラーが受け持つルートを echo に登録する。
func (healthController *HealthController) Register(server *echo.Echo) {
	server.GET("/health", healthController.Get)
}

// Get は GET /health の処理。
// すべての接続が正常なら 200、どれかが異常なら 503 を返す。
func (healthController *HealthController) Get(echoCtx echo.Context) error {
	// リクエストのコンテキストに制限時間を付ける。
	// クライアントが切断した場合も、このコンテキスト経由で処理が中断される。
	ctx, cancel := context.WithTimeout(echoCtx.Request().Context(), healthCheckTimeout)
	defer cancel()

	if err := healthController.healthService.Check(ctx); err != nil {
		// 503 Service Unavailable: 依存先の障害で、今は処理できないことを表す。
		return echo.NewHTTPError(http.StatusServiceUnavailable, err.Error())
	}

	return echoCtx.JSON(http.StatusOK, map[string]string{"status": "ok"})
}
