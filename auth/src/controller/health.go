// Package controller は HTTP のリクエストとレスポンスを担当する。
package controller

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/meecha/auth/service"
)

// healthCheckTimeout は、ヘルスチェック 1 回あたりの制限時間。
const healthCheckTimeout = 2 * time.Second

// HealthController は、ヘルスチェック用のエンドポイントを提供する。
type HealthController struct {
	healthService *service.HealthService
}

// NewHealthController は HealthController を生成する。
func NewHealthController(healthService *service.HealthService) *HealthController {
	return &HealthController{healthService: healthService}
}

// Register は、ルートを echo に登録する。
func (healthController *HealthController) Register(server *echo.Echo) {
	server.GET("/health", healthController.Get)
}

// Get は GET /health の処理。正常なら 200、異常なら 503 を返す。
func (healthController *HealthController) Get(echoCtx echo.Context) error {
	ctx, cancel := context.WithTimeout(echoCtx.Request().Context(), healthCheckTimeout)
	defer cancel()

	if err := healthController.healthService.Check(ctx); err != nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, err.Error())
	}
	return echoCtx.JSON(http.StatusOK, map[string]string{"status": "ok"})
}
