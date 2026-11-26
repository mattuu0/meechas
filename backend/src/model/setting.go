package model

import "time"

// DefaultRadiusMeters は、通知距離を設定していないユーザーに使う初期値（メートル）。
const DefaultRadiusMeters = 500

// UserSetting はユーザーごとの設定。
type UserSetting struct {
	UserID string `gorm:"primaryKey;type:uuid"`

	// RadiusMeters は、フレンドが何メートル以内に来たら知らせるかという通知距離。
	RadiusMeters int `gorm:"not null"`

	UpdatedAt time.Time
}

// IgnoreArea は「この範囲の中では位置を共有しない」という除外範囲（自宅や職場など）。
// 中心の座標と半径で円として表す。
type IgnoreArea struct {
	ID     uint   `gorm:"primaryKey"`
	UserID string `gorm:"type:uuid;not null;index"`

	Name         string // 「自宅」など、本人が分かるための名前
	Latitude     float64
	Longitude    float64
	RadiusMeters int
}
