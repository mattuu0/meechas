package controller

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/meecha/backend/middlewares"
	"github.com/meecha/backend/model"
	"github.com/meecha/backend/service"
)

// radiusBody は、通知距離のリクエスト・レスポンスの本文。
type radiusBody struct {
	RadiusMeters int `json:"radius_meters"`
}

// ignoreAreaBody は、除外範囲 1 件分のリクエスト・レスポンスの本文。
type ignoreAreaBody struct {
	Name         string  `json:"name"`
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
	RadiusMeters int     `json:"radius_meters"`
}

// ignoresBody は、除外範囲の一覧のリクエスト・レスポンスの本文。
type ignoresBody struct {
	Ignores []ignoreAreaBody `json:"ignores"`
}

// SettingController は、設定（通知距離・除外範囲）のエンドポイントを提供する。
type SettingController struct {
	settingService *service.SettingService
}

// NewSettingController は SettingController を生成する。
func NewSettingController(settingService *service.SettingService) *SettingController {
	return &SettingController{settingService: settingService}
}

// Register は、認証が必要なルートのグループにエンドポイントを登録する。
func (settingController *SettingController) Register(group *echo.Group) {
	group.GET("/setting/radius", settingController.GetRadius)
	group.PUT("/setting/radius", settingController.UpdateRadius)
	group.GET("/setting/ignores", settingController.GetIgnores)
	group.PUT("/setting/ignores", settingController.ReplaceIgnores)
}

// GetRadius は GET /setting/radius の処理。通知距離を返す。
func (settingController *SettingController) GetRadius(echoCtx echo.Context) error {
	radiusMeters, err := settingController.settingService.GetRadius(echoCtx.Request().Context(), middlewares.UserID(echoCtx))
	if err != nil {
		return err
	}
	return echoCtx.JSON(http.StatusOK, radiusBody{RadiusMeters: radiusMeters})
}

// UpdateRadius は PUT /setting/radius の処理。通知距離を更新する。
func (settingController *SettingController) UpdateRadius(echoCtx echo.Context) error {
	var body radiusBody
	if err := bindBody(echoCtx, &body); err != nil {
		return err
	}

	err := settingController.settingService.UpdateRadius(echoCtx.Request().Context(), middlewares.UserID(echoCtx), body.RadiusMeters)
	if err != nil {
		return err
	}
	return echoCtx.JSON(http.StatusOK, body)
}

// GetIgnores は GET /setting/ignores の処理。除外範囲の一覧を返す。
func (settingController *SettingController) GetIgnores(echoCtx echo.Context) error {
	areas, err := settingController.settingService.GetIgnoreAreas(echoCtx.Request().Context(), middlewares.UserID(echoCtx))
	if err != nil {
		return err
	}

	body := ignoresBody{Ignores: make([]ignoreAreaBody, 0, len(areas))}
	for _, area := range areas {
		body.Ignores = append(body.Ignores, ignoreAreaBody{
			Name: area.Name, Latitude: area.Latitude, Longitude: area.Longitude, RadiusMeters: area.RadiusMeters,
		})
	}
	return echoCtx.JSON(http.StatusOK, body)
}

// ReplaceIgnores は PUT /setting/ignores の処理。除外範囲を、送られた一覧にすべて置き換える。
func (settingController *SettingController) ReplaceIgnores(echoCtx echo.Context) error {
	var body ignoresBody
	if err := bindBody(echoCtx, &body); err != nil {
		return err
	}

	areas := make([]model.IgnoreArea, 0, len(body.Ignores))
	for _, ignore := range body.Ignores {
		areas = append(areas, model.IgnoreArea{
			Name: ignore.Name, Latitude: ignore.Latitude, Longitude: ignore.Longitude, RadiusMeters: ignore.RadiusMeters,
		})
	}

	if err := settingController.settingService.ReplaceIgnoreAreas(echoCtx.Request().Context(), middlewares.UserID(echoCtx), areas); err != nil {
		return err
	}
	return echoCtx.JSON(http.StatusOK, body)
}
