// Package model は DB のテーブルに対応する構造体を定義するパッケージ。
// ビジネスロジックは持たず、データの形だけを表現する。
package model

import "time"

// User はバックエンドが保持するユーザーのプロフィール情報。
//
// 認証情報（パスワードや外部 IdP との紐付け）は auth サービス側が持つ。
// ここにあるのは「アプリ内で表示する情報」だけ。
type User struct {
	// ID は auth サービスが発行したユーザー ID（JWT の sub クレームと同じ値）。
	// バックエンド側では採番せず、auth が決めた値をそのまま主キーにする。
	ID string `gorm:"primaryKey;type:uuid"`

	// Username はフレンド検索に使う一意のユーザー名。
	Username string `gorm:"uniqueIndex;not null"`

	// Icon はアイコンに使う絵文字（1 文字）。未設定なら空で、アプリはユーザー名の頭文字を表示する。
	Icon string `gorm:"not null;default:''"`

	// CreatedAt は登録日時。GORM が INSERT 時に自動で設定する。
	CreatedAt time.Time
}
