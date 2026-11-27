package controller

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/meecha/backend/middlewares"
	"github.com/meecha/backend/model"
	"github.com/meecha/backend/service"
)

// userResponse は、ユーザー情報のレスポンス。
type userResponse struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	Icon     string `json:"icon"`
}

// newUserResponse は model.User をレスポンス用の形に変換する。
func newUserResponse(user model.User) userResponse {
	return userResponse{UserID: user.ID, Username: user.Username, Icon: user.Icon}
}

// UserController は、ユーザー自身のプロフィールに関するエンドポイントを提供する。
type UserController struct {
	userService *service.UserService
}

// NewUserController は UserController を生成する。
func NewUserController(userService *service.UserService) *UserController {
	return &UserController{userService: userService}
}

// Register は、認証が必要なルートのグループにエンドポイントを登録する。
func (userController *UserController) Register(group *echo.Group) {
	group.POST("/user/me", userController.RegisterProfile)
	group.GET("/user/me", userController.Get)
	group.PUT("/user/me", userController.UpdateProfile)
	group.PUT("/user/me/icon", userController.UpdateIcon)
}

// registerRequest は、プロフィール登録のリクエスト本文。
type registerRequest struct {
	Username string `json:"username"`
}

// RegisterProfile は POST /user/me の処理。初回ログイン後にプロフィール（ユーザー名）を登録する。
func (userController *UserController) RegisterProfile(echoCtx echo.Context) error {
	var request registerRequest
	if err := bindBody(echoCtx, &request); err != nil {
		return err
	}

	user, err := userController.userService.Register(echoCtx.Request().Context(), middlewares.UserID(echoCtx), request.Username)
	if err != nil {
		return err
	}
	return echoCtx.JSON(http.StatusCreated, newUserResponse(*user))
}

// UpdateProfile は PUT /user/me の処理。自分のユーザー名を変更する。
func (userController *UserController) UpdateProfile(echoCtx echo.Context) error {
	var request registerRequest
	if err := bindBody(echoCtx, &request); err != nil {
		return err
	}

	user, err := userController.userService.UpdateUsername(echoCtx.Request().Context(), middlewares.UserID(echoCtx), request.Username)
	if err != nil {
		return err
	}
	return echoCtx.JSON(http.StatusOK, newUserResponse(*user))
}

// iconRequest は、アイコン変更のリクエスト本文。
type iconRequest struct {
	Icon string `json:"icon"`
}

// UpdateIcon は PUT /user/me/icon の処理。自分のアイコン（絵文字）を変更する。
func (userController *UserController) UpdateIcon(echoCtx echo.Context) error {
	var request iconRequest
	if err := bindBody(echoCtx, &request); err != nil {
		return err
	}

	user, err := userController.userService.UpdateIcon(echoCtx.Request().Context(), middlewares.UserID(echoCtx), request.Icon)
	if err != nil {
		return err
	}
	return echoCtx.JSON(http.StatusOK, newUserResponse(*user))
}

// Get は GET /user/me の処理。自分のプロフィールを返す。
func (userController *UserController) Get(echoCtx echo.Context) error {
	user, err := userController.userService.Get(echoCtx.Request().Context(), middlewares.UserID(echoCtx))
	if err != nil {
		return err
	}
	return echoCtx.JSON(http.StatusOK, newUserResponse(*user))
}
