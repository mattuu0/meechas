package controller

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/meecha/auth/model"
	"github.com/meecha/auth/service"
)

// loginRequest は、ログインのリクエスト本文。
type loginRequest struct {
	// Provider は認証基盤の名前（"firebase" や、開発用の "dev"）。
	Provider string `json:"provider"`

	// Token は、その認証基盤が発行したトークン（Firebase の ID トークンなど）。
	Token string `json:"token"`
}

// loginResponse は、ログインのレスポンス。
type loginResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"` // 有効期間（秒）
	UserID      string `json:"user_id"`
}

// AuthController は、認証のエンドポイントを提供する。
type AuthController struct {
	authService *service.AuthService
}

// NewAuthController は AuthController を生成する。
func NewAuthController(authService *service.AuthService) *AuthController {
	return &AuthController{authService: authService}
}

// Register は、ルートを echo に登録する。
func (authController *AuthController) Register(server *echo.Echo) {
	server.POST("/auth/login", authController.Login)
}

// Login は POST /auth/login の処理。外部トークンを検証し、アクセストークンを返す。
func (authController *AuthController) Login(echoCtx echo.Context) error {
	var request loginRequest
	if err := echoCtx.Bind(&request); err != nil {
		return model.NewInvalidArgument("リクエストの JSON が正しくありません")
	}

	result, err := authController.authService.Login(echoCtx.Request().Context(), request.Provider, request.Token)
	if err != nil {
		return err
	}

	return echoCtx.JSON(http.StatusOK, loginResponse{
		AccessToken: result.AccessToken,
		TokenType:   "Bearer",
		ExpiresIn:   int(time.Until(result.ExpiresAt).Seconds()),
		UserID:      result.UserID,
	})
}
