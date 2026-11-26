package model

// NearbyUser は、位置情報の検索で見つかった近くのユーザー。
type NearbyUser struct {
	UserID string

	// DistanceMeters は、検索の中心からの距離（メートル）。
	DistanceMeters float64

	// Latitude と Longitude は、そのユーザーの最新の位置。
	Latitude  float64
	Longitude float64
}
