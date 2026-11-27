package controller

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/meecha/backend/middlewares"
	"github.com/meecha/backend/service"
)

// friendResponse は、フレンド 1 人分のレスポンス。
type friendResponse struct {
	UserID   string    `json:"user_id"`
	Username string    `json:"username"`
	Icon     string    `json:"icon"`
	Since    time.Time `json:"since"`
}

// pendingRequestResponse は、申請中のフレンド申請 1 件分のレスポンス。
type pendingRequestResponse struct {
	UserID      string    `json:"user_id"`
	Username    string    `json:"username"`
	Icon        string    `json:"icon"`
	RequestedAt time.Time `json:"requested_at"`
}

// FriendController は、フレンド機能のエンドポイントを提供する。
type FriendController struct {
	friendService *service.FriendService
}

// NewFriendController は FriendController を生成する。
func NewFriendController(friendService *service.FriendService) *FriendController {
	return &FriendController{friendService: friendService}
}

// Register は、認証が必要なルートのグループにエンドポイントを登録する。
func (friendController *FriendController) Register(group *echo.Group) {
	group.GET("/friend/search", friendController.Search)
	group.POST("/friend/send", friendController.Send)
	group.POST("/friend/accept", friendController.Accept)
	group.POST("/friend/reject", friendController.Reject)
	group.POST("/friend/cancel", friendController.Cancel)
	group.GET("/friend/list", friendController.List)
	group.GET("/friend/requests", friendController.Requests)
	group.POST("/friend/delete", friendController.Delete)
	group.GET("/friend/info", friendController.Info)
}

// Search は GET /friend/search?username=xxx の処理。ユーザー名の前方一致で検索する。
func (friendController *FriendController) Search(echoCtx echo.Context) error {
	users, err := friendController.friendService.Search(
		echoCtx.Request().Context(), middlewares.UserID(echoCtx), echoCtx.QueryParam("username"))
	if err != nil {
		return err
	}

	responses := make([]userResponse, 0, len(users))
	for _, user := range users {
		responses = append(responses, newUserResponse(user))
	}
	return echoCtx.JSON(http.StatusOK, map[string]any{"users": responses})
}

// Send は POST /friend/send の処理。フレンド申請を送る。
func (friendController *FriendController) Send(echoCtx echo.Context) error {
	return friendController.handleAction(echoCtx, friendController.friendService.Send)
}

// Accept は POST /friend/accept の処理。届いた申請を承認する。
func (friendController *FriendController) Accept(echoCtx echo.Context) error {
	return friendController.handleAction(echoCtx, friendController.friendService.Accept)
}

// Reject は POST /friend/reject の処理。届いた申請を拒否する。
func (friendController *FriendController) Reject(echoCtx echo.Context) error {
	return friendController.handleAction(echoCtx, friendController.friendService.Reject)
}

// Cancel は POST /friend/cancel の処理。送った申請を取り消す。
func (friendController *FriendController) Cancel(echoCtx echo.Context) error {
	return friendController.handleAction(echoCtx, friendController.friendService.Cancel)
}

// Delete は POST /friend/delete の処理。フレンドを削除する。
func (friendController *FriendController) Delete(echoCtx echo.Context) error {
	return friendController.handleAction(echoCtx, friendController.friendService.Delete)
}

// List は GET /friend/list の処理。フレンドの一覧を返す。
func (friendController *FriendController) List(echoCtx echo.Context) error {
	summaries, err := friendController.friendService.List(echoCtx.Request().Context(), middlewares.UserID(echoCtx))
	if err != nil {
		return err
	}

	responses := make([]friendResponse, 0, len(summaries))
	for _, summary := range summaries {
		responses = append(responses, friendResponse{UserID: summary.UserID, Username: summary.Username, Icon: summary.Icon, Since: summary.Since})
	}
	return echoCtx.JSON(http.StatusOK, map[string]any{"friends": responses})
}

// Requests は GET /friend/requests の処理。申請中の申請（受信・送信）を返す。
func (friendController *FriendController) Requests(echoCtx echo.Context) error {
	requests, err := friendController.friendService.Requests(echoCtx.Request().Context(), middlewares.UserID(echoCtx))
	if err != nil {
		return err
	}

	return echoCtx.JSON(http.StatusOK, map[string]any{
		"received": toPendingResponses(requests.Received),
		"sent":     toPendingResponses(requests.Sent),
	})
}

// Info は GET /friend/info?user_id=xxx の処理。フレンド 1 人の情報を返す。
func (friendController *FriendController) Info(echoCtx echo.Context) error {
	summary, err := friendController.friendService.Info(
		echoCtx.Request().Context(), middlewares.UserID(echoCtx), echoCtx.QueryParam("user_id"))
	if err != nil {
		return err
	}
	return echoCtx.JSON(http.StatusOK, friendResponse{UserID: summary.UserID, Username: summary.Username, Icon: summary.Icon, Since: summary.Since})
}

// handleAction は、「自分のユーザー ID と対象の user_id を渡して実行し、成功したら 204 を返す」
// という共通の流れをまとめたもの。send / accept / reject / cancel / delete で使う。
func (friendController *FriendController) handleAction(
	echoCtx echo.Context,
	action func(ctx context.Context, userID string, targetUserID string) error,
) error {
	var request userIDRequest
	if err := bindBody(echoCtx, &request); err != nil {
		return err
	}
	if err := action(echoCtx.Request().Context(), middlewares.UserID(echoCtx), request.UserID); err != nil {
		return err
	}
	return echoCtx.NoContent(http.StatusNoContent)
}

// toPendingResponses は、申請の一覧をレスポンス用の形に変換する。
func toPendingResponses(requests []service.PendingRequest) []pendingRequestResponse {
	responses := make([]pendingRequestResponse, 0, len(requests))
	for _, request := range requests {
		responses = append(responses, pendingRequestResponse{
			UserID: request.UserID, Username: request.Username, Icon: request.Icon, RequestedAt: request.RequestedAt,
		})
	}
	return responses
}
