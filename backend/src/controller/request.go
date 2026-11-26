package controller

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// userIDRequest は、対象のユーザーを user_id で指定するリクエストの本文。
type userIDRequest struct {
	UserID string `json:"user_id"`
}

// bindBody は、リクエストの JSON 本文を dest に読み込む。
// 読み込めなかった場合は 400 のエラーを返す。
func bindBody(echoCtx echo.Context, dest any) error {
	if err := echoCtx.Bind(dest); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "リクエストの JSON が正しくありません")
	}
	return nil
}
