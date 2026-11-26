package middlewares

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/meecha/backend/model"
)

// newErrorHandler は、ハンドラーが返したエラーを HTTP レスポンスに変換する関数を返す。
//
// controller は「エラーをそのまま return する」だけでよく、
// ステータスコードへの変換はここに集約する。
// レスポンスの形式はすべて {"message": "..."} にそろえる。
func newErrorHandler(server *echo.Echo) echo.HTTPErrorHandler {
	return func(err error, echoCtx echo.Context) {
		// すでにレスポンスを返し始めている場合は、何もできない。
		if echoCtx.Response().Committed {
			return
		}

		status, message := statusAndMessage(err)

		// 想定外のエラーは、原因を調べられるようにログへ出す。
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
		// echo のエラー（認証エラーや 404 など）は、そのステータスコードを使う。
		message, isText := httpErr.Message.(string)
		if !isText {
			message = http.StatusText(httpErr.Code)
		}
		return httpErr.Code, message
	case errors.Is(err, model.ErrNotFound):
		return http.StatusNotFound, err.Error()
	case errors.Is(err, model.ErrConflict):
		return http.StatusConflict, err.Error()
	case errors.Is(err, model.ErrInvalidArgument):
		return http.StatusBadRequest, err.Error()
	default:
		// 想定外のエラーの詳細は、内部情報が漏れないように利用者へは返さない。
		return http.StatusInternalServerError, "サーバー内部でエラーが発生しました"
	}
}
