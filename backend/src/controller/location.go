package controller

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/meecha/backend/middlewares"
	"github.com/meecha/backend/service"
)

// postLocationRequest は、位置情報更新のリクエスト本文。
// 値が省略されたことを検出するために、ポインタで受け取る（0 は有効な座標のため）。
type postLocationRequest struct {
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
}

// nearbyFriendResponse は、近くにいるフレンド 1 人分のレスポンス。
type nearbyFriendResponse struct {
	UserID         string  `json:"user_id"`
	Username       string  `json:"username"`
	Icon           string  `json:"icon"`
	DistanceMeters int     `json:"distance_meters"`
	Latitude       float64 `json:"latitude"`
	Longitude      float64 `json:"longitude"`
}

// postLocationResponse は、位置情報更新のレスポンス。
type postLocationResponse struct {
	Shared  bool                   `json:"shared"`
	Friends []nearbyFriendResponse `json:"friends"`
}

// LocationController は、位置情報のエンドポイントを提供する。
type LocationController struct {
	locationService *service.LocationService
}

// NewLocationController は LocationController を生成する。
func NewLocationController(locationService *service.LocationService) *LocationController {
	return &LocationController{locationService: locationService}
}

// Register は、認証が必要なルートのグループにエンドポイントを登録する。
func (locationController *LocationController) Register(group *echo.Group) {
	group.POST("/location/post", locationController.Post)
}

// Post は POST /location/post の処理。自分の位置を更新し、近くにいるフレンドを返す。
func (locationController *LocationController) Post(echoCtx echo.Context) error {
	var request postLocationRequest
	if err := bindBody(echoCtx, &request); err != nil {
		return err
	}
	if request.Latitude == nil || request.Longitude == nil {
		return echo.NewHTTPError(http.StatusBadRequest, "latitude と longitude は必須です")
	}

	result, err := locationController.locationService.Post(
		echoCtx.Request().Context(), middlewares.UserID(echoCtx), *request.Latitude, *request.Longitude)
	if err != nil {
		return err
	}

	response := postLocationResponse{Shared: result.Shared, Friends: make([]nearbyFriendResponse, 0, len(result.Friends))}
	for _, friend := range result.Friends {
		response.Friends = append(response.Friends, nearbyFriendResponse{
			UserID: friend.UserID, Username: friend.Username, Icon: friend.Icon, DistanceMeters: friend.DistanceMeters,
			Latitude: friend.Latitude, Longitude: friend.Longitude,
		})
	}
	return echoCtx.JSON(http.StatusOK, response)
}
